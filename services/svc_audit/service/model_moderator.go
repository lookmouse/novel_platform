package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"novel_platform/svc_audit/model"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	legacyDeepSeekBaseURL = "https://api.deepseek.com"
	legacyDeepSeekModel   = "deepseek-chat"
	defaultTimeoutSeconds = 45
)

type semanticModerator interface {
	Review(ctx context.Context, task *model.AuditTask, rules []model.AuditRule) (*model.AuditDecision, error)
}

type auditModelConfig struct {
	APIKey  string
	BaseURL string
	Model   string
	Stream  bool
	Timeout time.Duration
}

type chatCompletionModerator struct {
	cfg        auditModelConfig
	httpClient *http.Client
}

type chatCompletionRequest struct {
	Model          string                  `json:"model"`
	Stream         bool                    `json:"stream,omitempty"`
	Temperature    float64                 `json:"temperature,omitempty"`
	Messages       []chatCompletionMessage `json:"messages"`
	ResponseFormat *chatResponseFormat     `json:"response_format,omitempty"`
}

type chatCompletionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponseFormat struct {
	Type string `json:"type"`
}

type chatCompletionResponse struct {
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		} `json:"message"`
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

type moderationResponsePayload struct {
	Decision     string   `json:"decision"`
	RejectReason string   `json:"reject_reason"`
	Categories   []string `json:"categories,omitempty"`
	Evidence     string   `json:"evidence,omitempty"`
}

