import React, { useState } from 'react';
import Link from '@docusaurus/Link';
import { useDoc } from '@docusaurus/plugin-content-docs/client';
import Heading from '@theme/Heading';
import { shortDate } from './dates';

// The front of Internals. The decisions and the research come from the page's front matter, which
// scripts/internals.mjs makes from the files, so a new one shows by itself.
const papers = [
  ['/internals/plan', 'The plan', 'What it’s for, what it will never do, and how fast it has to be.'],
  ['/internals/brand', 'The brand', 'The mark, the colours, the type and the words.'],
  ['/internals/releasing', 'Releasing', 'Versions, the changelog, and how a release is made.'],
];

export default function InternalsHome() {
  const { decisions, research } = useDoc().frontMatter;
  const [area, setArea] = useState('All');
  const areas = ['All', ...new Set(decisions.map((decision) => decision.area))];
  const shown = decisions.filter((decision) => area === 'All' || decision.area === area);
  return (
    <div className="front front--internals">
      <header className="front__top">
        <div className="wide">
          <h1>
            Why it’s built this way
          </h1>
          <p className="front__lede">
            Every decision with its reasons, and the research behind it. You need none of this to use
            the app: <Link to="/docs">the docs</Link> are for that. There’s one copy, and it’s always
            the newest.
          </p>
        </div>
      </header>

      <div className="wide front__body">
        <ul className="papers" aria-label="Where to start">
          {papers.map(([to, title, body]) => (
            <li key={to}>
              <Link to={to}>
                <strong>{title}</strong>
                <span>{body}</span>
              </Link>
            </li>
          ))}
        </ul>

        <section aria-labelledby="log">
          <div className="front__log">
            <Heading as="h2" id="log">
              Decisions
            </Heading>
            <div className="segments" role="group" aria-label="Show decisions about">
              {areas.map((name) => (
                <button key={name} type="button" aria-pressed={name === area} onClick={() => setArea(name)}>
                  {name}
                </button>
              ))}
            </div>
          </div>
          <p className="visually-hidden" role="status">
            {area !== 'All' && `${shown.length} of ${decisions.length} are about ${area}`}
          </p>
          <ol className="log">
            {shown.map(({ to, number, heading, status, date, amended, area: about }) => (
              <li key={number}>
                <Link to={to}>
                  <span className="log__number">{number}</span>
                  <span className="log__title">
                    <strong>{heading.replaceAll('`', '')}</strong>
                    {(status !== 'Accepted' || amended) && (
                      <span>
                        {[status !== 'Accepted' && status, amended && `Changed ${shortDate(amended)}`]
                          .filter(Boolean)
                          .join(', ')}
                      </span>
                    )}
                  </span>
                  <span className="log__area">{about}</span>
                  <span className="log__date">{shortDate(date)}</span>
                </Link>
              </li>
            ))}
          </ol>
        </section>

        <section aria-labelledby="research">
          <Heading as="h2" id="research">
            Research
          </Heading>
          <p>Measured or read before deciding, and kept so that the numbers can be checked.</p>
          <ul className="rows rows--two">
            {research.map(({ to, title, body }) => (
              <li key={to}>
                <Link to={to}>
                  <strong>{title}</strong>
                  <span>{body}</span>
                </Link>
              </li>
            ))}
          </ul>
        </section>
      </div>
    </div>
  );
}
