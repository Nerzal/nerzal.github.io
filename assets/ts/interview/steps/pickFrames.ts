import { element } from '../dom';
import { attemptScore, evaluateLevers } from '../domain/evaluate';
import { format, plural } from '../labels';
import type { FlameFrame, FlameProfile, PickFramesStep } from '../types';
import type { StepContext, StepRenderer } from './context';
import { actions, button, createFeedback, shortcutKbd } from './shared';

interface PlacedFrame {
  readonly frame: FlameFrame;
  readonly offset: number;
  readonly depth: number;
}

/** Lays frames out like `go tool pprof -http` (icicle): callers on top, children left to right by cost. */
export function layoutFrames(profile: FlameProfile): readonly PlacedFrame[] {
  const childrenOf = new Map<string | null, FlameFrame[]>();
  for (const frame of profile.frames) {
    const siblings = childrenOf.get(frame.parent) ?? [];
    siblings.push(frame);
    childrenOf.set(frame.parent, siblings);
  }
  const placed: PlacedFrame[] = [];
  const place = (parent: string | null, offset: number, depth: number): void => {
    let cursor = offset;
    const children = [...(childrenOf.get(parent) ?? [])].sort((left, right) => right.seconds - left.seconds);
    for (const child of children) {
      placed.push({ frame: child, offset: cursor, depth });
      place(child.id, cursor, depth + 1);
      cursor += child.seconds;
    }
  };
  place(null, 0, 0);
  return placed;
}

function shortName(name: string): string {
  const lastSlash = name.lastIndexOf('/');
  return lastSlash === -1 ? name : name.slice(lastSlash + 1);
}

function percent(part: number, whole: number): string {
  return (part / whole * 100).toFixed(2);
}

