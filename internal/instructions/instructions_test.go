package instructions

import (
	"strings"
	"testing"
)

func TestTemplateContainsPRDSections(t *testing.T) {
	tmpl := Template()
	for _, want := range []string{
		"You are writing the knowledge file",
		"## heading per topic",
		"Never include:",
		"Unreleased, disabled or feature-flagged functionality",
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("template missing %q", want)
		}
	}
}

func TestParseExcludeAcceptance(t *testing.T) {
	got := ParseExclude("billing, admin,,billing")
	want := []string{"billing", "admin"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("ParseExclude = %v, want %v", got, want)
	}
}

func TestBuildAppendsExactlyTwoLines(t *testing.T) {
	out := Build("billing, admin,,billing")
	if strings.Count(out, "\n- billing\n") != 1 {
		t.Errorf("expected exactly one - billing line, got:\n%s", out)
	}
	if strings.Count(out, "\n- admin\n") != 1 {
		t.Errorf("expected exactly one - admin line, got:\n%s", out)
	}
	never := strings.Index(out, "Never include:")
	billing := strings.Index(out, "- billing")
	admin := strings.Index(out, "- admin")
	if !(never >= 0 && billing > never && admin > billing) {
		t.Errorf("exclude lines must follow Never include, in order: never=%d billing=%d admin=%d", never, billing, admin)
	}
}

func TestBuildEmptyExcludeReturnsTemplate(t *testing.T) {
	if Build("") != strings.TrimRight(Template(), "\n")+"\n" {
		t.Error("empty exclude should return the template unchanged")
	}
}
