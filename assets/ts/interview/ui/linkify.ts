/** Turns URLs and site blog paths in exercise prose into links; exercise texts are plain strings without markup. */
const linkPattern = /https?:\/\/[^\s"<>]+|\/(?:de\/)?blog\/[a-z0-9-]+\//g;
const trailingPunctuation = /[).,:;!?]+$/;
const skipped = 'a, pre, code, svg, button, textarea, .chroma';

export function linkTarget(match: string): string {
  return match.replace(trailingPunctuation, '');
}

function linkedFragment(text: string): DocumentFragment | null {
  const fragment = document.createDocumentFragment();
  let last = 0;
  for (const match of text.matchAll(linkPattern)) {
    const href = linkTarget(match[0]);
    fragment.append(text.slice(last, match.index));
    const link = document.createElement('a');
    link.href = href;
    link.textContent = href;
    if (href.startsWith('http')) {
      link.target = '_blank';
      link.rel = 'noopener';
    }
    fragment.append(link);
    last = match.index + href.length;
  }
  if (last === 0) return null;
  fragment.append(text.slice(last));
  return fragment;
}

export function linkifyText(container: HTMLElement): void {
  const walker = document.createTreeWalker(container, NodeFilter.SHOW_TEXT);
  const textNodes: Text[] = [];
  for (let node = walker.nextNode(); node !== null; node = walker.nextNode()) {
    if (node.parentElement?.closest(skipped) === null) textNodes.push(node as Text);
  }
  for (const node of textNodes) {
    const fragment = linkedFragment(node.data);
    if (fragment !== null) node.replaceWith(fragment);
  }
}
