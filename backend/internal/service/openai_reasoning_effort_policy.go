package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const (
	maxReasoningEffortMappings = 64
	maxReasoningEffortValueLen = 64
	maxReasoningEffortModelLen = 200

	// ReasoningEffortOverLimitDowngrade rewrites values above the ceiling.
	ReasoningEffortOverLimitDowngrade = "downgrade"
	// ReasoningEffortOverLimitDeny rejects the request when the ceiling is exceeded.
	ReasoningEffortOverLimitDeny = "deny"
)

var openAIReasoningEffortValues = []string{"minimal", "low", "medium", "high", "xhigh", "max"}

func normalizeReasoningEffortMappingSource(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), "none") {
		return "none"
	}
	return NormalizeMaxReasoningEffort(raw)
}

type openAIReasoningEffortPolicyContextKey struct{}

type openAIReasoningEffortPolicy struct {
	maxEffort string
	overLimit string
	mappings  []ReasoningEffortMapping
}

// ReasoningEffortOverLimitError is returned when a group policy is set to deny
// requests whose explicit reasoning effort exceeds the ceiling.
type ReasoningEffortOverLimitError struct {
	Requested string
	Max       string
}

func (e *ReasoningEffortOverLimitError) Error() string {
	if e == nil {
		return "reasoning effort exceeds this group's limit"
	}
	requested := strings.TrimSpace(e.Requested)
	max := strings.TrimSpace(e.Max)
	if requested == "" && max == "" {
		return "reasoning effort exceeds this group's limit"
	}
	if requested == "" {
		return fmt.Sprintf("reasoning effort exceeds this group's limit of %q", max)
	}
	if max == "" {
		return fmt.Sprintf("reasoning effort %q exceeds this group's limit", requested)
	}
	return fmt.Sprintf("reasoning effort %q exceeds this group's limit of %q", requested, max)
}

// NormalizeMaxReasoningEffort validates and canonicalizes a group policy value.
// Empty means that the group does not impose a ceiling.
func NormalizeMaxReasoningEffort(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	value = strings.NewReplacer("-", "", "_", "", " ", "").Replace(value)
	switch value {
	case "":
		return ""
	case "minimal":
		return "minimal"
	case "low":
		return "low"
	case "medium":
		return "medium"
	case "high":
		return "high"
	case "xhigh", "extrahigh":
		return "xhigh"
	case "max":
		return "max"
	default:
		return ""
	}
}

func reasoningEffortValuesForPlatform(platform string) []string {
	if platform != PlatformOpenAI && platform != PlatformComposite && platform != PlatformAnthropic {
		return nil
	}
	return openAIReasoningEffortValues
}

func normalizeMaxReasoningEffortForPlatform(platform, raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}

	allowedValues := reasoningEffortValuesForPlatform(platform)
	if len(allowedValues) == 0 {
		return "", fmt.Errorf(
			"reasoning effort policy is only supported for platforms %q, %q and %q",
			PlatformOpenAI,
			PlatformComposite,
			PlatformAnthropic,
		)
	}

	value := NormalizeMaxReasoningEffort(raw)
	for _, allowed := range allowedValues {
		if value == allowed {
			return value, nil
		}
	}
	return "", fmt.Errorf(
		"reasoning effort %q is not supported for platform %q; allowed values: %s",
		raw,
		platform,
		strings.Join(allowedValues, ", "),
	)
}

// NormalizeMaxReasoningEffortOverLimit canonicalizes the over-limit action.
// Empty means the historical default: automatically downgrade to the ceiling.
func NormalizeMaxReasoningEffortOverLimit(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", ReasoningEffortOverLimitDowngrade:
		return ReasoningEffortOverLimitDowngrade
	case ReasoningEffortOverLimitDeny:
		return ReasoningEffortOverLimitDeny
	default:
		return ""
	}
}

