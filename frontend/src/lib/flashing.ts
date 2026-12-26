import type { Flash, Flashing } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

/** How often something flashes, and where. */
export function howOften({ often, red, bad, box }: Flash) {
  const times = Number.isInteger(often) ? `${often}` : often.toFixed(1)
  const small = !bad && often > 3 ? '. That is too often, but it is too small to count' : ''
  return `${times} times in a second${red ? ', to a strong red' : ''}, ${Math.round(box.width)} by ${Math.round(box.height)} from ${Math.round(box.x)}, ${Math.round(box.y)}${small}`
}

/** What a watch can have missed, or have got wrong. */
export function whatIsUnsure({ seconds, rate }: Flashing) {
  return [
    `It saw what was in sight, for ${seconds} seconds. What comes later, or further down, needs a look of its own.`,
    ...(rate > 0 ? [`It saw about ${rate} pictures in a second, so it can miss what flashes more than ${Math.floor(rate / 2)} times.`] : []),
    'Fine patterns that flash, such as thin stripes, are taken together, and can look still to it.',
    'Whether something is large enough to count goes by its pixels, as WCAG does. On a large screen seen from close by, less is enough.',
  ]
}
