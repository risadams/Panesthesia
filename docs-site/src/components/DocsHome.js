import React from 'react';
import Link from '@docusaurus/Link';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import { useDoc, useDocsSidebar, useDocsVersion } from '@docusaurus/plugin-content-docs/client';
import DocVersionBanner from '@theme/DocVersionBanner';
import Heading from '@theme/Heading';
import { useSearchKeys, useSearchUrl } from './search';
import VersionMenu from './VersionMenu';

// The front of the docs, for each version. It's drawn from that version's own menu, so it only
// ever offers pages the version has. Its three panes are the ones in the mark, with the disc
// behind them.

// Each walkthrough as something a reader would say they want. One that isn't here shows under its
// name in the menu.
const jobs = {
  'walkthroughs/find-what-sticks-out': 'Find what makes a page scroll sideways',
  'walkthroughs/try-a-change': 'Try CSS at every width before I touch the file',
  'walkthroughs/test-a-form': 'Test a form without typing in it',
  'walkthroughs/mend-a-link': 'See how a link to my page will look',
  'walkthroughs/work-with-an-agent': 'Let my coding agent see the page',
};

const minor = (version) => version.split('.').slice(0, 2).join('.');

export default function DocsHome() {
  const { version, label } = useDocsVersion();
  const searchUrl = useSearchUrl();
  const searchKeys = useSearchKeys();
  const { frontMatter } = useDoc();
  const { newest } = useDocusaurusContext().siteConfig.customFields;
  const [start, ...groups] = useDocsSidebar().items.filter(({ type }) => type === 'category');
  const walkthroughs = groups.find(({ label }) => label === 'Walkthroughs');
  const guide = groups.filter((group) => group !== walkthroughs);

  const next = version === 'current';
  const mark = next ? 'Next' : minor(version);
  const changed = new Set(frontMatter.changed);
  const pages = (group) => group.items.filter(({ docId }) => docId !== 'README');
  const marked = guide.some((group) => pages(group).some(({ docId }) => changed.has(docId)));

  return (
    <div className="front">
      <header className="front__top">
        <div className="wide">
          <DocVersionBanner />
          <VersionMenu />
          <h1>
            What do you want to see?
          </h1>
          <Link className="ask" to={searchUrl}>
            <svg width="22" height="22" viewBox="0 0 24 24" aria-hidden="true">
              <circle cx="11" cy="11" r="7" />
              <path d="M16.5 16.5 L21 21" />
            </svg>
            <span>Search the docs{newest && ` for ${label}`}</span>
            <kbd>{searchKeys}</kbd>
          </Link>
        </div>
      </header>

      <div className="wide triptych">
        <section className="slab" aria-labelledby="start">
          <Heading as="h2" id="start">
            New here
          </Heading>
          <ul>
            {pages(start).map(({ docId, href, label }) => (
              <li key={docId}>
                <Link to={href}>{label}</Link>
              </li>
            ))}
          </ul>
        </section>

        <section className="slab" aria-labelledby="jobs">
          <Heading as="h2" id="jobs">
            I want to…
          </Heading>
          <ul>
            {walkthroughs.items.map(({ docId, href, label }) => (
              <li key={docId}>
                <Link to={href}>{jobs[docId] || label}</Link>
              </li>
            ))}
          </ul>
          <p>
            All on <Link to={walkthroughs.href}>a practice site</Link> with faults to find.
          </p>
        </section>

        <section className="slab" aria-labelledby="guide">
          <Heading as="h2" id="guide">
            Every part of it
          </Heading>
          {marked && (
            <p>
              <b className="mark">{mark}</b> marks a page that{' '}
              {next ? 'has changed since the newest release.' : 'changed in this release.'}
            </p>
          )}
          <div className="slab__groups">
            {guide.map((group) => (
              <div key={group.label}>
                <h3>{group.label}</h3>
                <ul>
                  {pages(group).map(({ docId, href, label }) => (
                    <li key={docId}>
                      <Link to={href}>{label}</Link>
                      {changed.has(docId) && <b className="mark">{mark}</b>}
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </section>
      </div>

      <p className="wide front__door">
        Wondering why it’s built the way it is? That’s in <Link to="/internals">Internals</Link>.
      </p>
    </div>
  );
}
