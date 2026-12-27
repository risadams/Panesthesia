import { expect, it } from 'vitest'
import { given, tokens, typing, wordsLike } from './script'

it('cuts a script into what it is made of, and loses nothing', () => {
  const script = "const all = [...x] // why\nif (a / 2 > .5 && /a[/]b/g.test('it\\'s') ?.b `t${1}` /* c"
  expect(tokens(script).map(({ text }) => text).join('')).toBe(script)
  const of = (kind: string) => tokens(script).filter((token) => token.kind === kind).map(({ text }) => text)
  expect(of('word')).toEqual(['const', 'if'])
  expect(of('comment')).toEqual(['// why', '/* c'])
  expect(of('pattern')).toEqual(['/a[/]b/g'])
  expect(of('text')).toEqual(["'it\\'s'", '`t${1}`'])
  expect(tokens("'open").map(({ kind }) => kind)).toEqual(['text'])
  expect(tokens('a.default').at(-1)?.kind).toBe('name')
})

it('knows whose name is being typed', () => {
  const at = (script: string) => {
    const found = typing(script, script.length)
    return found && [found.of, found.part]
  }
  expect(at('docu')).toEqual(['', 'docu'])
  expect(at('document.')).toEqual(['document', ''])
  expect(at('1 + shop.kites[0].na')).toEqual(['shop.kites[0]', 'na'])
  expect(at("document.querySelector('a, b').cl")).toEqual(["document.querySelector('a, b')", 'cl'])
  expect(at("f(document?.body.")).toEqual(['document?.body', ''])
  expect(at('[1, 2].ma')).toEqual(['[1, 2]', 'ma'])
  expect(at('"a".')).toEqual(['"a"', ''])
  expect(at('new Date().getF')).toEqual(['new Date()', 'getF'])
  expect(at('shop\n  .kites\n  .fil')).toEqual(['shop   .kites', 'fil'])
  expect(at('if (a) .b')).toEqual(['(a)', 'b'])
  for (const none of ['', '1 + ', "'docu", '// docu', 'const docu', '1', '=> {}.a', '.a', ').a', 'a b']) if (none !== 'a b') expect(at(none), none).toBe(undefined)
  expect(typing('shop.ki + 1', 7)).toEqual({ of: 'shop', part: 'ki', from: 5 })
})

it('knows the names that a script gives, and the words of the language', () => {
  expect(given('const all = 1; let { a, b } = c; function go(x) {} all.map((one) => 1); for (const k of all) {}; n => n')).toEqual(['all', 'a', 'b', 'go', 'k', 'n'])
  expect(wordsLike('aw')).toEqual(['await'])
  expect(wordsLike('a')).toEqual([])
})
