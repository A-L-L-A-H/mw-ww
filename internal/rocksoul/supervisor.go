package rocksoul

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

var daemonPorts = []int{4510, 4520, 4530, 4540}

type PortStatus struct {
	Port    int  `json:"port"`
	Healthy bool `json:"healthy"`
}
type Status struct {
	Mode    string       `json:"mode"`
	Ports   []PortStatus `json:"ports"`
	Ollama  bool         `json:"ollama"`
	Healthy bool         `json:"healthy"`
}
type Release struct {
	TagName string `json:"tag_name"`
	Name    string `json:"name"`
	HTMLURL string `json:"html_url"`
}

func NormalizeMode(mode string) string {
	if strings.EqualFold(strings.TrimSpace(mode), "dx") || strings.EqualFold(strings.TrimSpace(mode), "developer") {
		return "dx"
	}
	return "user"
}
func Probe(ctx context.Context, client *http.Client, port int) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/health", port), nil)
	if err != nil {
		return false
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}
func GetStatus(ctx context.Context) Status {
	client := &http.Client{Timeout: 800 * time.Millisecond}
	s := Status{Mode: NormalizeMode(os.Getenv("ROCKSOUL_MODE"))}
	for _, p := range daemonPorts {
		s.Ports = append(s.Ports, PortStatus{Port: p, Healthy: Probe(ctx, client, p)})
	}
	s.Ollama = ProbeURL(ctx, client, "http://127.0.0.1:11434/api/tags")
	s.Healthy = s.Ollama
	for _, p := range s.Ports {
		s.Healthy = s.Healthy && p.Healthy
	}
	return s
}
func ProbeURL(ctx context.Context, client *http.Client, url string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}
func CheckReleases(ctx context.Context, baseURL, mirrorURL string) ([]Release, error) {
	client := &http.Client{Timeout: 2 * time.Second}
	urls := []string{strings.TrimRight(baseURL, "/") + "/api/releases"}
	if strings.TrimSpace(mirrorURL) != "" {
		urls = append(urls, mirrorURL)
	}
	var last error
	for _, u := range urls {
		req, e := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if e != nil {
			last = e
			continue
		}
		resp, e := client.Do(req)
		if e != nil {
			last = e
			continue
		}
		var r []Release
		e = json.NewDecoder(resp.Body).Decode(&r)
		_ = resp.Body.Close()
		if e == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return r, nil
		}
		last = e
	}
	return nil, last
}
