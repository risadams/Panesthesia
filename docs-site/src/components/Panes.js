import React, { useCallback, useEffect, useRef, useState } from 'react';
import clsx from 'clsx';
import useBaseUrl from '@docusaurus/useBaseUrl';

// The idea of the app, running: the practice shop (docs/practice) in three frames, which follow each
// other by element, as panes do. The frames are from this site, so the page can look into them. It's
// a sketch of what the app does and shares no code with it.

const sizes = [
  { name: 'Phone', width: 390, height: 844 },
  { name: 'Tablet', width: 820, height: 1100 },
  { name: 'Laptop', width: 1280, height: 800 },
];
const narrowest = 320;
// Where the shop's CSS changes.
const breaks = [600, 1000];

// What a tour of it points at, one after the other.
const tour = ['.hero .button', '.kites li:nth-child(2)', '#wind table', '.hint', '.hero .button'];
const pause = 2600;

const things = 'a, button, input, select, textarea, tr, h1, h2, h3, p, img, li';
const parts = 'header, main > section, main > h1, main > form, footer';

const everything = (doc) => [...doc.querySelectorAll('*')];

// How far down a page is, as the part at its top and the share of that part that has gone by.
function place(doc) {
  const all = [...doc.querySelectorAll(parts)];
  const part = all.findLastIndex((element) => element.getBoundingClientRect().top <= 0);
  const { top, height } = all[Math.max(part, 0)].getBoundingClientRect();
  return { part: Math.max(part, 0), share: Math.max(0, -top / height) };
}

function goTo(win, { part, share }) {
  const element = win.document.querySelectorAll(parts)[part];
  if (element) {
    const { top, height } = element.getBoundingClientRect();
    win.scrollTo(0, win.scrollY + top + share * height);
  }
}

function scrollToId(win, hash) {
  const target = hash && win.document.querySelector(hash);
  win.scrollTo(0, target ? win.scrollY + target.getBoundingClientRect().top : 0);
}

