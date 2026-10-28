package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"novel_platform/svc_audit/model"
	"strings"
	"testing"

	"gorm.io/datatypes"
)

func TestModeratorReviewParsesStructuredReject(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST request, got %s", r.Method)
		}
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			t.Fatalf("unexpected request path: %s", r.URL.Path)
		}
		if auth := r.Header.Get("Authorization"); auth != "Bearer test-key" {
			t.Fatalf("unexpected authorization header: %s", auth)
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

	m := &arkModerator{
		cfg: arkAuditConfig{
			APIKey:  "test-key",
			BaseURL: server.URL,
			Model:   "deepseek-chat",
		},
		httpClient: server.Client(),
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

	m := &arkModerator{
		cfg: arkAuditConfig{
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

	m := &arkModerator{
		cfg: arkAuditConfig{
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
