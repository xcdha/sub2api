const srcdocCache = new Map<string, string>()

function currentCspNonce(): string {
  if (typeof document === 'undefined') return ''
  const el = document.querySelector('script[nonce]') as HTMLScriptElement | null
  return el?.nonce || el?.getAttribute('nonce') || ''
}

/**
 * Work HTML is rendered in a sandboxed srcdoc iframe. srcdoc inherits the app CSP,
 * so inline scripts need the current page nonce or the browser blocks them
 * (for example pelican legs are drawn by JS and disappear without this).
 */
export function pelicanSrcdoc(key: string | number, content?: string): string {
  content = content || ''
  const cacheKey = `${key}:${content.length}`
  const cached = srcdocCache.get(cacheKey)
  if (cached !== undefined) return cached
  const nonce = currentCspNonce()
  let out = content
  if (nonce) {
    out = content.replace(/<script(?![^>]*\bnonce\s*=)/gi, `<script nonce="${nonce}"`)
  }
  srcdocCache.set(cacheKey, out)
  return out
}
