package service

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const maxOpenAIResponsesRejectedFieldRetries = 6

var (
	openAIResponsesRejectedNamespaceParamPattern    = regexp.MustCompile(`(?i)^input\[(\d+)\]\.namespace$`)
	openAIResponsesRejectedCacheParamPattern        = regexp.MustCompile(`(?i)^input\[(\d+)\]\.prompt_cache_breakpoint$`)
	openAIResponsesRejectedContentCacheParamPattern = regexp.MustCompile(`(?i)^input\[(\d+)\]\.content\[(\d+)\]\.prompt_cache_breakpoint$`)
	openAIResponsesRejectedMessageParamPattern      = regexp.MustCompile(`(?i)(?:unknown|unsupported)[ _-]+parameter\s*(?::|=|is)?\s*["']?(max_output_tokens|prompt_cache_breakpoint|input\[\d+\]\.(?:namespace|prompt_cache_breakpoint|content\[\d+\]\.prompt_cache_breakpoint))(?:["']|\b)`)
	openAIResponsesCacheModelRejectionPattern       = regexp.MustCompile(`(?i)(?:^|[^a-z0-9_.\[\]"'])["']?(input\[\d+\]\.content\[\d+\]\.prompt_cache_breakpoint|input\[\d+\]\.prompt_cache_breakpoint|prompt_cache_breakpoint)["']?\s+is\s+not\s+supported\s+on\s+this\s+model\b`)
)

type openAIResponsesRejectedFieldRetryState struct {
	attempts       int
	seenBodyHashes map[[sha256.Size]byte]struct{}
}

func newOpenAIResponsesRejectedFieldRetryState(initialBody []byte) *openAIResponsesRejectedFieldRetryState {
	state := &openAIResponsesRejectedFieldRetryState{
		seenBodyHashes: make(map[[sha256.Size]byte]struct{}, maxOpenAIResponsesRejectedFieldRetries+1),
	}
	state.remember(initialBody)
	return state
}

func (s *openAIResponsesRejectedFieldRetryState) Allow(nextBody []byte) bool {
	if s == nil || len(nextBody) == 0 || s.attempts >= maxOpenAIResponsesRejectedFieldRetries {
		return false
	}
	bodyHash := sha256.Sum256(nextBody)
	if _, seen := s.seenBodyHashes[bodyHash]; seen {
		return false
	}
	s.seenBodyHashes[bodyHash] = struct{}{}
	s.attempts++
	return true
}

func (s *openAIResponsesRejectedFieldRetryState) remember(body []byte) {
	if s == nil || len(body) == 0 {
		return
	}
	if s.seenBodyHashes == nil {
		s.seenBodyHashes = make(map[[sha256.Size]byte]struct{}, maxOpenAIResponsesRejectedFieldRetries+1)
	}
	s.seenBodyHashes[sha256.Sum256(body)] = struct{}{}
}

