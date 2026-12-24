/** The ruler's two ends, unless something is beyond them. */
const FROM = 320
const TO = 1920

/** Where each width is along the ruler, from 0 to 1, and back. */
export function scale(widths: number[]) {
  const from = Math.min(FROM, ...widths)
  const to = Math.max(TO, ...widths)
  return {
    at: (width: number) => (width - from) / (to - from),
    width: (at: number) => Math.round(from + at * (to - from)),
  }
}