func normalizeMaxReasoningEffortOverLimitForPlatform(platform, raw string) (string, error) {
	value := NormalizeMaxReasoningEffortOverLimit(raw)
	if value == "" {
		return "", fmt.Errorf(
			"reasoning effort over-limit action %q is not supported; allowed values: %s, %s",
			raw,
			ReasoningEffortOverLimitDowngrade,
			ReasoningEffortOverLimitDeny,
		)
	}
	if value == ReasoningEffortOverLimitDowngrade {
		return value, nil
	}
	if len(reasoningEffortValuesForPlatform(platform)) == 0 {
		return "", fmt.Errorf(
			"reasoning effort policy is only supported for platforms %q, %q and %q",
			PlatformOpenAI,
			PlatformComposite,
			PlatformAnthropic,
		)
	}
	return value, nil
}

func reasoningEffortRank(raw string) (int, bool) {
	switch NormalizeMaxReasoningEffort(raw) {
	case "minimal":
		return 1, true
	case "low":
		return 2, true
	case "medium":
		return 3, true
	case "high":
		return 4, true
	case "xhigh":
		return 5, true
	case "max":
		return 6, true
	default:
		return 0, false
	}
}

func normalizeReasoningEffortMatchType(matchType, model string) (string, error) {
	model = strings.TrimSpace(model)
	matchType = strings.ToLower(strings.TrimSpace(matchType))
	if model == "" {
		return "", nil
	}
	switch matchType {
	case "", domain.ReasoningEffortMatchExact:
		return domain.ReasoningEffortMatchExact, nil
	case domain.ReasoningEffortMatchPrefix:
		return domain.ReasoningEffortMatchPrefix, nil
	case domain.ReasoningEffortMatchSuffix:
		return domain.ReasoningEffortMatchSuffix, nil
	default:
		return "", fmt.Errorf("invalid match_type %q", matchType)
	}
}

func reasoningEffortMappingDuplicateKey(from, matchType, model string) string {
	return from + "\x00" + matchType + "\x00" + strings.ToLower(strings.TrimSpace(model))
}

func requestModelMatchesReasoningEffortMapping(requestModel, matchType, mappingModel string) bool {
	scope := strings.ToLower(strings.TrimSpace(mappingModel))
	req := strings.ToLower(strings.TrimSpace(requestModel))
	switch matchType {
	case "":
		return true
	case domain.ReasoningEffortMatchExact:
		return scope != "" && scope == req
	case domain.ReasoningEffortMatchPrefix:
		return scope != "" && req != "" && strings.HasPrefix(req, scope)
	case domain.ReasoningEffortMatchSuffix:
		return scope != "" && req != "" && strings.HasSuffix(req, scope)
	default:
		return false
	}
}

func selectReasoningEffortMapping(mappings []ReasoningEffortMapping, from, requestModel string) (ReasoningEffortMapping, bool) {
	type candidate struct {
		mapping       ReasoningEffortMapping
		matchStrength int
		patternLen    int
		index         int
	}
	candidates := make([]candidate, 0, len(mappings))
	for i, mapping := range mappings {
		if normalizeReasoningEffortMappingSource(mapping.From) != from {
			continue
		}
		model := strings.TrimSpace(mapping.Model)
		matchType, err := normalizeReasoningEffortMatchType(mapping.MatchType, model)
		if err != nil {
			continue
		}
		if !requestModelMatchesReasoningEffortMapping(requestModel, matchType, model) {
			continue
		}
		strength := 1
		patternLen := 0
		switch matchType {
		case domain.ReasoningEffortMatchExact:
			strength = 3
		case domain.ReasoningEffortMatchPrefix, domain.ReasoningEffortMatchSuffix:
			strength = 2
			patternLen = len(strings.ToLower(model))
		}
		candidates = append(candidates, candidate{
			mapping:       mapping,
			matchStrength: strength,
			patternLen:    patternLen,
			index:         i,
		})
	}
	if len(candidates) == 0 {
		return ReasoningEffortMapping{}, false
	}
	best := candidates[0]
	for _, item := range candidates[1:] {
		if item.matchStrength != best.matchStrength {
			if item.matchStrength > best.matchStrength {
				best = item
			}
			continue
		}
		if item.patternLen != best.patternLen {
			if item.patternLen > best.patternLen {
				best = item
			}
			continue
		}
		if item.index < best.index {
			best = item
		}
	}
	return best.mapping, true
}

