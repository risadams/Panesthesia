import { expect, test } from 'vitest'
import type { Found, Head } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { own, PLACES, rows, toAdd, wordsIn } from './share'

const head = (metas: Record<string, string> = {}, more: Partial<Head> = {}): Head => ({
  address: 'https://bakery.example/', title: 'Bakery', lang: 'en', canonical: 'https://bakery.example/', picture: '', rest: '',
  metas: Object.entries(metas).map(([name, content]) => ({ name, content })), ...more,
})
const found = (picture: Partial<Found['picture']> = {}, robots = 'open'): Found => ({ picture: { number: 1, problem: '', status: 200, width: 1200, height: 630, size: 214_000, ...picture }, robots })
const whole = {
  description: 'Bread', 'og:title': 'Warm by seven', 'og:description': 'Three loaves', 'og:image': 'https://bakery.example/card.png', 'og:image:alt': 'A loaf', 'twitter:card': 'summary_large_image',
}
const wrong = (head: Head, about?: Found) => rows(head, about).filter((row) => row.wrong).map((row) => row.tag)
const note = (tag: string, head: Head, about?: Found) => rows(head, about).find((row) => row.tag === tag)?.note

test('a page that has everything has nothing wrong, and nothing to add', () => {
  const page = head(whole, { picture: whole['og:image'] })
  expect(wrong(page, found())).toEqual([])
  expect(note('og:image', page, found())).toBe('1200 × 630, 214 kB')
  expect(toAdd(page, own(page))).toBe('')
})

test('a page that has nothing is told what it lacks', () => {
  expect(wrong(head({}, { title: '', lang: '', canonical: '' }), found({ problem: 'missing' }))).toEqual(['title', 'description', 'og:description', 'og:image', 'lang'])
})

test('a link falls back on the words of the page', () => {
  expect(own(head({ description: 'Bread' }))).toEqual({ title: 'Bakery', description: 'Bread' })
  expect(own(head(whole))).toEqual({ title: 'Warm by seven', description: 'Three loaves' })
})

test.each([
  [{ problem: 'status', status: 404 }, 'The server answers 404'],
  [{ problem: 'status', status: 0 }, "It can't be reached"],
  [{ problem: 'large' }, 'Over 10 MB, which is too large to be shown'],
  [{ width: 300, height: 200 }, "300 × 200, 214 kB. Under 600 × 315 it's shown small, or not at all"],
])('a picture that is %o is a fault', (picture, words) => {
  expect(wrong(head(whole), found(picture))).toEqual(['og:image'])
  expect(note('og:image', head(whole), found(picture))).toBe(words)
})

test('each place takes the words that are meant for it', () => {
  const titles = Object.fromEntries(PLACES.map((place) => [place.name, wordsIn(place, head({ ...whole, 'twitter:title': 'Rye' })).title]))
  expect(titles).toMatchObject({ Google: 'Bakery', X: 'Rye', Facebook: 'Warm by seven', Slack: 'Warm by seven' })
})

test('a page can close itself off, and so can its site', () => {
  expect(wrong(head({ ...whole, robots: 'noindex, follow' }), found())).toEqual(['robots'])
  expect(wrong(head(whole), found({}, 'closed'))).toEqual(['robots'])
  expect(wrong(head({ ...whole, robots: 'max-image-preview:none' }), found())).toEqual([])
})

test('what was typed becomes tags, whatever is in it', () => {
  expect(toAdd(head({ description: 'Bread', 'og:image': '/card.png' }, { picture: 'https://bakery.example/card.png' }), { title: 'Rye & "more" <b>', description: 'Bread' })).toBe(
    [
      '<title>Rye &amp; "more" &lt;b&gt;</title>'.replaceAll('"', '&quot;'),
      '<meta property="og:title" content="Rye &amp; &quot;more&quot; &lt;b&gt;">',
      '<meta property="og:description" content="Bread">',
      '<meta property="og:image" content="https://bakery.example/card.png">',
      '<meta property="og:image:alt" content="Say what the picture shows">',
      '<meta name="twitter:card" content="summary_large_image">',
    ].join('\n'),
  )
  expect(toAdd(head(whole), { title: 'Gone by noon', description: 'Three loaves' })).toBe('<title>Gone by noon</title>\n<meta property="og:title" content="Gone by noon">')
})
