# vciy-action: Vesper Scanner Crusher, VEX & CISA KEV Receipt Gate

[![vciy VEX audit](https://app.vciy.com/api/v1/badge/vex?status=pass)](https://vciy.com/vex)
[![vciy CISA KEV](https://app.vciy.com/api/v1/badge/kev)](https://vciy.com/scoreboard)

Composite GitHub Action powered by **[vciy](https://vciy.com)** and **[Vesper Sovereign AI](https://vciy.com/vesper)** that:

1. **Crushes raw scanner dumps (`scan-file`)** from **Trivy JSON**, **Grype JSON**, **Snyk JSON**, **SARIF 2.1.0**, **CycloneDX**, **OpenVEX**, or **CSV** against 410,000+ dated CNA, NIST NVD, CISA KEV, and FIRST EPSS receipts.
2. **Posts idempotent Pull Request rebuttal tables (`comment-pr: 'true'`)** with direct dated CVE receipt links (`https://vciy.com/cve/CVE-...`) and live status badges.
3. **Audits CycloneDX VEX (`1.4` to `1.6`), OpenVEX (`v0.2.0`), and OASIS CSAF (`2.0`) (`vex-file`)** to catch active CISA KEV contradictions before an unvetted `not_affected` suppression merges into `main`.
4. **Works immediately with zero API key** (5 free Vesper scan runs/hour and 20 MCP calls/hour per runner IP).

## Quick Start 1: Crush Trivy or Grype Noise & Comment on PRs (Zero Key)

```yaml
name: Vesper Scanner Crusher
on: [pull_request]

permissions:
  contents: read
  pull-requests: write

jobs:
  crush-scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Run Trivy JSON scan
        uses: aquasecurity/trivy-action@0.28.0
        with:
          scan-type: fs
          format: json
          output: trivy.json

      - name: Crush scanner false positives and gate active CISA KEVs
        uses: VoxellInc/vciy-action@v1
        with:
          scan-file: trivy.json
          comment-pr: 'true'
          fail-on-kev-conflict: 'true'
```

## Quick Start 2: Gate OpenVEX or CycloneDX VEX Against CISA KEV

```yaml
      - name: Audit OpenVEX or CycloneDX VEX against CISA KEV
        uses: VoxellInc/vciy-action@v1
        with:
          vex-file: security/openvex.json
          fail-on-kev-conflict: 'true'
```

## Batch-Mint Immutable Decision Records on Merge

With a [vciy Practitioner API key](https://vciy.com/pricing), set `mint: 'true'` to freeze dated source receipts in the immutable R2 vault and emit auditor-verifiable proof URLs into `$GITHUB_STEP_SUMMARY`:

```yaml
      - name: Audit and mint Vulnerability Decision Records
        uses: VoxellInc/vciy-action@v1
        with:
          vex-file: bom.vex.json
          api-key: ${{ secrets.VCIY_API_KEY }}
          mint: 'true'
```

## Live SVG Badges for `README.md` and `SECURITY.md`

Add deterministic, zero-Postgres status and CVE receipt badges straight to any repository `README.md` or `SECURITY.md`:

```markdown
[![vciy VEX audit](https://app.vciy.com/api/v1/badge/vex?status=pass)](https://vciy.com/vex)
[![vciy CISA KEV](https://app.vciy.com/api/v1/badge/kev)](https://vciy.com/kev)
[![CVE-2021-44228](https://app.vciy.com/api/v1/badge/cve/CVE-2021-44228)](https://vciy.com/cve/CVE-2021-44228)
```

## Inputs

| Input | Required | Default | Description |
|---|---|---|---|
| `scan-file` (`report-path`) | No | `""` | Path to Trivy, Grype, Snyk, SARIF 2.1.0, CycloneDX, OpenVEX, or CSV scan dump to crush via Vesper. |
| `vex-file` | No | `""` | Path to CycloneDX VEX (`1.4`-`1.6`), OpenVEX (`v0.2.0`), or CSAF (`2.0`) JSON file. |
| `patch-cve` / `patch-target` | No | `""` | Audit an upstream GitHub fix commit URL, PR URL, or local unified diff for unpatched sibling handlers via `vciy_audit_patch`. |
| `cves` | No | `""` | Comma- or space-separated CVE IDs to look up with dated source receipts. |
| `comment-pr` | No | `"false"` | Post or update an idempotent Pull Request comment with CVE receipt links when running on `pull_request`. |
| `api-key` (`vciy-api-key`) | No | `""` | Optional `VCIY_API_KEY` (`$0` Community key for higher rate limits, or Practitioner key for unlocked exports and `mint`). |
| `mint` | No | `"false"` | Batch-mints immutable Vulnerability Decision Records when `api-key` is provided. |
| `fail-on-kev-conflict` | No | `"true"` | Exit non-zero on active unmitigated CISA KEV obligations or VEX KEV contradictions. |
| `fail-on-unattributed` | No | `"false"` | Exit non-zero if VEX statements omit a human author/signer. |

## Related Links

- **[Vesper Sovereign AI Workbench](https://vciy.com/vesper)**
- **[Weekly Multi-Authority CVE Disagreements](https://vciy.com/disagreements)**
- **[vciy VEX Audit & API](https://vciy.com/vex)**
- **[vciy MCP Server (`@vciy/mcp` / `ai.voxell/vciy`)](https://vciy.com/mcp)**
- **[NVD Lag & Multi-Authority Conflict Scoreboard](https://vciy.com/scoreboard)**
- **[Vulnerability Decision Records](https://vciy.com/vdr)**
- **[Upstream Vulnerability Advisories](https://vciy.com/advisories)**

## License

Apache-2.0. Copyright 2026 Voxell, Inc.

## Live Receipt Badges & Reference Surfaces

Embed a live CISA KEV or per-CVE multi-authority badge in any repository `README.md` or `SECURITY.md`:

```markdown
[![vciy CISA KEV](https://app.vciy.com/api/v1/badge/kev)](https://vciy.com/kev)
[![vciy VEX audit](https://app.vciy.com/api/v1/badge/vex?status=pass)](https://vciy.com/vex)
```

- [Live CISA KEV Catalog & Due Dates](https://vciy.com/kev)
- [CISA BOD 26-04 Compliance Tracker](https://vciy.com/compliance/bod-26-04)
- [Vulnerability Decision Records (VDR)](https://vciy.com/vdr)
- [vciy Security Advisories](https://vciy.com/advisories) & [Practitioner Field Notes](https://vciy.com/articles)
