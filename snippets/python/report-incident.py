#!/usr/bin/env python3
"""Report a security incident to the Port Cyber Alliance API (stdlib only)."""
import json, os, urllib.request
base = os.environ.get("PCA_API_BASE", "https://portcyberalliance.org/wp-json/pca/v1")
body = {"severity": "high", "title": "Crane HMI brute-force", "cve_ids": ["CVE-2026-1234"], "src_ip": "203.0.113.7", "payload": {"siem": "wazuh"}}
req = urllib.request.Request(base + "/incidents", data=json.dumps(body).encode(), method="POST", headers={"X-API-Key": os.environ["PCA_API_KEY"], "Content-Type": "application/json"})
with urllib.request.urlopen(req) as r:
    print(r.status, r.read().decode())
