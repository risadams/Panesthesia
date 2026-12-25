import React from 'react';
import Navbar from '@theme-original/Navbar';
import WindowRuler from '../../components/WindowRuler';

// The header, with a ruler under it for the window you're reading in, as every pane in the app has.
export default function NavbarWithRuler(props) {
  return (
    <div className="top">
      <Navbar {...props} />
      <WindowRuler />
    </div>
  );
}
