package check

import (
	"strings"
	"testing"

	"github.com/shellhaki/pingtext/internal/config"
)

func ruleNames(content string) map[string]bool {
	names := make(map[string]bool)
	for _, f := range ScanText(content) {
		names[f.Rule] = true
	}
	return names
}

func TestCleanContent(t *testing.T) {
	content := "## How do I reset my password?\nGo to Settings > Account.\n"
	if findings := ScanText(content); len(findings) != 0 {
		t.Fatalf("clean content: got %v, want no findings", findings)
	}
}

var errorCases = []struct {
	rule   string
	input  string
	secret string
}{
	{"private-key", "-----BEGIN RSA PRIVATE KEY-----", "-----BEGIN RSA PRIVATE KEY-----"},
	{"aws-access-key", "key: AKIAIOSFODNN7EXAMPLE", "AKIAIOSFODNN7EXAMPLE"},
	{"github-token", "token ghp_" + strings.Repeat("A", 36), "ghp_" + strings.Repeat("A", 36)},
	{"github-token", "token github_pat_" + strings.Repeat("A", 22), "github_pat_" + strings.Repeat("A", 22)},
	{"stripe-secret-key", "stripe sk_live_" + strings.Repeat("A", 24), "sk_live_" + strings.Repeat("A", 24)},
	{"slack-token", "slack " + strings.Join([]string{"xox" + "p", "123456789012", "123456789012", "123456789012", "abcdef"}, "-"), strings.Join([]string{"xox" + "p", "123456789012", "123456789012", "123456789012", "abcdef"}, "-")},
	{"openai-api-key", "openai sk-" + strings.Repeat("A", 48), "sk-" + strings.Repeat("A", 48)},
	{"google-api-key", "google AIza" + strings.Repeat("A", 35), "AIza" + strings.Repeat("A", 35)},
	{"jwt", "jwt eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.SflKxwRJSMeKKF2QT4", "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.SflKxwRJSMeKKF2QT4"},
	{"connection-string", "postgres://user:s3cr3tp4ss@db.example.com/app", "postgres://user:s3cr3tp4ss@db.example.com/app"},
	{"connection-string", "mongodb+srv://user:hunter2@cluster.example.com/app", "mongodb+srv://user:hunter2@cluster.example.com/app"},
	{"connection-string", "rediss://user:hunter2@cache.example.com:6379/0", "rediss://user:hunter2@cache.example.com:6379/0"},
	{"secret-assignment", "API_TOKEN=SUPERSECRETVALUE123", "SUPERSECRETVALUE123"},
	{"secret-assignment", `"db_password": "hunter2hunter2"`, "hunter2hunter2"},
}

func TestErrorRulesFlagAndMask(t *testing.T) {
	for _, tc := range errorCases {
		t.Run(tc.rule, func(t *testing.T) {
			found := false
			for _, f := range ScanText(tc.input) {
				if f.Rule != tc.rule {
					continue
				}
				found = true
				if f.Severity != SeverityError {
					t.Errorf("severity = %v, want error", f.Severity)
				}
				rendered := f.String()
				if strings.Contains(rendered, tc.secret) {
					t.Errorf("full secret %q leaked in %q", tc.secret, rendered)
				}
				want := tc.secret[:4] + "****"
				if tc.rule == "secret-assignment" {
					want = strings.TrimLeft(tc.input, "\"")[:4] + "****"
				}
				if f.Excerpt != want {
					t.Errorf("excerpt = %q, want %q", f.Excerpt, want)
				}
				if !strings.Contains(rendered, want) {
					t.Errorf("expected masked excerpt %q in %q", want, rendered)
				}
			}
			if !found {
				t.Errorf("rule %s not triggered by %q", tc.rule, tc.input)
			}
		})
	}
}

var errorPassCases = []struct{ rule, input string }{
	{"aws-access-key", "AKIA123"},
	{"stripe-secret-key", "pk_live_" + strings.Repeat("A", 24)},
	{"github-token", "ghp_short"},
	{"connection-string", "postgres://user@db.example.com/app"},
}

func TestErrorRulesPassing(t *testing.T) {
	for _, tc := range errorPassCases {
		if ruleNames(tc.input)[tc.rule] {
			t.Errorf("rule %s falsely triggered by %q", tc.rule, tc.input)
		}
	}
	if HasErrors(ScanText("API_TOKEN\nMY_SECRET\nPASSWORD\n")) {
		t.Error("value-less secret names must not be errors")
	}
}

var warningCases = []struct{ rule, input string }{
	{"localhost", "run http://localhost:3000"},
	{"local-host", "http://printer.local/status"},
	{"internal-host", "db.internal:5432"},
	{"private-ip", "ping 192.168.1.10"},
	{"private-ip", "ping 10.0.0.5"},
	{"private-ip", "ping 172.16.0.9"},
	{"private-ip", "ping 127.0.0.1"},
	{"admin-path", "see /admin/users for more"},
	{"internal-path", "see /internal/metrics for more"},
	{"source-path", "edit src/index.ts to change it"},
	{"file-too-long", strings.Repeat("x", config.MaxChars+1)},
	{"too-many-sections", strings.Repeat("## Topic\n", config.MaxSections+1)},
}

func TestWarningRulesFlag(t *testing.T) {
	for _, tc := range warningCases {
		t.Run(tc.rule, func(t *testing.T) {
			found := false
			for _, f := range ScanText(tc.input) {
				if f.Rule == tc.rule {
					found = true
					if f.Severity != SeverityWarning {
						t.Errorf("severity = %v, want warning", f.Severity)
					}
				}
			}
			if !found {
				t.Errorf("rule %s not triggered by %q", tc.rule, tc.input)
			}
			if HasErrors(ScanText(tc.input)) {
				t.Errorf("warning %s must not be an error", tc.rule)
			}
		})
	}
}

func TestLimitsAtExactlyMaxPass(t *testing.T) {
	sections := strings.Repeat("## Topic\n", config.MaxSections)
	content := strings.Repeat("x", config.MaxChars-len(sections)-1) + "\n" + sections
	names := ruleNames(content)
	if names["file-too-long"] || names["too-many-sections"] {
		t.Errorf("at-limit content triggered size warnings: %v", names)
	}
}

func TestPlaceholdersProduceNoErrors(t *testing.T) {
	inputs := []string{
		"API_TOKEN=<your-token>",
		"API_KEY=YOUR_API_KEY",
		"YOUR_API_KEY",
		"TOKEN=xxxx",
		"SECRET=...",
		"API_KEY=$API_KEY",
		"API_KEY=${API_KEY}",
		"API_KEY=",
	}
	for _, input := range inputs {
		if HasErrors(ScanText(input)) {
			t.Errorf("placeholder %q produced an error", input)
		}
	}
}

func TestNoFullSecretInAnyOutput(t *testing.T) {
	var content strings.Builder
	for _, tc := range errorCases {
		content.WriteString(tc.input)
		content.WriteString("\n")
	}
	for _, f := range ScanText(content.String()) {
		for _, tc := range errorCases {
			if tc.secret != "" && strings.Contains(f.String(), tc.secret) {
				t.Errorf("full secret leaked: %q", f)
			}
		}
	}
}

func TestFindingLineNumber(t *testing.T) {
	content := "line one\nkey is AKIAIOSFODNN7EXAMPLE\nline three"
	for _, f := range ScanText(content) {
		if f.Rule == "aws-access-key" && f.Line != 2 {
			t.Fatalf("line = %d, want 2", f.Line)
		}
	}
}
