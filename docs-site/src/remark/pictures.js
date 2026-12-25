// A remark plugin for the docs site: pictures that are written as HTML. Docusaurus finds the file of
// a picture in Markdown and stops the build without it, but leaves the address in HTML as it is,
// where it leads nowhere. So the drawings of the mark, from build/icons/, become this site's own
// copies in static/img/, one for each theme, and anything else stops the build.
const fs = require('fs');
const path = require('path');

const own = path.resolve(__dirname, '../../static/img');
const relative = /\s(?:src|srcset)="(?![a-z][a-z0-9+.-]*:|\/)([^"]*)"/gi;

function rewrite(html, baseUrl, from) {
  const picture = /<picture>\s*<source media="\(prefers-color-scheme: dark\)" srcset="([^"]+)">\s*(<img [^>]*>)\s*<\/picture>/g;
  const local = (url) => {
    const name = /^(?:\.\.\/)+build\/icons\/([\w-]+\.svg)$/.exec(url)?.[1];
    return name && fs.existsSync(path.join(own, name)) ? `${baseUrl}img/${name}` : url;
  };
  const made = html.replace(picture, (_, dark, img) => {
    const as = (url, theme) => img.replace(/\ssrc="[^"]*"/, ` src="${local(url)}#gh-${theme}-mode-only"`);
    return as(/\ssrc="([^"]*)"/.exec(img)[1], 'light') + as(dark, 'dark');
  });
  const lost = [...made.matchAll(relative)].map(([, url]) => url);
  if (lost.length > 0) {
    throw new Error(`${from} has a picture in HTML that wouldn't be found on the site: ${lost.join(', ')}. Write it in Markdown.`);
  }
  return made;
}

module.exports = function pictures({ baseUrl }) {
  const walk = (node, from) => {
    if (node.type === 'html') {
      node.value = rewrite(node.value, baseUrl, from);
    }
    for (const child of node.children || []) {
      walk(child, from);
    }
  };
  return (tree, file) => walk(tree, file.path);
};
