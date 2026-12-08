package securityaudit

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"regexp"
	"strings"

	"golang.org/x/image/webp"
)

const (
	promptInlineImagePlaceholder     = "[image data omitted]"
	promptInlineImageMinPayloadChars = 256
	promptInlineImageMaxBytes        = 4 << 20
	promptInlineImageMaxPixels       = 4 << 20
	promptInlineImageMaxCandidates   = 16
)

var inlineImageDataURIPattern = regexp.MustCompile(
	`(?i:data:image(?:/|\\/)(png|jpeg|gif|webp)(?:;[a-z0-9._+-]+=[a-z0-9._+-]*)*;base64,)[ \t\r\n]*((?:[A-Za-z0-9+/]|\\/)+={0,2})`,
)

type inlineImageAuditBudget struct {
	bytesLeft      int
	pixelsLeft     int
	candidatesLeft int
}

// sanitize removes only base64 payloads of complete raster images that fit
// the inspection budget. The header and surrounding text stay in the audit.
func (b *inlineImageAuditBudget) sanitize(text string) string {
	var out strings.Builder
	written, next := 0, 0
	for next < len(text) && b.bytesLeft > 0 && b.pixelsLeft > 0 && b.candidatesLeft > 0 {
		match := inlineImageDataURIPattern.FindStringSubmatchIndex(text[next:])
		if match == nil {
			break
		}
		format := strings.ToLower(text[next+match[2] : next+match[3]])
		start, end := next+match[4], next+match[5]
		next = end
		if end-start < promptInlineImageMinPayloadChars {
			continue
		}
		b.candidatesLeft--
		if end-start > b.bytesLeft {
			continue
		}
		b.bytesLeft -= end - start
		if !b.verify(format, text[start:end]) {
			continue
		}
		_, _ = out.WriteString(text[written:start])
		_, _ = out.WriteString(promptInlineImagePlaceholder)
		written = end
	}
	if written == 0 {
		return text
	}
	_, _ = out.WriteString(text[written:])
	return out.String()
}

func (b *inlineImageAuditBudget) verify(format, payload string) bool {
	payload = strings.ReplaceAll(payload, `\/`, "/")
	decoded, err := base64.StdEncoding.Strict().DecodeString(payload)
	if err != nil {
		return false
	}
	var config func(io.Reader) (image.Config, error)
	var decode func(io.Reader) (image.Image, error)
	switch format {
	case "png":
		config, decode = png.DecodeConfig, png.Decode
	case "jpeg":
		config, decode = jpeg.DecodeConfig, jpeg.Decode
	case "gif":
		config, decode = gif.DecodeConfig, gif.Decode
	case "webp":
		config, decode = webp.DecodeConfig, webp.Decode
	default:
		return false
	}
	reader := bytes.NewReader(decoded)
	size, err := config(reader)
	if err != nil || size.Width <= 0 || size.Height <= 0 || size.Width > b.pixelsLeft/size.Height {
		return false
	}
	b.pixelsLeft -= size.Width * size.Height
	reader.Reset(decoded)
	if _, err := decode(reader); err != nil {
		return false
	}
	switch format {
	case "gif":
		// The GIF decoder reads just the first frame. Require its immediate
		// trailer so animations and unvalidated trailing data stay in the audit.
		return reader.Len() == 1 && decoded[len(decoded)-1] == 0x3b
	case "jpeg":
		// JPEG may read ahead internally. Check the stream ends at the marker.
		eoi := []byte{0xff, 0xd9}
		return len(decoded) >= len(eoi) && bytes.Index(decoded, eoi) == len(decoded)-len(eoi)
	case "webp":
		// RIFF uses one zero pad byte for an odd-length final chunk.
		return reader.Len() == 0 || (reader.Len() == 1 && decoded[len(decoded)-1] == 0)
	default:
		return reader.Len() == 0
	}
}
