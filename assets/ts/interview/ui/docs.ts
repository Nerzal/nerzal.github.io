import { element } from '../dom';
import { format, type Labels } from '../labels';
import type { GoDocs } from '../types';

export interface DocPanel {
  readonly names: ReadonlySet<string>;
  open(name: string, trigger: HTMLElement, pinned: boolean): void;
  closeUnpinned(): void;
  close(): void;
}

const hoverDelayMilliseconds = 250;
const closeIcon = '<svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true" focusable="false"><path d="M3.5 3.5l9 9m0-9l-9 9" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" fill="none"/></svg>';

/** One shared panel: a tooltip on hover (fine pointers), a pinned popover on click or tap, a bottom sheet on small screens. */
export function createDocPanel(docs: GoDocs, labels: Labels): DocPanel {
  const title = element('h2', { class: 'iv-doc-title', id: 'iv-doc-title' });
  const signature = element('pre', { class: 'iv-doc-signature' });
  const text = element('div', { class: 'iv-doc-text' });
  const link = element('a', { class: 'iv-doc-link', rel: 'noopener', target: '_blank' }, ['pkg.go.dev']);
  const closeButton = element('button', { type: 'button', class: 'iv-doc-close', 'aria-label': labels.docClose });
  closeButton.innerHTML = closeIcon;
  const panel = element('aside', { class: 'iv-doc-panel', role: 'dialog', 'aria-labelledby': 'iv-doc-title', hidden: true }, [
    element('div', { class: 'iv-doc-head' }, [title, closeButton]),
    signature,
    text,
    link,
  ]);
  document.body.append(panel);

  let trigger: HTMLElement | null = null;
  let pinned = false;
  let closeTimer: number | undefined;

  const cancelClose = (): void => {
    window.clearTimeout(closeTimer);
    closeTimer = undefined;
  };
  const close = (): void => {
    cancelClose();
    panel.hidden = true;
    pinned = false;
    trigger?.setAttribute('aria-expanded', 'false');
  };
  const scheduleCloseUnpinned = (): void => {
    if (pinned) return;
    cancelClose();
    closeTimer = window.setTimeout(() => {
      if (!pinned) close();
    }, 200);
  };
  panel.addEventListener('pointerenter', cancelClose);
  panel.addEventListener('pointerleave', scheduleCloseUnpinned);
  panel.addEventListener('focusout', (event) => {
    const next = event.relatedTarget as Node | null;
    if (!panel.hidden && next !== null && !panel.contains(next) && trigger?.contains(next) !== true) close();
  });
  const closeAndReturnFocus = (): void => {
    const previous = trigger;
    close();
    previous?.focus();
  };
  closeButton.addEventListener('click', closeAndReturnFocus);
  document.addEventListener('keydown', (event) => {
    if (event.key === 'Escape' && !panel.hidden) closeAndReturnFocus();
  });
  document.addEventListener('click', (event) => {
    const target = event.target as Node;
    if (!panel.hidden && !panel.contains(target) && trigger?.contains(target) !== true) close();
  });

  return {
    names: new Set(Object.keys(docs)),
    open(name: string, nextTrigger: HTMLElement, pin: boolean): void {
      const entry = docs[name];
      if (entry === undefined) return;
      cancelClose();
      trigger?.setAttribute('aria-expanded', 'false');
      trigger = nextTrigger;
      pinned = pin;
      title.textContent = entry.title;
      signature.textContent = entry.signature;
      text.replaceChildren(...entry.text.split('\n\n').map((paragraph) => element('p', {}, [paragraph])));
      link.href = entry.url;
      link.setAttribute('aria-label', `${entry.title} – pkg.go.dev`);
      panel.hidden = false;
      nextTrigger.setAttribute('aria-expanded', 'true');
      placeNear(panel, nextTrigger);
      if (pin) closeButton.focus({ preventScroll: true });
    },
    closeUnpinned(): void {
      scheduleCloseUnpinned();
    },
    close,
  };
}

