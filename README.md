# vciy-action: CycloneDX VEX, OpenVEX & CISA KEV Receipt Gate

[![vciy VEX audit](https://app.vciy.com/api/v1/badge/vex?status=pass)](https://vciy.com/vex)
[![vciy CISA KEV](https://app.vciy.com/api/v1/badge/kev)](https://vciy.com/scoreboard)

Composite GitHub Action that audits **CycloneDX VEX (`1.4` to `1.6`)**, **OpenVEX (`v0.2.0`)**, **OASIS CSAF (`2.0`)**, and **CVE identifier lists** against live CISA KEV, cvelistV5 CNA, NIST NVD, and FIRST EPSS source receipts from [vciy.com](https://vciy.com).

- **Works immediately with zero API key** (20 calls/hour per runner IP over Streamable HTTP MCP at `https://app.vciy.com/api/v1/mcp`).
- **Catches active CISA KEV contradictions** before an unvetted `not_affected` suppression merges into `main`.
- **Flags unattributed VEX suppressions** where scanners or importers stripped the human signer name.
- **Optional immutable custody (`mint: 'true'`)**: pass a Practitioner `VCIY_API_KEY` to batch-mint SHA-256 hash-chained Vulnerability Decision Records with frozen NVD, KEV, and EPSS evidence.

## Quick Start (Zero API Key Required)

```yaml
name: VEX & KEV Gate
on: [pull_request]

jobs:
  vex-gate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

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

## Inspect Multi-Authority CVE Receipts in PRs

42.35% of dual-scored CVEs cross Critical/High/Medium/Low severity bands between the assigning CNA and NIST NVD ([benchmark dataset](https://vciy.com/scoreboard)). Inspect specific CVEs directly in your workflow summary:

```yaml
      - name: Inspect CNA vs NVD vs CISA KEV receipts
        uses: VoxellInc/vciy-action@v1
        with:
          cves: CVE-2021-44228,CVE-2026-56164
```

## Live SVG Badges for READMEs

Add deterministic, zero-Postgres status and CVE receipt badges straight to any repository `README.md`:

```markdown
[![vciy VEX audit](https://app.vciy.com/api/v1/badge/vex?status=pass)](https://vciy.com/vex)
[![vciy CISA KEV](https://app.vciy.com/api/v1/badge/kev)](https://vciy.com/kev)
[![CVE-2021-44228](https://app.vciy.com/api/v1/badge/cve/CVE-2021-44228)](https://vciy.com/cve/CVE-2021-44228)
```

## Inputs

| Input | Required | Default | Description |
|---|---|---|---|
| `vex-file` | No | `""` | Path to CycloneDX VEX (`1.4`-`1.6`), OpenVEX (`v0.2.0`), or CSAF (`2.0`) JSON file. |
| `cves` | No | `""` | Comma- or space-separated CVE IDs to look up with dated source receipts. |
| `api-key` | No | `""` | Optional `VCIY_API_KEY` (`$0` Community key for higher rate limits, or Practitioner key for `mint`). |
| `mint` | No | `"false"` | Batch-mint immutable Vulnerability Decision Records when `api-key` is provided. |
| `fail-on-kev-conflict` | No | `"true"` | Exit non-zero if a `not_affected` claim conflicts with active CISA KEV. |
| `fail-on-unattributed` | No | `"false"` | Exit non-zero if VEX statements omit a human author/signer. |

## Related Links

- **[vciy VEX Audit & API](https://vciy.com/vex)**
- **[vciy MCP Server (`@vciy/mcp` / `ai.voxell/vciy`)](https://vciy.com/mcp)**
- **[NVD Lag & Multi-Authority Conflict Scoreboard](https://vciy.com/scoreboard)**
- **[Vulnerability Decision Records](https://vciy.com/vdr)**

## License

Apache-2.0. Copyright 2026 Voxell, Inc.
