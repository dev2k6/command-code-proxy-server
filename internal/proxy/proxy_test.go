package proxy

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dev2k6/command-code-proxy-server/internal/api"
)

func TestNonStreamResponseLargeLine(t *testing.T) {
	largeText := strings.Repeat("a", 1500*1024)
	eventLine, err := json.Marshal(api.CCStreamEvent{
		Type: "text-delta",
		Text: largeText,
	})
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}

	ccResp := &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(string(eventLine) + "\n")),
	}

	p := &Proxy{}
	rec := httptest.NewRecorder()
	p.NonStreamResponse(rec, ccResp, "req-1", "test-model", 123456)

	var resp api.OpenAIChatResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if len(resp.Choices) != 1 || resp.Choices[0].Message == nil {
		t.Fatalf("expected 1 choice with message, got %+v", resp.Choices)
	}
	if got, _ := resp.Choices[0].Message.Content.(string); got != largeText {
		t.Fatalf("expected content length %d, got %d", len(largeText), len(got))
	}
}

func TestStreamResponseLargeLine(t *testing.T) {
	largeText := strings.Repeat("b", 1500*1024)
	eventLine, err := json.Marshal(api.CCStreamEvent{
		Type: "text-delta",
		Text: largeText,
	})
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}

	ccResp := &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(string(eventLine) + "\n")),
	}

	p := &Proxy{}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	rec := httptest.NewRecorder()
	p.StreamResponse(rec, req, ccResp, "req-2", "test-model", 123456)

	body := rec.Body.String()
	if !strings.Contains(body, largeText) {
		t.Fatalf("expected streamed SSE body to contain %d-byte payload, got body length %d", len(largeText), len(body))
	}
}
