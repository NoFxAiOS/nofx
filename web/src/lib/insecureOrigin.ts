/**
 * NOFX serves plain HTTP. On a loopback origin (direct local access or an SSH
 * tunnel) that never leaves the machine; on any other http:// origin the
 * password, session token and exchange API keys cross the network unencrypted.
 */
export function isInsecureRemoteOrigin(
  location: Pick<Location, 'protocol' | 'hostname'> = window.location
): boolean {
  if (location.protocol !== 'http:') {
    return false
  }
  // Normalize: strip a single trailing dot (FQDN notation) from the hostname.
  // Browsers preserve it (e.g. new URL('http://localhost./').hostname === 'localhost.'),
  // but localhost. / 127.0.0.1. / foo.localhost. are still loopback.
  let host = location.hostname.toLowerCase()
  if (host.endsWith('.')) {
    host = host.slice(0, -1)
  }
  return !(
    host === 'localhost' ||
    host.endsWith('.localhost') ||
    host === '[::1]' ||
    host === '::1' ||
    /^127(\.\d{1,3}){3}$/.test(host)
  )
}
