package service

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// Retain only possible fake-name prefixes, with a bound on the number of
// simultaneously open blocks even if an upstream omits block-stop events.
const maxToolRewriteStreamBlocks = 256

type toolRewriteStream struct {
	names   []string
	maxName int
	pending map[toolRewriteStreamKey]string
}

type toolRewriteStreamKey struct {
	index int64
	kind  string
}

func newToolRewriteStream(rewrite *ToolNameRewrite) *toolRewriteStream {
	r := &toolRewriteStream{}
	for _, name := range staticToolNameRewrites {
		r.names = append(r.names, name)
		r.maxName = max(r.maxName, len(name))
	}
	if rewrite != nil {
		for _, pair := range rewrite.ReverseOrdered {
			if pair[0] != "" && pair[0] != pair[1] {
				r.names = append(r.names, pair[0])
				r.maxName = max(r.maxName, len(pair[0]))
			}
		}
	}
	return r
}

func toolRewriteStreamField(kind string) string {
	switch kind {
	case "text_delta":
		return "text"
	case "input_json_delta":
		return "partial_json"
	default:
		return ""
	}
}

// prepare joins decoded text across SSE boundaries before the existing
// per-event name replacement. A completely held fragment emits no event.
func (r *toolRewriteStream) prepare(data string, emit func(string)) {
	kind := gjson.Get(data, "type").String()
	if kind == "message_stop" || data == "[DONE]" {
		r.flush(emit)
	}
	index := gjson.Get(data, "index")
	if index.Type != gjson.Number {
		emit(data)
		return
	}
	if kind == "content_block_stop" {
		for _, delta := range []string{"text_delta", "input_json_delta"} {
			r.emitPending(toolRewriteStreamKey{index.Int(), delta}, emit)
		}
	}
	if kind != "content_block_delta" {
		emit(data)
		return
	}
	delta := gjson.Get(data, "delta")
	deltaType := delta.Get("type").String()
	field := toolRewriteStreamField(deltaType)
	value := delta.Get(field)
	if field == "" || value.Type != gjson.String || value.String() == "" {
		emit(data)
		return
	}
	key := toolRewriteStreamKey{index.Int(), deltaType}
	previous := r.pending[key]
	delete(r.pending, key)
	joined := previous + value.String()
	held := r.prefixSuffixLength(joined)
	if held > 0 && len(r.pending) < maxToolRewriteStreamBlocks {
		if r.pending == nil {
			r.pending = make(map[toolRewriteStreamKey]string)
		}
		r.pending[key] = strings.Clone(joined[len(joined)-held:])
		joined = joined[:len(joined)-held]
	}
	if joined == "" {
		return
	}
	if previous != "" || joined != value.String() || strings.Contains(value.Raw, "\\u") {
		if updated, err := sjson.Set(data, "delta."+field, joined); err == nil {
			data = updated
		}
	}
	emit(data)
}

func (r *toolRewriteStream) prefixSuffixLength(text string) int {
	for length := min(r.maxName-1, len(text)); length > 0; length-- {
		suffix := text[len(text)-length:]
		for _, name := range r.names {
			if length < len(name) && strings.HasPrefix(name, suffix) {
				return length
			}
		}
	}
	return 0
}

func (r *toolRewriteStream) emitPending(key toolRewriteStreamKey, emit func(string)) {
	if text := r.pending[key]; text != "" {
		delete(r.pending, key)
		data, _ := json.Marshal(map[string]any{
			"type":  "content_block_delta",
			"index": key.index,
			"delta": map[string]string{"type": key.kind, toolRewriteStreamField(key.kind): text},
		})
		emit(string(data))
	}
}

func (r *toolRewriteStream) flush(emit func(string)) {
	keys := slices.Collect(maps.Keys(r.pending))
	slices.SortFunc(keys, func(a, b toolRewriteStreamKey) int {
		if a.index < b.index {
			return -1
		}
		if a.index > b.index {
			return 1
		}
		return strings.Compare(a.kind, b.kind)
	})
	for _, key := range keys {
		r.emitPending(key, emit)
	}
}
