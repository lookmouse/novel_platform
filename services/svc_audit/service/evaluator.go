package service

import (
	"encoding/json"
	"novel_platform/svc_audit/model"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type auditEvaluator struct{}

func newAuditEvaluator() *auditEvaluator {
	return &auditEvaluator{}
}

func (e *auditEvaluator) Evaluate(task *model.AuditTask, rules []model.AuditRule) (*model.AuditDecision, error) {
	texts := flattenJSONString(json.RawMessage(task.NewContent))
	sort.SliceStable(rules, func(i, j int) bool {
		return rules[i].Priority > rules[j].Priority
	})
	hits := make([]model.RuleHit, 0)
	for _, rule := range rules {
		hit := e.matchRule(rule, texts)
		if hit != nil {
			hits = append(hits, *hit)
		}
	}
	now := time.Now()
	if len(hits) == 0 {
		return &model.AuditDecision{
			Status:     model.AuditStatusPass,
			ReviewedAt: &now,
		}, nil
	}
	return &model.AuditDecision{
		Status:       model.AuditStatusReject,
		RejectReason: buildRuleRejectReason(hits),
		HitDetails:   hits,
		ReviewedAt:   &now,
	}, nil
}

func (e *auditEvaluator) matchRule(rule model.AuditRule, texts []string) *model.RuleHit {
	if !rule.Enabled {
		return nil
	}
	threshold := int(rule.Threshold)
	if threshold <= 0 {
		threshold = 1
	}
	matches := make([]string, 0)
	sample := ""
	for _, text := range texts {
		normalized := normalizeAuditText(text)
		for _, keyword := range rule.Keywords {
			keyword = strings.TrimSpace(keyword)
			if keyword == "" {
				continue
			}
			if strings.Contains(normalized, normalizeAuditText(keyword)) && !containsString(matches, keyword) {
				matches = append(matches, keyword)
				if sample == "" {
					sample = extractSnippet(text, keyword)
				}
			}
		}
		for _, pattern := range rule.RegexPatterns {
			pattern = strings.TrimSpace(pattern)
			if pattern == "" {
				continue
			}
			re, err := regexp.Compile(pattern)
			if err != nil {
				continue
			}
			found := re.FindString(text)
			if found != "" && !containsString(matches, found) {
				matches = append(matches, found)
				if sample == "" {
					sample = extractSnippet(text, found)
				}
			}
		}
		if len(matches) >= threshold {
			break
		}
	}
	if len(matches) < threshold {
		return nil
	}
	rejectReason := rule.RejectReason
	if rejectReason == "" {
		rejectReason = "命中" + rule.Category + "规则"
	}
	return &model.RuleHit{
		RuleID:        rule.ID,
		Category:      rule.Category,
		Priority:      rule.Priority,
		MatchedTerms:  matches,
		RejectReason:  rejectReason,
		MatchedSample: sample,
	}
}

func flattenJSONString(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var payload interface{}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return []string{string(raw)}
	}
	texts := make([]string, 0)
	collectText(payload, &texts)
	return texts
}

func collectText(node interface{}, texts *[]string) {
	switch value := node.(type) {
	case string:
		value = strings.TrimSpace(value)
		if value == "" || looksLikeResourceLocator(value) {
			return
		}
		*texts = append(*texts, value)
	case []interface{}:
		for _, item := range value {
			collectText(item, texts)
		}
	case map[string]interface{}:
		for _, item := range value {
			collectText(item, texts)
		}
	}
}

func looksLikeResourceLocator(text string) bool {
	lowered := strings.ToLower(text)
	return strings.HasPrefix(lowered, "http://") || strings.HasPrefix(lowered, "https://") ||
		strings.Contains(lowered, ".jpg") || strings.Contains(lowered, ".png") || strings.Contains(lowered, ".jpeg")
}

func normalizeAuditText(text string) string {
	replacer := strings.NewReplacer(" ", "", "\n", "", "\r", "", "\t", "")
	return strings.ToLower(replacer.Replace(text))
}

func extractSnippet(text, term string) string {
	lowerText := strings.ToLower(text)
	lowerTerm := strings.ToLower(term)
	idx := strings.Index(lowerText, lowerTerm)
	if idx < 0 {
		return ""
	}
	startRune := utf8.RuneCountInString(text[:idx]) - 12
	if startRune < 0 {
		startRune = 0
	}
	matchStartRune := utf8.RuneCountInString(text[:idx])
	endRune := matchStartRune + utf8.RuneCountInString(term) + 12
	runes := []rune(text)
	if endRune > len(runes) {
		endRune = len(runes)
	}
	return string(runes[startRune:endRune])
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func buildRuleRejectReason(hits []model.RuleHit) string {
	if len(hits) == 0 {
		return ""
	}
	reasons := make([]string, 0, len(hits))
	for _, hit := range hits {
		reason := strings.TrimSpace(hit.RejectReason)
		if reason == "" {
			reason = "命中" + hit.Category + "内容规则"
		}
		if terms := summarizeMatchedTerms(hit.MatchedTerms); terms != "" {
			reason += "，命中关键词：" + terms
		}
		reasons = append(reasons, reason)
	}
	return strings.Join(reasons, "；")
}

func summarizeMatchedTerms(terms []string) string {
	if len(terms) == 0 {
		return ""
	}
	if len(terms) <= 3 {
		return strings.Join(terms, "、")
	}
	return strings.Join(terms[:3], "、") + " 等" + strconv.Itoa(len(terms)) + "项"
}
