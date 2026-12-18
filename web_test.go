package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var h map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&h)
	resp.Body.Close()
	if h["ok"] != true || h["agente"] != "ara1632" || h["porta"] != float64(16320) {
		t.Fatalf("health=%v", h)
	}
	resp, err = http.Post(srv.URL+"/api/log", "application/json", strings.NewReader(DemoJSON))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("analyze status %d", resp.StatusCode)
	}
	resp.Body.Close()
}
