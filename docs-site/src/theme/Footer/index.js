import React from 'react';
import Link from '@docusaurus/Link';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';

const source = 'https://github.com/risadams/Panesthesia';
const groups = [
  ['Use it', [['Docs', '/docs'], ['Building it', '/docs/guide/install'], ['Walkthroughs', '/docs/walkthroughs']]],
  ['Build on it', [['Internals', '/internals'], ['Source', source], ['Issues', `${source}/issues`]]],
  ['Trust it', [['Privacy', '/docs/privacy'], ["What it doesn't do", '/docs/guide/limits'], ['Security', `${source}/security/policy`]]],
];

export default function Footer() {
  const { newest, year } = useDocusaurusContext().siteConfig.customFields;
  return (
    <footer className="foot">
      <div className="wide">
        <div className="foot__groups">
          <p className="foot__about">Panesthesia is an independent project. It’s free, and its source is open.</p>
          {groups.map(([title, links]) => (
            <nav key={title} aria-label={title}>
              <h2>{title}</h2>
              <ul>
                {links.map(([label, to]) => (
                  <li key={label}>
                    <Link to={to}>{label}</Link>
                  </li>
                ))}
              </ul>
            </nav>
          ))}
        </div>
        <p className="meta">
          © {year} Ris Adams, Apache-2.0{newest && `, version ${newest}`}
        </p>
      </div>
    </footer>
  );
}
