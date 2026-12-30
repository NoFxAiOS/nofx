// Scan intervals are configured in whole minutes. The status endpoint
// serializes them as Go durations, e.g. 90 minutes becomes "1h30m0s".
export function parseScanMinutes(scan?: string): number {
  const text = scan?.trim()
  if (!text) return 15

  const duration = text.match(/^(?:(\d+)\s*h\s*)?(?:(\d+)\s*m\s*)?(?:0s)?$/i)
  const minutes = duration
    ? Number(duration[1] || 0) * 60 + Number(duration[2] || 0)
    : /^\d+$/.test(text)
      ? Number(text)
      : 0

  return Number.isSafeInteger(minutes) && minutes > 0 ? minutes : 15
}
