import React, { useEffect } from 'react';
import { useHistory } from '@docusaurus/router';
import Link from '@docusaurus/Link';
import useBaseUrl from '@docusaurus/useBaseUrl';
import { useSearchKeys, useSearchUrl } from '../../components/search';

// The header's way to the search page, and the keys for it: Ctrl+K, or ⌘K on a Mac.
export default function SearchBar() {
  const history = useHistory();
  const url = useSearchUrl();
  const address = useBaseUrl(url); // A link adds the site's own folder, and the history doesn't.
  const keys = useSearchKeys();

  useEffect(() => {
    const press = (event) => {
      if (event.key.toLowerCase() !== 'k' || !(event.ctrlKey || event.metaKey) || event.shiftKey || event.altKey) {
        return;
      }
      event.preventDefault();
      const box = document.getElementById('search-words');
      if (box) {
        box.select();
      } else {
        history.push(address);
      }
    };
    document.addEventListener('keydown', press);
    return () => document.removeEventListener('keydown', press);
  }, [history, address]);

  return (
    <Link className="find" to={url} aria-label="Search" aria-keyshortcuts="Control+K Meta+K">
      <svg width="18" height="18" viewBox="0 0 24 24" aria-hidden="true">
        <circle cx="11" cy="11" r="7" />
        <path d="M16.5 16.5 L21 21" />
      </svg>
      <span>Search</span>
      <kbd>{keys}</kbd>
    </Link>
  );
}
