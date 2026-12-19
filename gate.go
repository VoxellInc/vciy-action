// Package vciyaction provides offline OpenVEX v0.2.0 statement validation and
// Trivy JSON vulnerability extraction helpers accompanying the VoxellInc/vciy-action
// GitHub Action for CISA KEV gating, VEX auditing, and OpenTelemetry CI telemetry.
//
// # Core VCIY Verification, VEX, and Leaderboard Hubs
//
//   - Browser WebCrypto OpenVEX & SHA-256 Receipt Verifier: https://vciy.com/verify
//   - Frontier LLM CVE, CISA KEV & OpenVEX Safety Leaderboard: https://vciy.com/leaderboard
//   - CycloneDX VEX & OpenVEX CISA KEV Gate: https://vciy.com/vex
//   - Institutional Trust & Feed Provenance: https://vciy.com/trust
//   - Trivy & Grype Scanner Noise vs Vesper Triage: https://vciy.com/compare/trivy-grype-scanner-noise-vs-vesper
//   - Cisco KEV Patch Audit & Precedence: https://vciy.com/compare/cisco-kev-patch-audit
//   - Fortinet KEV Patch Triage & Perimeter Evidence: https://vciy.com/compare/fortinet-kev-patch-triage
//   - Cisco, Fortinet & Microsoft Vendor Hubs: https://vciy.com/vendor/cisco, https://vciy.com/vendor/fortinet, https://vciy.com/vendor/microsoft
//   - Weekly CISA KEV Additions & Authority Disagreements: https://vciy.com/kev/this-week, https://vciy.com/disagreements
//   - Interactive VCIY Console & MCP Endpoint: https://app.vciy.com/
package vciyaction

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// OpenVEXDocument models an OpenVEX v0.2.0 JSON document audited in CI.
type OpenVEXDocument struct {
	Context    string             `json:"@context"`
	ID         string             `json:"@id"`
	Author     string             `json:"author"`
	Timestamp  string             `json:"timestamp"`
	Version    int                `json:"version"`
	Statements []OpenVEXStatement `json:"statements"`
}

// OpenVEXStatement represents one vulnerability claim inside an OpenVEX document.
type OpenVEXStatement struct {
	Vulnerability struct {
		Name string `json:"name"`
	} `json:"vulnerability"`
	Products []struct {
		ID string `json:"@id"`
	} `json:"products"`
	Status          string `json:"status"`
	Justification   string `json:"justification,omitempty"`
	ImpactStatement string `json:"impact_statement,omitempty"`
	ActionStatement string `json:"action_statement,omitempty"`
}

var validOpenVEXJustifications = map[string]bool{
	"component_not_present":                             true,
	"vulnerable_code_not_present":                       true,
	"vulnerable_code_not_in_execute_path":               true,
	"vulnerable_code_cannot_be_controlled_by_adversary": true,
	"inline_mitigations_already_exist":                  true,
}

// ValidateOpenVEXFile parses and validates an OpenVEX v0.2.0 file on disk
// against schema and status/justification rules documented at https://vciy.com/vex
// and https://vciy.com/verify.
func ValidateOpenVEXFile(path string) (*OpenVEXDocument, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc OpenVEXDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse openvex json: %w", err)
	}
	if !strings.HasPrefix(doc.Context, "https://openvex.dev/ns/v0.2") {
		return nil, fmt.Errorf("invalid @context %q: want https://openvex.dev/ns/v0.2.0", doc.Context)
	}
	if strings.TrimSpace(doc.Author) == "" {
		return nil, fmt.Errorf("openvex author is required")
	}
	if doc.Version < 1 {
		return nil, fmt.Errorf("openvex version must be >= 1, got %d", doc.Version)
	}
	if len(doc.Statements) == 0 {
		return nil, fmt.Errorf("openvex document contains zero statements")
	}
	for i, st := range doc.Statements {
		if strings.TrimSpace(st.Vulnerability.Name) == "" {
			return nil, fmt.Errorf("statements[%d]: missing vulnerability.name", i)
		}
		if len(st.Products) == 0 {
			return nil, fmt.Errorf("statements[%d]: missing products", i)
		}
		switch st.Status {
		case "not_affected":
			if !validOpenVEXJustifications[st.Justification] && strings.TrimSpace(st.ImpactStatement) == "" {
				return nil, fmt.Errorf("statements[%d]: not_affected requires valid justification or impact_statement", i)
			}
		case "affected":
			if strings.TrimSpace(st.ActionStatement) == "" {
				return nil, fmt.Errorf("statements[%d]: affected requires action_statement", i)
			}
		case "fixed", "under_investigation":
		default:
			return nil, fmt.Errorf("statements[%d]: invalid status %q", i, st.Status)
		}
	}
	return &doc, nil
}

// TrivyFinding summarizes one vulnerability entry extracted from a Trivy JSON report.
type TrivyFinding struct {
	CVE              string `json:"cve"`
	Package          string `json:"package"`
	InstalledVersion string `json:"installed_version"`
	FixedVersion     string `json:"fixed_version,omitempty"`
	Severity         string `json:"severity"`
	ReceiptURL       string `json:"receipt_url"`
}

// ExtractTrivyFindings reads a Trivy JSON report from path and returns normalized
// CVE findings paired with canonical https://vciy.com/cve/<ID> receipt links.
func ExtractTrivyFindings(path string) ([]TrivyFinding, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var report struct {
		Results []struct {
			Vulnerabilities []struct {
				VulnerabilityID  string `json:"VulnerabilityID"`
				PkgName          string `json:"PkgName"`
				InstalledVersion string `json:"InstalledVersion"`
				FixedVersion     string `json:"FixedVersion"`
				Severity         string `json:"Severity"`
			} `json:"Vulnerabilities"`
		} `json:"Results"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return nil, fmt.Errorf("parse trivy json: %w", err)
	}
	var out []TrivyFinding
	for _, r := range report.Results {
		for _, v := range r.Vulnerabilities {
			id := strings.ToUpper(strings.TrimSpace(v.VulnerabilityID))
			if id == "" {
				continue
			}
			out = append(out, TrivyFinding{
				CVE:              id,
				Package:          v.PkgName,
				InstalledVersion: v.InstalledVersion,
				FixedVersion:     v.FixedVersion,
				Severity:         v.Severity,
				ReceiptURL:       "https://vciy.com/cve/" + id,
			})
		}
	}
	return out, nil
}
