import type { HardenOptions } from 'vue-stream-markdown'

export function escapeModelHtml(value: string): string {
  // A rejected javascript: link falls back to its source text, so the protocol
  // has to leave the string before markdown sees it. Repeat so a nested
  // `javaJAVASCRIPT:script:` cannot reassemble the protocol.
  let out = value.replaceAll('<', '&lt;')
  for (;;) {
    const next = out.replace(/javascript:/gi, '')
    if (next === out) {
      return next
    }
    out = next
  }
}

export const modelHardenOptions: HardenOptions = {
  allowedProtocols: ['http', 'https'],
  allowedLinkPrefixes: ['*'],
  allowedImagePrefixes: [],
  allowDataImages: false,
}
