// A remark plugin for the docs site: keys that are pressed together stay on one line. They are put
// in a span, and src/css/custom.css does the rest. Nothing is added to the words, because the search
// would no longer find "ctrl+k".
const html = (value) => ({ type: 'html', value });

function walk(node) {
  const children = node.children || [];
  const is = (at, value) => children[at]?.value === value;
  const together = (at) => is(at, '</kbd>') && is(at + 1, '+') && is(at + 2, '<kbd>');
  const made = [];
  for (let at = 0; at < children.length; at++) {
    let end = at;
    if (is(at, '<kbd>') && is(at + 2, '</kbd>')) {
      end = at + 2;
      while (together(end) && is(end + 4, '</kbd>')) {
        end += 4;
      }
    }
    const some = children.slice(at, end + 1);
    made.push(...(some.length > 3 ? [html('<span class="keys">'), ...some, html('</span>')] : some));
    at = end;
  }
  made.forEach(walk);
  if (node.children) {
    node.children = made;
  }
}

module.exports = () => walk;
