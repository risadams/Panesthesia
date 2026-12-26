import React from 'react';
import Link from '@docusaurus/Link';
import { PageMetadata } from '@docusaurus/theme-common';

// The page for an address that leads nowhere, in place of Docusaurus's, which asks the reader to
// tell the site's owner. It sets its own title, since a missing page under /docs is drawn by the
// docs layout, which gives it none.
const places = [
  { title: 'Getting it', desc: 'An installer for your system, or the source.', to: '/docs/guide/install' },
  { title: 'Walkthroughs', desc: 'Five short jobs on a practice site.', to: '/docs/walkthroughs' },
  { title: 'Keyboard shortcuts', desc: 'Every key.', to: '/docs/guide/shortcuts' },
];

export default function NotFoundContent() {
  return (
    <main className="lost">
      <PageMetadata title="Page not found" />
      <div className="lost__pane">
        <h1>
          This page is <em>out of frame.</em>
        </h1>
        <p>
          Nothing is at this address. <Link to="/search">Search for it</Link>, or try one of these.
        </p>
        <ul>
          {places.map(({ title, desc, to }) => (
            <li key={to}>
              <Link to={to}>
                <strong>{title}</strong>
                {desc}
              </Link>
            </li>
          ))}
        </ul>
        <p>
          Did a link in these docs lead you here?{' '}
          <Link to="https://github.com/risadams/Panesthesia/issues/new?title=Broken+link+in+the+docs">
            Say which one
          </Link>
          , and it will be mended.
        </p>
      </div>
    </main>
  );
}
