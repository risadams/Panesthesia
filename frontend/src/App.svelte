<script lang="ts">
  import { Events, Window } from '@wailsio/runtime'
  import { tick, untrack } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import { Service as About } from '../bindings/github.com/risadams/panesthesia/internal/about'
  import { Service as Panes, type Ask, type Changed, type Element, type Errors, type Keyboard, type Line, type Local, type Marks, type Note, type Options, type Pane, type Place, type Question, type Scrolled, type Set as Saved, type Shot, type Watched, type Wish, type Tip, type Turn } from '../bindings/github.com/risadams/panesthesia/internal/panes'
  import { Service as AgentService, type State } from '../bindings/github.com/risadams/panesthesia/internal/agent'
  import { colours } from './lib/Colours.svelte'
  import { followPictures, type Picture } from './lib/frames'
  import { NAMED } from './lib/named'
  import { strayed } from './lib/own'
  import { reason } from './lib/reason'
  import AddMenu from './lib/AddMenu.svelte'
  import Card from './lib/Card.svelte'
  import Build, { BUILD, type Building } from './lib/Build.svelte'
  import Agent from './lib/Agent.svelte'
  import { MARKS, SIGHTS, STRAINS } from './lib/check'
  import Check from './lib/Check.svelte'
  import Compare from './lib/Compare.svelte'
  import Console from './lib/Console.svelte'
  import Depth from './lib/Depth.svelte'
  import Flashing from './lib/Flashing.svelte'
  import Site from './lib/Site.svelte'
  import { walk } from './lib/walk.svelte'
  import { errorsOf } from './lib/console'
  import { ways } from './lib/logging.svelte'
  import { DEVICES, nameOf, NETWORKS, ownSize, type Wanted } from './lib/devices'
  import type { Tool } from './lib/find'
  import FindTool from './lib/FindTool.svelte'
  import OptionsDialog from './lib/Options.svelte'
  import { mine } from './lib/mine.svelte'
  import Icon from './lib/Icon.svelte'
  import { newestOnly } from './lib/input'
  import { countOf, POSES } from './lib/inspect'
  import LookMenu from './lib/Look.svelte'
  import Marker from './lib/Marker.svelte'
  import { copyPicture, takeShot } from './lib/marking'
  import Network from './lib/Network.svelte'
  import Sets from './lib/Sets.svelte'
  import Share, { type Part } from './lib/Share.svelte'
  import Speed from './lib/Speed.svelte'
  import Source from './lib/Source.svelte'
  import Stored from './lib/Stored.svelte'
  import Tools from './lib/Tools.svelte'
  import { atRight, cramped, pin, type Tabs } from './lib/Bench.svelte'
  import { drawn as drawnAt, EDGE, FARTHEST, fit, fitting, focused, LEAST, lie, MOST, pack, reach, spread, step, written, type Spot } from './lib/layout'
  import { isNothing, nothing, usualGrid, type Laid } from './lib/overlay'
  import Recent from './lib/Recent.svelte'
  import { answers, matching, recall as recallRecent, type Offer, remember as rememberRecent, withNewest } from './lib/recent'
  import { BENCHES, recall as recallLeft, remember, type Bench } from './lib/left'
  import PaneList from './lib/PaneList.svelte'
  import PanesMenu, { type Part as MenuPart } from './lib/PanesMenu.svelte'
  import PaneSettings from './lib/PaneSettings.svelte'
  import PaneView from './lib/PaneView.svelte'
  import Questions from './lib/Questions.svelte'
  import { added, called, closed, moved, MOST as MOST_TABS, recall as recallTabs, remember as rememberTabs, type Tabs as Opened } from './lib/tabs'
  import { onMac, shortcut } from './lib/shortcuts'
  import { density, size, sized, usualSize } from './lib/size.svelte'
  import { flipTheme, isDark, look as worn, LOOKS, useLook } from './lib/theme.svelte'

  const version = About.Version()

  let panes = $state<Pane[]>([])
  /** The browser is starting, or the panes are there, or this is why they aren't. */
  let browser = $state<'starting' | 'ready' | { failed: string }>('starting')
  let address = $state('')
  let problem = $state('')
  /** What was done last, for the strip at the bottom. */
  let said = $state('')

  // Where the panes are, and which of them was used last. The address is that one's.
  let places = $state<Record<number, Place>>({})
  let used = $state<number>()
  // One with a site of its own doesn't say where the others are.
  const place = $derived.by<Place | undefined>(() => {
    if (focus && places[focus]) return places[focus]
    const known = panes.filter(({ id }) => places[id])
    const common = known.some(({ own }) => !own) ? known.filter(({ own }) => !own) : known
    return places[(common.find(({ id }) => id === used) ?? common[0])?.id ?? 0]
  })
  let field = $state<HTMLInputElement>()
  // Nothing takes away what is being typed. Once it is asked for, it stays until the pane goes there.
  let entry = $state<'none' | 'typing' | 'asked'>('none')
  function went(data: Place) {
    if (data.turn < (places[data.pane]?.turn ?? 0)) return // It crossed with something newer.
    // The first that is heard of may be a pane that has already got there.
    if (entry === 'asked' && data.pane === (place?.pane ?? data.pane) && data.address !== (place?.address ?? '')) entry = 'none'
    places[data.pane] = data
  }
  $effect(() => Events.On('went', ({ data }) => went(data)))
  /** Finds out where the panes are, in case they said so before anyone was listening. */
  async function locate() {
    for (const place of (await Panes.Places()) ?? []) went(place)
  }
  $effect(() => {
    if (place?.address && entry === 'none') address = place.address
  })

  // Where the site's own CSS changes. It is known once the page has loaded.
  let turns = $state.raw<Turn[]>([])
  const settled = $derived(place && !place.loading && !place.crashed && place.address ? `${place.pane} ${place.address}` : '')
  async function look() {
    const pane = place?.pane
    if (!settled || !pane) return
    try {
      turns = (await Panes.Turns(pane)) ?? []
    } catch {
      // The page has gone, and the next one is asked in its turn.
    }
  }
  $effect(() => {
    if (!place?.address) turns = []
    if (settled) void look()
  })

  /** How wide the pages are that scroll sideways. */
  let wide = $state<Record<number, number>>({})
  $effect(() => Events.On('fitted', ({ data }) => void (wide[data.pane] = data.wide)))

  /** The keyboards that are up. */
  let keyboards = $state.raw<Record<number, Keyboard>>({})
  $effect(() => Events.On('raised', ({ data }) => void (keyboards = { ...keyboards, [data.pane]: data })))

  /** Where a pane is, if that isn't where the address says. */
  function elsewhere(id: number) {
    const pane = panes.find((pane) => pane.id === id)
    return pane && !(place && panes.find((pane) => pane.id === place.pane)?.own) ? strayed(pane, places[id]?.address, place?.address) : ''
  }

  let stopped = $state(false)
  $effect(() => Events.On('stopped', () => void (stopped = true)))

  // The pages that are open at once. The panes show one, which is wherever they are. Of the others there
  // is only the address, so each loads again when it is turned to.
  let opened = $state.raw<Opened>({ all: [], at: 0 })
  let turning = $state(0) // How many turns are under way. The last one counts.
  let leaving = $state<string>() // Where the panes were, until they are known to be at the other tab's page.
  $effect(() => {
    const at = place?.address
    if (!resumed || !at || turning || at === leaving || entry === 'asked') return
    leaving = undefined
    untrack(() => (opened = moved(opened, at)))
  })
  $effect(() => {
    if (resumed) rememberTabs(opened)
  })
  async function turnTo(to: Opened) {
    const other = to.all[to.at]
    turning++
    opened = to
    address = other
    const arrived = arrive(() => Panes.Turn(other), false)
    leaving = place?.address === other ? undefined : place?.address
    await arrived
    turning--
  }
  /** Turns to the next tab, or the one before. After the last comes the first. */
  function nextTab(by: number) {
    const { all, at } = opened
    if (all.length > 1) void turnTo({ all, at: (at + by + all.length) % all.length })
  }
  /** A new one begins at the page that is open, with its address there to be replaced. */
  function newTab() {
    if (!place?.address || opened.all.length >= MOST_TABS) return
    opened = added(opened)
    void toAddress()
  }
  function closeTab(which: number) {
    const left = closed(opened, which)
    if (which === opened.at) void turnTo(left)
    else opened = left
  }

  // The window comes back as it was left, but for what was changed in the pages.
  let resumed = $state(false)
  /** Puts it as it was left, the first time, and returns what the panel showed. */
  function resume() {
    if (resumed) return
    // The panes of a set aren't those that it was left with.
    const set = options?.start === 'set' ? sets.find(({ name }) => name === options?.set) : undefined
    const left = recallLeft(set ? 0 : panes.length)
    if (options?.start !== 'panes' && !set) opened = recallTabs()
    if (set) {
      Object.assign(left, { row: set.row, free: set.free === true, zoom: undefined })
      lastSet = set.name
    }
    layout = left.free ? 'free' : left.row ? 'row' : ''
    chosen = left.zoom
    focus = used = left.focus === undefined ? undefined : panes[left.focus].id
    for (const at of left.alone) alone.add(panes[at].id)
    together = left.together
    if (left.bench !== 'DevTools') bench = left.bench
    if (debugs) debug = DEBUG.find((name) => name === bench) ?? debug
    resumed = true
    return left.bench
  }
  $effect(() => {
    if (!resumed || browser !== 'ready') return
    const at = (id: number) => panes.findIndex((pane) => pane.id === id)
    remember({ row, free, zoom: chosen, focus: focus && at(focus), alone: [...alone].map(at), together, bench: BENCHES.find((name) => name === bench) })
  })

  /** Starts the browser, and goes where the panes were if it had stopped. */
  async function start() {
    const was = place?.address
    stopped = false
    browser = 'starting'
    places = {}
    wide = {}
    question = ask = focus = picked = undefined
    try {
      panes = (await Panes.Panes()) ?? []
      void Panes.Unpick()
      void Panes.See(browserSees(sight))
      void Panes.Strictly(strict)
      void Panes.StopWalk() // Nobody hears of one that an earlier window began.
      void Panes.Strain(strained)
      void Panes.Mark(drawn)
      void recall()
      await Promise.all([choices(), Panes.Sets().then((all) => (sets = all ?? []), () => undefined)]) // Whoever saves or uses a set is told why not.
      await Panes.Focus(0, 0, 0) // Until it is known below which pane had it, if any.
      const left = resume()
      browser = 'ready'
      void locate()
      for (const fits of (await Panes.Fitting()) ?? []) wide[fits.pane] ??= fits.wide
      errors = errorsOf((await Panes.Console()) ?? [])
      if (ways.keep) await Panes.KeepLines(true)
      if (was) await Panes.Open(was).finally(welcome)
      else {
        try {
          const full = await Panes.Resume()
          if (full && entry === 'none') address = full
        } finally {
          watched = await Panes.Watched()
          await locate()
          await welcome()
        }
      }
      // The browser's own tools are for a page that is there.
      if (left === 'DevTools' && !bench) tabs.turn('DevTools')
    } catch (error) {
      if (browser === 'ready') problem = reason(error)
      else browser = { failed: reason(error) }
    }
  }
  async function go(where: string) {
    problem = ''
    try {
      await Panes.Go(where)
    } catch (error) {
      problem = reason(error)
    }
  }

  // One change at a time, each to the pane as the last one left it.
  let changing: Promise<void> = Promise.resolve()

  /** Has a pane be something else. If it can't, it stays as it was. */
  function change(id: number, part: Partial<Pane>) {
    problem = ''
    changing = changing.then(async () => {
      const at = panes.findIndex((pane) => pane.id === id)
      if (at < 0) return
      const wanted = { ...panes[at], ...part }
      try {
        await Panes.Change(wanted)
        const now = panes.findIndex((pane) => pane.id === id) // One before it may have gone meanwhile.
        if (now >= 0) panes[now] = wanted
      } catch (error) {
        problem = reason(error)
      }
    })
    return changing
  }

  // The width that a pane is being given, which the next press of a key goes on from.
  let going: { id: number; width: number } | undefined
  const resizing = newestOnly(async (to: { id: number; width: number }) => {
    await change(to.id, { width: to.width })
    if (going === to) going = undefined
  })
  function resize(id: number, width: number) {
    going = { id, width: Math.min(4000, Math.max(200, width)) }
    resizing(going)
  }

  async function add(wanted: Wanted) {
    problem = ''
    try {
      const spot = free ? { spot: written(spread([...panes, wanted])[panes.length]) } : {}
      const pane = await Panes.Add({ id: 0, ...wanted, ...spot })
      if (!panes.some(({ id }) => id === pane.id)) panes.push(pane)
      used = pane.id
      if (focus) focus = pane.id
      say(`Added ${nameOf(pane)}, ${pane.width} wide.`)
    } catch (error) {
      problem = reason(error)
    }
  }

  // An agent can add panes, and remove those. It can change others.
  $effect(() =>
    Events.On('arranged', ({ data }) => {
      const now = data ?? []
      const by = now.length - panes.length
      say(`The agent ${by > 0 ? 'added' : by < 0 ? 'removed' : 'changed'} a pane.`)
      panes = now
      if (!now.some(({ id }) => id === used)) used = undefined
    }),
  )

  // What was removed, the latest last. What went at once comes back at once.
  interface Gone {
    pane: Pane
    /** How many came before it. */
    at: number
    alone: boolean
    address: string
  }
  let gone = $state.raw<Gone[][]>([])
  /** What the strip says while the latest of them can be brought back from there. */
  let parting = $state('')

  async function remove(...ids: number[]) {
    problem = ''
    const went: Gone[] = []
    for (const id of ids) {
      const pane = panes.find((pane) => pane.id === id)
      if (!pane) continue
      if (focus === id) focus = undefined
      try {
        await Panes.Remove(id)
      } catch (error) {
        problem = reason(error)
        break
      }
      const at = panes.indexOf(pane)
      if (at < 0) continue
      went.push({ pane: { ...pane }, at, alone: alone.has(id), address: places[id]?.address ?? '' })
      panes.splice(at, 1)
      delete places[id]
      delete notes[id]
      delete wide[id]
      alone.delete(id)
      if (used === id) used = undefined
    }
    if (went.length === 0) return
    gone = [...gone, went]
    parting = went.length === 1 ? `Removed ${nameOf(went[0].pane)}.` : `Removed ${went.length} panes.`
    say(parting)
  }

  let returning: Promise<void> = Promise.resolve()
  /** Brings back what was removed last. Asked for twice, it brings back what went before that as well. */
  function bringBack() {
    if (menu === 'add') menu = undefined // The list stays, and shows it.
    returning = returning.then(async () => {
      const back = gone.at(-1)
      if (!back) return
      problem = ''
      gone = gone.slice(0, -1)
      const left = [...back]
      try {
        // The last to go is the first to come, so that each finds its place.
        for (let was = left.at(-1); was; left.pop(), was = left.at(-1)) {
          // One that moves with the others goes where they are now, if there are any.
          const pane = await Panes.Restore(was.pane, was.at, was.alone || panes.length === 0 ? was.address : '')
          if (!panes.some(({ id }) => id === pane.id)) panes.splice(was.at, 0, pane)
          if (was.alone) alone.add(pane.id)
          used = pane.id
          if (focus) focus = pane.id
        }
        say(back.length === 1 ? `${nameOf(back[0].pane)} is back.` : `${back.length} panes are back.`)
      } catch (error) {
        gone = [...gone, left]
        problem = reason(error)
      }
    })
    return returning
  }

  function keepOne() {
    if (menu === 'add') menu = undefined // The list stays, and shows it.
    void remove(...panes.map(({ id }) => id).filter((id) => id !== used))
  }

  function say(what: string) {
    said = what
  }
  /** Takes back what no longer holds, if it is still there. */
  function unsay(what: string) {
    if (said === what) said = ''
  }

  // One pane can have the canvas to itself. The others sleep until all are shown again.
  let focus = $state<number>()
  let keeps = $state(false)
  const shown = $derived(focus ? panes.filter(({ id }) => id === focus) : panes)
  let canvas = $state({ width: 0, height: 0 })
  const alight = $derived.by(() => {
    const pane = shown[0]
    return focus && pane && canvas.width > 0 && canvas.height > 0 ? focused(pane, canvas, keeps) : undefined
  })
  const focusing = newestOnly(async (on: { id: number; width: number; height: number }) => {
    try {
      await Panes.Focus(on.id, on.width, on.height)
    } catch (error) {
      problem = reason(error)
    }
  })
  let asked = false
  $effect(() => {
    if (focus && alight) focusing({ id: focus, width: alight.width, height: alight.height })
    else if (!focus && asked) focusing({ id: 0, width: 0, height: 0 })
    asked = focus !== undefined
  })

  function focusOn(id: number) {
    focus = used = id
    if (menu !== 'panes') menu = undefined
    const others = panes.length - 1
    const pane = panes.find((pane) => pane.id === id)
    if (pane) say(`Focused on ${nameOf(pane)}.${others ? ` ${others === 1 ? 'The other is' : `The other ${others} are`} asleep.` : ''}`)
  }

  function pick(id: number) {
    if (focus) return focusOn(id)
    used = id
    document.getElementById(`pane-${id}`)?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
  }

  /** Whether the tools are hidden, and only the panes are there. */
  let bare = $state(false)

  // How the panes lie on the canvas. Unless a zoom is chosen, it is the largest that shows them all.
  let layout = $state<'' | 'row' | 'free'>('')
  const row = $derived(layout === 'row')
  const free = $derived(layout === 'free')
  let chosen = $state<number>()
  let inside = $state(0) // The width that a scroll bar leaves.
  // While a ruler's end is dragged, everything lies as it did when that began. Otherwise the end
  // would run from under the pointer.
  let held = $state.raw<Pane>()
  const lying = $derived(panes.map((pane) => (pane.id === held?.id ? held : pane)))
  // The dock floats over the canvas, and what is fitted stays clear of it.
  let dock = $state(44)
  const below = $derived(bare ? EDGE : Math.ceil((dock + 20) / 4) * 4 + EDGE)
  const room = $derived({ width: canvas.width - 2 * EDGE, height: canvas.height - EDGE - below })
  // While a pane is moved the zoom stays, though it may go farther than all of them reached.
  let moving = $state.raw<{ id: number; spot: Spot; zoom: number }>()
  const spots = $derived.by(() => {
    const all = spread(lying)
    const at = panes.findIndex(({ id }) => id === moving?.id)
    if (moving && at >= 0) all[at] = moving.spot
    return all
  })
  const zoom = $derived(alight?.zoom ?? chosen ?? moving?.zoom ?? (free ? fitting(room, (at) => reach(lying, spots, at)) : fit(lying, room, row)))
  const packed = $derived(free ? reach(lying, spots, zoom) : pack(lying, zoom, Math.min(inside, canvas.width) - 2 * EDGE, row))
  const margin = $derived(free ? 0 : Math.max(0, Math.floor((inside - 2 * EDGE - packed.width) / 8) * 4))

  // Control and the wheel zoom the panes, as a pinch on a touchpad does, about where the pointer is.
  let exact = 0
  async function pinch(event: WheelEvent & { currentTarget: HTMLElement }) {
    if (!event.ctrlKey) return
    event.preventDefault()
    event.stopPropagation() // The page under it doesn't scroll.
    if (focus || panes.length === 0) return
    const main = event.currentTarget
    const box = main.getBoundingClientRect()
    const [x, y, before] = [event.clientX - box.x, event.clientY - box.y, zoom]
    // A touchpad's steps are too small to show, one by one.
    if (Math.abs(exact - before) > 0.006) exact = before
    exact = Math.min(MOST, Math.max(LEAST, exact * Math.exp(-event.deltaY * (event.deltaMode ? 0.05 : 0.002))))
    chosen = Math.round(exact * 100) / 100
    const [left, top] = [main.scrollLeft + x, main.scrollTop + y]
    await tick()
    main.scrollTo((left * zoom) / before - x, (top * zoom) / before - y)
  }

  /** Lets every pane be put anywhere. The first time, they begin where they are. */
  function loosen() {
    if (panes.every(({ spot }) => !spot)) tidy()
    layout = 'free'
  }
  /** Puts them where they would be if they were wrapped, or in a row if they are in one. */
  function tidy() {
    const at = chosen ?? fit(panes, room, row)
    const { spots } = lie(panes, at, room.width, row)
    panes.forEach(({ id }, i) => void change(id, { spot: written({ x: Math.ceil(spots[i].x / at), y: Math.ceil(spots[i].y / at) }) }))
  }
  // One that has come since is put where it is shown, so that it stays there when another moves.
  $effect(() => {
    if (!free || browser !== 'ready') return
    const all = spread(panes)
    panes.forEach(({ id, spot }, i) => {
      if (!spot) untrack(() => void change(id, { spot: written(all[i]) }))
    })
  })

  const putting = newestOnly(async (to: { id: number; spot: Spot; zoom: number }) => {
    await change(to.id, { spot: written(to.spot) })
    if (moving === to) moving = undefined
  })
  let taken: { id: number; spot: Spot } | undefined
  /** Moves a pane that far from where it was taken hold of, and leaves it there once it is let go. */
  function put(id: number, by: Spot, how: 'drag' | 'drop' | 'key') {
    const at = panes.findIndex((pane) => pane.id === id)
    if (at < 0) return
    if (taken?.id !== id) taken = { id, spot: spots[at] }
    const within = (to: number) => Math.min(FARTHEST, Math.max(0, Math.round(to)))
    const to = { id, spot: { x: within(taken.spot.x + by.x / zoom), y: within(taken.spot.y + by.y / zoom) }, zoom }
    moving = to
    if (how === 'drag') return
    taken = undefined
    putting(to)
    say(`${nameOf(panes[at])} is at ${to.spot.x}, ${to.spot.y}.`)
    if (how === 'key') void tick().then(() => document.getElementById(`pane-${id}`)?.scrollIntoView({ block: 'nearest', inline: 'nearest' }))
  }

  /** Has the canvas follow the pointer that took hold of it where no pane is. */
  let panning = $state.raw<{ x: number; y: number }>()
  function pan(event: PointerEvent & { currentTarget: HTMLElement }) {
    const { currentTarget: main, target, button, clientX, clientY, offsetX, offsetY } = event
    const bare = target instanceof Element && (target === main ? offsetX < main.clientWidth && offsetY < main.clientHeight : target.classList.contains('panes'))
    if (!free || focus || button > 1 || !bare) return
    event.preventDefault()
    main.focus({ preventScroll: true })
    main.setPointerCapture(event.pointerId)
    panning = { x: main.scrollLeft + clientX, y: main.scrollTop + clientY }
  }

  // Panes that were saved under a name.
  let sets = $state.raw<Saved[]>([])
  let lastSet = $state('')
  async function useSet(name: string) {
    menu = undefined
    problem = ''
    const set = sets.find((one) => one.name === name)
    focus = undefined
    try {
      panes = (await Panes.UseSet(name)) ?? []
      if (set) layout = set.free ? 'free' : set.row ? 'row' : ''
      chosen = undefined
      lastSet = name
      say(`The panes are those of ${name}.`)
    } catch (error) {
      problem = reason(error)
      panes = (await Panes.Panes().catch(() => undefined)) ?? panes // Some may be another by now.
    }
    if (!panes.some(({ id }) => id === used)) used = undefined
  }

  /** Saves a set to a file, for someone else. */
  async function passSet(name: string) {
    if (await Panes.PassSet(name)) say(`Saved ${name} to a file.`)
  }
  async function takeSets() {
    const { sets: all, added } = await Panes.TakeSets()
    if (!added?.length) return // No file was chosen.
    sets = all ?? []
    say(`Added ${added.length === 1 ? added[0] : `${added.length} sets`}.`)
  }

  // A folder whose changes load the pages again.
  let watched = $state.raw<Watched>()
  let saves = $state(0) // How often something in it was saved. A rule may be another since.
  const folder = $derived(watched?.folder.split(/[\\/]/).findLast(Boolean) ?? '')
  $effect(() =>
    Events.On('watched', ({ data }) => {
      watched = data
      saves++
      if (data.problem) problem = reason(data.problem)
      else say(`${(data.changed ?? []).join(', ')}${data.more > 0 ? ` and ${data.more} more` : ''} changed, so the ${data.styles ? 'styles' : 'pages'} loaded again.`)
    }),
  )
  async function watch() {
    if (watched?.folder) {
      await Panes.Unwatch()
      watched = undefined
      return
    }
    watched = await Panes.Watch()
    if (watched.folder) say(`The pages load again when something in ${folder} changes.`)
  }

  /** What the menu over the dock shows, if it is open. */
  let menu = $state<MenuPart>()
  function show(part: MenuPart) {
    menu = menu ? undefined : part
    looking = false
    if (menu === 'add') void look()
  }

  // A tool that is opened brings the rest back.
  $effect(() => {
    void [bench, menu]
    untrack(() => (bare = false))
  })

  // Whether the window stays above those of other apps.
  let above = $state(false)
  async function rise() {
    await Window.SetAlwaysOnTop(!above)
    above = !above
    say(above ? 'The window stays on top.' : 'Other windows can cover this one.')
  }

  // While another window is used, the panes take less of the computer.
  const present = () => void Panes.InFront(document.hasFocus() && !document.hidden).catch(() => {})
  $effect(present)

  // What is done in one pane is done in all of them, but for those that are on their own.
  let together = $state(true)
  const alone = new SvelteSet<number>()
  let notes = $state<Record<number, Note>>({})

  $effect(() => Events.On('followed', ({ data }) => void (notes[data.pane] = data)))

  // What the pane that is used would open outside its page. Only one does at a time.
  let ask = $state.raw<Ask>()
  let tip = $state.raw<Tip>()
  $effect(() => Events.On('asked', ({ data }) => void (ask = data)))
  $effect(() => Events.On('tipped', ({ data }) => void (tip = data)))

  let question = $state.raw<Question>()
  $effect(() =>
    Events.On('questioned', ({ data }) => {
      question = data.kind ? data : undefined
      if (question?.files) unsay(filled)
    }),
  )

  let agent = $state.raw<State>()
  /** What the panel shows, if it is open. */
  let bench = $state<Bench | Building | 'pane'>()
  const flip = (which: typeof bench) => (bench = bench === which ? undefined : which)
  // Debug opens the one that was open last.
  const DEBUG = ['Console', 'Network', 'Speed', 'Stored', 'Source', 'DevTools'] as const
  let debug = $state<(typeof DEBUG)[number]>('Console')
  let sharing = $state<Part>('link')
  const debugs = $derived(DEBUG.some((name) => name === bench))
  const tabs: Tabs = {
    tool: 'Debug',
    label: 'Debug shows',
    names: [...DEBUG],
    turn: (to) => {
      bench = debug = DEBUG.find((name) => name === to) ?? 'Console'
      if (bench === 'DevTools') tooled = usual?.id
    },
  }
  $effect(() => {
    const stop = Events.On('agent', ({ data }) => void (agent = data))
    void AgentService.State().then((state) => (agent ??= state))
    return stop
  })

  // The inspector. While it aims, the panes show what the pointer is on, and a press picks that.
  let building = $state<Building>('Element')
  const inspects = $derived(BUILD.some((name) => name === bench))
  let aiming = $state(false)
  let pointed = $state.raw<{ pane: number; element: Element }>()
  let picked = $state.raw<Element>()
  // The rules that were changed. A page that has loaded may not have them all.
  let changes = $state.raw<Changed[]>([])
  $effect(() => Events.On('changed', () => void recall()))
  async function recall() {
    changes = (await Panes.Changes()) ?? []
  }
  $effect(() =>
    Events.On('shaped', ({ data }) => {
      if (!picked) return
      const shapes = picked.shapes ?? []
      const others = shapes.filter(({ pane }) => pane !== data.pane)
      const order = panes.map(({ id }) => id)
      picked = { ...picked, shapes: [...others, data].sort((a, b) => order.indexOf(a.pane) - order.indexOf(b.pane)) }
    }),
  )

  // What is picked can be held as if it were hovered or focused. It is let go of when that changes.
  let posed = $state.raw<string[]>([])
  async function pose(as: string) {
    const before = posed
    posed = posed.includes(as) ? posed.filter((one) => one !== as) : [...posed, as]
    try {
      await Panes.HoldAs(posed)
    } catch (error) {
      posed = before
      throw error
    }
  }

  function build(part: Building) {
    bench = building = part
  }
  function inspect() {
    build(building)
    aim(!picked)
  }
  // Another tool may be about what is picked, which stays until the panel is closed.
  const opens = $derived(bench !== undefined)
  $effect(() => {
    if (!opens) return
    return () => {
      picked = undefined
      posed = []
      void Panes.Unpick()
    }
  })
  // Pictures picks what it is to be of, as Build does. No other tool does, and a sample can be dropped with any.
  $effect(() => {
    if (!inspects && bench !== 'share') untrack(() => dropping || aim(false))
  })
  function aim(on: boolean) {
    aiming = on
    dropping = false
    taking = undefined
    pointed = undefined
  }

  // Whether the next press says where a sample file is dropped, and picks nothing.
  let dropping = $state(false)
  function drop() {
    aim(true)
    dropping = true
  }

  // Which of the two colours the next press in a pane takes, if it takes one.
  let taking = $state<number>()
  function take(which: number | undefined) {
    build('Colours')
    aim(which !== undefined)
    taking = which
  }

  // What a form can be filled in with, to try it.
  const FILLS = {
    right: { name: 'Fill the form in with test data', words: 'forms autofill dummy fake sample name email address' },
    awkward: { name: 'Fill the form in with long and awkward text', words: 'forms autofill test data unicode accents overflow' },
    wrong: { name: 'Fill the form in with mistakes', words: 'forms autofill test data wrong invalid errors validation' },
    empty: { name: 'Empty the form', words: 'forms clear fields' },
  }
  async function fill(id: number, kind: string) {
    const { fields, files, panes: many, refused } = await Panes.Fill(id, kind)
    const count = (what: number, one: string) => `${what} ${one}${what === 1 ? '' : 's'}`
    const names = refused ?? []
    filled = [
      `${kind === 'empty' ? 'Emptied' : 'Filled in'} ${count(fields, 'field')} in ${count(many, 'pane')}${kind === 'wrong' ? ', with mistakes' : ''}.`,
      names.length > 0 && `Not accepted: ${names.slice(0, 3).join(', ')}${names.length > 3 ? ` and ${names.length - 3} more` : ''}.`,
      files > 0 && kind !== 'empty' && `Press ${files === 1 ? 'the file field' : 'a file field'} to give it a sample.`,
    ]
      .filter(Boolean)
      .join(' ')
    say(filled)
  }
  // It is of one form, and says what to press there.
  let filled = $state('')
  $effect(() => {
    void place?.address
    untrack(() => unsay(filled))
  })

  const usual = $derived(shown.find(({ id }) => id === used) ?? shown[0])
  /** Opens the settings of a pane, or closes them. They go along to whichever pane is used. */
  function settings(id: number) {
    bench = bench === 'pane' && usual?.id === id ? undefined : 'pane'
    used = id
  }

  // The browser's own tools stay with their pane while others are used.
  let tooled = $state<number>()
  $effect(() =>
    Events.On('walked', ({ data }) => {
      if (data.done) walk.end = data
      else walk.walked = [...walk.walked, data]
    }),
  )
  $effect(() => Events.On('untooled', () => void (bench = bench === 'DevTools' ? undefined : bench)))
  let picks = $state(0)

  function took(element: Element) {
    picked = element
    posed = []
    picks++
    if (element.name && (bench === 'Colours' || bench === 'Changes')) build('Element') // They say nothing of it.
    if (!element.name) aim(true) // There is nothing to be had of it, so another can be tried.
  }
  /** Picks what a note is about. */
  async function showNoted(note: number) {
    if (!usual) return
    aim(false)
    took(await Panes.PickNoted(usual.id, note))
  }
  /** Picks an element that a page put in its console. */
  async function pickLogged(held: number) {
    const element = await Panes.PointLogged(held, true)
    if (!element.name) throw new Error(element.shapes?.some(({ problem }) => problem === 'frame') ? 'it is in a frame, and only what is in the page itself can be picked here' : 'it is no longer in the page')
    aim(false)
    took(element)
  }
  function visit(to: string) {
    address = to
    void open()
  }

  type Aimed = { pane: number; pick: boolean; layer?: number; x?: number; y?: number } | undefined
  let latest: Aimed
  const pointing = newestOnly(async (at: Aimed) => {
    if (!at) return
    const element = at.layer ? await Panes.PointLayer(at.pane, at.layer, at.pick) : await Panes.Point(at.pane, at.x ?? 0, at.y ?? 0, at.pick)
    if (at.pick) {
      if (at.layer && !element.name) return // It has just gone, and the tree is told so.
      took(element)
    } else if ((aiming || at.layer) && latest === at) pointed = { pane: at.pane, element }
  })
  function point(pane: number, at: { x: number; y: number; pick: boolean } | { layer: number; pick: boolean } | undefined) {
    if (taking !== undefined) {
      if (!at?.pick || !('x' in at)) return // Nothing is outlined, because it would be in the way.
      const which = taking
      aim(false)
      return attempt(Panes.ColourAt(pane, at.x, at.y).then((colour) => void (colours.texts[which] = colour)))
    }
    if (latest?.pick && !at?.pick && !aiming && !(at && 'layer' in at)) return // The press was the last of it.
    latest = at && { pane, ...at }
    if (!at) pointed = undefined
    const drops = dropping && at?.pick
    if (at?.pick) aim(false)
    if (drops && 'x' in at) {
      latest = undefined
      return attempt(Panes.Drop(pane, at.x, at.y))
    }
    pointing(latest)
  }

  const CHECKS = ['Found', 'View', 'Outline', 'Site', 'Depth', 'Flashing'] as const
  let checking = $state<(typeof CHECKS)[number]>('Found')
  const checks = $derived(CHECKS.some((name) => name === bench))
  const checkTabs: Tabs = {
    tool: 'Check',
    label: 'Check shows',
    names: [...CHECKS],
    turn: (to) => (bench = checking = CHECKS.find((name) => name === to) ?? 'Found'),
  }
  /** The tool whose panel is open, as the rail has it. */
  const tooling = $derived(!bench ? '' : inspects ? 'Build' : debugs ? 'Debug' : checks ? 'Check' : bench === 'compare' ? 'Compare' : bench === 'share' ? 'Share' : bench === 'pane' ? 'Pane' : 'Agent')
  const turnOver = (which: (typeof CHECKS)[number]) => (bench === which ? (bench = undefined) : checkTabs.turn(which))
  /** Shows an element that a check or the speed is about in every pane. */
  function showIn(id: number, layer: number) {
    pick(id)
    point(id, { layer, pick: true })
  }
  let check = $state<Check>()
  /** Has Check do something with what it found, opened first if it isn't. */
  async function withCheck(does: 'copyAll' | 'save') {
    checkTabs.turn('Found')
    await tick()
    await check?.[does]()
  }
  // How the pages are seen, which stays when the bench is closed.
  let sight = $state('')
  // Those that are drawn over the panes can be weaker or stronger, each on its own.
  let strengths = $state<Record<string, number>>({})
  const strength = $derived(strengths[sight] ?? 50)
  const STEP = 10
  const strengthen = (to: number) => (strengths[sight] = Math.min(100, Math.max(STEP, to)))
  const browserSees = (sight: string) => (SIGHTS[sight].drawn ? '' : sight)
  async function see(wanted: string) {
    const before = sight
    sight = wanted
    try {
      await Panes.See(browserSees(wanted))
      say(wanted ? `The pages are seen ${SIGHTS[wanted].name.toLowerCase()}. ${SIGHTS[wanted].about}.` : 'The pages are seen as they are.')
    } catch (error) {
      sight = before
      throw error
    }
  }

  // What is drawn over the pages, and stays too.
  let drawn = $state.raw<string[]>([])
  let marks = $state.raw<Record<number, Marks>>({})
  $effect(() => Events.On('marked', ({ data }) => void (drawn.length > 0 && (marks = { ...marks, [data.pane]: data }))))
  function draw(kind?: string) {
    drawn = kind ? (drawn.includes(kind) ? drawn.filter((one) => one !== kind) : [...drawn, kind]) : []
    if (drawn.length === 0) marks = {}
    attempt(Panes.Mark(drawn))
  }

  // What the pages are tried with, which they weren't made for. The window says so until it ends.
  let strained = $state.raw<string[]>([])
  async function strain(kind?: string) {
    const before = strained
    strained = kind ? (strained.includes(kind) ? strained.filter((one) => one !== kind) : [...strained, kind]) : []
    try {
      await Panes.Strain(strained)
      const one = STRAINS.find((one) => one.kind === kind)
      if (one && strained.includes(one.kind)) say(`${one.name}. ${one.about}.`)
      else if (strained.length === 0) say('The pages are as they were.')
    } catch (error) {
      strained = before
      throw error
    }
  }

  // Whether text needs the stricter contrast, which stays for the next time.
  const STRICT = 'strict'
  let strict = $state(localStorage.getItem(STRICT) === 'on')
  async function strictly(on: boolean) {
    await Panes.Strictly(on)
    strict = on
    localStorage.setItem(STRICT, on ? 'on' : 'off')
  }
  // What the window lays over the panes to compare them with. It stays when the bench is closed.
  let laid = $state.raw<Record<number, Laid>>({})
  /** Whether Compare shows the page beside how it was, and not under a design. */
  let earlier = $state(false)
  let scrolled = $state.raw<Record<number, Scrolled>>({})
  const lays = $derived(panes.some(({ id }) => laid[id]))
  function lay(id: number, what: Laid | undefined) {
    const next = { ...laid }
    if (what && !isNothing(what)) next[id] = what
    else delete next[id]
    laid = next
  }
  /** Everything that changes how the pages look, and what ends each. */
  const over = $derived([
    ...MARKS.filter(({ kind }) => drawn.includes(kind)).map(({ kind, name }) => ({ name, stop: () => draw(kind) })),
    ...STRAINS.filter(({ kind }) => strained.includes(kind)).map(({ kind, name }) => ({ name, stop: () => attempt(strain(kind)) })),
    ...(sight ? [{ name: SIGHTS[sight].name, stop: () => attempt(see('')) }] : []),
    ...(lays ? [{ name: 'What Compare lays over', stop: () => void (laid = {}) }] : []),
  ])
  function asTheyAre() {
    if (drawn.length > 0) draw()
    if (strained.length > 0) attempt(strain())
    if (sight) attempt(see(''))
    laid = {}
  }
  $effect(() => Events.On('scrolled', ({ data }) => void (scrolled = { ...scrolled, [data.pane]: data })))
  $effect(() => {
    if (!lays || browser !== 'ready') return
    void Panes.FollowScrolling(true)
    return () => void Panes.FollowScrolling(false)
  })

  // What the pages say in the console. Only how many errors there are is told, and the rest is asked
  // for while it shows.
  let errors = $state.raw<Errors>({ lines: 0, panes: {} })
  const wrongIn = (pane: number) => errors.panes?.[`${pane}`] ?? 0
  let heard = $state<number>()
  let lines = $state.raw<Line[]>([])
  const listen = newestOnly(async () => void (lines = (await Panes.Console()) ?? []))
  $effect(() =>
    Events.On('logged', ({ data }) => {
      errors = data
      if (bench === 'Console') listen(undefined)
    }),
  )
  $effect(() => {
    if (bench === 'Console') listen(undefined)
  })

  function hear(pane: number) {
    heard = pane
    tabs.turn('Console')
  }

  function attempt(work: Promise<unknown>) {
    problem = ''
    work.catch((error: unknown) => (problem = reason(error)))
  }

  /** What the picked element is called, if it shows in a pane. */
  const pickedIn = (id?: number) => (picked?.shapes?.some((shape) => shape.pane === id && !shape.problem) ? picked.name : undefined)
  const shoot = (id: number, element: boolean) => Panes.Shoot(id, element, density())
  async function copyShot(id: number, element: boolean) {
    await copyPicture(shoot(id, element).then(({ number }) => takeShot(number)))
    say('Copied the picture.')
  }
  let marking = $state.raw<{ pane: number; shot: Shot }>()
  async function markShot(id: number, element: boolean) {
    marking = { pane: id, shot: await shoot(id, element) }
  }

  // What is being recorded, or was and isn't saved yet.
  let recording = $state<{ seconds: number; over: boolean }>()
  /** Whether it's being ended, or the user is being asked where it goes. */
  let keeping = $state(false)
  async function record(id = 0) {
    if (recording) return
    await Panes.Record(id)
    recording = { seconds: 0, over: false }
    said = ''
  }
  async function endRecording() {
    if (!recording || recording.over) return
    recording.over = keeping = true
    try {
      await Panes.StopRecording()
    } catch (error) {
      recording = undefined
      keeping = false
      throw error
    }
    await saveRecording()
  }
  async function saveRecording() {
    keeping = true
    try {
      if (!(await Panes.SaveRecording())) return
      recording = undefined
      say('Saved the recording.')
    } finally {
      keeping = false
    }
  }
  async function dropRecording() {
    await Panes.DropRecording()
    recording = undefined
  }
  $effect(() => Events.On('ended', () => attempt(endRecording())))
  const films = $derived(recording?.over === false)
  const clockOf = (seconds: number) => `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`
  $effect(() => {
    if (!films) return
    const from = Date.now()
    const clock = setInterval(() => recording && (recording.seconds = Math.floor((Date.now() - from) / 1000)), 200)
    return () => clearInterval(clock)
  })

  /** Saves a picture of a pane's whole page, or of every pane's if none is given. */
  let picturing = $state(false)
  async function picture(id = 0) {
    if (picturing) return
    picturing = true
    said = 'Taking the picture'
    try {
      const { files, cut, left } = await Panes.SavePages(id)
      const parts = [files === 1 ? 'Saved the picture' : `Saved ${files} pictures`]
      if (cut) parts.push('A page was too large to have all of it')
      if (left > 0) parts.push(`${left === 1 ? '1 pane has' : `${left} panes have`} no page to picture`)
      said = files > 0 ? parts.join('. ') : ''
    } catch (error) {
      said = ''
      throw error
    } finally {
      picturing = false
    }
  }

  $effect(() => {
    if (panes.length > 0) void Panes.Together(panes.map(({ id }) => id).filter((id) => together && !alone.has(id)))
  })

  /** What the list says of a pane. */
  function standing({ id, width }: Pane) {
    if (focus && focus !== id) return 'asleep'
    if (places[id]?.crashed) return 'crashed'
    if (wide[id]) return 'too wide'
    return alone.has(id) ? 'on its own' : String(width)
  }
  const crashed = $derived(panes.filter(({ id }) => places[id]?.crashed))
  const sideways = $derived(shown.filter(({ id }) => wide[id] && !places[id]?.crashed))

  const shows: Record<number, ((picture: Picture) => void) | undefined> = {}

  function pictures(pane: number, show: (picture: Picture) => void) {
    shows[pane] = show
    return () => {
      shows[pane] = undefined
    }
  }

  // It starts once the panes are there to draw on, because a picture is only handed over once.
  function follow() {
    const stop = new AbortController()
    void followPictures((picture) => shows[picture.pane]?.(picture), stop.signal)
    return () => stop.abort()
  }

  // Go's errors are written to be read. They start in lower case, as Go's do.
  // Every key goes to the page being typed in, Tab included, but for a few that a browser keeps for
  // itself. F6 is the way out, as it is between the parts of a browser's own window.
  const mac = onMac()
  function escape(event: KeyboardEvent) {
    if (event.key !== 'Escape' || !aiming || finding) return
    event.preventDefault()
    event.stopPropagation() // The page being typed in doesn't get this one.
    aim(false)
  }
  function keys(event: KeyboardEvent) {
    const does = shortcut(event, mac, event.target instanceof Element && event.target.closest('[data-page]') !== null)
    if (!does || does === 'system') return
    event.preventDefault()
    if (optioning || marking) return
    if (does === 'find') return void (finding = true)
    if (finding) return // What is behind it waits.
    if (does === 'options') return void (optioning = options !== undefined)
    if (does === 'restore') return browser === 'ready' && !event.repeat ? void bringBack() : undefined
    if (does === 'tab') return event.repeat ? undefined : newTab()
    if (does === 'next' || does === 'previous') return nextTab(does === 'next' ? 1 : -1)
    if (does === 'larger' || does === 'smaller') return sized(does === 'larger')
    if (does === 'usual') return usualSize()
    if (does === 'tools') return event.repeat ? undefined : void (bare = !bare)
    if (does === 'address') return void toAddress()
    if (does === 'inspect') return browser === 'ready' ? (inspects || (bench === 'share' && sharing === 'pictures') ? aim(!aiming) : inspect()) : undefined
    if (does !== 'parts') return event.repeat ? undefined : void go(does)
    const stops = [...document.querySelectorAll<HTMLElement>('[data-stop]')].filter((stop) => stop.checkVisibility())
    const at = stops.indexOf(document.activeElement as HTMLElement)
    stops.at((at + (event.shiftKey ? -1 : 1)) % stops.length)?.focus()
  }

  async function toAddress() {
    bare = false
    await tick()
    field?.select()
  }
  const sessions = $derived([...new Set(panes.map(({ session }) => session ?? ''))].filter(Boolean).sort())

  /** What the settings of every pane become at once. */
  function everyPane(part: Partial<Pane>) {
    for (const { id } of panes) void change(id, part)
  }

  // What was chosen for the app itself.
  let options = $state.raw<Options>()
  let optioning = $state(false)
  let looking = $state(false)
  $effect(() => void (mine.devices = options?.devices ?? []))
  /** Finds out what was chosen. The name of a set that the app starts with goes along with it. */
  async function choices() {
    options = await Panes.Options()
  }

  // Everything that can be done to the window, by name.
  let finding = $state(false)
  const command = mac ? '⌘' : 'Ctrl '
  const tools = $derived.by((): Tool[] => {
    if (!finding) return []
    const all: Tool[] = [{ name: 'Go to an address', at: `${command}L`, words: 'open site url', go: () => void toAddress() }]
    if (browser === 'ready') all.push({ name: 'Open a folder', at: 'without a server', words: 'site files html local disk path static', go: () => void openFolder() })
    if (place?.address) {
      all.push({ name: 'Reload', at: `${command}R`, words: 'refresh', go: () => void go('reload') })
      all.push({ name: 'Reload without the cache', at: mac ? '⇧⌘R' : 'Ctrl Shift R', words: 'refresh fresh hard empty', go: () => void go('fresh') })
    }
    if (place?.address) all.push({ name: 'Open in your everyday browser', words: 'outside external default chrome firefox safari', go: outside })
    if (place?.address) all.push({ name: 'New tab', at: `${command}T`, words: 'page open another several', go: newTab })
    if (opened.all.length > 1) {
      opened.all.forEach((one, at) => at !== opened.at && all.push({ name: `Turn to ${called(one, opened.all)}`, words: 'tab page switch', go: () => void turnTo({ all: opened.all, at }) }))
      all.push({ name: 'Close this tab', words: 'page', go: () => closeTab(opened.at) })
    }
    if (place?.back) all.push({ name: 'Back', words: 'previous', go: () => void go('back') })
    if (place?.forward) all.push({ name: 'Forward', words: 'next', go: () => void go('forward') })
    if (browser === 'ready') {
      if (focus) all.push({ name: 'Show all panes', words: 'canvas unfocus leave', go: () => (focus = undefined) })
      for (const pane of panes) if (pane.id !== focus) all.push({ name: `Focus on ${nameOf(pane)}`, at: String(pane.width), words: 'only single fill', go: () => focusOn(pane.id) })
      for (const pane of shown) all.push({ name: `Settings of ${nameOf(pane)}`, at: String(pane.width), words: 'size density touch dark language zone network sign-in emulate device', go: () => ((bench = 'pane'), (used = pane.id)) })
      for (const { width } of turns) all.push({ name: `Add a pane from ${width}`, at: 'where the site changes', words: 'breakpoint new', go: () => void add(ownSize(width, 900)) })
      for (const { group, all: devices } of DEVICES)
        for (const { name, pane } of devices) all.push({ name: `Add ${name}`, at: `${pane.width} × ${pane.height}`, words: `${group} new pane device`, go: () => void add(pane) })
      for (const { name, words, pane } of NAMED) all.push({ name: `Add ${name}`, at: `${pane.width} × ${pane.height}`, words: `${words} new pane device`, go: () => void add(pane) })
      for (const { name, panes: those } of sets) all.push({ name: `Use the set ${name}`, at: (those ?? []).map(({ width }) => width).join(', '), words: 'saved workspace panes', go: () => void useSet(name) })
      all.push({ name: folder ? `Stop watching ${folder}` : 'Watch a folder', at: folder ? '' : 'reload when files change', words: 'live hot reload refresh files save', go: () => attempt(watch()) })
      for (const { name } of sets) all.push({ name: `Save the set ${name} to a file`, words: 'export share pass send colleague json', go: () => attempt(passSet(name)) })
      all.push({ name: 'Open a file of sets', words: 'import load take json panes', go: () => attempt(takeSets()) })
      if (!focus) all.push({ name: 'Save or change sets of panes', words: 'workspace name rename remove keep', go: () => (menu = 'sets') })
      if (panes.length > 0) {
        all.push({ name: 'Every pane dark', words: 'night theme colour color scheme', go: () => everyPane({ scheme: 'dark' }) })
        all.push({ name: 'Every pane light', words: 'day theme colour color scheme', go: () => everyPane({ scheme: 'light' }) })
        all.push({ name: 'Every pane as the system is', words: 'dark light theme colour color scheme', go: () => everyPane({ scheme: '' }) })
        all.push({ name: 'Less motion in every pane', words: 'reduced animation', go: () => everyPane({ motion: 'reduce' }) })
        all.push({ name: 'Motion as the system has it in every pane', words: 'reduced animation', go: () => everyPane({ motion: '' }) })
        all.push({ name: 'More contrast in every pane', words: 'high prefers accessibility', go: () => everyPane({ contrast: 'more' }) })
        all.push({ name: 'Less contrast in every pane', words: 'low prefers accessibility', go: () => everyPane({ contrast: 'less' }) })
        all.push({ name: 'Contrast as the system has it in every pane', words: 'prefers accessibility', go: () => everyPane({ contrast: '' }) })
        for (const [network, name] of Object.entries({ '': "this computer's network", ...NETWORKS })) all.push({ name: `Every pane ${network === 'none' ? 'without a network' : `on ${name}`}`, words: 'slow throttle offline connection speed mobile', go: () => everyPane({ network }) })
        for (const slowed of [0, 4]) all.push({ name: slowed ? `Every pane ${slowed} times slower` : "Every pane at this computer's speed", words: 'slow cpu processor throttle', go: () => everyPane({ slowed }) })
        // Each is turned on until every pane has it.
        const wish = (key: 'forced' | 'opaque' | 'saving' | 'print' | 'rtl' | 'keys', on: string, off: string, words: string) => {
          const had = panes.every((pane) => pane[key])
          all.push({ name: `${had ? off : on} in every pane`, words, go: () => everyPane({ [key]: !had }) })
        }
        wish('forced', 'As with a contrast theme', "The page's own colours", 'forced colors high contrast windows accessibility')
        wish('opaque', 'Nothing seen through', 'Things seen through again', 'transparency reduced glass blur')
        wish('saving', 'Less data', 'As much data as usual', 'save saver reduced slow')
        wish('rtl', 'Lay the page out from right to left', 'Lay the page out its own way', 'rtl direction arabic hebrew bidi mirror')
        wish('keys', 'A keyboard comes up for fields', 'No keyboard comes up', 'phone virtual screen touch typing soft')
        wish('print', 'Lay the page out for print', 'Lay the page out for a screen', 'paper media printer pdf')
      }
      if (!focus) {
        if (layout) all.push({ name: 'Wrap the panes', words: 'layout', go: () => (layout = '') })
        if (!row) all.push({ name: 'Panes in a row', words: 'layout', go: () => (layout = 'row') })
        all.push(free ? { name: 'Tidy the panes up', words: 'layout arrange reset align', go: tidy } : { name: 'Put the panes anywhere', words: 'layout free canvas move drag arrange', go: loosen })
        if (chosen) all.push({ name: 'Fit every pane in sight', words: 'zoom', go: () => (chosen = undefined) })
        all.push({ name: 'Zoom to full size', at: '100%', go: () => (chosen = 1) })
      }
      if (used && panes.length > 1) all.push({ name: 'Keep only the picked pane', words: 'remove close others', go: keepOne })
      const last = gone.at(-1)
      if (last) all.push({ name: last.length === 1 ? `Bring back ${nameOf(last[0].pane)}` : `Bring back ${last.length} panes`, at: mac ? '⇧⌘T' : 'Ctrl Shift T', words: 'undo removed closed pane restore reopen', go: () => void bringBack() })
      for (const pane of panes) all.push({ name: `Remove ${nameOf(pane)}`, at: String(pane.width), words: 'close delete', go: () => void remove(pane.id) })
    }
    all.push({ name: together ? 'Stop moving together' : 'Move together', words: 'sync scroll', go: () => (together = !together) })
    if (tooling && !cramped()) {
      const right = atRight(tooling)
      all.push({ name: `Pin ${bench === 'pane' ? 'the settings' : tooling} to the ${right ? 'bottom' : 'right'}`, words: 'dock panel tray side layout', go: () => pin(tooling, right ? 'bottom' : 'right') })
    }
    all.push({ name: 'List the panes', words: 'show open now awake asleep', go: () => (menu = 'panes') })
    if (browser === 'ready') all.push({ name: 'Pick an element', at: mac ? '⇧⌘C' : 'Ctrl Shift C', words: 'inspect inspector build css styles', go: () => (inspects ? aim(true) : inspect()) })
    if (browser === 'ready') all.push({ name: 'Pick a colour', words: 'color eyedropper hex rgb hsl oklch contrast build', go: () => take(0) })
    if (inspects && picked?.name) for (const [as, name] of Object.entries(POSES)) all.push({ name: `${posed.includes(as) ? 'Stop holding' : 'Hold'} it as ${name.toLowerCase()}`, at: picked.name, words: 'hover focus active visited state pseudo force element', go: () => attempt(pose(as)) })
    if (place?.address && usual) {
      const { id } = usual
      for (const [kind, { name, words }] of Object.entries(FILLS)) all.push({ name, words, go: () => attempt(fill(id, kind)) })
    }
    if (place?.address) all.push({ name: 'Drop a sample file on the page', words: 'upload drag attach form test picture pdf', go: drop })
    const WORDS = { Console: 'debug errors log script javascript', Network: 'debug requests fetch files size', Speed: 'debug performance vitals fcp lcp cls inp load largest jumps', Stored: 'debug cookies local session storage indexeddb clear', Source: 'debug html markup view sent server difference diff' }
    for (const name of DEBUG) if (name !== 'DevTools') all.push({ name: `${bench === name ? 'Hide' : 'Show'} ${name === 'Stored' ? 'what is stored' : name === 'Source' ? 'the source of the page' : name.toLowerCase()}`, words: WORDS[name], go: () => (bench === name ? (bench = undefined) : tabs.turn(name)) })
    if (usual) {
      const { id, width } = usual
      if (wrongIn(id) > 0) all.push({ name: "Show this pane's errors", at: String(width), words: 'debug console log javascript wrong', go: () => hear(id) })
    }
    if (place?.address && usual) {
      const { id } = usual
      all.push({ name: 'Clear the caches, and keep the cookies', words: 'debug stored cache storage empty refresh', go: () => attempt(Panes.ClearCaches(id).then(() => say('The caches are empty. The cookies are still there.'))) })
    }
    all.push({ name: `${bench === 'Found' ? 'Hide' : 'Show'} what needs a look`, words: 'check accessibility a11y contrast tap targets headings outline alt labels aria wcag overflow audit', go: () => turnOver('Found') })
    all.push({ name: `${bench === 'View' ? 'Hide' : 'Show'} how the pages can be seen`, words: 'check view sight draw strain marks accessibility colour blind', go: () => turnOver('View') })
    all.push({ name: `${bench === 'Outline' ? 'Hide' : 'Show'} the outline of the page`, words: 'check headings h1 links follow broken', go: () => turnOver('Outline') })
    if (browser === 'ready') all.push({ name: bench === 'Depth' ? 'Put the page together again' : 'Pull the page apart', words: 'depth layers 3d stacking context z-index over behind exploded', go: () => turnOver('Depth') })
    if (browser === 'ready') all.push({ name: `${bench === 'Site' ? 'Hide' : 'Look at'} many pages of the site`, words: 'check crawl whole site sitemap audit links all pages', go: () => turnOver('Site') })
    if (walk.going) all.push({ name: 'Stop looking at the site', words: 'crawl many pages', go: () => attempt(Panes.StopWalk()) })
    if (browser === 'ready') all.push({ name: `${bench === 'Flashing' ? 'Hide' : 'Show'} what flashes`, words: 'flashing blink strobe seizure epilepsy photosensitive wcag 2.3.1 animation video', go: () => turnOver('Flashing') })
    if (place?.address) {
      all.push({ name: 'Copy what needs a look', at: 'as Markdown', words: 'check findings faults issue export clipboard', go: () => attempt(withCheck('copyAll')) })
      all.push({ name: 'Save a report of what needs a look', at: 'as Markdown', words: 'check findings faults export file audit', go: () => attempt(withCheck('save')) })
    }
    if (browser === 'ready') {
      for (const { kind, name, about, words } of STRAINS) all.push({ name: `${strained.includes(kind) ? 'Stop trying' : 'Try the pages with'} ${name.toLowerCase()}`, words: `${words} ${about} strain stress test layout`, go: () => attempt(strain(kind)) })
      if (strained.length > 0) all.push({ name: 'Put it all back', at: 'the strains', words: 'layout as they were undo stop trying', go: () => attempt(strain()) })
      all.push({ name: strict ? 'Check text for the usual contrast' : 'Check text for the stricter contrast', at: strict ? '4.5:1' : '7:1', words: 'wcag aaa aa accessibility faint colour color', go: () => attempt(strictly(!strict)) })
      for (const { kind, name, about } of MARKS) all.push({ name: `${drawn.includes(kind) ? 'Stop drawing' : 'Draw'} ${name.toLowerCase()} on the pages`, words: `${about} outline debug layout overlay focus contrast`, go: () => draw(kind) })
      for (const [key, { name, words }] of Object.entries(SIGHTS)) {
        if (key !== sight) all.push({ name: `See the pages ${name.toLowerCase()}`, words: `${words} colour color blind blindness vision sight simulate`, go: () => attempt(see(key)) })
      }
      if (SIGHTS[sight].drawn) {
        const { name } = SIGHTS[sight]
        if (strength < 100) all.push({ name: `${name}, but stronger`, at: `${strength}%`, words: 'sight vision more worse', go: () => strengthen(strength + 2 * STEP) })
        if (strength > STEP) all.push({ name: `${name}, but weaker`, at: `${strength}%`, words: 'sight vision less better', go: () => strengthen(strength - 2 * STEP) })
      }
    }
    all.push({ name: `${bench === 'compare' && !earlier ? 'Hide' : 'Show'} what lies over the panes`, words: 'compare design overlay mockup picture pixel perfect difference guides rulers', go: () => (bench === 'compare' && !earlier ? (bench = undefined) : ([bench, earlier] = ['compare', false])) })
    all.push({ name: 'Compare the page with how it was', words: 'before after visual regression difference snapshot baseline screenshot slider', go: () => ((bench = 'compare'), (earlier = true)) })
    if (panes.length > 0) {
      const has = shown.every(({ id }) => laid[id]?.grid)
      const grid = () => {
        for (const { id, width } of shown) lay(id, { ...(laid[id] ?? nothing()), grid: has ? undefined : usualGrid(width) })
        if (!has) [bench, earlier] = ['compare', false]
      }
      all.push({ name: `${has ? 'Hide' : 'Show'} a grid of columns over the panes`, words: 'compare design overlay layout twelve gutter', go: grid })
    }
    all.push({ name: `${bench === 'share' ? 'Hide' : 'Show'} how a link looks`, words: 'share social preview card og open graph twitter title description tags seo robots', go: () => flip('share') })
    all.push({ name: 'Show structured data and the manifest', words: 'share json-ld microdata schema.org rich results search google install pwa icons webmanifest home screen splash installed app', go: () => ((bench = 'share'), (sharing = 'data')) })
    if (place?.address && usual) {
      const { id } = usual
      if (films) all.push({ name: 'Stop recording', words: 'film video screencast capture end', go: () => attempt(endRecording()) })
      else if (!recording) {
        all.push({ name: 'Record this pane', at: String(usual.width), words: 'film video screencast capture movie', go: () => attempt(record(id)) })
        if (shown.length > 1) all.push({ name: 'Record every pane', words: 'film video screencast capture movie all', go: () => attempt(record()) })
      }
      all.push({ name: 'Copy a picture of what is in sight', at: String(usual.width), words: 'screenshot capture clipboard png', go: () => attempt(copyShot(id, false)) })
      all.push({ name: 'Mark a picture of what is in sight', at: String(usual.width), words: 'screenshot capture annotate draw arrow box text blur', go: () => attempt(markShot(id, false)) })
      if (pickedIn(id)) {
        all.push({ name: 'Copy a picture of the picked element', at: pickedIn(id), words: 'screenshot capture clipboard png', go: () => attempt(copyShot(id, true)) })
        all.push({ name: 'Mark a picture of the picked element', at: pickedIn(id), words: 'screenshot capture annotate draw arrow box text blur', go: () => attempt(markShot(id, true)) })
      }
      all.push({ name: 'Save a picture of the whole page', at: String(usual.width), words: 'screenshot capture full png export', go: () => attempt(picture(id)) })
      if (shown.length > 1) all.push({ name: 'Save a picture of every whole page', words: 'screenshot capture full png export all panes', go: () => attempt(picture()) })
    }
    if (browser === 'ready') all.push({ name: `${bench === 'DevTools' ? 'Hide' : 'Show'} DevTools`, words: 'debug chrome edge browser elements sources breakpoint performance memory lighthouse', go: () => (bench === 'DevTools' ? (bench = undefined) : tabs.turn('DevTools')) })
    if (agent) {
      all.push({ name: bench === 'agent' ? 'Hide the agent' : 'Show the agent', words: 'claude mcp connect', go: () => flip('agent') })
      if (agent.on) all.push({ name: 'Stop the agent', words: 'claude mcp', go: () => attempt(AgentService.Stop()) })
    }
    if (options) all.push({ name: 'Headers for a site', words: 'request key token staging send', go: () => (optioning = true) })
    if (options) all.push({ name: 'Options', at: `${command},`, words: 'settings preferences start browser chrome edge devices sizes', go: () => (optioning = true) })
    all.push({ name: bare ? 'Show the tools' : 'Hide the tools', at: mac ? '⇧⌘H' : 'Ctrl Shift H', words: 'only panes present full clean chrome toolbar rail', go: () => (bare = !bare) })
    all.push({ name: above ? 'Let other windows cover this one' : 'Keep the window on top', words: 'always above pin float', go: () => attempt(rise()) })
    all.push({ name: isDark() ? 'Light window' : 'Dark window', words: 'theme night', go: flipTheme })
    if (size() < 200) all.push({ name: 'Larger text and buttons', at: `${command}+`, words: 'size zoom scale app window accessibility', go: () => sized(true) })
    if (size() > 80) all.push({ name: 'Smaller text and buttons', at: `${command}-`, words: 'size zoom scale app window', go: () => sized(false) })
    if (size() !== 100) all.push({ name: 'Text and buttons as they were made', at: `${command}0`, words: 'size zoom scale app window reset usual', go: usualSize })
    for (const { id, name } of LOOKS) if (id !== worn()) all.push({ name: `Look: ${name}`, words: 'theme colours font appearance', go: () => useLook(id) })
    return all
  })

  // What was opened last is offered while the address is being given.
  let recent = $state.raw(recallRecent())
  let listing = $state(false)
  let pointer = $state(-1)
  // What answers on this computer is looked for whenever the list opens, and at no other time.
  let running = $state.raw<Local[]>([])
  const offered = $derived.by((): Offer[] => {
    if (!listing) return []
    const typed = entry === 'typing'
    const wanted = typed ? address : ''
    const been = matching(recent, wanted).filter((one) => typed || one !== place?.address)
    const titles = new Map(running.map(({ address, title }) => [address, title]))
    return [
      ...been.map((one) => ({ address: one, title: titles.get(one) ?? '', here: false })),
      ...running.filter((one) => !been.includes(one.address) && one.address !== place?.address && answers(one, wanted)).map((one) => ({ ...one, here: true })),
    ]
  })
  function list(on: boolean) {
    if (on && !listing) Panes.Running().then((all) => (running = all ?? []), () => (running = []))
    listing = on
    pointer = -1
  }
  function keepRecent(all: string[]) {
    recent = all
    rememberRecent(all)
  }
  function choose(event: KeyboardEvent) {
    const step = { ArrowDown: 1, ArrowUp: -1 }[event.key]
    if (event.key === 'Escape' && offered.length > 0) list(false)
    else if (step && !listing) list(true)
    // Before the first is the field itself.
    else if (step && offered.length > 0) pointer = ((pointer + 1 + step + offered.length + 1) % (offered.length + 1)) - 1
    else if (event.key === 'Enter' && offered[pointer]) address = offered[pointer].address
    else return
    if (event.key !== 'Enter') event.preventDefault()
  }

  async function open(event?: SubmitEvent) {
    event?.preventDefault()
    const wanted = address
    // A folder can be typed as well, and it is watched once it is open.
    await arrive(() => Panes.Open(wanted), !/^\s*https?:/i.test(wanted) && /[\\/]/.test(wanted))
  }
  const openFolder = () => arrive(() => Panes.OpenFolder(), true)

  async function arrive(go: () => Promise<string>, folders: boolean) {
    list(false)
    problem = ''
    const before = address
    entry = 'asked'
    leaving = undefined
    try {
      const full = await go()
      if (!full) return void (entry = 'none') // No folder was chosen.
      if (address === before) address = full
      keepRecent(withNewest(recent, full))
      await locate()
    } catch (error) {
      problem = reason(error)
    } finally {
      if (folders) watched = await Panes.Watched()
    }
  }

  // What a command line or a link wants open. A site that isn't on this computer is asked about.
  let wish = $state.raw<Wish>()
  /** What comes from outside takes no tab's place. With only one page open there are none to keep. */
  function apart() {
    if (opened.all.length > 1) opened = added(opened)
  }
  async function welcome() {
    const now = await Panes.Wished()
    wish = now.id && now.ask ? now : undefined
    if (!now.id || now.ask) return
    apart()
    await arrive(() => Panes.Grant(now.id, true), true)
  }
  $effect(() => Events.On('wished', () => void (browser === 'ready' && attempt(welcome()))))
  function grant(yes: boolean) {
    const id = wish?.id ?? 0
    wish = undefined
    if (yes) apart()
    void arrive(() => Panes.Grant(id, yes), false)
  }

  function outside() {
    if (place) attempt(Panes.OpenOutside(place.pane).then(() => say('Opened in your everyday browser.')))
  }

  // The side buttons that some mice have.
  function side(event: MouseEvent) {
    const where = { 3: 'back', 4: 'forward' }[event.button]
    if (!where) return
    event.preventDefault()
    if (event.type === 'mouseup') void go(where)
  }

  void start()