func normalizeOpenAIResponsesRejectedFieldRetryBody(statusCode int, body, responseBody []byte) ([]byte, string, bool, error) {
	if statusCode != http.StatusBadRequest || len(body) == 0 || len(responseBody) == 0 {
		return nil, "", false, nil
	}

	code := strings.ToLower(strings.TrimSpace(extractUpstreamErrorCode(responseBody)))
	message := strings.ToLower(strings.TrimSpace(extractUpstreamErrorMessage(responseBody)))
	param := strings.ToLower(strings.TrimSpace(gjson.GetBytes(responseBody, "error.param").String()))
	cacheMessageParam := openAIResponsesCacheModelRejectionParamFromMessage(message)

	cacheParam := param
	if cacheParam == "" {
		cacheParam = cacheMessageParam
	}
	cacheParamMatchesMessage := cacheMessageParam == "" || cacheParam == cacheMessageParam
	cacheModelRejection := code == "invalid_parameter" || cacheMessageParam != ""
	if cacheParam != "" && cacheParamMatchesMessage && cacheModelRejection {
		if retryBody, reason, changed, err := removeOpenAIResponsesRejectedCacheParam(body, cacheParam); changed || err != nil {
			return retryBody, reason, changed, err
		}
	}

	if !isExplicitOpenAIResponsesFieldRejection(code, message) {
		return nil, "", false, nil
	}

	messageParam := openAIResponsesRejectedParamFromMessage(message)
	if param != "" && messageParam != "" && param != messageParam {
		return nil, "", false, nil
	}
	if param != "" && cacheMessageParam != "" && param != cacheMessageParam {
		return nil, "", false, nil
	}
	if param == "" {
		param = messageParam
	}
	if index, ok := openAIResponsesRejectedNamespaceIndex(param); ok {
		return removeOpenAIResponsesRejectedNamespaceAtIndex(body, index)
	}
	if param == "max_output_tokens" && gjson.GetBytes(body, "max_output_tokens").Exists() {
		retryBody, err := sjson.DeleteBytes(body, "max_output_tokens")
		if err != nil {
			return nil, "", false, fmt.Errorf("delete rejected max_output_tokens: %w", err)
		}
		return retryBody, "max_output_tokens parameter rejection", true, nil
	}
	if retryBody, reason, changed, err := removeOpenAIResponsesRejectedCacheParam(body, param); changed || err != nil {
		return retryBody, reason, changed, err
	}
	return nil, "", false, nil
}

func isExplicitOpenAIResponsesFieldRejection(code, message string) bool {
	switch strings.TrimSpace(code) {
	case "unknown_parameter", "unsupported_parameter":
		return true
	}
	return strings.Contains(message, "unknown parameter") ||
		strings.Contains(message, "unsupported parameter")
}

func openAIResponsesRejectedParamFromMessage(message string) string {
	match := openAIResponsesRejectedMessageParamPattern.FindStringSubmatch(strings.TrimSpace(message))
	if len(match) != 2 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(match[1]))
}

func openAIResponsesCacheModelRejectionParamFromMessage(message string) string {
	match := openAIResponsesCacheModelRejectionPattern.FindStringSubmatch(strings.TrimSpace(message))
	if len(match) != 2 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(match[1]))
}

func openAIResponsesRejectedNamespaceIndex(param string) (int, bool) {
	return openAIResponsesRejectedInputIndex(openAIResponsesRejectedNamespaceParamPattern, param)
}

func openAIResponsesRejectedCacheIndex(param string) (int, bool) {
	return openAIResponsesRejectedInputIndex(openAIResponsesRejectedCacheParamPattern, param)
}

func openAIResponsesRejectedContentCacheIndex(param string) (int, int, bool) {
	match := openAIResponsesRejectedContentCacheParamPattern.FindStringSubmatch(strings.TrimSpace(param))
	if len(match) != 3 {
		return 0, 0, false
	}
	itemIndex, err := strconv.Atoi(match[1])
	if err != nil || itemIndex < 0 {
		return 0, 0, false
	}
	contentIndex, err := strconv.Atoi(match[2])
	if err != nil || contentIndex < 0 {
		return 0, 0, false
	}
	return itemIndex, contentIndex, true
}

func openAIResponsesRejectedInputIndex(pattern *regexp.Regexp, param string) (int, bool) {
	match := pattern.FindStringSubmatch(strings.TrimSpace(param))
	if len(match) != 2 {
		return 0, false
	}
	index, err := strconv.Atoi(match[1])
	if err == nil && index >= 0 {
		return index, true
	}
	return 0, false
}

