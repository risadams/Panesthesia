import { say } from './backend'
import { expect, test } from './support'

const off = {
  on: false,
  command: '',
  address: '',
  token: '',
  agent: '',
  wants: null,
  did: [],
  sites: [],
}
const on = {
  ...off,
  on: true,
  command: 'claude mcp add --transport http panesthesia http://127.0.0.1:1/mcp',
  address: 'http://127.0.0.1:1/mcp',
  token: 'secret',
}
const did = {
  id: 1,
  at: 0,
  what: 'Read every pane',
  state: 'done',
  problem: '',
  why: '',
  css: '',
}
const answers = {
  'agent.State': off,
  'agent.TurnOn': null,
  'agent.Stop': null,
  'agent.Allow': null,
  'agent.Keep': null,
  'agent.Undo': null,
}

test('the agent is off until it is turned on, and the window always says when it is on', async ({ page, open }) => {
  const backend = await open(answers)
  const calls = () => backend.calls.map(([name]) => name).filter((name) => name.startsWith('agent.') && name !== 'agent.State')
  const button = page.getByRole('button', { name: 'Agent', exact: true })
  const strip = page.getByRole('contentinfo')
  await expect(strip).not.toContainText('Agent')
  await expect(page.getByRole('region', { name: 'Agent' })).toBeHidden()
  await button.click()
  await page.getByRole('button', { name: 'Let an agent connect' }).click()
  await say(page, 'agent', on)
  await expect(strip).toContainText('Agent: waiting')
  await expect(page.getByText('claude mcp add')).toBeVisible()
  await say(page, 'agent', { ...on, agent: 'Claude Code' })
  await expect(page.getByText('claude mcp add')).toBeHidden()
  await button.click()
  await expect(strip).toContainText('Agent: Claude Code')
  // It can be stopped with the panel closed.
  await page.getByRole('button', { name: 'Stop the agent' }).click()
  await expect.poll(calls).toEqual(['agent.TurnOn', 'agent.Stop'])
})

test('what the agent did is listed, with keep and undo for a change', async ({ page, open }) => {
  const change = {
    ...did,
    id: 2,
    what: 'Tried CSS in every pane',
    state: 'tried',
    why: '<b>Fits</b>',
    css: '.shelf { width: auto }',
  }
  const backend = await open({
    ...answers,
    'agent.State': {
      ...on,
      agent: 'Claude Code',
      did: [
        did,
        change,
        {
          ...did,
          id: 3,
          what: 'Opened x',
          state: 'failed',
          problem: 'nobody answered',
        },
      ],
    },
  })
  await page.getByRole('button', { name: 'Agent', exact: true }).click()
  const items = page.getByRole('region', { name: 'Agent' }).getByRole('listitem')
  await expect(items).toHaveText([/Opened x.*Failed: nobody answered/s, /Tried CSS in every pane: <b>Fits<\/b>.*Being tried/s, /Read every pane/])
  await items.nth(1).getByText('CSS', { exact: true }).click()
  await expect(items.nth(1).getByText('.shelf { width: auto }')).toBeVisible()
  await page.getByRole('button', { name: 'Keep change 2' }).click()
  await say(page, 'agent', {
    ...on,
    agent: 'Claude Code',
    did: [did, { ...change, state: 'kept' }],
  })
  await expect(page.getByRole('button', { name: 'Keep change 2' })).toBeHidden()
  await page.getByRole('button', { name: 'Undo change 2' }).click()
  await expect
    .poll(() => backend.calls.filter(([name]) => /Keep|Undo/.test(name)))
    .toEqual([
      ['agent.Keep', 2],
      ['agent.Undo', 2],
    ])
})

test('a site is only allowed by pressing the button for it', async ({ page, open }) => {
  const backend = await open(answers)
  const allowed = () => backend.calls.filter(([name]) => name === 'agent.Allow')
  await page.getByLabel('Address').focus()
  await say(page, 'agent', {
    ...on,
    agent: 'Claude Code',
    wants: {
      id: 7,
      site: 'https://example.com',
      address: 'https://example.com/a',
    },
  })
  const asks = page.getByRole('alert')
  // It can come up under the pointer, so a press at once is not an answer.
  await expect(asks.getByRole('button', { name: 'Allow', exact: true })).toBeDisabled()
  await expect(asks).toContainText('Claude Code wants to look at https://example.com')
  // Whoever is typing when it appears doesn't answer it by accident.
  await expect(page.getByLabel('Address')).toBeFocused()
  await page.keyboard.press('Enter')
  await page.keyboard.press('Escape')
  await expect(asks).toBeVisible()
  expect(allowed()).toEqual([])
  await asks.getByRole('button', { name: 'Allow', exact: true }).click()
  await say(page, 'agent', {
    ...on,
    agent: 'Claude Code',
    wants: {
      id: 8,
      site: 'https://example.org',
      address: 'https://example.org/',
      acts: true,
    },
  })
  await expect(asks).toContainText('Claude Code wants to press and type on https://example.org. It could then do whatever you can do there')
  await asks.getByRole('button', { name: "Don't allow" }).click()
  await expect.poll(allowed).toEqual([
    ['agent.Allow', 7, true],
    ['agent.Allow', 8, false],
  ])
})

test('what was allowed is listed, and can be taken back', async ({ page, open }) => {
  const connected = { ...on, agent: 'Claude Code' }
  const backend = await open({ ...answers, 'agent.TakeBack': null, 'agent.State': { ...connected, sites: [{ site: 'http://localhost:5173', acts: true }, { site: 'https://example.com', acts: false }] } })
  await page.getByRole('button', { name: 'Agent', exact: true }).click()
  const list = page.getByRole('region', { name: 'Agent' }).getByRole('list').first()
  await expect(list.getByRole('listitem')).toHaveText([/localhost:5173\s*Look, press and type/, /example\.com\s*Look\s*Take back/])
  await page.getByRole('button', { name: 'Take back http://localhost:5173' }).click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'agent.TakeBack')).toEqual([['agent.TakeBack', 'http://localhost:5173']])
  await say(page, 'agent', { ...connected, sites: [] })
  await expect(page.getByText('What you allowed')).toBeHidden()
})

test('a pane that the agent adds or removes is so in the window', async ({ page, open }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
  const pane = { id: 1, width: 390, height: 844, touch: false, scheme: '', motion: '', agent: '' }
  await open({ ...answers, 'panes.Panes': [pane], 'panes.Show': null })
  await expect(page.getByRole('figure')).toHaveCount(1)
  await say(page, 'arranged', [pane, { ...pane, id: 2, width: 700 }])
  await expect(page.getByLabel('The page at 700 by 844')).toBeVisible()
  await expect(page.getByRole('contentinfo')).toContainText('The agent added a pane.')
  await say(page, 'arranged', [pane, { ...pane, id: 2, width: 800 }])
  await expect(page.getByText('The agent changed a pane.')).toBeVisible()
  await say(page, 'arranged', [pane])
  await expect(page.getByRole('figure')).toHaveCount(1)
})
