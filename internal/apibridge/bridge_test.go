package apibridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"testing"
)

// mockProvider implements ProviderClient for testing.
type mockProvider struct {
	name           string
	authenticated  bool
	promptResponse string
	promptError    error
}

func (m *mockProvider) SendPrompt(ctx context.Context, prompt string) (string, error) {
	if m.promptError != nil {
		return "", m.promptError
	}
	return m.promptResponse, nil
}

func (m *mockProvider) IsAuthenticated() bool { return m.authenticated }
func (m *mockProvider) Name() string          { return m.name }

func TestModelRegistry(t *testing.T) {
	cases := []struct {
		model    string
		wantProv Provider
		wantOK   bool
	}{
		{"gpt-4o", ProviderChatGPT, true},
		{"gemini-2.5-pro", ProviderGemini, true},
		{"grok-3", ProviderGrok, true},
		{"unknown-model", "", false},
	}

	for _, tc := range cases {
		route, ok := ResolveModel(tc.model)
		if ok != tc.wantOK {
			t.Errorf("ResolveModel(%q) ok=%v, want %v", tc.model, ok, tc.wantOK)
			continue
		}
		if ok && route.Provider != tc.wantProv {
			t.Errorf("ResolveModel(%q) provider=%q, want %q", tc.model, route.Provider, tc.wantProv)
		}
	}
}

func TestPrefixMatching(t *testing.T) {
	cases := []struct {
		model    string
		wantProv Provider
		wantOK   bool
	}{
		{"gpt-anything", ProviderChatGPT, true},
		{"gemini-experimental", ProviderGemini, true},
		{"grok-latest", ProviderGrok, true},
	}

	for _, tc := range cases {
		route, ok := ResolveModel(tc.model)
		if ok != tc.wantOK {
			t.Errorf("ResolveModel(%q) ok=%v, want %v", tc.model, ok, tc.wantOK)
			continue
		}
		if ok && route.Provider != tc.wantProv {
			t.Errorf("ResolveModel(%q) provider=%q, want %q", tc.model, route.Provider, tc.wantProv)
		}
	}
}

func TestServerRoutesToCorrectProvider(t *testing.T) {
	srv := NewServer()
	srv.RegisterProvider("chatgpt", &mockProvider{
		name: "ChatGPT", authenticated: true, promptResponse: "chatgpt response",
	}, "gpt-4o")
	srv.RegisterProvider("gemini", &mockProvider{
		name: "Gemini", authenticated: true, promptResponse: "gemini response",
	}, "gemini-2.5-pro")

	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	// Test ChatGPT routing
	resp := sendChatRequest(t, srv.BaseURL(), "gpt-4o", "hello")
	if resp != "chatgpt response" {
		t.Fatalf("chatgpt response = %q", resp)
	}

	// Test Gemini routing
	resp = sendChatRequest(t, srv.BaseURL(), "gemini-2.5-pro", "hello")
	if resp != "gemini response" {
		t.Fatalf("gemini response = %q", resp)
	}
}

func TestServerListsModels(t *testing.T) {
	srv := NewServer()
	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	resp, err := http.Get(srv.BaseURL() + "/v1/models")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}

	var body struct {
		Object string `json:"object"`
		Data   []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Data) == 0 {
		t.Fatal("no models returned")
	}
}

