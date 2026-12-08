import { describe, expect, it } from 'vitest'
import { buildCodexModelsManifestUrl } from '../codex'

describe('intake028 F04 codex manifest url', () => {
  it('intake028 F04 emits format=codex when clientVersion is omitted', () => {
    const url = buildCodexModelsManifestUrl('https://example.com/v1')
    expect(url).toBe('https://example.com/v1/models?format=codex')
  })

  it('intake028 F04 control preserves explicit clientVersion', () => {
    const url = buildCodexModelsManifestUrl('https://example.com/v1', '0.167.0')
    expect(url).toBe('https://example.com/v1/models?client_version=0.167.0')
  })
})
