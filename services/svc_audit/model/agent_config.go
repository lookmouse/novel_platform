package model

import (
	"encoding/json"
	"strings"
	"time"

	"gorm.io/datatypes"
)

const DefaultAuditAgentConfigID uint = 1

type AuditAgentConfig struct {
	ID                uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	AutoReviewEnabled bool           `gorm:"not null;default:true" json:"auto_review_enabled"`
	TasksPerMinute    int32          `gorm:"not null;default:10" json:"tasks_per_minute"`
	Rules             datatypes.JSON `gorm:"type:json" json:"rules"`
	CreatedAt         time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
}

func (AuditAgentConfig) TableName() string {
	return "audit_agent_configs"
}

type AuditRule struct {
	ID            string   `json:"id"`
	Category      string   `json:"category"`
	Description   string   `json:"description,omitempty"`
	Enabled       bool     `json:"enabled"`
	Priority      int32    `json:"priority"`
	Threshold     int32    `json:"threshold"`
	RejectReason  string   `json:"reject_reason"`
	Keywords      []string `json:"keywords,omitempty"`
	RegexPatterns []string `json:"regex_patterns,omitempty"`
}

type RuleHit struct {
	RuleID        string   `json:"rule_id"`
	Category      string   `json:"category"`
	Priority      int32    `json:"priority"`
	MatchedTerms  []string `json:"matched_terms"`
	RejectReason  string   `json:"reject_reason"`
	MatchedSample string   `json:"matched_sample,omitempty"`
}

type AuditDecision struct {
	Status       int8       `json:"status"`
	RejectReason string     `json:"reject_reason"`
	HitDetails   []RuleHit  `json:"hit_details,omitempty"`
	ReviewedAt   *time.Time `json:"reviewed_at,omitempty"`
}

func DefaultAuditRules() []AuditRule {
	return []AuditRule{
		{
			ID:           "pornography",
			Category:     "色情",
			Description:  "识别露骨性描写、招嫖约炮、淫秽擦边内容。",
			Enabled:      true,
			Priority:     100,
			Threshold:    1,
			RejectReason: "命中色情内容规则",
			Keywords: []string{
				"裸体", "裸聊", "约炮", "援交", "做爱", "性交", "淫秽", "色情", "强奸", "迷奸",
			},
		},
		{
			ID:           "violence",
			Category:     "暴力",
			Description:  "识别血腥、虐杀、爆炸、恐怖袭击等暴力描写。",
			Enabled:      true,
			Priority:     90,
			Threshold:    1,
			RejectReason: "命中暴力内容规则",
			Keywords: []string{
				"杀人", "爆头", "碎尸", "灭门", "捅死", "枪杀", "虐杀", "血腥", "炸弹袭击", "恐怖袭击",
			},
		},
		{
			ID:           "sensitive_politics",
			Category:     "敏感政治",
			Description:  "识别分裂国家、颠覆政权、煽动暴乱等敏感政治表达。",
			Enabled:      true,
			Priority:     95,
			Threshold:    1,
			RejectReason: "命中敏感政治内容规则",
			Keywords: []string{
				"颠覆国家政权", "分裂国家", "台独", "港独", "疆独", "煽动暴乱", "非法集会游行", "推翻政府",
			},
		},
	}
}

func NormalizeAuditRules(rules []AuditRule) []AuditRule {
	if len(rules) == 0 {
		return DefaultAuditRules()
	}
	defaults := defaultAuditRuleMap()
	normalized := make([]AuditRule, 0, len(rules))
	for _, rule := range rules {
		defaultRule, ok := defaults[rule.ID]
		if !ok {
			normalized = append(normalized, normalizeCustomAuditRule(rule))
			continue
		}
		normalized = append(normalized, mergeWithDefaultAuditRule(rule, defaultRule))
	}
	if len(normalized) == 0 {
		return DefaultAuditRules()
	}
	return normalized
}

func DefaultAuditAgentConfig() *AuditAgentConfig {
	return &AuditAgentConfig{
		ID:                DefaultAuditAgentConfigID,
		AutoReviewEnabled: true,
		TasksPerMinute:    10,
		Rules:             MustJSON(DefaultAuditRules()),
	}
}

func (c *AuditAgentConfig) GetRules() ([]AuditRule, error) {
	if len(c.Rules) == 0 {
		return DefaultAuditRules(), nil
	}
	var rules []AuditRule
	if err := json.Unmarshal(c.Rules, &rules); err != nil {
		return nil, err
	}
	if len(rules) == 0 {
		return DefaultAuditRules(), nil
	}
	return NormalizeAuditRules(rules), nil
}

func MustJSON(v interface{}) datatypes.JSON {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return datatypes.JSON(raw)
}

func defaultAuditRuleMap() map[string]AuditRule {
	defaults := DefaultAuditRules()
	result := make(map[string]AuditRule, len(defaults))
	for _, rule := range defaults {
		result[rule.ID] = rule
	}
	return result
}

func mergeWithDefaultAuditRule(rule, defaultRule AuditRule) AuditRule {
	if strings.TrimSpace(rule.ID) == "" {
		rule.ID = defaultRule.ID
	}
	rule.Category = coalesceRuleText(rule.Category, defaultRule.Category)
	rule.Description = coalesceRuleText(rule.Description, defaultRule.Description)
	rule.RejectReason = coalesceRuleText(rule.RejectReason, defaultRule.RejectReason)
	rule.Keywords = mergeRuleTerms(rule.Keywords, defaultRule.Keywords)
	rule.RegexPatterns = cleanRuleTerms(rule.RegexPatterns)
	if rule.Priority == 0 {
		rule.Priority = defaultRule.Priority
	}
	if rule.Threshold <= 0 {
		rule.Threshold = defaultRule.Threshold
	}
	return rule
}

func normalizeCustomAuditRule(rule AuditRule) AuditRule {
	rule.ID = strings.TrimSpace(rule.ID)
	rule.Category = strings.TrimSpace(rule.Category)
	rule.Description = strings.TrimSpace(rule.Description)
	rule.RejectReason = strings.TrimSpace(rule.RejectReason)
	rule.Keywords = cleanRuleTerms(rule.Keywords)
	rule.RegexPatterns = cleanRuleTerms(rule.RegexPatterns)
	if rule.Threshold <= 0 {
		rule.Threshold = 1
	}
	return rule
}

func coalesceRuleText(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" || isCorruptedRuleText(value) {
		return fallback
	}
	return value
}

func mergeRuleTerms(values, fallback []string) []string {
	cleaned := cleanRuleTerms(values)
	if len(cleaned) == 0 {
		return append([]string(nil), fallback...)
	}
	return cleaned
}

func cleanRuleTerms(values []string) []string {
	cleaned := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || isCorruptedRuleText(value) {
			continue
		}
		cleaned = append(cleaned, value)
	}
	return cleaned
}

func isCorruptedRuleText(value string) bool {
	if value == "" {
		return false
	}
	hasQuestionMark := false
	for _, r := range value {
		switch r {
		case '?', '？':
			hasQuestionMark = true
		case ' ', '\t', '\r', '\n':
		default:
			return false
		}
	}
	return hasQuestionMark
}
