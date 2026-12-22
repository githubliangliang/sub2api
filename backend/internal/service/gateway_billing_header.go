package service

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// ccVersionInBillingRe matches the semver part of cc_version (X.Y.Z).
var ccVersionInBillingRe = regexp.MustCompile(`cc_version=\d+\.\d+\.\d+`)

var ccVersionWithFingerprintInBillingRe = regexp.MustCompile(`cc_version=\d+\.\d+\.\d+\.[0-9a-fA-F]{3}\b`)

var ccThirdPartyEntrypointInBillingRe = regexp.MustCompile(`(?i)\bcc_entrypoint=claude-(?:[a-z0-9]+-)+3p([;\s]|$)`)

// OAuth mimicry forces the built-in User-Agent after applying account fingerprints.
func effectiveBillingUserAgent(tokenType string, mimicClaudeCode bool, fingerprint *Fingerprint) string {
	if tokenType == "oauth" && mimicClaudeCode {
		return claude.DefaultHeaders["User-Agent"]
	}
	if fingerprint == nil {
		return ""
	}
	return fingerprint.UserAgent
}

// syncOAuthBillingHeader aligns x-anthropic-billing-header in system blocks
// with the effective outbound User-Agent and normalizes third-party
// cc_entrypoint markers to cli on OAuth requests in a single pass.
func syncOAuthBillingHeader(body []byte, tokenType string, mimicClaudeCode bool, fingerprint *Fingerprint, clientUA string) []byte {
	billingUA := effectiveBillingUserAgent(tokenType, mimicClaudeCode, fingerprint)
	if billingUA == "" && tokenType == "oauth" && hasClaudeCLIThirdPartyMarker(clientUA) {
		if sanitized, usedFallback := sanitizeClaudeOAuthUserAgentWithFallback(clientUA, claude.DefaultHeaders["User-Agent"]); usedFallback {
			billingUA = sanitized
		}
	}
	return rewriteBillingHeaderBlocks(body, ExtractCLIVersion(billingUA), tokenType == "oauth")
}

// syncBillingHeaderVersion rewrites cc_version in x-anthropic-billing-header
// system text blocks to match the version extracted from userAgent.
// Recompute any recognized fingerprint suffix because its input includes the version.
// Only touches system array blocks whose text starts with "x-anthropic-billing-header".
func syncBillingHeaderVersion(body []byte, userAgent string) []byte {
	return rewriteBillingHeaderBlocks(body, ExtractCLIVersion(userAgent), false)
}

func rewriteBillingHeaderBlocks(body []byte, version string, sanitizeThirdPartyEntrypoint bool) []byte {
	if len(body) == 0 || (version == "" && !sanitizeThirdPartyEntrypoint) {
		return body
	}

	systemResult := gjson.GetBytes(body, "system")
	if !systemResult.Exists() || !systemResult.IsArray() {
		return body
	}

	replacement := ""
	if version != "" {
		replacement = "cc_version=" + version
	}
	fingerprintedReplacement := ""
	idx := 0
	systemResult.ForEach(func(_, item gjson.Result) bool {
		text := item.Get("text")
		if text.Exists() && text.Type == gjson.String {
			rawText := text.String()
			if strings.HasPrefix(rawText, "x-anthropic-billing-header") {
				newText := rawText
				if version != "" {
					if fingerprintedReplacement == "" {
						fingerprintedReplacement = replacement + "." + computeClaudeCodeFingerprint(body, version)
					}
					newText = ccVersionWithFingerprintInBillingRe.ReplaceAllString(newText, fingerprintedReplacement)
					newText = ccVersionInBillingRe.ReplaceAllString(newText, replacement)
				}
				if sanitizeThirdPartyEntrypoint {
					newText = ccThirdPartyEntrypointInBillingRe.ReplaceAllString(newText, "cc_entrypoint=cli$1")
				}
				if newText != rawText {
					if updated, err := sjson.SetBytes(body, fmt.Sprintf("system.%d.text", idx), newText); err == nil {
						body = updated
					}
				}
			}
		}
		idx++
		return true
	})

	return body
}
