/** Learning progress, review queue, filtering, and backup on the overview and track pages. */
import { element, readJson } from './dom';
import { localProgressStore, needsReview, type Progress } from './domain/progress';

type ExerciseState = 'done' | 'started' | 'new';
type FilterMode = 'all' | 'open' | 'done' | 'review';

interface CatalogItem {
  readonly key: string;
  readonly title: string;
  readonly url: string;
  readonly track: string;
  readonly level: string;
}

export function exerciseState(progress: Progress): ExerciseState {
  if (progress.bestScore !== undefined) return 'done';
  return progress.results.length > 0 || progress.stepIndex > 0 ? 'started' : 'new';
}

function percent(part: number, whole: number): number {
  return whole === 0 ? 0 : Math.round(part / Math.max(1, whole) * 100);
}

export function fillTemplate(template: string, values: Readonly<Record<string, number>>): string {
  return template.replace(/\{(\w+)\}/g, (match, name: string) => (name in values ? String(values[name]) : match));
}

function keysOf(el: HTMLElement): readonly string[] {
  return (el.dataset['ivKeys'] ?? '').split(' ').filter((key) => key !== '');
}

function markExercise(link: HTMLElement, progress: Progress, labels: DOMStringMap): void {
  const state = exerciseState(progress);
  const review = state !== 'new' && needsReview(progress);
  link.dataset['ivState'] = state;
  link.dataset['ivReview'] = review ? 'true' : 'false';
  if (state === 'new') return;
  const best = progress.bestScore;
  const text = state === 'done' && best !== undefined
    ? fillTemplate(labels['ivDone'] ?? '', { score: best.earned, possible: best.possible })
    : labels['ivStarted'] ?? '';
  const titleEl = link.querySelector('.iv-exercise-title');
  if (titleEl === null) return;
  titleEl.append(' ', element('span', { class: `iv-state iv-state--${state}` }, [text]));
  if (review && (labels['ivReview'] ?? '') !== '') {
    titleEl.append(' ', element('span', { class: 'iv-state iv-state--review' }, [labels['ivReview'] ?? '']));
  }
}

function showSummary(el: HTMLElement, states: readonly ExerciseState[]): void {
  const done = states.filter((state) => state === 'done').length;
  const started = states.filter((state) => state === 'started').length;
  const text = el.querySelector('.iv-learn-text');
  if (text !== null) text.textContent = fillTemplate(el.dataset['ivTemplate'] ?? '', { done, started, total: states.length });
  el.style.setProperty('--iv-done', String(percent(done, states.length)));
  el.style.setProperty('--iv-started', String(percent(done + started, states.length)));
  el.classList.toggle('iv-learn--empty', done + started === 0);
  el.hidden = false;
}

