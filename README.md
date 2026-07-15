# maritime-cyber-toolkit

Copy-paste integration snippets for the **Port Cyber Alliance API** — in every language, for humans
**and** coding agents. Drop a few lines into your app and start streaming security events to PCA.

> **Generated, not hand-written.** Every snippet and the vendored `openapi.yaml` are generated from the
> Port Cyber Alliance OpenAPI single source of truth — never edit them by hand (see *Regenerating*).

## Quickstart (humans)

1. **Get an API key.** Register on the PCA site → *My Account → API Keys → Create key* (shown once).
   See the Get-Started page (I7).
2. **Set two env vars:**
   ```bash
   export PCA_API_BASE="https://portcyberalliance.org/wp-json/pca/v1"   # the PCA API base
   export PCA_API_KEY="pca_live_xxxxxx_your_secret_here"                # the key you just created
   ```
3. **Copy a snippet and run it** — each one reports a canonical incident:

   | Language | File |
   |---|---|
   | curl | `snippets/curl/report-incident.sh` |
   | Python | `snippets/python/report-incident.py` |
   | JavaScript (Node) | `snippets/js/report-incident.mjs` |
   | PHP | `snippets/php/report-incident.php` |
   | Go | `snippets/go/report-incident.go` |

   A success prints `201 {"incident_id":"…","status":"new"}`.

## The canonical event (`IncidentIn`)

Every snippet POSTs to `POST /incidents` with these fields:

| Field | Type | Notes |
|---|---|---|
| `severity` | `low\|medium\|high\|critical` | required |
| `title` | string ≤ 200 | required |
| `cve_ids` | string[] | optional |
| `src_ip` | string (IPv4/IPv6) | optional |
| `payload` | object | optional — your raw SIEM event |

Auth is the `X-API-Key` header. Map your SIEM event onto these fields, then POST.

## Errors

| Code | Meaning | Fix |
|---|---|---|
| `401` | bad / revoked key | regenerate your key (My Account → API Keys) |
| `422` | bad schema | check the required fields above |
| `429` | over quota | wait for `reset_at` (free-tier daily cap) |

## For coding agents

Hand [`AGENTS.md`](AGENTS.md) to your AI dev agent — it contains machine-followable instructions to
wire your SIEM to `POST /incidents` unattended.

## Regenerating

Snippets + the vendored `openapi.yaml` are generated from the SOT by
`scripts/gen_snippets.py` (in the parent monorepo). Run it after any spec change; CI drift-checks
with `--check`. Never hand-edit `snippets/**`.
