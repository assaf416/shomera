package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
)

// Thin client for the doc-manager service (generates isure certificates, KP
// cards, and sends medical-form SMS invites). Base URL from DOC_MANAGER_URL.
func docBase() string {
	if v := os.Getenv("DOC_MANAGER_URL"); v != "" {
		return v
	}
	return "http://localhost:3005"
}

// docPost POSTs JSON to doc-manager and returns the decoded response.
func docPost(path string, payload map[string]interface{}) (map[string]interface{}, int, error) {
	b, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", docBase()+path, bytes.NewReader(b))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Caller", "agent-web")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	var out map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&out)
	return out, resp.StatusCode, nil
}

// docGet GETs JSON from doc-manager and returns the decoded response.
func docGet(path string) (map[string]interface{}, int, error) {
	req, err := http.NewRequest("GET", docBase()+path, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("X-Caller", "employer-web")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	var out map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&out)
	return out, resp.StatusCode, nil
}

// insurer Hebrew name -> doc-manager isure template key (harel has no template)
var insurerKey = map[string]string{"מנורה": "menora", "איילון": "ayalon", "הכשרה": "hachshara"}

// insurer Hebrew name -> a medical-form template key (for the SMS invite)
var insurerMFTemplate = map[string]string{"מנורה": "menora-img", "איילון": "ayalon-current", "הכשרה": "menora-img", "הראל": "menora-img"}

// health-fund Hebrew name -> doc-manager KP card template key
var kpKey = map[string]string{"כללית": "clalit", "לאומית": "leumit", "מאוחדת": "meuhedet"}

// absURL returns an absolute doc-manager URL. doc-manager already returns absolute
// URLs (built from its public_base_url); only prefix when a bare path is returned.
func absURL(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	return docBase() + path
}