func TestServerHealth(t *testing.T) {
	srv := NewServer()
	srv.RegisterProvider("chatgpt", &mockProvider{
		name: "ChatGPT", authenticated: true,
	})
	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	resp, err := http.Get(srv.BaseURL() + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestServerUnknownModel(t *testing.T) {
	srv := NewServer()
	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	resp, err := http.Post(srv.BaseURL()+"/v1/chat/completions", "application/json",
		bytes.NewReader([]byte(`{"model":"unknown","messages":[{"role":"user","content":"hi"}]}`)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestServerNoProvider(t *testing.T) {
	srv := NewServer()
	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	resp, err := http.Post(srv.BaseURL()+"/v1/chat/completions", "application/json",
		bytes.NewReader([]byte(`{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}]}`)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
}

func sendChatRequest(t *testing.T, baseURL, model, prompt string) string {
	t.Helper()
	body := map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}
	data, _ := json.Marshal(body)

	resp, err := http.Post(baseURL+"/v1/chat/completions", "application/json", bytes.NewReader(data))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}

	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(chatResp.Choices) == 0 {
		t.Fatal("no choices")
	}
	return chatResp.Choices[0].Message.Content
}

// ── Hardening regression tests ──

func TestOversizeBody(t *testing.T) {
	srv := NewServer()
	srv.RegisterProvider("chatgpt", &mockProvider{
		name: "ChatGPT", authenticated: true, promptResponse: "ok",
	}, "gpt-4o")
	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	// Build a body larger than maxBodyBytes (1 MiB).
	big := strings.Repeat("x", maxBodyBytes+1)
	body := fmt.Sprintf(`{"model":"gpt-4o","messages":[{"role":"user","content":"%s"}]}`, big)

	resp, err := http.Post(srv.BaseURL()+"/v1/chat/completions", "application/json",
		strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", resp.StatusCode)
	}
	assertJSONError(t, resp)
}

func TestTrailingJSON(t *testing.T) {
	srv := NewServer()
	srv.RegisterProvider("chatgpt", &mockProvider{
		name: "ChatGPT", authenticated: true, promptResponse: "ok",
	}, "gpt-4o")
	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	body := `{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}]}{"extra":true}`
	resp, err := http.Post(srv.BaseURL()+"/v1/chat/completions", "application/json",
		strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	assertJSONError(t, resp)
}

func TestMethodNotAllowed(t *testing.T) {
	srv := NewServer()
	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		req, err := http.NewRequest(method, srv.BaseURL()+"/v1/chat/completions", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()

		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("%s: status = %d, want 405", method, resp.StatusCode)
		}
		if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("%s: Content-Type = %q, want application/json", method, ct)
		}
		if allow := resp.Header.Get("Allow"); allow == "" {
			t.Errorf("%s: missing Allow header", method)
		}
	}
}

func TestProviderErrorRedaction(t *testing.T) {
	srv := NewServer()
	srv.RegisterProvider("chatgpt", &mockProvider{
		name: "ChatGPT", authenticated: true,
		promptError: fmt.Errorf("internal: secret-token-abc123 connection refused"),
	}, "gpt-4o")
	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	resp := postChat(t, srv.BaseURL(), "gpt-4o", "hi")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", resp.StatusCode)
	}

	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	msg := body["error"]
	if strings.Contains(msg, "secret-token-abc123") {
		t.Fatalf("internal error leaked: %q", msg)
	}
	if msg != "provider error" {
		t.Fatalf("error = %q, want %q", msg, "provider error")
	}
}

func TestProviderErrorLoggedNotLeaked(t *testing.T) {
	var logBuf bytes.Buffer
	previousLogWriter := log.Writer()
	log.SetOutput(&logBuf)
	defer log.SetOutput(previousLogWriter)

	srv := NewServer()
	srv.RegisterProvider("chatgpt", &mockProvider{
		name: "ChatGPT", authenticated: true,
		promptError: fmt.Errorf("dial tcp 10.0.0.1:443: secret-token-xyz"),
	}, "gpt-4o")
	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	resp := postChat(t, srv.BaseURL(), "gpt-4o", "hi")
	defer resp.Body.Close()

	// Client body must NOT contain the internal error.
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(body["error"], "secret-token-xyz") {
		t.Fatalf("internal error leaked to client: %q", body["error"])
	}

	// Server log MUST contain provider name and internal error for diagnosis.
	logged := logBuf.String()
	if !strings.Contains(logged, "ChatGPT") {
		t.Fatalf("server log missing provider name, got: %q", logged)
	}
	if !strings.Contains(logged, "secret-token-xyz") {
		t.Fatalf("server log missing internal error detail, got: %q", logged)
	}
}

func TestProviderContextCanceled(t *testing.T) {
	srv := NewServer()
	srv.RegisterProvider("chatgpt", &mockProvider{
		name: "ChatGPT", authenticated: true,
		promptError: context.Canceled,
	}, "gpt-4o")
	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	resp := postChat(t, srv.BaseURL(), "gpt-4o", "hi")
	defer resp.Body.Close()

	if resp.StatusCode != 499 {
		t.Fatalf("status = %d, want 499", resp.StatusCode)
	}
	assertJSONError(t, resp)
}

func TestProviderDeadlineExceeded(t *testing.T) {
	srv := NewServer()
	srv.RegisterProvider("chatgpt", &mockProvider{
		name: "ChatGPT", authenticated: true,
		promptError: context.DeadlineExceeded,
	}, "gpt-4o")
	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	resp := postChat(t, srv.BaseURL(), "gpt-4o", "hi")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want 504", resp.StatusCode)
	}
	assertJSONError(t, resp)
}

func TestUnknownFieldsAccepted(t *testing.T) {
	srv := NewServer()
	srv.RegisterProvider("chatgpt", &mockProvider{
		name: "ChatGPT", authenticated: true, promptResponse: "ok",
	}, "gpt-4o")
	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	body := `{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}],"custom_field":123}`
	resp, err := http.Post(srv.BaseURL()+"/v1/chat/completions", "application/json",
		strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 (unknown fields must not break)", resp.StatusCode)
	}
}

// ── Test helpers ──

func postChat(t *testing.T, baseURL, model, prompt string) *http.Response {
	t.Helper()
	body := fmt.Sprintf(`{"model":%q,"messages":[{"role":"user","content":%q}]}`, model, prompt)
	resp, err := http.Post(baseURL+"/v1/chat/completions", "application/json",
		strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func assertJSONError(t *testing.T, resp *http.Response) {
	t.Helper()
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("error body not valid JSON: %v", err)
	}
	if _, ok := body["error"]; !ok {
		t.Fatal("error response missing 'error' key")
	}
}
