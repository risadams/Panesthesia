import React from 'react';
import Link from '@docusaurus/Link';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import CodeBlock from '@theme/CodeBlock';
import Layout from '@theme/Layout';
import Panes from '../components/Panes';
import Tools from '../components/Tools';

const source = 'https://github.com/risadams/Panesthesia';

const never = [
  ['Send anything home', 'No account, no telemetry, no cloud service. The browser it drives is kept as quiet.'],
  ['Hand a page your files', 'A page that asks for one gets a sample. Downloads are stopped, and you’re told their names.'],
  ['Touch your everyday browser', 'It uses the Chrome or Edge you have, with a profile of its own.'],
  ['Download a model', 'Not for itself, and not when a page asks the browser for one.'],
];

export default function Home() {
  const { newest } = useDocusaurusContext().siteConfig.customFields;
  return (
    <Layout description="A desktop browser for people who make websites. It opens your page at every width side by side, and what you do in one pane happens in all of them.">
      <main className="home">
        <section className="opening wide">
          <h1>
            Stop resizing the window to see <span className="breaks">what breaks</span>
          </h1>
          <div className="opening__side">
            <p>
              Panesthesia is a desktop browser for people who make websites. It opens your page at every
              width, side by side. What you do in one happens in all of them.
            </p>
            <p className="buttons">
              <Link className="button-main" to={newest ? `${source}/releases/latest` : '/docs/guide/install'}>
                {newest ? `Get version ${newest}` : 'Build it'}
              </Link>
              <Link className="button-plain" to="/docs">
                Read the docs
              </Link>
            </p>
            {!newest && <p className="opening__state">It’s an alpha. There are no installers yet, so you build it from source.</p>}
          </div>
        </section>

        <section className="stage" aria-label="Three panes that move together">
          <div className="wide">
            <Panes />
          </div>
        </section>

        <section className="wide" aria-labelledby="tools">
          <h2 id="tools">The tools look at every pane</h2>
          <p className="lede">
            An everyday browser’s tools see one size at a time. These see all of them, and tell you where they
            differ.
          </p>
          <Tools />
        </section>

        <section className="agent" aria-labelledby="agent">
          <div className="wide agent__in">
            <div>
              <h2 id="agent">Your coding agent can look too</h2>
              <p className="lede">
                Turn it on, run one command, and an agent such as Claude Code can see the page at every
                width instead of guessing from your source. You watch what it does, as it does it.
              </p>
              <CodeBlock language="bash">
                {'claude mcp add --transport http panesthesia \\\n  http://127.0.0.1:… --header "Authorization: Bearer …"'}
              </CodeBlock>
              <p>
                <Link to="/docs/guide/agent">What it can do, and what it has to ask</Link>
              </p>
            </div>
            <ul className="agent__rules">
              <li>
                <strong>It’s off</strong> until you turn it on, and one press stops it.
              </li>
              <li>
                <strong>It tries CSS</strong> in the panes. You keep each change or undo it, and no file is
                touched.
              </li>
              <li>
                <strong>It asks</strong> before it presses or types on a site, and before it opens another.
              </li>
              <li>
                <strong>It’s yours.</strong> Panesthesia has no agent of its own and never calls a model.
              </li>
            </ul>
          </div>
        </section>

        <section className="wide" aria-labelledby="never">
          <h2 id="never">What it will never do</h2>
          <dl className="never">
            {never.map(([title, body]) => (
              <div key={title}>
                <dt>{title}</dt>
                <dd>{body}</dd>
              </div>
            ))}
          </dl>
          <p>
            It isn’t an everyday browser, and it draws with Chromium only. The docs have{' '}
            <Link to="/docs/guide/limits">the whole list of what it doesn’t do</Link>.
          </p>
        </section>

        <section className="wide build" aria-labelledby="build">
          <div>
            <h2 id="build">Try it on a shop that’s broken on purpose</h2>
            <p className="lede">
              The kite shop above comes with the source, and five short walkthroughs go with it. Build the
              app, open the folder, and find out why the phones scroll sideways.
            </p>
            <p className="buttons">
              <Link className="button-plain" to="/docs/walkthroughs">
                Walkthroughs
              </Link>
              <Link className="button-plain" to={source}>
                Source on GitHub
              </Link>
            </p>
          </div>
          <CodeBlock language="bash">
            {`git clone ${source}.git\ncd Panesthesia\ngo install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0\nwails3 build`}
          </CodeBlock>
        </section>
      </main>
    </Layout>
  );
}
