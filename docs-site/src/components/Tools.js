import React, { useState } from 'react';
import Link from '@docusaurus/Link';
import clsx from 'clsx';

// The app's own window, one tool at a time. The pictures are the docs', which
// scripts/screenshots.mjs takes.
const tools = [
  {
    name: 'Panes',
    says: 'Phones, tablets and desktops, or both sides of each breakpoint your site has.',
    page: 'panes',
    alt: 'Six panes from 390 to 1920 wide, all showing one page',
    light: require('@site/../docs/img/window-light.webp').default,
    dark: require('@site/../docs/img/window-dark.webp').default,
  },
  {
    name: 'Build',
    says: 'Pick an element once. See its CSS at every width, and change it in all of them.',
    page: 'inspector',
    alt: 'An element outlined in three panes, with its box and its rules beside them',
    light: require('@site/../docs/img/inspector-light.webp').default,
    dark: require('@site/../docs/img/inspector-dark.webp').default,
  },
  {
    name: 'Debug',
    says: 'One console, one list of requests. Each line says which panes it came from.',
    page: 'debug',
    alt: 'A script that gave a different answer in each of three panes',
    light: require('@site/../docs/img/console-light.webp').default,
    dark: require('@site/../docs/img/console-dark.webp').default,
  },
  {
    name: 'DevTools',
    says: 'For the rest, the browser’s own are in the same window, for one pane at a time.',
    page: 'devtools',
    alt: 'Chrome’s DevTools open under three panes',
    light: require('@site/../docs/img/devtools-light.webp').default,
    dark: require('@site/../docs/img/devtools-dark.webp').default,
  },
  {
    name: 'Check',
    says: 'Finds what scrolls sideways, faint text, small targets and dead links.',
    page: 'check',
    alt: 'A list of what is wrong with the page, and the panes each fault is in',
    light: require('@site/../docs/img/check-light.webp').default,
    dark: require('@site/../docs/img/check-dark.webp').default,
  },
  {
    name: 'Share',
    says: 'How a link to your page looks in eight places, and the tags it still needs.',
    page: 'share',
    alt: 'Previews of a link beside the title and description of the page',
    light: require('@site/../docs/img/share-light.webp').default,
    dark: require('@site/../docs/img/share-dark.webp').default,
  },
  {
    name: 'Forms',
    says: 'Fills a form in with test data, long text or mistakes. Hands over sample files, never yours.',
    page: 'forms',
    alt: 'An order form filled in with mistakes in three panes',
    light: require('@site/../docs/img/form-light.webp').default,
    dark: require('@site/../docs/img/form-dark.webp').default,
  },
];

export default function Tools() {
  const [open, setOpen] = useState(0);
  const { name, page, alt, light, dark } = tools[open];
  return (
    <div className="tools">
      <ul className="tools__list">
        {tools.map((tool, i) => (
          <li key={tool.name}>
            <button type="button" aria-pressed={i === open} onClick={() => setOpen(i)}>
              <strong>{tool.name}</strong>
              <span>{tool.says}</span>
            </button>
          </li>
        ))}
      </ul>
      <figure>
        {[light, dark].map((picture, i) => (
          <img key={picture} className={clsx(i ? 'in-dark' : 'in-light')} src={picture} alt={alt} width="1920" height="1200" loading="lazy" />
        ))}
        <figcaption>
          <Link to={`/docs/guide/${page}`}>Read about {name}</Link>
        </figcaption>
      </figure>
    </div>
  );
}
