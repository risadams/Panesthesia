/** Why something failed, as a sentence. */
export function reason(error: unknown) {
  const message = error instanceof Error ? error.message : String(error)
  return `${message.charAt(0).toUpperCase()}${message.slice(1)}${/ (Is|Are|Does|Do) [^.]*$/.test(message) ? '?' : '.'}`
}
