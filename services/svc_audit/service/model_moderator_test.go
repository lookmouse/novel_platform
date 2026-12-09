package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"novel_platform/svc_audit/model"
	"strings"
	"testing"
	"time"

	"gorm.io/datatypes"
)

func TestModeratorReviewParsesStructuredReject(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST request, got %s", r.Method)
		}
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected request path: %s", r.URL.Path)
		}
		if auth := r.Header.Get("Authorization"); auth != "Bearer relay-test-key" {
			t.Error("unexpected authorization header")
		}
		var req chatCompletionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode audit request: %v", err)
		}
		if req.Model != "relay/custom-audit-model" {
			t.Errorf("unexpected model: %s", req.Model)
		}
		if req.Stream {
			t.Error("expected a non-streaming request")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [
				{
					"finish_reason": "stop",
					"message": {
						"role": "assistant",
						"content": "{\"decision\":\"reject\",\"reject_reason\":\"内容包含明显的性暗示与露骨性行为描写，不能发布\",\"categories\":[\"色情\"],\"evidence\":\"描述了直接的性行为场景\"}"
					}
				}
			]
		}`))
	}))
	defer server.Close()

	t.Setenv("AUDIT_API_KEY", "relay-test-key")
	t.Setenv("AUDIT_BASE_URL", server.URL+"/v1/")
	t.Setenv("AUDIT_MODEL", "relay/custom-audit-model")
	t.Setenv("AUDIT_STREAM", "")
	t.Setenv("AUDIT_TIMEOUT_SECONDS", "10")
	t.Setenv("DEEPSEEK_API_KEY", "legacy-test-key")
	t.Setenv("DEEPSEEK_BASE_URL", "https://legacy.example.invalid")
	t.Setenv("DEEPSEEK_AUDIT_MODEL", "legacy-model")
	m := newSemanticModeratorFromEnv().(*chatCompletionModerator)
	if m.httpClient.Timeout != 10*time.Second {
		t.Fatalf("unexpected timeout: %v", m.httpClient.Timeout)
	}

	decision, err := m.Review(context.Background(), &model.AuditTask{
		TaskID:     "task-deepseek",
		TaskType:   model.TaskTypeUpdateChap,
		NewContent: datatypes.JSON(`{"chapter_content":"两人暧昧缠绵，随后进行了露骨的床戏描写。"}`),
	}, model.DefaultAuditRules())
	if err != nil {
		t.Fatalf("Review() error = %v", err)
	}
	if decision.Status != model.AuditStatusReject {
		t.Fatalf("expected reject, got %d", decision.Status)
	}
	if decision.RejectReason != "内容包含明显的性暗示与露骨性行为描写，不能发布" {
		t.Fatalf("unexpected reject reason: %s", decision.RejectReason)
	}
}

func TestModeratorReviewParsesStreamedDecision(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatCompletionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode audit request: %v", err)
		}
		if !req.Stream || r.Header.Get("Accept") != "text/event-stream" {
			t.Error("expected a streaming request")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		events := []string{
			`: keepalive`,
			`data: {"choices":[{"index":0,"delta":{"role":"assistant","reasoning_content":"不属于审核结论"}}]}`,
			`data: {"choices":[{"index":0,"delta":{"content":"{\"decision\":\"re"}}]}`,
			`data: {"choices":[{"index":0,"delta":{"content":"ject\",\"reject_reason\":\"unsafe"}}]}`,
			`data: {"choices":[{"index":0,"delta":{"content":" content\"}"}}]}`,
			`data: {"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
			`data: [DONE]`,
		}
		for _, event := range events {
			_, _ = w.Write([]byte(event + "\r\n\r\n"))
			w.(http.Flusher).Flush()
		}
	}))
	defer server.Close()

	t.Setenv("AUDIT_API_KEY", "relay-test-key")
	t.Setenv("AUDIT_BASE_URL", server.URL)
	t.Setenv("AUDIT_MODEL", "relay-model")
	t.Setenv("AUDIT_STREAM", "true")
	m := newSemanticModeratorFromEnv()
	decision, err := m.Review(context.Background(), &model.AuditTask{
		TaskID:     "task-stream",
		TaskType:   model.TaskTypeUpdateBook,
		NewContent: datatypes.JSON(`{"intro":"测试内容"}`),
	}, model.DefaultAuditRules())
	if err != nil {
		t.Fatalf("Review() error = %v", err)
	}
	if decision.Status != model.AuditStatusReject || decision.RejectReason != "unsafe content" {
		t.Fatalf("unexpected streamed decision: %+v", decision)
	}
}