</script>

<svelte:document onvisibilitychange={present} />
<svelte:window onfocus={present} onblur={present} onkeydowncapture={escape} onkeydown={keys} onmousedown={side} onmouseup={side} />

<div class="window" class:bare>
  <nav aria-label="Tools">
    <svg class="mark" width="46" height="37" viewBox="206 270 612 484" aria-hidden="true">
      <defs>
        <clipPath id="panes">
          <rect x="218" y="367" width="120" height="290" rx="30" />
          <rect x="366" y="282" width="180" height="460" rx="30" />
          <rect x="574" y="326" width="232" height="372" rx="30" />
        </clipPath>
      </defs>
      <g fill="#5ba3b8">
        <rect x="218" y="367" width="120" height="290" rx="30" />
        <rect x="366" y="282" width="180" height="460" rx="30" />
        <rect x="574" y="326" width="232" height="372" rx="30" />
      </g>
      <g clip-path="url(#panes)">
        <circle cx="456" cy="512" r="190" fill="#14100e" />
        <circle cx="456" cy="512" r="168" fill="#e24a8a" />
      </g>
    </svg>
    <button aria-pressed={inspects} aria-label={changes.length > 0 ? `Build, ${countOf(changes)}` : 'Build'} disabled={browser !== 'ready'} onclick={() => (inspects ? (bench = undefined) : inspect())}>
      <Icon name="build" size={24} />Build{#if changes.length > 0}<b class="count">{changes.length}</b>{/if}
    </button>
    <button aria-pressed={debugs} aria-label={errors.lines > 0 ? `Debug, ${errors.lines === 1 ? '1 error' : `${errors.lines} errors`}` : 'Debug'} onclick={() => (bench = debugs ? undefined : debug)}>
      <Icon name="debug" size={24} />Debug{#if errors.lines > 0}<b class="count">{errors.lines > 99 ? '99+' : errors.lines}</b>{/if}
    </button>
    <button aria-pressed={checks} onclick={() => (bench = checks ? undefined : checking)}><Icon name="check" size={24} />Check</button>
    <button aria-pressed={bench === 'compare'} onclick={() => flip('compare')}><Icon name="compare" size={24} />Compare</button>
    <button aria-pressed={bench === 'share'} onclick={() => flip('share')}><Icon name="share" size={24} />Share</button>
    {#if agent}
      <button aria-pressed={bench === 'agent'} onclick={() => flip('agent')}>
        <Icon name="agent" size={24} />Agent{#if agent.on}<b aria-hidden="true"></b>{/if}
      </button>
    {/if}
    <button class="last" aria-haspopup="dialog" aria-expanded={looking} onclick={() => {
        looking = !looking
        menu = undefined
      }}>
      <svg width="24" height="24" viewBox="0 0 24 24" aria-hidden="true">
        <circle cx="12" cy="12" r="8" fill="none" stroke="currentColor" stroke-width="1.7" />
        <path d="M12 4a8 8 0 0 1 0 16z" fill="currentColor" />
      </svg>Look
    </button>
    <button aria-haspopup="dialog" disabled={!options} onclick={() => (optioning = true)}><Icon name="settings" size={24} />Options</button>
  </nav>

  <header>
    <h1 class="spoken">Panesthesia</h1>
    <form onsubmit={open}>
      <button type="button" class="icon" aria-label="Back" title="Back" disabled={!place?.back} onclick={() => go('back')}><Icon name="back" /></button>
      <button type="button" class="icon" aria-label="Forward" title="Forward" disabled={!place?.forward} onclick={() => go('forward')}><Icon name="forward" /></button>
      {#if place?.loading}
        <button type="button" class="icon" aria-label="Stop" title="Stop loading" onclick={() => go('stop')}><Icon name="stop" /></button>
      {:else}
        <button type="button" class="icon" aria-label="Reload" title="Reload" disabled={!place?.address} onclick={() => go('reload')}><Icon name="reload" /></button>
      {/if}
      <input
        data-stop
        aria-label="Address"
        bind:this={field}
        bind:value={address}
        oninput={() => {
          entry = 'typing'
          list(true)
        }}
        onfocus={() => list(true)}
        onpointerdown={() => list(true)}
        onblur={() => {
          entry = entry === 'typing' ? 'none' : entry
          list(false)
        }}
        onkeydown={choose}
        role="combobox"
        aria-autocomplete="list"
        aria-expanded={offered.length > 0}
        aria-controls="recent"
        aria-activedescendant={offered[pointer] ? `recent-${pointer}` : undefined}
        placeholder="localhost:5173"
        autocomplete="off"
        spellcheck="false"
        required
      />
      {#if !place?.address && !folder}
        <button type="button" class="by" disabled={browser !== 'ready'} title="Shows a folder of pages as a site, without a server" onclick={() => void openFolder()}>Open a folder</button>
      {/if}
      {#if folder}
        <button type="button" class="by on" aria-pressed="true" title="{watched?.folder}. Press to stop" onclick={() => attempt(watch())}><Icon name="watch" size={16} /><span>Watching {folder}</span></button>
      {:else}
        <button type="button" class="icon" aria-label="Watch a folder" aria-pressed="false" title="Watch a folder, and load the pages again when a file in it changes" onclick={() => attempt(watch())}><Icon name="watch" /></button>
      {/if}
      <button type="button" class="icon" aria-label="Open in your everyday browser" title="Open in your everyday browser" disabled={!place?.address} onclick={outside}><Icon name="outside" /></button>
      <button type="button" class="icon" aria-label="New tab" title="New tab ({command}T)" disabled={!place?.address || opened.all.length >= MOST_TABS} onclick={newTab}><Icon name="plus" /></button>
      {#if offered.length > 0}
        <Recent
          {offered}
          bind:at={pointer}
          use={(one) => {
            address = one
            void open()
          }}
          clear={() => keepRecent([])}
        />
      {/if}
    </form>
    <button class="find" aria-haspopup="dialog" onclick={() => (finding = true)}><Icon name="find" size={16} /><span>Find a tool</span> <kbd>{command}K</kbd></button>
  </header>

  {#if optioning && options}<OptionsDialog {options} {sets} {address} changed={(now) => (options = now)} close={() => (optioning = false)} />{/if}
  {#if marking}<Marker {...marking} {say} close={() => (marking = undefined)} />{/if}
  {#if looking}<LookMenu {above} rise={() => attempt(rise())} hide={() => ((bare = true), (looking = false))} keys={mac ? '⇧⌘H' : 'Ctrl Shift H'} close={() => (looking = false)} />{/if}
  {#if finding}<FindTool {tools} close={() => (finding = false)} />{/if}

  {#if question}
    {@const { id } = question}
    {#key id}
      <Questions {question} answer={(answer) => Panes.Answer(id, answer)} />
    {/key}
  {/if}

  {#if bare}<button class="back" onclick={() => (bare = false)}>Show the tools <kbd>{mac ? '⇧⌘H' : 'Ctrl Shift H'}</kbd></button>{/if}

  <div class="stage" style:--below="{below}px">
    {#if opened.all.length > 1}
      <div class="tabs" role="navigation" aria-label="Tabs">
        {#each opened.all as one, at (at)}
          <span class:on={at === opened.at} {@attach (tab) => { if (at === opened.at) tab.scrollIntoView({ block: 'nearest', inline: 'nearest' }) }}>
            <button aria-current={at === opened.at ? 'page' : undefined} title={one} onclick={() => at !== opened.at && void turnTo({ all: opened.all, at })}>{called(one, opened.all)}</button>
            <button class="icon small" aria-label="Close {called(one, opened.all)}" title="Close" onclick={() => closeTab(at)}><Icon name="close" size={14} /></button>
          </span>
        {/each}
      </div>
    {/if}
    {#if over.length > 0 || recording || dropping}
      <div class="over" class:doing={recording || dropping}>
        {#if recording}
          <div class="film" role="group" aria-label="Recording">
            {#if recording.over}
              <span class="number">{clockOf(recording.seconds)}</span>
              <button class="main" disabled={keeping} onclick={() => attempt(saveRecording())}>Save the recording</button>
              <button disabled={keeping} onclick={() => attempt(dropRecording())}>Throw it away</button>
            {:else}
              <i></i><strong>Recording</strong> <span class="number">{clockOf(recording.seconds)}</span>
              <button aria-label="Stop recording" onclick={() => attempt(endRecording())}>Stop</button>
            {/if}
          </div>
        {/if}
        {#if dropping}
          <span role="status">Press where the sample file is to be dropped.</span>
          <button onclick={() => aim(false)}>Cancel</button>
        {/if}
        {#if over.length > 0}
          <div class="looks" role="group" aria-label="What changes how the pages look">
            <span>Shown with</span>
            {#each over as { name, stop } (name)}<button aria-label="Stop showing: {name}" title="Stop" onclick={stop}>{name}<Icon name="close" size={12} /></button>{/each}
            {#if over.length > 1}<button class="all" onclick={asTheyAre}>Put it all back</button>{/if}
          </div>
        {/if}
      </div>
    {/if}

    <div class="notices">
      <div>
        {#if agent?.wants}
          {@const { id, site, address, acts } = agent.wants}
          {#key id}
            <Card
              title={acts ? 'May it press and type here?' : 'May it look here?'}
              text={acts
                ? `${agent.agent} wants to press and type on ${site}. It could then do whatever you can do there, such as send a form or delete something.`
                : `${agent.agent} wants to look at ${site} in the panes. It could then read what you see there.`}
              {address}
            >
              <button onclick={() => attempt(AgentService.Allow(id, false))}>Don't allow</button>
              <button onclick={() => attempt(AgentService.Allow(id, true))}>Allow</button>
            </Card>
          {/key}
        {/if}

        {#if wish}
          {#key wish.id}
            <Card title="Open {new URL(wish.address).host}?" text="A link wants to open it in the panes. It isn't on this computer." address={wish.address}>
              <button onclick={() => grant(false)}>Don't open it</button>
              <button onclick={() => grant(true)}>Open it</button>
            </Card>
          {/key}
        {/if}

        {#if stopped}
          <Card title="The browser has stopped" text="It draws the panes, so none of them can load until it runs again.">
            <button class="main" onclick={start}>Start it again</button>
          </Card>
        {/if}

        {#if problem}
          {#key problem}
            <Card text={problem} wrong><button onclick={() => (problem = '')}>Close</button></Card>
          {/key}
        {/if}
      </div>
    </div>

    <!-- What scrolls has to be within reach of the keys. -->
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <main
      class:focused={focus}
      class:free={free && !focus}
      class:panning
      onwheelcapture={pinch}
      data-stop={free && !focus ? '' : undefined}
      tabindex={free && !focus ? 0 : undefined}
      aria-label={free && !focus ? 'Canvas' : undefined}
      onpointerdown={pan}
      onpointermove={({ currentTarget, clientX, clientY }) => panning && currentTarget.scrollTo(panning.x - clientX, panning.y - clientY)}
      onpointerup={() => (panning = undefined)}
      onlostpointercapture={() => (panning = undefined)}
      bind:offsetWidth={() => canvas.width, (width) => (canvas.width = width)} bind:offsetHeight={() => canvas.height, (height) => (canvas.height = height)} bind:clientWidth={inside}>
      {#if browser === 'starting'}
        <p class="none">Starting the browser…</p>
      {:else if browser !== 'ready'}
        <section class="none">
          <p role="alert">{browser.failed}</p>
          <button onclick={start}>Try again</button>
        </section>
      {:else if panes.length === 0}
        <section class="none">
          <h2>No panes</h2>
          <p>Add as many as you need.</p>
        </section>
      {:else}
        <div
          class="panes"
          class:row
          class:free={free && !focus}
          style:width={focus ? undefined : `${packed.width + 1}px`}
          style:height={free && !focus ? `${packed.height}px` : undefined}
          style:margin-inline-start={focus ? `${Math.max(0, Math.floor((canvas.width - (alight?.width ?? 0) * zoom) / 8) * 4)}px` : `${margin}px`}
          {@attach follow}
        >
          {#each shown as pane, i (pane.id)}
            <PaneView
              at={free && !focus ? drawnAt(spots[i], zoom) : undefined}
              put={(by, how) => put(pane.id, by, how)}
              pane={alight ? { ...pane, width: alight.width, height: alight.height } : pane}
              {zoom}
              lies={held?.id === pane.id ? held.width : pane.width}
              {turns}
              resize={(width) => resize(pane.id, width)}
              widen={(by) => resize(pane.id, (going?.id === pane.id ? going : pane).width + by)}
              hold={(on) => (held = on ? { ...pane } : undefined)}
              add={(width) => void add(ownSize(width, 900))}
              look={() => void look()}
              {pictures}
              setting={bench === 'pane' && usual?.id === pane.id}
              settings={() => settings(pane.id)}
              alone={focus === pane.id}
              note={notes[pane.id]}
              ask={ask?.pane === pane.id && ask.kind ? ask : undefined}
              elsewhere={elsewhere(pane.id)}
              crashed={places[pane.id]?.crashed ?? false}
              revive={() => attempt(Panes.Revive(pane.id))}
              errors={wrongIn(pane.id)}
              hear={() => hear(pane.id)}
              wide={wide[pane.id] ?? 0}
              keyboard={keyboards[pane.id]}
              use={() => (used = pane.id)}
              picked={used === pane.id}
              answered={() => (ask = undefined)}
              tip={tip?.pane === pane.id ? tip.text : ''}
              change={(part) => change(pane.id, part)}
              {aiming}
              point={(at) => point(pane.id, at)}
              pointed={pointed?.element.shapes?.find((shape) => shape.pane === pane.id)}
              pointedName={pointed?.pane === pane.id ? pointed.element.name : undefined}
              shape={picked?.shapes?.find((shape) => shape.pane === pane.id)}
              marks={marks[pane.id]}
              sight={SIGHTS[sight].drawn ? { kind: sight, strength: strength / 100 } : undefined}
              laid={laid[pane.id]}
              scrolled={scrolled[pane.id]}
              focus={() => focusOn(pane.id)}
              remove={() => void remove(pane.id)}
            />
          {/each}
        </div>
      {/if}
    </main>
    <div class="docked" class:still={focus}>
      <div class="dock" role="toolbar" aria-label="Canvas" bind:offsetHeight={dock}>
        <button data-panes aria-expanded={menu !== undefined && menu !== 'add'} disabled={browser !== 'ready'} title="The panes there are, and sets of them" onclick={() => show('panes')}><Icon name="panes" size={16} /><span>Panes</span><span class="number" aria-hidden="true">{panes.length}</span></button>
        {#if focus}
          <button class="main" onclick={() => (focus = undefined)}>{panes.length === 1 ? 'Back to the canvas' : `Show all ${panes.length} panes`}</button>
          <div class="group chips" role="group" aria-label="Focus on">
            {#each panes as pane (pane.id)}
              <button aria-pressed={pane.id === focus} onclick={() => focusOn(pane.id)}>{nameOf(pane)}</button>
            {/each}
          </div>
          <div class="group" role="group" aria-label="Its size">
            <button aria-pressed={!keeps} onclick={() => (keeps = false)}>Fill</button>
            <button aria-pressed={keeps} onclick={() => (keeps = true)}>Its own width</button>
          </div>
          {#if alight}<span class="number">{alight.width} × {alight.height}</span>{/if}
        {:else}
          <button class="icon" data-panes aria-label="Add a pane" title="Add a pane" aria-expanded={menu === 'add'} disabled={browser !== 'ready'} onclick={() => show('add')}><Icon name="plus" /></button>
          <i></i>
          <div class="group" role="group" aria-label="Layout">
            <button aria-label="Wrap" title="Beside and under each other" aria-pressed={!layout} onclick={() => (layout = '')}><Icon name="wrap" size={16} /><span>Wrap</span></button>
            <button aria-label="Row" title="All in one row" aria-pressed={row} onclick={() => (layout = 'row')}><Icon name="row" size={16} /><span>Row</span></button>
            <button aria-label="Free" title="Each pane is wherever you put it" aria-pressed={free} onclick={loosen}><Icon name="free" size={16} /><span>Free</span></button>
          </div>
          {#if free}<button title="Puts them beside and under each other again" onclick={tidy}>Tidy up</button>{/if}
          <i></i>
          <div class="zoom" role="group" aria-label="Zoom">
            <button class="icon" aria-label="Smaller" title="Smaller" disabled={zoom <= LEAST} onclick={() => (chosen = step(zoom, false))}><Icon name="minus" size={16} /></button>
            <output class="number">{Math.round(zoom * 100)}%</output>
            <button class="icon" aria-label="Larger" title="Larger" disabled={zoom >= MOST} onclick={() => (chosen = step(zoom, true))}><Icon name="plus" size={16} /></button>
            <button aria-pressed={!chosen} title="As large as shows them all" onclick={() => (chosen = undefined)}>Fit</button>
          </div>
        {/if}
        <i></i>
        <label title="What you do in one pane is done in all of them"><input type="checkbox" aria-label="Move together" bind:checked={together} /> <span>Move together</span></label>
      </div>
    </div>
    {#if menu}
      <PanesMenu
        part={focus ? 'panes' : menu}
        turn={focus ? undefined : (to) => {
          menu = to
          if (to === 'add') void look()
        }}
        close={() => (menu = undefined)}
      >
        {#if menu === 'panes' || focus}
          <PaneList {panes} {used} {focus} state={standing} {pick} {focusOn} remove={(id) => void remove(id)} />
        {:else if menu === 'add'}
          <AddMenu
            add={(wanted) => void add(wanted)}
            turns={turns.map(({ width }) => width)}
            open={settled !== '' || turns.length > 0}
            keepOne={used && panes.length > 1 ? keepOne : undefined}
          />
        {:else}
          <Sets
            {sets}
            changed={(all) => {
              sets = all
              void choices() // One of them may be what the app starts with.
            }}
            last={lastSet}
            {layout}
            at={place?.address ?? ''}
            count={panes.length}
            use={(name) => void useSet(name)}
            pass={passSet}
            bring={takeSets}
            saved={(name) => {
              lastSet = name.trim()
              menu = undefined
              say(`Saved as ${name.trim()}.`)
            }}
          />
        {/if}
      </PanesMenu>
    {/if}
  </div>

  {#if inspects}
    <Build
      part={building}
      turn={build}
      panes={shown}
      {used}
      element={picked}
      {picks}
      held={posed}
      hold={(as) => attempt(pose(as))}
      {changes}
      {saves}
      {attempt}
      {aiming}
      {aim}
      {taking}
      {take}
      {pick}
      show={(id, layer) => point(id, { layer, pick: true })}
      point={(id, layer) => point(id, layer ? { layer, pick: false } : undefined)}
      apart={() => checkTabs.turn('Depth')}
      at={place?.address ?? ''}
      {showNoted}
      {visit}
      close={() => (bench = undefined)}
    />
  {:else if bench === 'pane' && usual}
    {@const { id } = usual}
    {#key id}
      <PaneSettings
        pane={usual}
        {together}
        {sessions}
        change={(part) => change(id, part)}
        bind:synced={() => !alone.has(id), (synced) => void (synced ? alone.delete(id) : alone.add(id))}
        focus={() => focusOn(id)}
        remove={() => void remove(id)}
        close={() => (bench = undefined)}
      />
    {/key}
  {:else if bench === 'Console'}
    <Console {panes} {focus} {lines} bind:only={heard} {tabs} {pick} pickLogged={(held) => attempt(pickLogged(held))} {attempt} close={() => (bench = undefined)} />
  {:else if bench === 'Network'}
    <Network {panes} {tabs} {pick} close={() => (bench = undefined)} />
  {:else if bench === 'Speed'}
    <Speed panes={shown} {tabs} {pick} show={showIn} close={() => (bench = undefined)} />
  {:else if bench === 'Stored'}
    <Stored pane={usual} {tabs} {attempt} close={() => (bench = undefined)} />
  {:else if bench === 'Source'}
    <Source pane={usual} at="{places[usual?.id ?? 0]?.address} {places[usual?.id ?? 0]?.loading}" {tabs} close={() => (bench = undefined)} />
  {:else if bench === 'Found' || bench === 'View' || bench === 'Outline'}
    <Check
      bind:this={check}
      part={bench}
      panes={shown}
      pane={usual}
      at={shown.map(({ id }) => `${places[id]?.address} ${places[id]?.loading}`).join(' ')}
      address={(id) => places[id]?.address ?? ''}
      tabs={checkTabs}
      show={showIn}
      {sight}
      see={(wanted) => attempt(see(wanted))}
      {strength}
      {strengthen}
      {drawn}
      {draw}
      {strained}
      strain={(kind) => attempt(strain(kind))}
      {strict}
      strictly={(on) => attempt(strictly(on))}
      {say}
      {attempt}
      close={() => (bench = undefined)}
    />
  {:else if bench === 'Depth'}
    <Depth pane={usual} at={usual ? `${places[usual.id]?.address} ${places[usual.id]?.loading}` : ''} tabs={checkTabs} show={showIn} close={() => (bench = undefined)} />
  {:else if bench === 'Flashing'}
    <Flashing pane={usual} at={usual ? (places[usual.id]?.address ?? '') : ''} tabs={checkTabs} show={showIn} {attempt} close={() => (bench = undefined)} />
  {:else if bench === 'Site'}
    <Site
      panes={shown}
      address={usual ? (places[usual.id]?.address ?? '') : ''}
      tabs={checkTabs}
      open={(address) => {
        checkTabs.turn('Found')
        attempt(Panes.Open(address))
      }}
      {say}
      {attempt}
      close={() => (bench = undefined)}
    />
  {:else if bench === 'compare'}
    <Compare panes={shown} pane={usual} {pick} {earlier} turn={(to) => (earlier = to)} {laid} {lay} {attempt} close={() => (bench = undefined)} />
  {:else if bench === 'share'}
    <Share pane={usual} part={sharing} turn={(part) => (sharing = part)} element={pickedIn(usual?.id)} {aiming} {aim} copy={(element) => usual && attempt(copyShot(usual.id, element))} mark={(element) => usual && attempt(markShot(usual.id, element))} recording={recording !== undefined} record={(id) => attempt(record(id))} at={usual ? (places[usual.id]?.address ?? '') : ''} loading={usual ? (places[usual.id]?.loading ?? false) : false} {picturing} picture={(id) => attempt(picture(id))} visit={(where) => void arrive(() => Panes.Open(where), false)} {attempt} close={() => (bench = undefined)} />
  {:else if bench === 'DevTools' && browser === 'ready'}
    <Tools
      panes={shown}
      pane={shown.find(({ id }) => id === tooled) ?? usual}
      turn={(id) => (tooled = id)}
      pictures={(show) => pictures(0, show)}
      ask={ask?.pane === 0 && ask.kind ? ask : undefined}
      answered={() => (ask = undefined)}
      tip={tip?.pane === 0 ? tip.text : ''}
      {tabs}
      close={() => (bench = undefined)}
    />
  {:else if agent && bench === 'agent'}
    <Agent {agent} {attempt} close={() => (bench = undefined)} />
  {/if}

  <footer>
    {#if agent?.on}
      <button onclick={() => (bench = 'agent')}>Agent: {agent.agent || 'waiting'}</button>
      {#if bench !== 'agent'}<button onclick={() => attempt(AgentService.Stop())}>Stop the agent</button>{/if}
    {/if}
    {#if crashed.length > 0}
      <button class="wrong" onclick={() => pick(crashed[0].id)}>{crashed.length === 1 ? 'A page crashed' : `${crashed.length} pages crashed`}</button>
    {/if}
    {#if sideways.length > 0}
      <button class="wrong" onclick={() => pick(sideways[0].id)}>Scrolls sideways in {sideways.length === 1 ? nameOf(sideways[0]) : `${sideways.length} panes`}</button>
    {/if}
    <span role="status">{said}</span>
    {#if gone.length > 0 && said === parting && browser === 'ready'}<button onclick={() => void bringBack()}>{gone.at(-1)?.length === 1 ? 'Bring it back' : 'Bring them back'}</button>{/if}
    {#if browser === 'ready'}<span class="number">{focus ? `1 awake, ${panes.length - 1} asleep` : `${panes.length} awake`}</span>{/if}
    {#await version then value}
      <span class="number">Version {value}</span>
    {:catch}
      <span role="alert">The backend didn't answer.</span>
    {/await}
  </footer>
</div>

<style>
  .window {
    display: grid;
    grid-template: 48px minmax(0, 1fr) auto 28px / 72px minmax(0, 1fr) auto;
    height: 100%;
    overflow: hidden;
  }

  .bare {
    grid-template: 0 minmax(0, 1fr) 0 0 / 0 minmax(0, 1fr) 0;
  }

  .bare > :global(:not(.stage, .back, dialog)),
  .bare .stage > :global(:not(main, .notices, .doing)),
  .bare .looks {
    display: none;
  }

  /* Below what says how to come back. */
  .bare .notices > div {
    inset-block-start: 44px;
  }

  /* It says how to come back, and then keeps out of the way until it is looked for. */
  .back {
    position: absolute;
    z-index: 7;
    inset-block-start: 0;
    inset-inline-start: 50%;
    border-start-start-radius: 0;
    border-start-end-radius: 0;
    opacity: 0;
    animation: told 5s;
    translate: -50%;
  }

  .back:hover,
  .back:focus-visible {
    opacity: 1;
  }

  @keyframes told {
    0%,
    90% {
      opacity: 1;
    }
  }

  /* The rail is dark in either window, so its colours are its own. */
  nav {
    display: flex;
    grid-row: 1 / -1;
    flex-direction: column;
    gap: 4px;
    align-items: center;
    padding-block: 8px;
    overflow-y: auto;
    background: var(--rail);
    scrollbar-width: none;
    color: var(--rail-quiet);
  }

  .mark {
    flex: none;
    margin-block-end: 12px;
  }

  nav .last {
    margin-block-start: auto;
  }

  nav button {
    position: relative;
    display: grid;
    flex: none;
    justify-items: center;
    gap: 2px;
    width: 68px;
    padding: 8px 0 6px;
    border: 0;
    background: none;
    color: inherit;
    font-size: var(--small);
    line-height: 18px;
  }

  nav button:hover,
  nav button:is([aria-pressed='true'], [aria-expanded='true']) {
    color: var(--rail-ink);
  }

  nav button:is([aria-pressed='true'], [aria-expanded='true']) {
    background: var(--rail-on);
  }

  nav button[aria-pressed='true']::before {
    position: absolute;
    inset-block: 12px;
    inset-inline-start: -2px;
    width: 4px;
    border-radius: 2px;
    background: var(--rail-accent);
    content: '';
  }

  nav button:focus-visible {
    outline-color: var(--rail-accent);
    outline-offset: -2px;
  }

  nav b {
    position: absolute;
    inset-block-start: 6px;
    inset-inline-end: 14px;
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: var(--rail-accent);
  }

  nav .count {
    inset-block-start: 4px;
    inset-inline-end: 8px;
    width: auto;
    min-width: 8px;
    height: 16px;
    padding-inline: 4px;
    border-radius: 8px;
    color: var(--rail);
    font: 400 12px/16px var(--code);
  }

  header {
    display: flex;
    grid-column: 2 / -1;
    gap: 12px;
    align-items: center;
    padding-inline: 12px;
    background: var(--warm);
  }

  .spoken {
    position: absolute;
    clip-path: inset(50%);
  }

  form {
    position: relative;
    display: flex;
    flex: 1;
    align-items: center;
    box-sizing: border-box;
    min-width: 0;
    height: 36px;
    padding-inline: 2px;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner);
    background: var(--paper);
  }

  form:focus-within {
    border-color: var(--accent);
    outline: 1px solid var(--accent);
  }

  form .icon {
    width: 30px;
    min-height: 30px;
  }

  form input:not([type='checkbox']) {
    flex: 1;
    min-width: 0;
    height: 32px;
    border: 0;
    outline: 0;
    background: none;
    font: 400 14px/20px var(--code);
  }

  .by {
    display: flex;
    flex: 0 1 auto;
    gap: 6px;
    align-items: center;
    min-width: 32px;
    min-height: 28px;
    margin-inline: 4px;
    padding: 0 8px;
    border-color: transparent;
    background: none;
    color: var(--quiet);
    font-size: var(--small);
  }

  .by.on {
    background: var(--deep);
    color: var(--good);
  }

  .by :global(svg),
  .find :global(svg) {
    flex: none;
  }

  .by span {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .find {
    display: flex;
    flex: none;
    gap: 8px;
    align-items: center;
  }

  .find kbd {
    margin: 0;
  }

  @media (width < 900px) {
    .by.on span,
    .find span {
      display: none;
    }
  }

  @media (width < 560px) {
    .find kbd {
      display: none;
    }
  }

  /* They lie over the canvas, and take no room from it. */
  .notices {
    position: relative;
    z-index: 6;
    flex: none;
    height: 0;
  }

  .notices > div {
    position: absolute;
    inset-block-start: 16px;
    inset-inline: 16px;
    display: grid;
    gap: 12px;
    grid-template-columns: minmax(0, 460px);
    justify-content: center;
    pointer-events: none;
  }

  .wrong {
    color: var(--wrong);
  }

  .stage {
    position: relative;
    display: flex;
    grid-column: 2;
    grid-row: 2;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
  }

  .tabs {
    display: flex;
    gap: 4px;
    padding: 6px 12px 0;
    overflow-x: auto;
    border-block-end: 1px solid var(--line);
    background: var(--warm);
    scrollbar-width: none;
  }

  .tabs span {
    display: flex;
    flex: 0 1 220px;
    align-items: center;
    min-width: 96px;
    margin-block-end: -1px;
    padding-inline-end: 4px;
    border: 1px solid transparent;
    border-block-end: 0;
    border-radius: var(--corner-large) var(--corner-large) 0 0;
  }

  .tabs .on {
    border-color: var(--line);
    background: var(--paper);
  }

  .tabs button:not(.icon) {
    flex: 1;
    min-width: 0;
    border: 0;
    background: none;
    color: var(--quiet);
    font: 400 13px/20px var(--code);
    overflow: hidden;
    text-align: start;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .tabs .on button {
    color: var(--ink);
  }

  .over {
    display: flex;
    flex: none;
    flex-wrap: wrap;
    gap: 6px;
    align-items: center;
    padding: 6px 12px;
    border-block-end: 1px solid var(--line);
    background: var(--warm);
  }

  .looks,
  .film {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    align-items: center;
  }

  .film {
    margin-inline-end: 10px;
    padding-inline-start: 4px;
  }

  .film i {
    width: 9px;
    height: 9px;
    border-radius: 50%;
    background: var(--wrong);
  }

  .film strong {
    color: var(--wrong);
    font-size: var(--small);
    font-weight: 500;
  }

  .over span {
    color: var(--quiet);
    font-size: var(--small);
  }

  .over button {
    display: flex;
    gap: 6px;
    align-items: center;
    min-height: 26px;
    padding: 0 8px;
    font-size: var(--small);
  }

  .over .all {
    border-color: transparent;
    background: none;
  }

  /* The dock lies over the canvas. Beside a pane that fills it there is no room to float in. */
  .docked {
    position: absolute;
    z-index: 4;
    inset: auto 12px 12px;
    display: grid;
    justify-items: center;
    container: docked / inline-size;
    pointer-events: none;
  }

  .docked.still {
    position: static;
    margin: 8px 12px;
  }

  .dock {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    align-items: center;
    justify-content: center;
    box-sizing: border-box;
    max-width: 100%;
    padding: 4px;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner-large);
    background: var(--paper);
    box-shadow: 0 6px 20px #0003;
    white-space: nowrap;
    pointer-events: auto;
  }

  .dock > button:not(.main),
  .dock .zoom button {
    display: flex;
    flex: none;
    gap: 8px;
    align-items: center;
    justify-content: center;
    min-height: 32px;
    border-color: transparent;
    background: none;
  }

  .dock > button:not(.main):is(:hover, [aria-expanded='true']),
  .dock .zoom button:is(:hover, [aria-pressed='true']) {
    background: var(--deep);
  }

  .dock > i {
    width: 1px;
    height: 20px;
    margin-inline: 4px;
    background: var(--line);
  }

  .dock .group {
    border-color: transparent;
    background: none;
  }

  /* With room they say what they are, and without it they show it. */
  .dock .group :global(svg) {
    display: none;
  }

  @container docked (width < 700px) {
    .dock .group :global(svg) {
      display: block;
    }

    .dock .group:not(.chips) button {
      padding-inline: 8px;
    }

    .dock .group span,
    .dock label span {
      position: absolute;
      clip-path: inset(50%);
    }
  }

  @container docked (width < 440px) {
    .dock > i {
      display: none;
    }

    .dock > button > span:not(.number) {
      position: absolute;
      clip-path: inset(50%);
    }
  }

  .chips {
    flex: 0 1 auto;
    min-width: 0;
    overflow-x: auto;
    scrollbar-width: none;
  }

  .zoom {
    display: flex;
    align-items: center;
  }

  .zoom output {
    min-width: 40px;
    text-align: center;
  }

  .dock label {
    display: flex;
    flex: none;
    gap: 8px;
    align-items: center;
    min-height: 32px;
    padding-inline: 8px;
  }

  main {
    flex: 1;
    min-height: 0;
    overflow: auto;
    background: radial-gradient(color-mix(in srgb, var(--still) 20%, transparent) 1px, transparent 1.4px) 0 0 / 20px 20px;
  }

  main:not(.focused) .panes {
    padding: 24px 24px var(--below);
  }

  main.focused {
    overflow: hidden;
  }

  .panes {
    display: flex;
    flex-wrap: wrap;
    gap: 20px 24px;
    align-items: start;
  }

  main.free {
    cursor: grab;
    outline-offset: -2px;
  }

  main.panning {
    cursor: grabbing;
  }

  .panes.free {
    display: block;
    position: relative;
  }

  .panes.row {
    flex-wrap: nowrap;
  }

  .none {
    display: grid;
    gap: 12px;
    justify-items: center;
    max-width: 32rem;
    margin: 20vh auto 0;
    padding-inline: 20px;
    text-align: center;
  }

  footer {
    display: flex;
    grid-column: 2 / -1;
    grid-row: 4;
    gap: 8px 16px;
    align-items: center;
    padding-inline: 12px 16px;
    overflow: hidden;
    background: var(--deep);
    font-size: var(--small);
    white-space: nowrap;
  }

  footer button {
    min-height: 24px;
    padding: 0 8px;
    border: 0;
    background: none;
    font-size: var(--small);
  }

  footer button:hover {
    background: var(--line);
  }

  footer [role='status'] {
    flex: 1;
    overflow: hidden;
    text-overflow: ellipsis;
  }
</style>