export default function Panes() {
  const shop = useBaseUrl('/practice/index.html');
  const stage = useRef(null);
  const frames = useRef([]);
  const rings = useRef([]);
  const dots = useRef([]);
  // What is pointed at: the frame it's done in, the element's number on the page, and where in it.
  const now = useRef({ lead: -1, element: -1, x: 0.5, y: 0.5, pointer: null });
  const drag = useRef(null);
  // Where each frame is to be once its next page has loaded.
  const next = useRef([]);
  const [widths, setWidths] = useState(sizes.map(({ width }) => width));
  const [sideways, setSideways] = useState(sizes.map(() => false));
  const [scale, setScale] = useState(0);
  const [touring, setTouring] = useState(false);
  const [touched, setTouched] = useState(false);

  const windows = () => frames.current.map((frame) => frame?.contentWindow);

  // Draws the ring round the same element in each frame, and the dot at the same place in it.
  const draw = useCallback(() => {
    const { element, x, y } = now.current;
    windows().forEach((win, i) => {
      const found = element >= 0 && win?.document && everything(win.document)[element];
      const ring = rings.current[i];
      const dot = dots.current[i];
      if (!ring) {
        return;
      }
      ring.hidden = dot.hidden = !found;
      if (found) {
        const box = found.getBoundingClientRect();
        ring.style.cssText = `left:${box.left - 6}px;top:${box.top - 6}px;width:${box.width + 12}px;height:${box.height + 12}px`;
        dot.style.cssText = `left:${box.left + box.width * x}px;top:${box.top + box.height * y}px`;
      }
    });
  }, []);

  const measure = useCallback(() => {
    setSideways(
      windows().map((win) => {
        const page = win?.document?.scrollingElement;
        return Boolean(page && page.scrollWidth > page.clientWidth + 1);
      }),
    );
    draw();
  }, [draw]);

  // Points at what is under the pointer in one frame.
  const pointAt = useCallback(
    (i, pointer) => {
      const { document } = frames.current[i].contentWindow;
      const target = document.elementFromPoint(pointer.x, pointer.y)?.closest(things);
      const box = target?.getBoundingClientRect();
      Object.assign(now.current, {
        element: target ? everything(document).indexOf(target) : -1,
        x: box ? (pointer.x - box.left) / box.width : 0.5,
        y: box ? (pointer.y - box.top) / box.height : 0.5,
        pointer,
      });
      draw();
    },
    [draw],
  );

  // Listens in a frame, each time it has loaded a page.
  const listen = useCallback(
    (i) => {
      const win = frames.current[i]?.contentWindow;
      const doc = win?.document;
      if (!doc || !win.location.pathname.includes('/practice/') || doc.documentElement.dataset.heard) {
        return;
      }
      doc.documentElement.dataset.heard = 'yes';
      const style = doc.createElement('style');
      style.textContent = 'html{scrollbar-width:none}html::-webkit-scrollbar{display:none}';
      doc.head.append(style);

      const lead = () => {
        now.current.lead = i;
        setTouring(false);
      };
      const point = ({ clientX, clientY }) => pointAt(i, { x: clientX, y: clientY });
      doc.addEventListener('pointermove', (event) => {
        lead();
        point(event);
      });
      doc.addEventListener('wheel', lead, { passive: true });
      doc.addEventListener('keydown', lead);
      doc.documentElement.addEventListener('pointerleave', () => {
        Object.assign(now.current, { element: -1, pointer: null });
        draw();
      });
      win.addEventListener('scroll', () => {
        const { lead, pointer } = now.current;
        if (lead === i) {
          const at = place(doc);
          windows().forEach((other, j) => j !== i && other && goTo(other, at));
          if (pointer) {
            pointAt(i, pointer);
          }
        }
        draw();
      });
      // A link is followed in every frame, without a step in this page's history for each.
      doc.addEventListener('click', (event) => {
        const link = event.target.closest('a');
        if (!link) {
          return;
        }
        event.preventDefault();
        const to = new URL(link.href);
        if (!/\/(index|order)\.html$/.test(to.pathname)) {
          return; // The dead link, and the one that writes a mail.
        }
        Object.assign(now.current, { element: -1, pointer: null });
        // Going to an address with a # would scroll this page as well, so the frame is scrolled
        // by hand, now or once it has loaded.
        windows().forEach((other, j) => {
          if (other.location.pathname !== to.pathname) {
            next.current[j] = to.hash;
            other.location.replace(to.pathname);
          } else {
            scrollToId(other, to.hash);
          }
        });
        draw();
      });
      doc.addEventListener('input', ({ target }) => {
        const element = everything(doc).indexOf(target);
        windows().forEach((other, j) => {
          const twin = j !== i && everything(other.document)[element];
          if (twin && target.type !== 'file') {
            twin.value = target.value;
          }
        });
      });
      doc.addEventListener('submit', (event) => event.preventDefault());
      if (next.current[i]) {
        scrollToId(win, next.current[i]);
        next.current[i] = '';
      }
      measure();
    },
    [draw, measure, pointAt],
  );

  // The frames may have loaded before this did.
  useEffect(() => {
    frames.current.forEach((frame, i) => frame.contentDocument?.readyState === 'complete' && listen(i));
  }, [listen]);

  // The frames are drawn as large as fits, and the CSS says how large that is.
  useEffect(() => {
    const read = () => {
      const frame = frames.current[0]?.parentElement;
      if (!frame) return; // The page is being left, and the frames go before the watching ends.
      setScale(frame.getBoundingClientRect().width / Number(frame.dataset.width));
    };
    const observer = new ResizeObserver(read);
    observer.observe(stage.current);
    read();
    return () => observer.disconnect();
  }, []);

  useEffect(measure, [measure, scale, widths]);

  // The tour starts once, when all of it is in sight, for someone who doesn't mind motion.
  useEffect(() => {
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      return undefined;
    }
    const observer = new IntersectionObserver(
      ([{ isIntersecting }]) => {
        if (isIntersecting) {
          observer.disconnect();
          setTouring(true);
        }
      },
      { threshold: 0.6 },
    );
    observer.observe(stage.current);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    if (!touring) {
      return undefined;
    }
    const timers = [];
    const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const visit = (step) => {
      now.current = { lead: -1, element: -1, x: 0.9, y: 0.85, pointer: null };
      draw();
      windows().forEach((win) => {
        const found = win?.document?.querySelector(tour[step]);
        if (found) {
          const { top, height } = found.getBoundingClientRect();
          win.scrollTo({ top: win.scrollY + top - (win.innerHeight - height) / 2, behavior: still ? 'auto' : 'smooth' });
        }
      });
      timers.push(
        setTimeout(() => {
          const doc = windows()[0]?.document;
          now.current.element = doc ? everything(doc).indexOf(doc.querySelector(tour[step])) : -1;
          draw();
        }, 700),
        setTimeout(() => (step + 1 < tour.length ? visit(step + 1) : setTouring(false)), pause),
      );
    };
    // It's a tour of the front page, so it goes back there first.
    windows().forEach((win) => !win?.location.pathname.endsWith('index.html') && win?.location.replace(shop));
    timers.push(setTimeout(() => visit(0), 600));
    return () => timers.forEach(clearTimeout);
  }, [touring, draw, shop]);

  const resize = (i, width) => {
    setTouring(false);
    setTouched(true);
    setWidths((all) => all.map((was, j) => (j === i ? Math.round(Math.min(sizes[i].width, Math.max(narrowest, width))) : was)));
  };
  const keys = (i, event) => {
    const by = { ArrowLeft: -10, ArrowDown: -10, ArrowRight: 10, ArrowUp: 10, PageDown: -100, PageUp: 100, Home: -9999, End: 9999 }[event.key];
    if (by) {
      event.preventDefault();
      resize(i, widths[i] + by);
    }
  };

  return (
    <div className={clsx('panes', drag.current && 'panes--held')} ref={stage}>
      <div className="panes__row">
        {sizes.map(({ name, width, height }, i) => (
          <figure key={name} className={clsx('pane', sideways[i] && 'pane--sideways')} style={{ '--w': width, '--h': height, '--now': widths[i] }}>
            <figcaption>
              {name} <span>{widths[i]}</span>
            </figcaption>
            <div className="pane__box">
              <div className="pane__ruler">
                {breaks.map((at) => at < widths[i] && <b key={at} style={{ '--at': at }}>{at}</b>)}
                <button
                  type="button"
                  role="slider"
                  className="pane__dot"
                  aria-label={`Width of the ${name.toLowerCase()} pane`}
                  aria-valuemin={narrowest}
                  aria-valuemax={width}
                  aria-valuenow={widths[i]}
                  onKeyDown={(event) => keys(i, event)}
                  onPointerDown={(event) => {
                    event.currentTarget.setPointerCapture(event.pointerId);
                    drag.current = { x: event.clientX, width: widths[i] };
                    resize(i, widths[i]);
                  }}
                  onPointerMove={(event) =>
                    drag.current && resize(i, drag.current.width + (event.clientX - drag.current.x) / scale)
                  }
                  onLostPointerCapture={() => {
                    drag.current = null;
                    setWidths((all) => [...all]);
                  }}
                />
                {i === 1 && !touched && <span className="hand pane__hint" aria-hidden="true">drag me</span>}
              </div>
              <div className="pane__page" data-width={widths[i]}>
                <iframe
                  ref={(frame) => {
                    frames.current[i] = frame;
                  }}
                  src={shop}
                  title={`The practice shop, ${widths[i]} wide`}
                  tabIndex={i === 0 ? undefined : -1}
                  style={{ width: widths[i], height, transform: `scale(${scale})`, visibility: scale ? 'visible' : 'hidden' }}
                  onLoad={() => listen(i)}
                />
                <div className="pane__over" style={{ transform: `scale(${scale})`, '--k': scale || 1 }} aria-hidden="true">
                  <span className="pane__ring" hidden ref={(ring) => { rings.current[i] = ring; }} />
                  <span className="pane__point" hidden ref={(dot) => { dots.current[i] = dot; }} />
                </div>
              </div>
            </div>
            <p className="pane__says" role="status">{sideways[i] && 'Scrolls sideways'}</p>
          </figure>
        ))}
      </div>
      <p className="panes__about">
        <span>
          Running on this page: a made-up kite shop, in frames that follow each other.{' '}
          <span className="with-pointer">Point, scroll or press in one.</span>{' '}
          Drag the tablet’s rose dot below 600, and its layout changes and breaks.
        </span>
        <button type="button" className="button-plain" onClick={() => setTouring(!touring)}>
          {touring ? 'Stop the tour' : 'Take a tour'}
        </button>
      </p>
    </div>
  );
}
