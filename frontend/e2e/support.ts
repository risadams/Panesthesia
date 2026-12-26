// What every browser test starts from: the page, a stand-in backend, and a record of everything
// the page tried to do that it shouldn't be able to.
import { test as base } from '@playwright/test'
import { stubBackend, type Answers, type Backend } from './backend'

export { expect } from '@playwright/test'

interface Fixtures {
  /**
   * Addresses the page asked for beyond its own origin. Each request is recorded and stopped
   * here, so no test can contact a real host, whatever the page does.
   */
  outside: string[]
  /**
   * What the page's content policy stopped, as "directive source": "connect-src
   * https://example.com", "script-src-elem inline".
   */
  stopped: string[]
  /** Errors nothing in the page caught. */
  errors: string[]
  /** Opens the page, with a backend that gives these answers, and no panes unless they say so. */
  open: (answers?: Answers) => Promise<Backend>
}

export const test = base.extend<Fixtures>({
  outside: [
    async ({ page, baseURL }, use) => {
      const outside: string[] = []
      const own = new URL(baseURL ?? '').origin
      await page.route(
        (url) => url.origin !== own,
        async (route) => {
          outside.push(route.request().url())
          await route.abort('blockedbyclient')
        },
      )
      // Sockets aren't caught here. Playwright can only catch one by swapping the page's
      // WebSocket for its own, and then the engine never gets to refuse it. A test that opens
      // a socket aims it at this machine.
      await use(outside)
    },
    { auto: true },
  ],

  stopped: [
    async ({ page }, use) => {
      const stopped: string[] = []
      await page.exposeFunction('__stopped', (what: string) => {
        stopped.push(what)
      })
      await page.addInitScript(() => {
        document.addEventListener('securitypolicyviolation', (event) => {
          // An address is cut down to its origin, which is as much as every engine reports.
          let source = event.blockedURI
          try {
            source = new URL(event.blockedURI).origin
          } catch {
            // "inline", "eval" and "data" are not addresses.
          }
          const report = (window as unknown as { __stopped: (what: string) => Promise<void> }).__stopped
          void report(`${event.effectiveDirective} ${source}`)
        })
      })
      await use(stopped)
    },
    { auto: true },
  ],

  errors: [
    async ({ page }, use) => {
      const errors: string[] = []
      page.on('pageerror', (error) => errors.push(error.message))
      await use(errors)
    },
    { auto: true },
  ],

  open: async ({ page }, use) => {
    await use(async (answers) => {
      const backend = await stubBackend(page, {
        'about.Version': '0.0.0-test',
        'panes.Panes': [],
        'panes.Together': null,
        'panes.Places': [],
        'panes.Focus': null,
        'panes.Resume': '',
        'panes.Running': [],
        'panes.Wished': { id: 0, address: '', ask: false },
        'panes.Options': { start: 'left', set: '', browser: '', devices: [] },
        'panes.Browsers': ['Chrome', 'Edge'],
        'panes.Headers': [],
        'panes.Turns': [],
        'panes.Fitting': [],
        'panes.Console': [],
        'panes.Unpick': null,
        'panes.HoldAs': null,
        'panes.Words': () => {
          throw new Error('it has no words of its own')
        },
        'panes.See': null,
        'panes.Sets': [],
        'panes.Watched': { folder: '', changed: [], more: 0, styles: false, problem: '' },
        'panes.Mark': null,
        'panes.Strictly': null,
        'panes.StopWalk': null,
        'panes.Strain': null,
        'panes.Heard': { problem: 'missing', left: '', role: '', name: '', from: '', about: '', value: '', states: [] },
        'panes.Links': [],
        'panes.Stack': { problem: '', plates: [], left: 0 },
        'panes.Over': { problem: '', sheets: [], own: false, over: [], left: 0 },
        'panes.Requests': [],
        'panes.Speeds': [],
        'panes.Source': { sent: '', now: '', cut: false },
        'panes.Stored': { site: '', items: [], left: 0, sizes: [] },
        'panes.Changes': [],
        'panes.Rules': [],
        'panes.Layers': { rows: [], left: 0 },
        'agent.State': {
          on: false,
          command: '',
          address: '',
          token: '',
          agent: '',
          wants: null,
          did: [],
        },
        ...answers,
      })
      await page.goto('/')
      return backend
    })
  },
})
