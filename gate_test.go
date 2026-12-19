package vciyaction

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateShippedOpenVEXAndTrivyFixtures(t *testing.T) {
	doc, err := ValidateOpenVEXFile(filepath.Join("testdata", "clean.openvex.json"))
	if err != nil {
		t.Fatalf("ValidateOpenVEXFile failed: %v", err)
	}
	if len(doc.Statements) != 1 || doc.Statements[0].Vulnerability.Name != "CVE-2024-23113" {
		t.Fatalf("unexpected OpenVEX statements: %+v", doc.Statements)
	}

	findings, err := ExtractTrivyFindings(filepath.Join("testdata", "sample-trivy.json"))
	if err != nil {
		t.Fatalf("ExtractTrivyFindings failed: %v", err)
	}
	if len(findings) != 2 || findings[0].ReceiptURL != "https://vciy.com/cve/CVE-2021-44228" {
		t.Fatalf("unexpected Trivy findings: %+v", findings)
	}
}

func TestCanonicalHubsAndZeroEmDashes(t *testing.T) {
	wantURLs := []string{
		"https://vciy.com/verify",
		"https://vciy.com/leaderboard",
		"https://vciy.com/vex",
		"https://vciy.com/trust",
		"https://vciy.com/compare/trivy-grype-scanner-noise-vs-vesper",
		"https://app.vciy.com/",
	}
	for _, f := range []string{"README.md", "gate.go"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		s := string(b)
		for _, u := range wantURLs {
			if !strings.Contains(s, u) {
				t.Errorf("%s missing canonical URL %s", f, u)
			}
		}
		for _, bad := range []string{"\u2014", "\u2013", "&mdash;", "&#8212;", " -- ", "vciy-2026-0007"} {
			if strings.Contains(s, bad) {
				t.Errorf("%s contains forbidden token %q", f, bad)
			}
		}
	}
}