func removeOpenAIResponsesRejectedCacheParam(body []byte, cacheParam string) ([]byte, string, bool, error) {
	if cacheParam == "prompt_cache_breakpoint" {
		retryBody, changed, err := removeOpenAIResponsesAllPromptCacheBreakpoints(body)
		if err != nil {
			return nil, "", false, err
		}
		if changed {
			return retryBody, "prompt_cache_breakpoint parameter rejection", true, nil
		}
		return nil, "", false, nil
	}
	if itemIndex, contentIndex, ok := openAIResponsesRejectedContentCacheIndex(cacheParam); ok {
		return removeOpenAIResponsesRejectedContentCaches(body, itemIndex, contentIndex)
	}
	if index, ok := openAIResponsesRejectedCacheIndex(cacheParam); ok {
		return removeOpenAIResponsesRejectedCacheAtIndex(body, index)
	}
	return nil, "", false, nil
}

func removeOpenAIResponsesAllPromptCacheBreakpoints(body []byte) ([]byte, bool, error) {
	retryBody, changed, err := stripOpenAIAllPromptCacheBreakpointsBody(body)
	if err != nil {
		return nil, false, fmt.Errorf("delete rejected prompt_cache_breakpoint: %w", err)
	}
	return retryBody, changed, nil
}

// removeOpenAIResponsesRejectedContentCaches clears prompt_cache_breakpoint from
// all input content parts after verifying the rejected index exists. Clients can
// attach breakpoints to multiple content blocks, so clearing one per retry would
// add unnecessary round trips and can hit maxOpenAIResponsesRejectedFieldRetries.
func removeOpenAIResponsesRejectedContentCaches(body []byte, itemIndex, contentIndex int) ([]byte, string, bool, error) {
	rejectedPart := parseRawJSONView(body).Get(fmt.Sprintf("input.%d.content.%d", itemIndex, contentIndex))
	if !rejectedPart.IsObject() || !rejectedPart.Get("prompt_cache_breakpoint").Exists() {
		return nil, "", false, nil
	}
	retryBody, changed, err := stripOpenAIInputPromptCacheBreakpoints(body, false)
	if err != nil {
		return nil, "", false, fmt.Errorf("delete rejected content prompt_cache_breakpoint: %w", err)
	}
	if !changed {
		return nil, "", false, nil
	}
	return retryBody, "indexed content prompt_cache_breakpoint parameter rejection", true, nil
}

func removeOpenAIResponsesRejectedCacheAtIndex(body []byte, index int) ([]byte, string, bool, error) {
	itemPath := fmt.Sprintf("input.%d", index)
	item := parseRawJSONView(body).Get(itemPath)
	if !item.IsObject() || !item.Get("prompt_cache_breakpoint").Exists() {
		return nil, "", false, nil
	}
	retryBody, err := sjson.DeleteBytes(body, itemPath+".prompt_cache_breakpoint")
	if err != nil {
		return nil, "", false, fmt.Errorf("delete rejected prompt_cache_breakpoint at input[%d]: %w", index, err)
	}
	return retryBody, "indexed prompt_cache_breakpoint parameter rejection", true, nil
}

func removeOpenAIResponsesRejectedNamespaceAtIndex(body []byte, index int) ([]byte, string, bool, error) {
	itemPath := fmt.Sprintf("input.%d", index)
	item := gjson.GetBytes(body, itemPath)
	itemType := strings.ToLower(strings.TrimSpace(item.Get("type").String()))
	switch itemType {
	case "function_call", "tool_call", "custom_tool_call", "mcp_tool_call":
	case "function_call_output":
		if !isCodexExternalMessageOutputItem(item) {
			return nil, "", false, nil
		}
	default:
		return nil, "", false, nil
	}

	namespacePath := itemPath + ".namespace"
	if !gjson.GetBytes(body, namespacePath).Exists() {
		return nil, "", false, nil
	}
	retryBody, err := sjson.DeleteBytes(body, namespacePath)
	if err != nil {
		return nil, "", false, fmt.Errorf("delete rejected namespace at input[%d]: %w", index, err)
	}
	return retryBody, "indexed namespace parameter rejection", true, nil
}
