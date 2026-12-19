# VoxellInc/vciy-action: VCIY Vesper Vulnerability & CISA KEV Receipt Gate

[![Go Reference](https://pkg.go.dev/badge/github.com/VoxellInc/vciy-action/v2.svg)](https://pkg.go.dev/github.com/VoxellInc/vciy-action/v2)
[![OpenVEX Verified](https://app.vciy.com/badge/openvex.svg)](https://vciy.com/verify)
[![Live CISA KEV](https://app.vciy.com/badge/kev.svg)](https://vciy.com/kev)
[![AI Docs Truth](https://api.voxell.ai/badge/github.com/voxellinc/vciy-action.svg)](https://voxell.ai/audit/)
[![MCP Registry](https://img.shields.io/badge/MCP_Registry-ai.voxell%2Fvciy-0d6b4a)](https://vciy.com/mcp)

Composite GitHub Action and Go VEX/Trivy helper package (`github.com/VoxellInc/vciy-action/v2`) powered by **[vciy](https://vciy.com)** ([app.vciy.com](https://app.vciy.com/)) and **[Vesper Sovereign AI](https://vciy.com/vesper)** that evaluates lockfiles, container scans, and SBOM/VEX documents against bitemporal CNA, NIST NVD, CISA KEV, and FIRST EPSS receipts:

1. **Crushes raw scanner dumps (`scan-file`)** from **Trivy JSON**, **Grype JSON**, **SARIF 2.1.0**, **CycloneDX**, **OpenVEX**, **Snyk JSON**, or **CSV**.
2. **Posts idempotent Pull Request triage receipts (`post-pr-comment: 'true'`)** with `Act Now (CISA KEV)`, `Cleared by Version`, `Authority Split`, and `Low Exploit Signal` counts plus direct dated CVE receipt links (`https://vciy.com/cve/CVE-...`).
3. **Runs keyless out of the box** on public and private repositories (instant preview + 1-click `claim-url` for `.trivyignore.yaml` and OpenVEX).
4. **Unlocks fail-closed `.trivyignore.yaml` and OpenVEX v0.2.0 in CI** when given a Practitioner `$20/mo` `VCIY_API_KEY` or an autonomous `vk_` key from **[https://agents.vciy.com](https://agents.vciy.com)**.

## Quick Start: `.github/workflows/vciy-triage.yml` (Keyless Mode)

```yaml
name: VCIY Vesper Triage
on:
  pull_request:

permissions:
  contents: read
  pull-requests: write

jobs:
  vesper-triage:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Run Trivy JSON scan
        uses: aquasecurity/trivy-action@0.28.0
        with:
          scan-type: fs
          format: json
          output: trivy.json

      - name: VCIY Vesper Vulnerability & KEV Receipt Gate
        uses: VoxellInc/vciy-action@v1
        with:
          scan-file: trivy.json
          fail-on-kev: 'true'
          post-pr-comment: 'true'
```

## Lockfile Check & OpenTelemetry Metrics (`@v2`, no scanner, no key)

```yaml
      - uses: actions/checkout@v4
      - uses: VoxellInc/vciy-action@v2
        env:
          OTEL_EXPORTER_OTLP_HEADERS: dd-api-key=${{ secrets.DD_API_KEY }}
        with:
          lockfile: package-lock.json
          vciy-token: ${{ secrets.CI_TOKEN }}
          otel-endpoint: https://otlp.datadoghq.com
          fail-on-kev: 'true'
```

vciy places each version in the published range; you make the call and sign it. The job log carries
three counts, a link to the rows behind them, and on a token's first run a claim link:

```text
vciy · 9 findings checked against records as of 2026-12-12
  5  outside the published affected range
  0  could not be placed against a range
  4  inside the affected range
full rows: https://app.vciy.com/ci/run/r_...
claim this repository: https://app.vciy.com/ci/claim/... (works until 2026-12-19)
```

- **Metrics** (OTLP/HTTP JSON gauges): `vciy.cves.suppressed` counts findings placed outside the
  published affected range. `vciy.premise.broken` counts CVEs your VEX documents call not affected
  that CISA lists as Known Exploited. Import the
  [Datadog](https://app.vciy.com/assets/dashboards/vciy-datadog.json) or
  [Grafana](https://app.vciy.com/assets/dashboards/vciy-grafana.json) dashboard.
- **Claim link:** requires the minting browser cookie or your repository's `CI_TOKEN`, so a public log reader cannot hijack it.
- **Token:** it files runs under the repository that first used it. Store it as `CI_TOKEN` in your repository secrets.
- **The gate:** with `fail-on-kev: 'true'` (the default) the step fails when a finding inside a range,
  or one your VEX calls not affected, is on CISA's KEV list, and when vciy cannot be reached. A
  collector that refuses the metrics is a warning.
- **What leaves the runner:** the lockfiles and VEX documents (credentials and tokens inside URLs removed), the
  repository name, and with metrics on the workflow, run id, branch and commit. Your collector
  address and headers never go to vciy. Needs Node 18+, which GitHub-hosted runners have.

The same check from a developer machine: `npx -y github:VoxellInc/vciy-cli scan --otel`.

## Practitioner CI Mode (`$20/mo`): Export Fail-Closed `.trivyignore.yaml` & OpenVEX

Pass either a `VCIY_API_KEY` from [https://app.vciy.com/app/api-keys](https://app.vciy.com/app/api-keys) or an autonomous ZeroClick `vk_` key from [https://agents.vciy.com](https://agents.vciy.com) (`https://agents.vciy.com/manifest.json`) to emit unlocked `.trivyignore.yaml` and OpenVEX v0.2.0 artifacts directly into your workflow workspace:

```yaml
      - name: VCIY Vesper Full Triage & OpenVEX Export
        id: vesper
        uses: VoxellInc/vciy-action@v1
        with:
          scan-file: trivy.json
          api-key: ${{ secrets.VCIY_API_KEY }}
          fail-on-kev: 'true'
          post-pr-comment: 'true'
          trivyignore-output: .trivyignore.yaml
          openvex-output: build/vciy.openvex.json
```

## Gate OpenVEX or CycloneDX VEX & Mint Decision Records

```yaml
      - name: Audit OpenVEX against live CISA KEV and mint VDRs
        uses: VoxellInc/vciy-action@v1
        with:
          vex-file: security/openvex.json
          api-key: ${{ secrets.VCIY_API_KEY }}
          mint: 'true'
          fail-on-kev: 'true'
```

## Streamable HTTP MCP Server (`ai.voxell/vciy`)

Pair CI gating with interactive CVE lookups (`vciy_lookup_cve`), deterministic version checks (`vciy_check_version`), VEX audits (`vciy_audit_vex`), and upstream fix-commit verification (`vciy_audit_patch`) in Claude Code, Cursor, Codex, or Antigravity via **[ai.voxell/vciy](https://vciy.com/mcp)** ([`VoxellInc/vciy-mcp`](https://github.com/VoxellInc/vciy-mcp)):

```bash
claude mcp add --transport http vciy https://app.vciy.com/api/v1/mcp
codex mcp add vciy --url https://app.vciy.com/api/v1/mcp
```

## Inputs & Outputs

### Inputs

| Input | Default | Description |
| :--- | :--- | :--- |
| `scan-file` (`report-path`) | `""` | Path to Trivy JSON, Grype JSON, SARIF 2.1.0, CycloneDX, OpenVEX, Snyk JSON, or CSV file. |
| `api-key` (`vciy-api-key`) | `""` | Optional `VCIY_API_KEY` or `ZC_AGENT_KEY` (`vk_...`) for Practitioner unlocked exports and VDR minting. |
| `fail-on-kev` (`fail-on-kev-conflict`) | `"true"` | Fail step (`exit 1`) when `act-now-kev > 0` or VEX contradicts active CISA KEV. |
| `post-pr-comment` (`comment-pr`) | `"true"` | Post or update an idempotent PR comment (`<!-- vciy-vesper-receipt -->`) on `pull_request` runs. |
| `github-token` | `${{ github.token }}` | GitHub token used for PR comment updates. |
| `trivyignore-output` | `".vciy-trivyignore.yaml"` | Destination path for unlocked `.trivyignore.yaml` when `api-key` is entitled. |
| `openvex-output` | `".vciy.openvex.json"` | Destination path for unlocked OpenVEX v0.2.0 JSON when `api-key` is entitled. |
| `vex-file` | `""` | Optional CycloneDX VEX, OpenVEX, or CSAF JSON document to audit against CISA KEV. |
| `patch-cve` / `patch-target` | `""` | Audit an upstream GitHub commit URL, PR URL, or unified diff via `vciy_audit_patch`. |
| `cves` | `""` | Comma- or space-separated CVE IDs to inspect with dated receipts. |
| `mint` | `"false"` | Batch-mint SHA-256 [Vulnerability Decision Records](https://vciy.com/vdr) for `vex-file`. |
| `lockfile` | `""` | Lockfiles or directories, comma or newline separated. Turns the lockfile check on. |
| `vciy-token` | `""` | CI token; runs are filed on the account that claimed it. |
| `otel-endpoint` | `""` | OTLP/HTTP collector for the two metrics (or set `OTEL_EXPORTER_OTLP_ENDPOINT`). |

### Outputs

| Output | Description |
| :--- | :--- |
| `total-findings` | Total vulnerability findings evaluated in `scan-file`. |
| `act-now-kev` | Active CISA KEV findings requiring remediation (`ACT_NOW_KEV`). |
| `cleared-by-version` | Findings deterministically outside held affected version ranges (`CLEARED_BY_VERSION`). |
| `claim-url` | 1-click 24h Vesper unlock URL when running keyless. |
| `trivyignore-path` | Written path of unlocked `.trivyignore.yaml` (when entitled). |
| `openvex-path` | Written path of unlocked OpenVEX JSON (when entitled). |
| `status` | `pass` or `conflict`. |
| `badge-url` | Live SVG status badge URL. |
| `suppressible-noise` | Total suppressible noise rows (`cleared_by_version + authority_split + low_exploit_signal`). |
| `summary-text` | Full Markdown receipt written to `$GITHUB_STEP_SUMMARY`. |
| `findings`, `outside-range`, `unplaced`, `inside-range` | Lockfile check counts. |
| `premise-broken` | CVEs your VEX calls not affected that are on CISA's KEV list (`unknown` if the list could not be read). |
| `rows-url` | The page listing every finding of the lockfile check. |

## Target Proof Hubs & Intelligence Surfaces

- **[Browser WebCrypto OpenVEX & SHA-256 Receipt Verifier](https://vciy.com/verify)** and **[Institutional Trust & Feed Provenance](https://vciy.com/trust)**
- **[Frontier LLM CVE, CISA KEV & OpenVEX Safety Leaderboard](https://vciy.com/leaderboard)**, **[CycloneDX & OpenVEX CISA KEV Gate](https://vciy.com/vex)**, and **[Authority Disagreements](https://vciy.com/disagreements)**
- **[Trivy & Grype Scanner Noise vs Vesper](https://vciy.com/compare/trivy-grype-scanner-noise-vs-vesper)**, **[NVD Lag Scoreboard](https://vciy.com/scoreboard)**, **[KEV This Week](https://vciy.com/kev/this-week)**, and **[Vulnerability Decision Records](https://vciy.com/vdr)**
- **[Cisco KEV Patch Audit](https://vciy.com/compare/cisco-kev-patch-audit)** ([Cisco Corpus](https://vciy.com/vendor/cisco)), **[Fortinet FortiOS & FortiManager KEV Triage](https://vciy.com/compare/fortinet-kev-patch-triage)** ([Fortinet Corpus](https://vciy.com/vendor/fortinet)), and **[Microsoft Vendor Hub](https://vciy.com/vendor/microsoft)**
- **[Modoboa (`modoboa/modoboa`) CVE & Patch Audit](https://vciy.com/compare/modoboa-cve-patch-audit)** ([Advisory `vciy-2026-0005`](https://vciy.com/advisories/vciy-2026-0005)) and **[openSIS Classic (`os4ed/opensis-classic`) Exposure Receipts](https://vciy.com/compare/opensis-cve-patch-audit)** ([Advisory `vciy-2026-0002`](https://vciy.com/advisories/vciy-2026-0002))

## Citation & License

Cite via [`CITATION.cff`](https://github.com/VoxellInc/vciy-action/blob/main/CITATION.cff). Apache-2.0 License. Copyright (c) 2026 Voxell, Inc.
