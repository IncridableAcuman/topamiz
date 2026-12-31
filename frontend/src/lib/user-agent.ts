/** Rough, dependency-free User-Agent summary for the sessions list. */
export function describeUserAgent(ua: string): { browser: string; os: string; mobile: boolean } {
  const browser =
    /Edg\//.test(ua) ? 'Edge'
    : /OPR\/|Opera/.test(ua) ? 'Opera'
    : /YaBrowser/.test(ua) ? 'Yandex Browser'
    : /Firefox\//.test(ua) ? 'Firefox'
    : /Chrome\//.test(ua) ? 'Chrome'
    : /Safari\//.test(ua) ? 'Safari'
    : /Telegram/i.test(ua) ? 'Telegram'
    : ua ? 'Brauzer' : "Noma'lum qurilma"
  const os =
    /Android/.test(ua) ? 'Android'
    : /iPhone|iPad|iPod/.test(ua) ? 'iOS'
    : /Windows/.test(ua) ? 'Windows'
    : /Mac OS X|Macintosh/.test(ua) ? 'macOS'
    : /Linux/.test(ua) ? 'Linux'
    : ''
  return { browser, os, mobile: /Mobile|Android|iPhone|iPad/.test(ua) }
}
