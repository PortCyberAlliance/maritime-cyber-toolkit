#!/usr/bin/env node
// Report a security incident to the Port Cyber Alliance API (Node 18+ fetch).
const base = process.env.PCA_API_BASE || "https://portcyberalliance.org/wp-json/pca/v1";
const body = {severity: "high", title: "Crane HMI brute-force", cve_ids: ["CVE-2026-1234"], src_ip: "203.0.113.7", payload: {siem: "wazuh"}};
const res = await fetch(base + "/incidents", {method: "POST", headers: {"X-API-Key": process.env.PCA_API_KEY, "Content-Type": "application/json"}, body: JSON.stringify(body)});
console.log(res.status, await res.text());
