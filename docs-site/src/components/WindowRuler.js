import React, { useEffect, useState } from 'react';

// Where this site's own layout changes. They are the media queries in src/css/, and Docusaurus's
// own at 997.
const marks = [769, 997, 1241];
const numbers = Array.from({ length: 38 }, (_, i) => (i + 1) * 100);

// It says nothing that a reader needs, so a screen reader is spared it.
export default function WindowRuler() {
  const [width, setWidth] = useState(null);
  useEffect(() => {
    // With the scrollbar, as a media query counts it.
    const read = () => setWidth(window.innerWidth);
    read();
    window.addEventListener('resize', read);
    return () => window.removeEventListener('resize', read);
  }, []);
  // A number that another would be drawn over is left out.
  const near = (at) => marks.some((mark) => at > mark - 20 && at < mark + 64) || (width && at > width - 85);
  return (
    <div className="ruler" aria-hidden="true">
      {numbers.map((at) => !near(at) && <span key={at} style={{ left: at }}>{at}</span>)}
      {marks.map((at) => (width === null || at < width - 85) && <b key={at} style={{ left: at }}>{at}</b>)}
      {width && <i>{width}</i>}
    </div>
  );
}
