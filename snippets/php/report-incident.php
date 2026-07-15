<?php
// Report a security incident to the Port Cyber Alliance API.
$base = getenv("PCA_API_BASE") ?: "https://portcyberalliance.org/wp-json/pca/v1";
$body = json_encode(["severity" => "high", "title" => "Crane HMI brute-force", "cve_ids" => ["CVE-2026-1234"], "src_ip" => "203.0.113.7", "payload" => ["siem" => "wazuh"]]);
$ch = curl_init($base . "/incidents");
curl_setopt_array($ch, [CURLOPT_POST => true, CURLOPT_RETURNTRANSFER => true, CURLOPT_HTTPHEADER => ["X-API-Key: " . getenv("PCA_API_KEY"), "Content-Type: application/json"], CURLOPT_POSTFIELDS => $body]);
$out = curl_exec($ch);
echo curl_getinfo($ch, CURLINFO_HTTP_CODE) . " " . $out . "\n";
