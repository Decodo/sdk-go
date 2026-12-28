package decodo

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestScrapeAsync_QueuesBingAiModePromptOnTaskRoute(t *testing.T) {
	var gotPath string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		writeJSON(w, map[string]any{"id": "task-1", "status": "pending"})
	}))
	defer srv.Close()

	api := newTestWebScrapingAPI(t, srv)
	params := NewBingAiModeParams()
	params.Prompt = Ptr("What are the top three dog breeds?")
	params.Parse = Ptr(true)

	task, err := api.ScrapeAsync(context.Background(), params)
	if err != nil {
		t.Fatalf("ScrapeAsync error: %v", err)
	}
	if task.ID != "task-1" {
		t.Fatalf("task ID = %q, want task-1", task.ID)
	}
	if gotPath != scraperAPITaskPath {
		t.Fatalf("path = %q, want %q", gotPath, scraperAPITaskPath)
	}

	var payload map[string]any
	if err := json.Unmarshal(gotBody, &payload); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	want := map[string]any{"target": "bing_ai_mode", "prompt": "What are the top three dog breeds?", "parse": true}
	if len(payload) != len(want) {
		t.Fatalf("payload = %v, want %v", payload, want)
	}
	for key, value := range want {
		if payload[key] != value {
			t.Fatalf("payload[%q] = %v, want %v", key, payload[key], value)
		}
	}
}
