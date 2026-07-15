package main
// Report a security incident to the Port Cyber Alliance API.
import ("bytes"; "fmt"; "io"; "net/http"; "os")
func main() {
	base := os.Getenv("PCA_API_BASE"); if base == "" { base = "https://portcyberalliance.org/wp-json/pca/v1" }
	body := []byte(`{"severity":"high","title":"Crane HMI brute-force","cve_ids":["CVE-2026-1234"],"src_ip":"203.0.113.7","payload":{"siem":"wazuh"}}`)
	req, _ := http.NewRequest("POST", base+"/incidents", bytes.NewReader(body))
	req.Header.Set("X-API-Key", os.Getenv("PCA_API_KEY")); req.Header.Set("Content-Type", "application/json")
	resp, _ := http.DefaultClient.Do(req); defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body); fmt.Println(resp.StatusCode, string(b))
}
