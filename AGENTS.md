# AGENTS.md — machine instructions for wiring a SIEM to the Port Cyber Alliance API

You are an AI coding agent. Your task: make the host application forward its security events to the
Port Cyber Alliance (PCA) API by calling **`POST /incidents`**. Follow this contract exactly.

## Connection

- **Base URL:** the env var `PCA_API_BASE` (default `https://portcyberalliance.org/wp-json/pca/v1`).
- **Auth header on every request:** `X-API-Key: <the operator's key>` (env var `PCA_API_KEY`, format
  `pca_live_<6hex>_<32hex>`). Never hard-code the key; read it from the environment / a secret store.
- **Content-Type:** `application/json`.

## The call

`POST {PCA_API_BASE}/incidents` with a JSON body matching the `IncidentIn` schema:

```json
{
  "severity": "high",                 // required: one of low|medium|high|critical
  "title": "Crane HMI brute-force",   // required: string, max 200 chars
  "cve_ids": ["CVE-2026-1234"],       // optional: array of strings
  "src_ip": "203.0.113.7",            // optional: valid IPv4/IPv6
  "payload": { "siem": "wazuh" }      // optional: the raw source event (any object)
}
```

Success = **`201`** with body `{"incident_id": "...", "status": "new"}`.

## Mapping instructions

1. Find where the host app emits or logs a security-relevant event (SIEM alert, WAF block, auth
   anomaly, IDS hit).
2. Map that event onto the `IncidentIn` fields above: pick a `severity`, a short `title`, attach any
   `cve_ids`/`src_ip` you have, and put the **entire original event** into `payload`.
3. POST it with the `X-API-Key` header. Do not batch — one incident per POST.

## Error handling (do not retry blindly)

| Status | Meaning | Action |
|---|---|---|
| `401` | invalid or revoked key | stop; surface "regenerate your PCA API key" to the operator |
| `422` | schema validation failed | fix the body to satisfy the required fields, then retry once |
| `429` | over daily quota | back off until the `reset_at` in the response; do not hammer |
| `5xx` | server error | exponential backoff, max 5 attempts |

## Reference

The authoritative contract is the vendored [`openapi.yaml`](openapi.yaml) (OpenAPI 3.1). The per-language
runnable examples in `snippets/` are generated from its `x-codeSamples` — read them for a working call.
