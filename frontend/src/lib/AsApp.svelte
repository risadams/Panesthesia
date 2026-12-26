<!-- How the site's icon and name look once it is installed, and what shows while it opens. -->
<script lang="ts">
  import type { Icon, Manifest } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { cuts, type Cut } from './structured'

  const { manifest, title }: { manifest: Manifest; title: string } = $props()

  const name = $derived(manifest.short || manifest.name || title)
  const all = $derived(cuts(manifest))
  const splash = $derived(all.find(({ system }) => system === 'Android')?.icon)

  // The window takes pictures from nowhere but the app, so the bytes are drawn here.
  const draw = (icon: Icon) => (canvas: HTMLCanvasElement) => {
    let gone = false
    void createImageBitmap(new Blob([Uint8Array.from(atob(icon.drawn ?? ''), (letter) => letter.charCodeAt(0))]))
      .then((picture) => !gone && canvas.getContext('2d')?.drawImage(picture, 0, 0, canvas.width, canvas.height))
      .catch(() => undefined)
    return () => {
      gone = true
    }
  }
</script>

{#snippet picture({ icon, shape, inset }: Cut)}
  <span class="cut {shape}" class:inset>
    {#if icon}<canvas width="192" height="192" {@attach draw(icon)}></canvas>{:else}<b aria-hidden="true">{name.slice(0, 1).toUpperCase()}</b>{/if}
  </span>
{/snippet}

<ul aria-label="The icon on each system">
  {#each all as cut (cut.system)}
    <li>
      {@render picture(cut)}
      <span class="name">{name}</span>
      <strong>{cut.system}</strong>
      <small>{cut.about}</small>
    </li>
  {/each}
  <li>
    <span class="splash" style:background-color={manifest.back || '#fff'}>
      <i style:background-color={manifest.theme || '#000'}></i>
      {#if splash}<canvas width="192" height="192" {@attach draw(splash)}></canvas>{/if}
      <span>{manifest.name || name}</span>
    </span>
    <strong>As it opens</strong>
    <small>On Android, until the page has drawn something</small>
  </li>
</ul>

<style>
  ul {
    display: flex;
    flex-wrap: wrap;
    gap: 12px 16px;
    margin: 8px 0 12px;
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    flex-direction: column;
    align-items: center;
    width: 112px;
    text-align: center;
  }

  strong {
    font-weight: 500;
  }

  small {
    color: var(--quiet);
    font: 400 12px/16px var(--reading);
  }

  .name {
    max-width: 88px;
    overflow: hidden;
    font: 400 12px/20px var(--reading);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  /* On a wallpaper of a middling grey, a white edge and a black one both show. */
  .cut {
    display: grid;
    place-items: center;
    width: 64px;
    height: 64px;
    overflow: hidden;
    outline: 8px solid #8a8f98;
    background: #8a8f98;
    margin: 8px;
  }

  .cut canvas {
    width: 100%;
    height: 100%;
  }

  .cut b {
    color: #fff;
    font: 500 28px/1 var(--reading);
  }

  .rounded {
    border-radius: 14px;
    background: #000;
  }

  .circle {
    border-radius: 50%;
  }

  .circle.inset {
    background: #fff;
  }

  .circle.inset canvas {
    width: 70%;
    height: 70%;
  }

  .circle.inset b {
    color: #000;
  }

  .splash {
    display: grid;
    position: relative;
    place-content: center;
    place-items: center;
    width: 72px;
    height: 128px;
    margin-block-end: 4px;
    overflow: hidden;
    border: 1px solid var(--edge);
    border-radius: 8px;
    font: 400 8px/12px var(--reading);
  }

  .splash i {
    position: absolute;
    inset: 0 0 auto;
    height: 8px;
  }

  .splash canvas {
    width: 32px;
    height: 32px;
  }

  .splash span {
    padding-inline: 4px;
    background: #fff;
    color: #000;
  }
</style>