function renderStartStrip(root: HTMLElement, catalog: readonly CatalogItem[], load: (key: string) => Progress): void {
  const host = document.getElementById('iv-start-strip');
  if (host === null || catalog.length === 0) return;
  const labels = root.dataset;
  const withProgress = catalog.map((item) => ({ item, progress: load(item.key) }));

  const started = withProgress
    .filter(({ progress }) => exerciseState(progress) === 'started')
    .sort((a, b) => (b.progress.updatedAt ?? 0) - (a.progress.updatedAt ?? 0));

  const reviewItems = withProgress
    .filter(({ progress }) => exerciseState(progress) === 'done' && needsReview(progress))
    .sort((a, b) => (b.progress.updatedAt ?? 0) - (a.progress.updatedAt ?? 0));

  const blocks: HTMLElement[] = [];

  if (started[0] !== undefined) {
    const first = started[0].item;
    blocks.push(element('div', { class: 'iv-start-card' }, [
      element('span', { class: 'iv-start-label' }, [labels['ivResumeHeading'] ?? 'Continue']),
      element('a', { href: first.url, class: 'iv-button iv-button--primary' }, [`${first.title} →`]),
      element('span', { class: 'iv-exercise-meta' }, [first.track]),
    ]));
  } else if (reviewItems.length === 0) {
    const unseen = withProgress.filter(({ progress }) => exerciseState(progress) === 'new');
    const starter = (
      unseen.find(({ item }) => item.level === 'beginner')
      ?? unseen.find(({ item }) => item.level === 'intermediate')
      ?? unseen[0]
    )?.item;
    if (starter !== undefined) {
      blocks.push(element('div', { class: 'iv-start-card' }, [
        element('span', { class: 'iv-start-label' }, [labels['ivStartHeading'] ?? 'Suggested start']),
        element('a', { href: starter.url, class: 'iv-button iv-button--primary' }, [`${labels['ivStartCta'] ?? 'Start'}: ${starter.title} →`]),
        element('span', { class: 'iv-exercise-meta' }, [starter.track]),
      ]));
    }
  }

  if (reviewItems.length > 0) {
    const top = reviewItems.slice(0, 3);
    blocks.push(element('div', { class: 'iv-review-card' }, [
      element('span', { class: 'iv-start-label' }, [`${labels['ivReviewHeading'] ?? 'Due for review'} (${String(reviewItems.length)})`]),
      element('ul', { class: 'iv-review-links' }, top.map(({ item }) => element('li', {}, [
        element('a', { href: item.url, class: 'link' }, [`${item.title} `, element('span', { class: 'iv-exercise-meta' }, [`(${item.track})`])]),
      ]))),
    ]));
  }

  if (blocks.length > 0) {
    host.replaceChildren(...blocks);
    host.hidden = false;
  }
}

function wireTrackFilters(root: HTMLElement): void {
  const buttons = [...root.querySelectorAll<HTMLButtonElement>('[data-iv-filter]')];
  if (buttons.length === 0) return;
  const emptyNotice = document.getElementById('iv-filter-empty');
  const sections = [...root.querySelectorAll<HTMLElement>('.iv-level-section')];
  const jumpLinks = [...root.querySelectorAll<HTMLAnchorElement>('.iv-jump-links a[href^="#"]')];

  const apply = (mode: FilterMode): void => {
    for (const btn of buttons) btn.setAttribute('aria-pressed', String(btn.dataset['ivFilter'] === mode));
    let visibleCount = 0;
    const visibleIds = new Set<string>();
    for (const section of sections) {
      let sectionVisible = 0;
      for (const li of section.querySelectorAll<HTMLElement>('.iv-exercises > li')) {
        const link = li.querySelector<HTMLElement>('[data-iv-key]');
        const state = link?.dataset['ivState'] ?? 'new';
        const review = link?.dataset['ivReview'] === 'true';
        const match = mode === 'all'
          || (mode === 'open' && state !== 'done')
          || (mode === 'done' && state === 'done')
          || (mode === 'review' && review);
        li.hidden = !match;
        if (match) sectionVisible += 1;
      }
      section.hidden = sectionVisible === 0;
      if (sectionVisible > 0) {
        const headingId = section.getAttribute('aria-labelledby');
        if (headingId !== null) visibleIds.add(headingId);
      }
      visibleCount += sectionVisible;
    }
    for (const jump of jumpLinks) {
      const targetId = jump.getAttribute('href')?.slice(1) ?? '';
      jump.hidden = !visibleIds.has(targetId);
    }
    if (emptyNotice !== null) emptyNotice.hidden = visibleCount > 0;
  };

  for (const btn of buttons) {
    btn.addEventListener('click', () => {
      const mode = btn.dataset['ivFilter'] as FilterMode | undefined;
      if (mode !== undefined) apply(mode);
    });
  }
}