export const renderPickFrames: StepRenderer<PickFramesStep> = (step, context) => {
  const profile = context.profile;
  if (profile === undefined) throw new Error(`step ${step.id}: profile ${step.profile} is not embedded`);
  const { labels } = context;
  const unit = profile.unit ?? labels.seconds;
  const flameAriaLabel = profile.unit === undefined ? labels.flameLabel : labels.flameLabelGeneric;
  const selected = new Set<string>();
  const triggers: HTMLButtonElement[] = [];
  const feedback = createFeedback(context);
  const statusLine = element('p', { class: 'iv-selection-status' });
  const inspector = element('p', { class: 'iv-flame-inspector', 'aria-live': 'polite' }, [labels.flameInspectorEmpty]);
  const hintList = element('ul', { class: 'iv-hints', hidden: true });
  let attempts = 0;

  const clearButton = element('button', { type: 'button', class: 'iv-button iv-button--ghost', hidden: true }, [labels.clearSelection]);
  clearButton.addEventListener('click', () => {
    selected.clear();
    for (const trigger of triggers) {
      trigger.setAttribute('aria-pressed', 'false');
      trigger.classList.remove('iv-frame--matched', 'iv-frame--extra');
    }
    updateSelectionStatus();
    feedback.markStale();
  });

  const updateSelectionStatus = (): void => {
    statusLine.textContent = format(labels.selectedCount, { selected: selected.size, total: step.levers.length });
    clearButton.hidden = selected.size < 2;
  };

  const toggle = (id: string): void => {
    if (selected.has(id)) selected.delete(id); else selected.add(id);
    for (const trigger of triggers) {
      if (trigger.dataset['frame'] === id) {
        trigger.setAttribute('aria-pressed', String(selected.has(id)));
        trigger.classList.remove('iv-frame--matched', 'iv-frame--extra');
      }
    }
    updateSelectionStatus();
    feedback.markStale();
  };

  const frameButton = (frame: FlameFrame, className: string, children: readonly (Node | string)[]): HTMLButtonElement => {
    const share = `${percent(frame.seconds, profile.totalSeconds)} %`;
    const detail = `${frame.name} — ${frame.seconds.toFixed(2)} ${unit} (${share})`;
    const created = element('button', {
      type: 'button',
      class: `${className} ${frame.own ? 'iv-frame--own' : 'iv-frame--runtime'}`,
      'aria-pressed': 'false',
      'aria-label': `${frame.name}, ${frame.seconds.toFixed(2)} ${unit} (${share})`,
      title: `${frame.name}\n${frame.seconds.toFixed(2)} ${unit} (${share})`,
      'data-frame': frame.id,
    }, children);
    created.addEventListener('click', () => { toggle(frame.id); });
    const showDetail = (): void => { inspector.textContent = detail; };
    created.addEventListener('pointerenter', showDetail);
    created.addEventListener('focus', showDetail);
    triggers.push(created);
    return created;
  };

  const placed = layoutFrames(profile);
  const depth = Math.max(0, ...placed.map((item) => item.depth)) + 1;
  const icicle = element('div', { class: 'iv-flame', role: 'group', 'aria-label': flameAriaLabel }, placed.map((item) => {
    const width = Number(percent(item.frame.seconds, profile.totalSeconds));
    const frameElement = frameButton(item.frame, 'iv-frame', [width >= 2.5 ? shortName(item.frame.name) : '']);
    frameElement.style.setProperty('--x', percent(item.offset, profile.totalSeconds));
    frameElement.style.setProperty('--w', String(width));
    frameElement.style.setProperty('--d', String(item.depth));
    return frameElement;
  }));
  icicle.style.setProperty('--rows', String(depth));

  const list = element('ul', { class: 'iv-flame-list', role: 'group', 'aria-label': flameAriaLabel }, placed.map((item) => {
    const bar = element('span', { class: 'iv-flame-bar' });
    bar.style.setProperty('--w', percent(item.frame.seconds, profile.totalSeconds));
    const row = element('li', { class: 'iv-flame-item' }, [frameButton(item.frame, 'iv-frame-row', [
      element('span', { class: 'iv-frame-name' }, [shortName(item.frame.name)]),
      element('span', { class: 'iv-frame-seconds' }, [`${item.frame.seconds.toFixed(2)} ${unit}`]),
      bar,
    ])]);
    row.style.setProperty('--d', String(item.depth));
    return row;
  }));

  let forceList = false;
  const viewToggle = element('button', { type: 'button', class: 'iv-button iv-button--ghost iv-flame-toggle', 'aria-pressed': 'false' }, [labels.flameViewList]);
  viewToggle.addEventListener('click', () => {
    forceList = !forceList;
    stepContainer.classList.toggle('iv-step--frames-list', forceList);
    viewToggle.setAttribute('aria-pressed', String(forceList));
    viewToggle.textContent = forceList ? labels.flameViewGraph : labels.flameViewList;
  });

  const originalView = pprofOriginal(step, profile.command, context);
  const checkButton = button(labels.check, 'primary', () => { check(); });
  checkButton.append(' ', shortcutKbd(labels.shortcutHint));
  const revealButton = button(labels.reveal, 'secondary', () => { finish(true, true); });
  revealButton.hidden = true;
  updateSelectionStatus();

  function check(): void {
    if (selected.size === 0) {
      feedback.show(labels.nothingSelected, 'neutral');
      return;
    }
    attempts += 1;
    const evaluation = evaluateLevers(step.levers, selected);
    if (evaluation.solved) {
      finish(false, true);
      return;
    }
    const matchedFrames = new Set(
      step.levers
        .filter((lever) => evaluation.foundLeverIds.includes(lever.id))
        .flatMap((lever) => lever.frames),
    );
    const extraSet = new Set(evaluation.extraFrames);
    for (const trigger of triggers) {
      const id = trigger.dataset['frame'] ?? '';
      trigger.classList.toggle('iv-frame--matched', selected.has(id) && matchedFrames.has(id));
      trigger.classList.toggle('iv-frame--extra', attempts >= 2 && extraSet.has(id));
    }
    const parts = [format(labels.foundLevers, { found: evaluation.foundLeverIds.length, total: step.levers.length })];
    if (evaluation.extraFrames.length > 0) parts.push(plural(evaluation.extraFrames.length, labels.extraFrameOne, labels.extraFrames));
    feedback.show(parts.join(' '), 'bad');
    const hints = step.hints.filter((hint) => hint.frames.some((frame) => selected.has(frame)));
    hintList.replaceChildren(...hints.map((hint) => element('li', {}, [context.text(hint.text)])));
    hintList.hidden = hints.length === 0;
    revealButton.hidden = attempts < step.revealAfterAttempts;
  }

  function finish(revealed: boolean, record: boolean): void {
    const leverFrames = new Set(step.levers.flatMap((lever) => lever.frames));
    for (const trigger of triggers) {
      const id = trigger.dataset['frame'] ?? '';
      const isLever = leverFrames.has(id);
      const wasPicked = selected.has(id);
      trigger.classList.remove('iv-frame--matched', 'iv-frame--extra');
      trigger.disabled = true;
      trigger.setAttribute('aria-pressed', String(isLever));
      const baseLabel = trigger.getAttribute('aria-label') ?? '';
      if (isLever) {
        trigger.classList.add('iv-frame--lever');
        trigger.setAttribute('aria-label', `${baseLabel}, ${labels.statusCorrect}`);
      } else if (wasPicked) {
        trigger.classList.add('iv-frame--miss');
        trigger.setAttribute('aria-label', `${baseLabel}, ${labels.statusExtra}`);
      }
    }
    hintList.replaceChildren(...step.levers.map((lever) => element('li', {}, [context.text(lever.note)])));
    hintList.hidden = false;
    originalView.hidden = originalView.childElementCount === 0;
    statusLine.hidden = true;
    clearButton.hidden = true;
    checkButton.hidden = true;
    revealButton.hidden = true;
    if (record) {
      const doneMessage = revealed
        ? labels.revealed
        : attempts > 1 ? format(labels.allFoundAttempts, { attempts }) : labels.allFound;
      feedback.show(doneMessage, revealed ? 'neutral' : 'good', true);
      context.complete({ stepId: step.id, earned: attemptScore(step.levers.length, attempts, revealed), possible: step.levers.length });
    }
  }

  const stepContainer = element('div', { class: 'iv-step iv-step--frames' }, [
    element('p', { class: 'iv-source' }, [`$ ${profile.command}`]),
    topTable(profile, context),
    element('div', { class: 'iv-flame-bar-head' }, [
      element('div', { class: 'iv-flame-legend' }, [
        element('span', { class: 'iv-swatch iv-frame--own' }), labels.ownCode,
        element('span', { class: 'iv-swatch iv-frame--runtime' }), labels.runtimeCode,
      ]),
      viewToggle,
    ]),
    icicle,
    list,
    inspector,
    statusLine,
    feedback.element,
    hintList,
    originalView,
    actions(checkButton, revealButton, clearButton),
  ]);

  if (context.results.has(step.id)) {
    finish(true, false);
  }

  return stepContainer;
};