// NormalizeReasoningEffortMappings validates group mapping rules against the
// fixed effort values supported by OpenAI routes. Optional model scopes are
// canonicalized to exact/prefix/suffix match; empty type and model keep the
// global all-models rule.
func NormalizeReasoningEffortMappings(platform string, raw []ReasoningEffortMapping) ([]ReasoningEffortMapping, error) {
	if len(raw) > maxReasoningEffortMappings {
		return nil, fmt.Errorf("reasoning effort mappings cannot exceed %d entries", maxReasoningEffortMappings)
	}

	normalized := make([]ReasoningEffortMapping, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for i, mapping := range raw {
		from := normalizeReasoningEffortMappingSource(mapping.From)
		to := NormalizeMaxReasoningEffort(mapping.To)
		if from == "" || to == "" {
			return nil, fmt.Errorf("reasoning effort mapping %d contains an empty or unknown value", i+1)
		}
		if len(from) > maxReasoningEffortValueLen || len(to) > maxReasoningEffortValueLen {
			return nil, fmt.Errorf("reasoning effort mapping %d values cannot exceed %d characters", i+1, maxReasoningEffortValueLen)
		}
		if from != "none" {
			if _, err := normalizeMaxReasoningEffortForPlatform(platform, from); err != nil {
				return nil, fmt.Errorf("reasoning effort mapping %d source: %w", i+1, err)
			}
		} else if len(reasoningEffortValuesForPlatform(platform)) == 0 {
			return nil, fmt.Errorf("reasoning effort mapping %d source: reasoning effort policy is only supported for platforms %q, %q and %q", i+1, PlatformOpenAI, PlatformComposite, PlatformAnthropic)
		}
		if _, err := normalizeMaxReasoningEffortForPlatform(platform, to); err != nil {
			return nil, fmt.Errorf("reasoning effort mapping %d target: %w", i+1, err)
		}
		model := strings.TrimSpace(mapping.Model)
		if len(model) > maxReasoningEffortModelLen {
			return nil, fmt.Errorf("reasoning effort mapping %d model cannot exceed %d characters", i+1, maxReasoningEffortModelLen)
		}
		matchType, err := normalizeReasoningEffortMatchType(mapping.MatchType, model)
		if err != nil {
			return nil, fmt.Errorf("reasoning effort mapping %d: %w", i+1, err)
		}
		key := reasoningEffortMappingDuplicateKey(from, matchType, model)
		if _, exists := seen[key]; exists {
			if model == "" {
				return nil, fmt.Errorf("duplicate reasoning effort mapping source %q", from)
			}
			return nil, fmt.Errorf("duplicate reasoning effort mapping source %q for %s model %q", from, matchType, strings.ToLower(model))
		}
		seen[key] = struct{}{}
		normalized = append(normalized, ReasoningEffortMapping{
			From:      from,
			To:        to,
			MatchType: matchType,
			Model:     model,
		})
	}
	return normalized, nil
}

// WithOpenAIReasoningEffortPolicy binds a group policy to a request after its
// concrete target platform has been resolved to OpenAI. The policy is copied so
// retries and asynchronous forwarding cannot observe later slice mutations.
func WithOpenAIReasoningEffortPolicy(ctx context.Context, maxEffort string, mappings []ReasoningEffortMapping, overLimit string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	policy := openAIReasoningEffortPolicy{
		maxEffort: maxEffort,
		overLimit: overLimit,
		mappings:  append([]ReasoningEffortMapping(nil), mappings...),
	}
	return context.WithValue(ctx, openAIReasoningEffortPolicyContextKey{}, policy)
}

// WithOpenAIReasoningEffortPolicyForMessages preserves ordinary bridge defaults,
// but retains ceilings and none mappings for explicitly disabled thinking.
func WithOpenAIReasoningEffortPolicyForMessages(ctx context.Context, body []byte, maxEffort string, mappings []ReasoningEffortMapping, overLimit string) context.Context {
	effort := gjson.GetBytes(body, "output_config.effort")
	if effort.Type != gjson.String || strings.TrimSpace(effort.String()) == "" {
		if gjson.GetBytes(body, "thinking.type").String() != "disabled" {
			maxEffort = ""
		}
		noneMappings := make([]ReasoningEffortMapping, 0, len(mappings))
		for _, mapping := range mappings {
			if normalizeReasoningEffortMappingSource(mapping.From) == "none" {
				noneMappings = append(noneMappings, mapping)
			}
		}
		mappings = noneMappings
	}
	return WithOpenAIReasoningEffortPolicy(ctx, maxEffort, mappings, overLimit)
}

// ApplyOpenAIReasoningEffortPolicyFromContext applies a policy previously bound
// to the request. An unbound request is returned byte-for-byte unchanged.
func ApplyOpenAIReasoningEffortPolicyFromContext(ctx context.Context, body []byte) ([]byte, bool, error) {
	if ctx == nil {
		return body, false, nil
	}
	policy, ok := ctx.Value(openAIReasoningEffortPolicyContextKey{}).(openAIReasoningEffortPolicy)
	if !ok {
		return body, false, nil
	}
	return ApplyOpenAIReasoningEffortPolicy(body, policy.maxEffort, policy.mappings, policy.overLimit)
}

func mapReasoningEffort(raw string, mappings []ReasoningEffortMapping, requestModel string) (string, bool) {
	value := strings.TrimSpace(raw)
	canonical := normalizeReasoningEffortMappingSource(value)
	if canonical == "" {
		return value, false
	}
	mapping, ok := selectReasoningEffortMapping(mappings, canonical, requestModel)
	if !ok {
		return value, false
	}
	return strings.TrimSpace(mapping.To), true
}

func sanitizeGroupReasoningEffortPolicy(group *Group) {
	if group == nil {
		return
	}
	maxEffort, maxErr := normalizeMaxReasoningEffortForPlatform(group.Platform, group.MaxReasoningEffort)
	mappings, mappingsErr := NormalizeReasoningEffortMappings(group.Platform, group.ReasoningEffortMappings)
	overLimit := NormalizeMaxReasoningEffortOverLimit(group.MaxReasoningEffortOverLimit)
	if maxErr != nil {
		maxEffort = ""
	}
	if mappingsErr != nil {
		mappings = []ReasoningEffortMapping{}
	}
	if overLimit == "" || len(reasoningEffortValuesForPlatform(group.Platform)) == 0 {
		overLimit = ReasoningEffortOverLimitDowngrade
	}
	group.MaxReasoningEffort = maxEffort
	group.MaxReasoningEffortOverLimit = overLimit
	group.ReasoningEffortMappings = mappings
}

// ApplyOpenAIReasoningEffortPolicy applies one mapping (optionally scoped to
// the request model by exact name, prefix, or suffix) and then either caps
// known effort levels or rejects the request when the group is configured to
// deny values above the ceiling. Omitted values remain untouched so upstream
// defaults stay in control.
func ApplyOpenAIReasoningEffortPolicy(body []byte, maxEffort string, mappings []ReasoningEffortMapping, overLimit string) ([]byte, bool, error) {
	return applyReasoningEffortPolicy(body, "", maxEffort, mappings, overLimit, false)
}

func applyReasoningEffortPolicy(body []byte, modelOverride, maxEffort string, mappings []ReasoningEffortMapping, overLimit string, gpt63PersistentOnly bool) ([]byte, bool, error) {
	maxRank, hasMax := reasoningEffortRank(maxEffort)
	if len(body) == 0 || (!hasMax && (gpt63PersistentOnly || len(mappings) == 0)) {
		return body, false, nil
	}
	requestModel := strings.TrimSpace(modelOverride)
	if requestModel == "" {
		requestModel = strings.TrimSpace(gjson.GetBytes(body, "model").String())
	}
	if gpt63PersistentOnly && openai.GPT63ModelID(requestModel) == "" {
		return body, false, nil
	}
	deny := hasMax && NormalizeMaxReasoningEffortOverLimit(overLimit) == ReasoningEffortOverLimitDeny
	canonicalMax := NormalizeMaxReasoningEffort(maxEffort)

	evaluateEffort := func(original string) (string, bool, error) {
		effective := original
		if !gpt63PersistentOnly {
			mappedVal, _ := mapReasoningEffort(original, mappings, requestModel)
			effective = mappedVal

		}
		if isGPT63PersistentEffort(requestModel, effective) {
			if hasMax {
				if deny {
					return "", false, &ReasoningEffortOverLimitError{Requested: "disabled", Max: canonicalMax}
				}
				effective = canonicalMax
			}
		} else if !gpt63PersistentOnly {
			if currentRank, recognized := reasoningEffortRank(effective); recognized {
				effective = NormalizeMaxReasoningEffort(effective)
				if hasMax && currentRank > maxRank {
					if deny {
						return "", false, &ReasoningEffortOverLimitError{Requested: effective, Max: canonicalMax}
					}
					effective = canonicalMax
				}
			}
		}
		return effective, effective != original, nil
	}

	result := body
	changed := false
	for _, path := range []string{"reasoning.effort", "reasoning_effort", "output_config.effort"} {
		field := gjson.GetBytes(result, path)
		if !field.Exists() || field.Type != gjson.String {
			continue
		}
		original := strings.TrimSpace(field.String())
		if original == "" {
			continue
		}

		effective, mutated, err := evaluateEffort(original)
		if err != nil {
			return body, false, err
		}
		if !mutated {
			continue
		}

		updated, err := sjson.SetBytes(result, path, effective)
		if err != nil {
			continue
		}
		result = updated
		changed = true
	}

	// 公开 Responses API 用独立的持久推理配置，降档时不能同时保留该配置和固定档位。
	const persistentPath = "reasoning.experimental.persistent"
	if hasMax && openai.GPT63ModelID(requestModel) != "" && gjson.GetBytes(result, persistentPath).IsObject() {
		if deny {
			return body, false, &ReasoningEffortOverLimitError{Requested: "persistent", Max: canonicalMax}
		}
		updated, err := sjson.DeleteBytes(result, persistentPath)
		if err != nil {
			return body, false, err
		}
		if len(gjson.GetBytes(updated, "reasoning.experimental").Map()) == 0 {
			updated, err = sjson.DeleteBytes(updated, "reasoning.experimental")
			if err != nil {
				return body, false, err
			}
		}
		result, err = sjson.SetBytes(updated, "reasoning.effort", canonicalMax)
		if err != nil {
			return body, false, err
		}
		changed = true
	}

	if bytes.Contains(result, []byte("configuration_update")) || bytes.Contains(result, []byte(`\u`)) {
		input := parseRawJSONView(result).Get("input")
		if input.IsArray() {
			// Codex CLI durably appends configuration_update items to input[] across
			// turns without removing prior updates until compaction. Evaluate only the
			// latest recognized update so superseded historical entries neither lock
			// out a compliant turn under deny nor mutate prompt-cache prefixes under
			// downgrade, while trailing empty/unrecognized strings cannot shadow an
			// active disallowed effort.
			lastIdx := -1
			lastEffort := ""
			idx := 0
			input.ForEach(func(_, item gjson.Result) bool {
				curIdx := idx
				idx++
				if item.Get("type").Str != "configuration_update" {
					return true
				}
				field := item.Get("reasoning.effort")
				if !field.Exists() || field.Type != gjson.String {
					return true
				}
				original := strings.TrimSpace(field.String())
				if original == "" {
					return true
				}
				if normalizeReasoningEffortMappingSource(original) != "" || isGPT63PersistentEffort(requestModel, original) {
					lastIdx = curIdx
					lastEffort = original
				}
				return true
			})
			if lastIdx >= 0 {
				effective, mutated, err := evaluateEffort(lastEffort)
				if err != nil {
					return body, false, err
				}
				if mutated {
					updated, err := sjson.SetBytes(result, fmt.Sprintf("input.%d.reasoning.effort", lastIdx), effective)
					if err == nil {
						result = updated
						changed = true
					}
				}
			}
		}
	}

	return result, changed, nil
}

func applyOpenAIWSReasoningEffortPolicy(payload []byte, hooks *OpenAIWSIngressHooks) ([]byte, error) {
	if hooks == nil || (hooks.MaxReasoningEffort == "" && len(hooks.ReasoningEffortMappings) == 0) {
		return payload, nil
	}
	capped, changed, err := ApplyOpenAIReasoningEffortPolicy(payload, hooks.MaxReasoningEffort, hooks.ReasoningEffortMappings, hooks.MaxReasoningEffortOverLimit)
	if err != nil {
		return payload, err
	}
	if changed {
		return capped, nil
	}
	return payload, nil
}

func enforceOpenAIWSGPT63PersistentCeiling(payload []byte, model string, hooks *OpenAIWSIngressHooks) ([]byte, error) {
	normalized, err := normalizeGPT63ResponsesRequest(payload, model)
	if err != nil {
		return payload, err
	}
	payload = normalized
	if hooks == nil || strings.TrimSpace(hooks.MaxReasoningEffort) == "" || openai.GPT63ModelID(model) == "" {
		return payload, nil
	}
	capped, changed, err := applyReasoningEffortPolicy(payload, model, hooks.MaxReasoningEffort, nil, hooks.MaxReasoningEffortOverLimit, true)
	if err != nil {
		return payload, err
	}
	if changed {
		return capped, nil
	}
	return payload, nil
}

func enforceOpenAIGPT63PersistentCeilingFromContext(ctx context.Context, account *Account, upstreamModel string, body []byte) ([]byte, bool, error) {
	if account == nil || account.Platform != PlatformOpenAI || openai.GPT63ModelID(upstreamModel) == "" {
		return body, false, nil
	}
	maxEffort, overLimit := "", ""
	if ctx != nil {
		if policy, ok := ctx.Value(openAIReasoningEffortPolicyContextKey{}).(openAIReasoningEffortPolicy); ok {
			maxEffort, overLimit = policy.maxEffort, policy.overLimit
		} else if group, _ := ctx.Value(ctxkey.Group).(*Group); IsGroupContextValid(group) &&
			(group.Platform == PlatformOpenAI || group.Platform == PlatformComposite || group.Platform == PlatformAnthropic) {
			maxEffort, overLimit = group.MaxReasoningEffort, group.MaxReasoningEffortOverLimit
		}
	}
	if strings.TrimSpace(maxEffort) == "" {
		return body, false, nil
	}
	return applyReasoningEffortPolicy(body, upstreamModel, maxEffort, nil, overLimit, true)
}

func isGPT63PersistentEffort(model, effort string) bool {
	return openai.GPT63ModelID(model) != "" && strings.EqualFold(strings.TrimSpace(effort), "disabled")
}

func IsReasoningEffortPolicyDenied(err error) bool {
	var target *ReasoningEffortOverLimitError
	return errors.As(err, &target)
}
