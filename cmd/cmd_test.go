package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	cmd := newRootCmd("0.0.0-test")
	var outBuf, errBuf bytes.Buffer
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs(args)
	err := cmd.Execute()
	code := 0
	if err != nil {
		code = 1
		if ee, ok := err.(*ExitError); ok {
			code = ee.Code
		}
	}
	return code, outBuf.String(), errBuf.String()
}

func TestHelp(t *testing.T) {
	code, out, _ := run(t, "--help")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(out, "pingtext") || !strings.Contains(out, "check") {
		t.Fatalf("help missing content: %q", out)
	}
}

func TestVersion(t *testing.T) {
	code, out, _ := run(t, "--version")
	if code != 0 || strings.TrimSpace(out) != "0.0.0-test" {
		t.Fatalf("version = code %d out %q", code, out)
	}
}

func TestPrintDoesNotTouchClipboard(t *testing.T) {
	code, out, errOut := run(t, "--print")
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %q", code, errOut)
	}
	if !strings.Contains(out, "You are writing the knowledge file") {
		t.Fatalf("stdout missing instructions: %q", out)
	}
}

func TestPrintExcludeAcceptance(t *testing.T) {
	_, out, _ := run(t, "--print", "--exclude", "billing, admin,,billing")
	if strings.Count(out, "\n- billing\n") != 1 || strings.Count(out, "\n- admin\n") != 1 {
		t.Fatalf("exclude lines wrong:\n%s", out)
	}
}

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pingtext.md")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCheckMissingFileExit2(t *testing.T) {
	code, _, _ := run(t, "check", filepath.Join(t.TempDir(), "nope.md"))
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}

func TestCheckSecretExit1Masked(t *testing.T) {
	secret := "AKIAIOSFODNN7EXAMPLE"
	path := writeTemp(t, "## How do I log in?\nkey: "+secret+"\n")
	code, out, errOut := run(t, "check", path)
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if strings.Contains(out, secret) || strings.Contains(errOut, secret) {
		t.Fatalf("full secret leaked: out=%q err=%q", out, errOut)
	}
	if !strings.Contains(out, "AKIA****") {
		t.Fatalf("expected masked excerpt: %q", out)
	}
}

func TestCheckWarningsOnlyExit0(t *testing.T) {
	path := writeTemp(t, "## How do I test locally?\nrun http://localhost:3000\n")
	code, out, _ := run(t, "check", path)
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(out, "localhost") {
		t.Fatalf("expected localhost warning: %q", out)
	}
}

func TestCheckCleanExit0(t *testing.T) {
	path := writeTemp(t, "## How do I log in?\nGo to Settings > Account.\n")
	code, out, _ := run(t, "check", path)
	if code != 0 || !strings.Contains(out, "clean") {
		t.Fatalf("exit = %d, out = %q", code, out)
	}
}