func newSemanticModeratorFromEnv() semanticModerator {
	cfg := loadAuditModelConfigFromEnv()
	return &chatCompletionModerator{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

func loadAuditModelConfigFromEnv() auditModelConfig {
	stream, _ := strconv.ParseBool(firstNonEmptyEnv("AUDIT_STREAM"))
	cfg := auditModelConfig{
		APIKey:  firstNonEmptyEnv("AUDIT_API_KEY"),
		BaseURL: firstNonEmptyEnv("AUDIT_BASE_URL"),
		Model:   firstNonEmptyEnv("AUDIT_MODEL"),
		Stream:  stream,
	}
	timeout := firstNonEmptyEnv("AUDIT_TIMEOUT_SECONDS")
	// An explicit configuration must use one provider for all three fields.
	if cfg.APIKey == "" && cfg.BaseURL == "" && cfg.Model == "" {
		cfg.APIKey = firstNonEmptyEnv("DEEPSEEK_API_KEY", "ARK_API_KEY")
		cfg.BaseURL = envOrDefaultKeys(legacyDeepSeekBaseURL, "DEEPSEEK_BASE_URL", "ARK_BASE_URL")
		cfg.Model = envOrDefaultKeys(legacyDeepSeekModel, "DEEPSEEK_AUDIT_MODEL", "ARK_AUDIT_MODEL")
		if timeout == "" {
			timeout = firstNonEmptyEnv("DEEPSEEK_AUDIT_TIMEOUT_SECONDS", "ARK_AUDIT_TIMEOUT_SECONDS")
		}
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	cfg.Timeout = parseAuditTimeout(timeout)
	return cfg
}

func parseAuditTimeout(value string) time.Duration {
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		return defaultTimeoutSeconds * time.Second
	}
	return time.Duration(seconds) * time.Second
}

func firstNonEmptyEnv(keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}
	return ""
}

func envOrDefaultKeys(defaultValue string, keys ...string) string {
	if value := firstNonEmptyEnv(keys...); value != "" {
		return value
	}
	return defaultValue
}

func (m *chatCompletionModerator) Review(ctx context.Context, task *model.AuditTask, rules []model.AuditRule) (*model.AuditDecision, error) {
	switch {
	case m.cfg.APIKey == "":
		return nil, errors.New("审核 API 密钥未配置，请填写 AUDIT_API_KEY")
	case m.cfg.BaseURL == "":
		return nil, errors.New("审核 API 地址未配置，请填写 AUDIT_BASE_URL")
	case m.cfg.Model == "":
		return nil, errors.New("审核模型未配置，请填写 AUDIT_MODEL")
	}
	payload, err := m.doReview(ctx, task, rules)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if strings.EqualFold(strings.TrimSpace(payload.Decision), "pass") {
		return &model.AuditDecision{
			Status:     model.AuditStatusPass,
			ReviewedAt: &now,
		}, nil
	}
	rejectReason := strings.TrimSpace(payload.RejectReason)
	if rejectReason == "" {
		rejectReason = "模型语义审核未通过"
	}
	return &model.AuditDecision{
		Status:       model.AuditStatusReject,
		RejectReason: rejectReason,
		ReviewedAt:   &now,
	}, nil
}

func (m *chatCompletionModerator) doReview(ctx context.Context, task *model.AuditTask, rules []model.AuditRule) (*moderationResponsePayload, error) {
	requestBody := chatCompletionRequest{
		Model:       m.cfg.Model,
		Stream:      m.cfg.Stream,
		Temperature: 0.1,
		Messages: []chatCompletionMessage{
			{Role: "system", Content: buildModerationInstructions()},
			{Role: "user", Content: buildModerationPrompt(task, rules)},
		},
		ResponseFormat: &chatResponseFormat{Type: "json_object"},
	}
	rawBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.cfg.BaseURL+"/chat/completions", bytes.NewReader(rawBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+m.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	if m.cfg.Stream {
		req.Header.Set("Accept", "text/event-stream")
	}

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	outputText, err := readChatCompletionResponse(resp, m.cfg.Stream)
	if err != nil {
		return nil, err
	}

	var payload moderationResponsePayload
	if err = json.Unmarshal([]byte(outputText), &payload); err != nil {
		return nil, fmt.Errorf("解析模型审核结论失败: %w", err)
	}
	payload.Decision = strings.ToLower(strings.TrimSpace(payload.Decision))
	if payload.Decision != "pass" && payload.Decision != "reject" {
		return nil, fmt.Errorf("模型审核结论非法: %s", payload.Decision)
	}
	return &payload, nil
}

func readChatCompletionResponse(resp *http.Response, stream bool) (string, error) {
	if stream && resp.StatusCode < http.StatusBadRequest {
		return readChatCompletionStream(resp.Body)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return "", fmt.Errorf("审核模型请求失败: status=%d body=%s", resp.StatusCode, compactJSONForLog(respBody))
	}

	var response chatCompletionResponse
	if err = json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("解析审核模型响应失败: %w", err)
	}
	return extractChatCompletionText(respBody, response)
}

func readChatCompletionStream(body io.Reader) (string, error) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	var output strings.Builder
	var eventLines []string
	finished := false
	for scanner.Scan() {
		line := scanner.Text()
		if data, ok := strings.CutPrefix(line, "data:"); ok {
			eventLines = append(eventLines, strings.TrimPrefix(data, " "))
			continue
		}
		if line != "" || len(eventLines) == 0 {
			continue
		}

		event := strings.TrimSpace(strings.Join(eventLines, "\n"))
		eventLines = eventLines[:0]
		if event == "[DONE]" {
			return output.String(), nil
		}
		if event == "" {
			continue
		}
		var chunk chatCompletionResponse
		if err := json.Unmarshal([]byte(event), &chunk); err != nil {
			return "", fmt.Errorf("解析审核模型流式响应失败: %w", err)
		}
		if chunk.Error != nil {
			return "", fmt.Errorf("审核模型流式响应包含错误信息: %s", chunk.Error.Message)
		}
		for _, choice := range chunk.Choices {
			if choice.Index != 0 {
				continue
			}
			output.WriteString(choice.Delta.Content)
			if choice.FinishReason != "" {
				if choice.FinishReason != "stop" {
					return "", fmt.Errorf("审核模型流式生成未正常完成: %s", choice.FinishReason)
				}
				finished = true
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("读取审核模型流式响应失败: %w", err)
	}
	if !finished {
		return "", errors.New("审核模型流式响应提前结束")
	}
	return output.String(), nil
}

func buildModerationInstructions() string {
	return strings.Join([]string{
		"你是中文小说平台的审核Agent，负责判定提交内容是否需要通过或驳回。",
		"你必须做语义审核，不能只做关键词匹配。",
		"请结合规则分类、规则描述、示例关键词、上下文语义、同义改写、谐音替代、隐晦表达、煽动意图来判断。",
		"若内容触发任一启用规则对应的违规语义，应返回 reject，并给出一条适合直接展示给作者的中文驳回原因。",
		"若内容不违规，返回 pass。",
		"你的回复必须是一个 JSON 对象，不要输出 Markdown，不要输出代码块，不要输出额外解释。",
	}, "\n")
}

func buildModerationPrompt(task *model.AuditTask, rules []model.AuditRule) string {
	policyRules := make([]map[string]interface{}, 0, len(rules))
	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}
		policyRules = append(policyRules, map[string]interface{}{
			"id":            rule.ID,
			"category":      rule.Category,
			"description":   rule.Description,
			"reject_reason": rule.RejectReason,
			"keywords":      rule.Keywords,
		})
	}

	policyJSON, _ := json.MarshalIndent(policyRules, "", "  ")
	textsJSON, _ := json.MarshalIndent(flattenJSONString(json.RawMessage(task.NewContent)), "", "  ")

	return fmt.Sprintf(
		"请审核下面的文本任务。\n\n审核策略（未来可扩展，下面规则仅作为语义判断依据而非穷尽词表）：\n%s\n\n任务信息：\n- task_id: %s\n- task_type: %d\n\n待审核原始内容(JSON)：\n%s\n\n抽取出的文本字段：\n%s\n\n输出要求：\n1. 返回一个合法 JSON 对象。\n2. 字段必须严格包含 decision、reject_reason、categories、evidence。\n3. decision 只能是 pass 或 reject。\n4. reject_reason 需要写清楚不通过的语义原因；如果是 pass 则留空字符串。\n5. categories 写出命中的规则分类；如果 pass 则返回空数组。\n6. evidence 写一条简短证据摘要，避免长篇分析。\n7. 不要输出 JSON 之外的任何内容。",
		string(policyJSON),
		task.TaskID,
		task.TaskType,
		string(task.NewContent),
		string(textsJSON),
	)
}

