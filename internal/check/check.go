package check

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/shellhaki/pingtext/internal/config"
)

type Severity int

const (
	SeverityError Severity = iota
	SeverityWarning
)

func (s Severity) String() string {
	if s == SeverityError {
		return "error"
	}
	return "warning"
}

type Finding struct {
	Line     int
	Severity Severity
	Rule     string
	Excerpt  string
}

func (f Finding) String() string {
	return fmt.Sprintf("line %d: %s [%s] %s", f.Line, f.Severity, f.Rule, f.Excerpt)
}

func HasErrors(findings []Finding) bool {
	for _, f := range findings {
		if f.Severity == SeverityError {
			return true
		}
	}
	return false
}

func mask(match string) string {
	if len(match) <= 4 {
		return "****"
	}
	return match[:4] + "****"
}

func isPlaceholderValue(rawValue string) bool {
	value := strings.TrimSpace(strings.Trim(rawValue, "\"'`"))
	if value == "" || value == "null" || value == "undefined" {
		return true
	}
	if strings.HasPrefix(value, "<") && strings.HasSuffix(value, ">") {
		return true
	}
	switch strings.ToLower(value) {
	case "your_api_key", "your-api-key", "your api key", "xxxx", "xxx", "xx", "x":
		return true
	}
	if strings.Trim(value, ".") == "" {
		return true
	}
	if strings.HasPrefix(value, "$") {
		return true
	}
	if strings.HasPrefix(value, "process.env.") {
		return true
	}
	return false
}

const bt = "\x60"

var assignmentPattern = regexp.MustCompile(
	`(?i)\b([A-Za-z0-9_]*?(?:SECRET|TOKEN|PASSWORD|API_KEY)[A-Za-z0-9_]*)\s*["'` + bt + `]?\s*[=:]\s*["'` + bt + `]?(.*?)["'` + bt + `]?\s*$`,
)

var sourcePathPattern = regexp.MustCompile(`(?:^|[\s"'` + bt + `])src\/\S+`)

type rule struct {
	name     string
	severity Severity
	pattern  *regexp.Regexp
	suppress func(groups []string) bool
}

func mustRule(name string, severity Severity, expr string) rule {
	return rule{name: name, severity: severity, pattern: regexp.MustCompile(expr)}
}

var lineRules = []rule{
	mustRule("private-key", SeverityError, `-----BEGIN (?:[A-Z0-9 ]+ )?PRIVATE KEY-----`),
	mustRule("aws-access-key", SeverityError, `\bAKIA[0-9A-Z]{16}\b`),
	mustRule("github-token", SeverityError, `\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{36,}\b|\bgithub_pat_[A-Za-z0-9_]{20,}\b`),
	mustRule("stripe-secret-key", SeverityError, `\b(?:sk|rk)_(?:live|test)_[A-Za-z0-9]{24,}\b`),
	mustRule("slack-token", SeverityError, `\bxox[baprs]-[0-9A-Za-z-]{10,}\b`),
	mustRule("openai-api-key", SeverityError, `\bsk-[A-Za-z0-9_-]{20,}\b`),
	mustRule("google-api-key", SeverityError, `\bAIza[A-Za-z0-9_-]{35}\b`),
	mustRule("jwt", SeverityError, `\beyJ[A-Za-z0-9_-]+\.eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\b`),
	mustRule("connection-string", SeverityError, `\b(?:postgres|postgresql|mysql|mongodb(?:\+srv)?|redis|rediss):\/\/[^\s:\/@]+:[^\s@\/]+@`),
	{
		name:     "secret-assignment",
		severity: SeverityError,
		pattern:  assignmentPattern,
		suppress: func(groups []string) bool {
			if len(groups) < 3 {
				return true
			}
			return isPlaceholderValue(groups[2])
		},
	},
	mustRule("localhost", SeverityWarning, `(?i)\blocalhost\b`),
	mustRule("local-host", SeverityWarning, `[\w-]{1,64}\.local\b`),
	mustRule("internal-host", SeverityWarning, `[\w-]{1,64}\.internal\b`),
	mustRule("private-ip", SeverityWarning, `\b(?:10\.\d{1,3}\.\d{1,3}\.\d{1,3}|172\.(?:1[6-9]|2\d|3[0-1])\.\d{1,3}\.\d{1,3}|192\.168\.\d{1,3}\.\d{1,3}|127\.\d{1,3}\.\d{1,3}\.\d{1,3})\b`),
	mustRule("admin-path", SeverityWarning, `/admin\b`),
	mustRule("internal-path", SeverityWarning, `/internal\b`),
	{
		name:     "source-path",
		severity: SeverityWarning,
		pattern:  sourcePathPattern,
	},
}

func ScanText(content string) []Finding {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	var findings []Finding

	for i, line := range lines {
		for _, r := range lineRules {
			loc := r.pattern.FindStringSubmatchIndex(line)
			if loc == nil || loc[0] == loc[1] {
				continue
			}
			if r.suppress != nil && r.suppress(r.pattern.FindStringSubmatch(line)) {
				continue
			}
			findings = append(findings, Finding{
				Line:     i + 1,
				Severity: r.severity,
				Rule:     r.name,
				Excerpt:  mask(line[loc[0]:loc[1]]),
			})
		}
	}

	if len(normalized) > config.MaxChars {
		findings = append(findings, Finding{
			Line:     1,
			Severity: SeverityWarning,
			Rule:     "file-too-long",
			Excerpt:  fmt.Sprintf("%d chars****", len(normalized)),
		})
	}

	sections := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "## ") {
			sections++
		}
	}
	if sections > config.MaxSections {
		findings = append(findings, Finding{
			Line:     1,
			Severity: SeverityWarning,
			Rule:     "too-many-sections",
			Excerpt:  fmt.Sprintf("%d sections****", sections),
		})
	}

	sort.Slice(findings, func(a, b int) bool {
		if findings[a].Line != findings[b].Line {
			return findings[a].Line < findings[b].Line
		}
		return findings[a].Rule < findings[b].Rule
	})
	return findings
}
