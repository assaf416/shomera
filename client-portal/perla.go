package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// ---- Perla API client ------------------------------------------------------
// Every page fetches its data from the legacy Perla backend over
// GET {base}/api/client/<path>?... , exactly like the Rails WebController.

func perlaGetRaw(path string, params map[string]string) (interface{}, error) {
	u := cfg.Perla.BaseURL + "/api/client/" + path
	if len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			q.Set(k, v)
		}
		u += "?" + q.Encode()
	}
	req, _ := http.NewRequest("GET", u, nil)
	if cfg.Perla.APIToken != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.Perla.APIToken)
	}
	resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(resp.Body)
	var out interface{}
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// fetch returns the Perla response for path, or demo data when demo mode is on
// (or when the live call fails) so the UI always renders.
func fetch(path string, params map[string]string, demo interface{}) interface{} {
	if cfg.DemoMode {
		return demo
	}
	v, err := perlaGetRaw(path, params)
	if err != nil {
		return demo
	}
	return v
}

func asList(v interface{}) []map[string]interface{} {
	switch x := v.(type) {
	case []map[string]interface{}: // demo data
		return x
	case []interface{}: // live JSON
		out := []map[string]interface{}{}
		for _, it := range x {
			if m, ok := it.(map[string]interface{}); ok {
				out = append(out, m)
			}
		}
		return out
	}
	return []map[string]interface{}{}
}
func asMap(v interface{}) map[string]interface{} {
	if m, ok := v.(map[string]interface{}); ok {
		return m
	}
	return map[string]interface{}{}
}

// ---- typed getters (used by handlers) --------------------------------------

func getSummary(employerID int) map[string]interface{} {
	return asMap(fetch("summary", map[string]string{"id": itoa(employerID)}, demoSummary))
}
func getMessages(email string) []map[string]interface{} {
	return asList(fetch("messages", map[string]string{"email": email}, demoMessages))
}
func getEmployees(employerID int, toUpdate bool) []map[string]interface{} {
	p := map[string]string{"id": itoa(employerID)}
	if toUpdate {
		p["to_update"] = "true"
	}
	return asList(fetch("employees", p, demoEmployees))
}
func getEmployee(employerID int, passport string) map[string]interface{} {
	return asMap(fetch("employee", map[string]string{"id": itoa(employerID), "passport": passport}, demoEmployee))
}
func getPolicies(employerID int) []map[string]interface{} {
	return asList(fetch("policies", map[string]string{"id": itoa(employerID)}, demoPolicies))
}
func getMedicalForms(employerID int) []map[string]interface{} {
	return asList(fetch("medical_forms", map[string]string{"id": itoa(employerID)}, demoMedicalForms))
}
func getInjuryForms(employerID int) []map[string]interface{} {
	return asList(fetch("injury_forms", map[string]string{"id": itoa(employerID)}, demoInjuryForms))
}
func getAggrements(employerID int) []map[string]interface{} {
	return asList(fetch("aggrements", map[string]string{"id": itoa(employerID)}, demoAggrements))
}
func getDocuments(employerID int) []map[string]interface{} {
	return asList(fetch("documents", map[string]string{"id": itoa(employerID)}, demoDocuments))
}

func itoa(i int) string { return fmt.Sprintf("%d", i) }