function placeNear(panel: HTMLElement, trigger: HTMLElement): void {
  const rect = trigger.getBoundingClientRect();
  const width = Math.min(panel.offsetWidth, window.innerWidth - 16);
  const left = Math.max(8, Math.min(rect.left, window.innerWidth - width - 8));
  const below = rect.bottom + 8;
  const top = below + panel.offsetHeight > window.innerHeight ? Math.max(8, rect.top - panel.offsetHeight - 8) : below;
  panel.style.setProperty('--iv-doc-left', `${String(Math.round(left))}px`);
  panel.style.setProperty('--iv-doc-top', `${String(Math.round(top))}px`);
}

/** Turns call sites in highlighted code (an identifier directly followed by "(") into documentation buttons. */
/**
 * Turns highlighted call sites with known docs into doc triggers (hover on desktop, tap on phones).
 * Inside a line label (mark-lines) a <button> is not allowed, so the trigger is a focusable span there.
 */
export function linkCallSites(container: HTMLElement, docs: DocPanel, labels: Labels, insideLabel = false): void {
  const candidates = container.querySelectorAll<HTMLSpanElement>('span.nx, span.nf, span.nb, span.fm');
  for (const span of candidates) {
    const name = span.textContent;
    if (!docs.names.has(name) || !(span.nextSibling?.textContent ?? '').startsWith('(')) continue;
    const attributes = {
      class: `iv-doc-call ${span.className}`,
      'aria-label': format(labels.docOpen, { name }),
      'aria-expanded': 'false',
      'aria-haspopup': 'dialog',
    };
    const trigger = insideLabel
      ? element('span', { ...attributes, role: 'button', tabindex: '0' }, [name])
      : element('button', { ...attributes, type: 'button' }, [name]);
    if (insideLabel) {
      trigger.addEventListener('keydown', (event) => {
        if (event.key !== 'Enter' && event.key !== ' ') return;
        event.preventDefault();
        trigger.click();
      });
    }
    wireDocTrigger(trigger, name, docs);
    span.replaceWith(trigger);
  }
}

/** Collects unique documented call-site names in a highlighted code block (used for mark-lines doc chips outside labels). */
export function collectCallSiteDocs(container: HTMLElement, docs: DocPanel): readonly string[] {
  const found: string[] = [];
  const seen = new Set<string>();
  const candidates = container.querySelectorAll<HTMLSpanElement>('span.nx, span.nf, span.nb, span.fm');
  for (const span of candidates) {
    const name = span.textContent;
    if (!docs.names.has(name) || seen.has(name) || !(span.nextSibling?.textContent ?? '').startsWith('(')) continue;
    seen.add(name);
    found.push(name);
  }
  return found;
}

/** Renders a row of real <button> doc triggers outside interactive code labels. */
export function renderDocChips(names: readonly string[], docs: DocPanel, labels: Labels): HTMLElement | null {
  if (names.length === 0) return null;
  const chips = names.map((name) => {
    const btn = element('button', {
      type: 'button',
      class: 'iv-doc-chip',
      'aria-label': format(labels.docOpen, { name }),
      'aria-expanded': 'false',
      'aria-haspopup': 'dialog',
    }, [name]);
    wireDocTrigger(btn, name, docs);
    return btn;
  });
  return element('div', { class: 'iv-doc-bar', role: 'group', 'aria-label': labels.docsUsed }, [
    element('span', { class: 'iv-doc-bar-label' }, [`${labels.docsUsed}:`]),
    ...chips,
  ]);
}

function wireDocTrigger(trigger: HTMLElement, name: string, docs: DocPanel): void {
  let timer: number | undefined;
  trigger.addEventListener('click', (event) => {
    event.preventDefault();
    event.stopPropagation();
    window.clearTimeout(timer);
    docs.open(name, trigger, true);
  });
  trigger.addEventListener('pointerenter', (event) => {
    if (event.pointerType !== 'mouse') return;
    timer = window.setTimeout(() => { docs.open(name, trigger, false); }, hoverDelayMilliseconds);
  });
  trigger.addEventListener('pointerleave', () => {
    window.clearTimeout(timer);
    docs.closeUnpinned();
  });
}