func TestChatCompletionStreamRejectsInterruptedDecision(t *testing.T) {
	stream := `data: {"choices":[{"index":0,"delta":{"content":"{\"decision\":\"pass\"}"}}]}` + "\n\n"
	if _, err := readChatCompletionStream(strings.NewReader(stream)); err == nil {
		t.Fatal("expected an incomplete stream to fail even when the partial decision is valid JSON")
	}
}

func TestModeratorRequiresCompleteExplicitConfig(t *testing.T) {
	t.Setenv("AUDIT_API_KEY", "")
	t.Setenv("AUDIT_BASE_URL", "https://relay.example.invalid/v1")
	t.Setenv("AUDIT_MODEL", "")
	t.Setenv("DEEPSEEK_API_KEY", "legacy-test-key")
	t.Setenv("DEEPSEEK_AUDIT_MODEL", "legacy-model")

	m := newSemanticModeratorFromEnv()
	_, err := m.Review(context.Background(), nil, nil)
	if err == nil || !strings.Contains(err.Error(), "AUDIT_API_KEY") {
		t.Fatalf("expected missing audit key error, got %v", err)
	}

	t.Setenv("AUDIT_API_KEY", "relay-test-key")
	m = newSemanticModeratorFromEnv()
	_, err = m.Review(context.Background(), nil, nil)
	if err == nil || !strings.Contains(err.Error(), "AUDIT_MODEL") {
		t.Fatalf("expected missing audit model error, got %v", err)
	}
}

func TestModeratorStillSupportsLegacyDeepSeekKey(t *testing.T) {
	for _, name := range []string{
		"AUDIT_API_KEY", "AUDIT_BASE_URL", "AUDIT_MODEL", "AUDIT_TIMEOUT_SECONDS",
		"DEEPSEEK_BASE_URL", "DEEPSEEK_AUDIT_MODEL", "DEEPSEEK_AUDIT_TIMEOUT_SECONDS",
		"ARK_BASE_URL", "ARK_AUDIT_MODEL", "ARK_AUDIT_TIMEOUT_SECONDS",
	} {
		t.Setenv(name, "")
	}
	t.Setenv("DEEPSEEK_API_KEY", "legacy-test-key")

	cfg := loadAuditModelConfigFromEnv()
	if cfg.APIKey != "legacy-test-key" || cfg.BaseURL != "https://api.deepseek.com" ||
		cfg.Model != "deepseek-chat" || cfg.Timeout != 45*time.Second {
		t.Fatal("unexpected legacy audit configuration")
	}
}

func TestModeratorReviewParsesNestedJSONArrayContent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [
				{
					"finish_reason": "stop",
					"message": {
						"role": "assistant",
						"content": [
							{
								"type": "text",
								"text": "{\"decision\":\"pass\",\"reject_reason\":\"\",\"categories\":[],\"evidence\":\"未发现违规内容\"}"
							}
						]
					}
				}
			]
		}`))
	}))
	defer server.Close()

	m := &chatCompletionModerator{
		cfg: auditModelConfig{
			APIKey:  "test-key",
			BaseURL: server.URL,
			Model:   "deepseek-chat",
		},
		httpClient: server.Client(),
	}

	decision, err := m.Review(context.Background(), &model.AuditTask{
		TaskID:     "task-deepseek-array",
		TaskType:   model.TaskTypeUpdateBook,
		NewContent: datatypes.JSON(`{"intro":"普通的剧情介绍"}`),
	}, model.DefaultAuditRules())
	if err != nil {
		t.Fatalf("Review() error = %v", err)
	}
	if decision.Status != model.AuditStatusPass {
		t.Fatalf("expected pass, got %d", decision.Status)
	}
}

func TestModeratorReviewReturnsProviderError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"error": {
				"message": "provider rejected request",
				"type": "invalid_request_error"
			}
		}`))
	}))
	defer server.Close()

	m := &chatCompletionModerator{
		cfg: auditModelConfig{
			APIKey:  "test-key",
			BaseURL: server.URL,
			Model:   "deepseek-chat",
		},
		httpClient: server.Client(),
	}

	_, err := m.Review(context.Background(), &model.AuditTask{
		TaskID:     "task-deepseek-error",
		TaskType:   model.TaskTypeUpdateBook,
		NewContent: datatypes.JSON(`{"intro":"普通的剧情介绍"}`),
	}, model.DefaultAuditRules())
	if err == nil || !strings.Contains(err.Error(), "provider rejected request") {
		t.Fatalf("expected provider error, got %v", err)
	}
}