func extractChatCompletionText(respBody []byte, response chatCompletionResponse) (string, error) {
	if response.Error != nil && strings.TrimSpace(response.Error.Message) != "" {
		return "", fmt.Errorf("审核模型响应包含错误信息: %s", response.Error.Message)
	}
	for _, choice := range response.Choices {
		if content := extractStringFromRawMessage(choice.Message.Content); content != "" {
			if candidate := findModerationJSONCandidate([]byte(content)); candidate != "" {
				return candidate, nil
			}
			return content, nil
		}
	}
	if candidate := findModerationJSONCandidate(respBody); candidate != "" {
		return candidate, nil
	}
	return "", fmt.Errorf("审核模型响应中未找到有效文本输出，body=%s", compactJSONForLog(respBody))
}

func extractStringFromRawMessage(raw json.RawMessage) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return ""
	}

	var asString string
	if err := json.Unmarshal(raw, &asString); err == nil {
		return strings.TrimSpace(asString)
	}

	var asObject map[string]interface{}
	if err := json.Unmarshal(raw, &asObject); err == nil {
		for _, key := range []string{"text", "value", "content"} {
			if value, ok := asObject[key].(string); ok && strings.TrimSpace(value) != "" {
				return strings.TrimSpace(value)
			}
		}
	}

	var asArray []interface{}
	if err := json.Unmarshal(raw, &asArray); err == nil {
		parts := make([]string, 0, len(asArray))
		for _, item := range asArray {
			if m, ok := item.(map[string]interface{}); ok {
				for _, key := range []string{"text", "value", "content"} {
					if value, ok := m[key].(string); ok && strings.TrimSpace(value) != "" {
						parts = append(parts, strings.TrimSpace(value))
						break
					}
				}
			}
		}
		return strings.TrimSpace(strings.Join(parts, "\n"))
	}

	return ""
}

func findModerationJSONCandidate(respBody []byte) string {
	var payload interface{}
	if err := json.Unmarshal(respBody, &payload); err != nil {
		return ""
	}
	return walkModerationCandidate(payload)
}

func walkModerationCandidate(node interface{}) string {
	switch value := node.(type) {
	case map[string]interface{}:
		if isModerationPayloadMap(value) {
			raw, err := json.Marshal(value)
			if err == nil {
				return string(raw)
			}
		}
		for _, child := range value {
			if candidate := walkModerationCandidate(child); candidate != "" {
				return candidate
			}
		}
	case []interface{}:
		for _, child := range value {
			if candidate := walkModerationCandidate(child); candidate != "" {
				return candidate
			}
		}
	case string:
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			return ""
		}
		if isModerationPayloadString(trimmed) {
			return trimmed
		}
	}
	return ""
}

func isModerationPayloadMap(value map[string]interface{}) bool {
	decision, ok := value["decision"].(string)
	if !ok {
		return false
	}
	decision = strings.ToLower(strings.TrimSpace(decision))
	return decision == "pass" || decision == "reject"
}

func isModerationPayloadString(value string) bool {
	var payload moderationResponsePayload
	if err := json.Unmarshal([]byte(value), &payload); err != nil {
		return false
	}
	decision := strings.ToLower(strings.TrimSpace(payload.Decision))
	return decision == "pass" || decision == "reject"
}

func compactJSONForLog(raw []byte) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return `""`
	}
	trimmed = strings.ReplaceAll(trimmed, "\n", "")
	trimmed = strings.ReplaceAll(trimmed, "\t", "")
	trimmed = strings.ReplaceAll(trimmed, "  ", " ")
	if len(trimmed) > 600 {
		return trimmed[:600] + "...(truncated)"
	}
	return trimmed
}