function wireProgressBackup(root: HTMLElement, catalog: readonly CatalogItem[]): void {
  const exportBtn = document.getElementById('iv-progress-export');
  const importInput = document.getElementById('iv-progress-import') as HTMLInputElement | null;
  const resetBtn = document.getElementById('iv-progress-reset');
  const statusEl = document.getElementById('iv-progress-status');
  if (exportBtn === null || importInput === null || resetBtn === null) return;
  const labels = root.dataset;
  const validKeys = new Set(catalog.map((item) => item.key));
  const importStatusKey = 'interview:import-status';
  try {
    const pendingStatus = window.sessionStorage.getItem(importStatusKey);
    if (pendingStatus !== null && statusEl !== null) {
      statusEl.textContent = pendingStatus;
      const details = statusEl.closest('details');
      if (details !== null) details.open = true;
      window.sessionStorage.removeItem(importStatusKey);
    }
  } catch {
    // ignore storage errors
  }

  exportBtn.addEventListener('click', () => {
    const snapshot: Record<string, unknown> = {};
    for (const key of validKeys) {
      const raw = window.localStorage.getItem(key);
      if (raw !== null) {
        try {
          snapshot[key] = JSON.parse(raw) as unknown;
        } catch {
          // skip corrupt entries
        }
      }
    }
    const url = URL.createObjectURL(new Blob([JSON.stringify({ version: 1, progress: snapshot }, null, 2)], { type: 'application/json' }));
    const link = element('a', { href: url, download: 'interview-progress.json' });
    link.click();
    URL.revokeObjectURL(url);
  });

  importInput.addEventListener('change', () => {
    const file = importInput.files?.[0];
    if (file === undefined) return;
    void file.text().then((content) => {
      try {
        const parsed = JSON.parse(content) as { version?: unknown; progress?: unknown };
        if (parsed.version !== 1 || typeof parsed.progress !== 'object' || parsed.progress === null || Array.isArray(parsed.progress)) {
          throw new Error('invalid');
        }
        let count = 0;
        for (const [key, value] of Object.entries(parsed.progress as Record<string, unknown>)) {
          if (!validKeys.has(key)) continue;
          window.localStorage.setItem(key, JSON.stringify(value));
          count += 1;
        }
        const msg = fillTemplate(labels['ivImported'] ?? '{count}', { count });
        try {
          window.sessionStorage.setItem(importStatusKey, msg);
        } catch {
          // ignore
        }
        window.location.reload();
      } catch {
        if (statusEl !== null) statusEl.textContent = labels['ivImportFailed'] ?? 'Import failed.';
      }
    });
    importInput.value = '';
  });

  let armed = false;
  const originalLabel = resetBtn.textContent;
  resetBtn.addEventListener('click', () => {
    if (!armed) {
      armed = true;
      resetBtn.textContent = labels['ivResetConfirm'] ?? 'Really reset?';
      resetBtn.classList.add('iv-button--armed');
      return;
    }
    for (const key of validKeys) {
      try {
        window.localStorage.removeItem(key);
      } catch {
        // ignore
      }
    }
    window.location.reload();
  });
  resetBtn.addEventListener('blur', () => {
    armed = false;
    resetBtn.textContent = originalLabel;
    resetBtn.classList.remove('iv-button--armed');
  });
}

function main(): void {
  const root = document.querySelector<HTMLElement>('.iv');
  if (root === null) return;
  const load = (key: string): Progress => localProgressStore(key).load();
  for (const link of root.querySelectorAll<HTMLElement>('[data-iv-key]')) {
    markExercise(link, load(link.dataset['ivKey'] ?? ''), root.dataset);
  }
  for (const summary of root.querySelectorAll<HTMLElement>('[data-iv-keys]')) {
    showSummary(summary, keysOf(summary).map((key) => exerciseState(load(key))));
  }
  wireTrackFilters(root);
  const catalog = (readJson('iv-catalog') as readonly CatalogItem[] | undefined) ?? [];
  if (catalog.length > 0) {
    renderStartStrip(root, catalog, load);
    wireProgressBackup(root, catalog);
  }
}

main();
