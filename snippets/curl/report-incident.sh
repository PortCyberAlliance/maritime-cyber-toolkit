#!/usr/bin/env bash
# Report a security incident to the Port Cyber Alliance API.
: "${PCA_API_BASE:=https://portcyberalliance.org/wp-json/pca/v1}"
curl -sS -X POST "$PCA_API_BASE/incidents" \
  -H "X-API-Key: ${PCA_API_KEY:?set PCA_API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{"severity":"high","title":"Crane HMI brute-force","cve_ids":["CVE-2026-1234"],"src_ip":"203.0.113.7","payload":{"siem":"wazuh"}}'
