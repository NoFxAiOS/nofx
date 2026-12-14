import { isInsecureRemoteOrigin } from '../../lib/insecureOrigin'

/**
 * Shown on the sign-in and registration forms when the page was loaded over
 * plain HTTP from a non-loopback address, where everything typed into the form
 * is readable on the network path.
 */
export function InsecureOriginWarning() {
  if (!isInsecureRemoteOrigin()) {
    return null
  }
  return (
    <div
      role="alert"
      className="mb-5 text-xs bg-nofx-danger/10 border border-nofx-danger/30 text-nofx-danger px-3 py-2 rounded-lg font-sans leading-relaxed"
    >
      <strong>This connection is not encrypted.</strong> Your password, session
      and exchange API keys can be read by anyone on the network between you and
      this server. Use an SSH tunnel and open http://127.0.0.1:3000, or put NOFX
      behind HTTPS before signing in.
    </div>
  )
}