/** The real pprof call graph and the raw profile, revealed after the step so they do not give the answer away. */
function pprofOriginal(step: PickFramesStep, command: string, context: StepContext): HTMLElement {
  const graphUrl = step.pprofGraph === undefined ? undefined : context.assetUrl(step.pprofGraph);
  const fileUrl = step.pprofFile === undefined ? undefined : context.assetUrl(step.pprofFile);
  const fileName = step.pprofFile?.split('/').pop() ?? '';
  const graph = graphUrl === undefined ? null : element('a', { href: graphUrl, target: '_blank', rel: 'noopener', class: 'iv-pprof-graph' }, [
    element('img', { src: graphUrl, alt: context.labels.pprofGraphAlt, loading: 'lazy' }),
  ]);
  const download = fileUrl === undefined ? null : element('p', { class: 'iv-pprof-download' }, [
    element('a', { href: fileUrl, download: fileName }, [format(context.labels.pprofDownload, { file: fileName })]),
    element('code', {}, [`go tool pprof -http=:8080 ${fileName}`]),
  ]);
  const children = [graph, download].filter((child) => child !== null);
  return element('figure', { class: 'iv-pprof-original', hidden: true }, children.length === 0 ? [] : [
    element('figcaption', {}, [context.labels.pprofOriginal]),
    element('p', { class: 'iv-source' }, [`$ ${command}`]),
    ...children,
  ]);
}

function topTable(profile: FlameProfile, context: StepContext): HTMLElement {
  const columns = ['flat', 'flat%', 'cum', 'cum%', ''];
  return element('figure', { class: 'iv-table' }, [
    element('figcaption', {}, [context.labels.topTable]),
    element('div', { class: 'iv-table-scroll', tabindex: '0', role: 'region', 'aria-label': context.labels.topTable }, [
      element('table', {}, [
        element('thead', {}, [element('tr', {}, columns.map((column) => element('th', { scope: 'col' }, [column])))]),
        element('tbody', {}, profile.top.map((row) => element('tr', {}, [
          element('td', {}, [row.flat]), element('td', {}, [row.flatPercent]),
          element('td', {}, [row.cum]), element('td', {}, [row.cumPercent]),
          element('td', { class: 'iv-fn' }, [row.name]),
        ]))),
      ]),
    ]),
  ]);
}
