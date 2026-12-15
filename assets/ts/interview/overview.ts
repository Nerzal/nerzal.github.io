/** Learning progress, Option B level filter, 1-click track starts, review queue, and backup on overview/track pages. */
import { element, readJson } from './dom';
import { localProgressStore, needsReview, type Progress } from './domain/progress';

type ExerciseState = 'done' | 'started' | 'new';
type FilterMode = 'all' | 'open' | 'done' | 'review';
type LevelFilter = 'all' | 'beginner' | 'intermediate' | 'expert';

interface CatalogItem {
  readonly key: string;
  readonly title: string;
  readonly url: string;
  readonly track: string;
  readonly trackUrl: string;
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

/** Hide empty 0/N progress bars on first visit so they don't clutter the layout; show them as soon as progress exists. */
function showSummary(el: HTMLElement, states: readonly ExerciseState[]): void {
  const done = states.filter((state) => state === 'done').length;
  const started = states.filter((state) => state === 'started').length;
  if (done + started === 0) {
    el.hidden = true;
    return;
  }
  const text = el.querySelector('.iv-learn-text');
  if (text !== null) text.textContent = fillTemplate(el.dataset['ivTemplate'] ?? '', { done, started, total: states.length });
  el.style.setProperty('--iv-done', String(percent(done, states.length)));
  el.style.setProperty('--iv-started', String(percent(done + started, states.length)));
  el.hidden = false;
}

/** Compact 1-line resume / review strip — shown only for returning users who have started or review-flagged exercises. */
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
    blocks.push(element('div', { class: 'iv-resume-bar' }, [
      element('div', { class: 'iv-resume-info' }, [
        element('span', { class: 'iv-state iv-state--done' }, [labels['ivResumeHeading'] ?? 'Continue']),
        element('strong', {}, [first.title]),
        element('span', { class: 'iv-exercise-meta' }, [`(${first.track})`]),
      ]),
      element('a', { href: first.url, class: 'iv-button iv-button--primary iv-resume-btn' }, [labels['ivTrackContinue'] ?? 'Continue →']),
    ]));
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

/** Option B: Global level filter on /interview/ retargets every track card's 1-click Start/Continue CTA and count. */
function wireOverviewLevelFilter(root: HTMLElement, catalog: readonly CatalogItem[], load: (key: string) => Progress): void {
  const buttons = [...root.querySelectorAll<HTMLButtonElement>('[data-iv-level-filter]')];
  const cards = [...root.querySelectorAll<HTMLElement>('.iv-track-card[data-iv-track]')];
  if (cards.length === 0) return;
  const labels = root.dataset;
  const startLabel = labels['ivTrackStart'] ?? 'Start →';
  const continueLabel = labels['ivTrackContinue'] ?? 'Continue →';
  const browseTemplate = labels['ivTrackBrowse'] ?? 'All {count}';

  const byTrack = new Map<string, readonly { item: CatalogItem; progress: Progress }[]>();
  for (const card of cards) {
    const trackUrl = card.dataset['ivTrack'] ?? '';
    byTrack.set(
      trackUrl,
      catalog.filter((item) => item.trackUrl === trackUrl).map((item) => ({ item, progress: load(item.key) })),
    );
  }

  const applyLevel = (level: LevelFilter): void => {
    for (const btn of buttons) btn.setAttribute('aria-pressed', String(btn.dataset['ivLevelFilter'] === level));
    for (const card of cards) {
      const trackUrl = card.dataset['ivTrack'] ?? '';
      const allInTrack = byTrack.get(trackUrl) ?? [];
      const matching = level === 'all' ? allInTrack : allInTrack.filter(({ item }) => item.level === level);
      const countBadge = card.querySelector<HTMLElement>('[data-iv-track-count]');
      const startLink = card.querySelector<HTMLAnchorElement>('[data-iv-track-start]');
      const browseLink = card.querySelector<HTMLAnchorElement>('.iv-track-browse');

      if (countBadge !== null) countBadge.textContent = String(matching.length);
      card.classList.toggle('iv-track-card--empty', matching.length === 0);

      if (browseLink !== null) {
        if (matching.length === 0) {
          browseLink.textContent = fillTemplate(browseTemplate, { count: allInTrack.length });
          browseLink.href = trackUrl;
        } else {
          browseLink.textContent = fillTemplate(browseTemplate, { count: matching.length });
          browseLink.href = level === 'all' ? trackUrl : `${trackUrl}#${level}`;
        }
      }

      if (startLink !== null) {
        if (matching.length === 0) {
          startLink.removeAttribute('href');
          startLink.setAttribute('aria-disabled', 'true');
          startLink.tabIndex = -1;
          startLink.textContent = startLabel;
        } else {
          startLink.removeAttribute('aria-disabled');
          startLink.removeAttribute('tabindex');
          const startedEntry = matching
            .filter(({ progress }) => exerciseState(progress) === 'started')
            .sort((a, b) => (b.progress.updatedAt ?? 0) - (a.progress.updatedAt ?? 0))[0];
          const unseenEntry = matching.find(({ progress }) => exerciseState(progress) === 'new');
          const target = startedEntry ?? unseenEntry ?? matching[0];
          const hasProgress = matching.some(({ progress }) => exerciseState(progress) !== 'new');
          if (target !== undefined) {
            startLink.href = target.item.url;
            startLink.title = target.item.title;
          }
          startLink.textContent = hasProgress && unseenEntry !== undefined ? continueLabel : startedEntry !== undefined ? continueLabel : startLabel;
        }
      }
    }
  };

  for (const btn of buttons) {
    btn.addEventListener('click', () => {
      const level = btn.dataset['ivLevelFilter'] as LevelFilter | undefined;
      if (level !== undefined) applyLevel(level);
    });
  }
  applyLevel('all');
}

/** Updates the track page's header CTA to point to the first started or unseen exercise in that track. */
function wireTrackNextCta(root: HTMLElement): void {
  const cta = document.getElementById('iv-track-next-cta') as HTMLAnchorElement | null;
  if (cta === null) return;
  const links = [...root.querySelectorAll<HTMLAnchorElement>('.iv-exercise-link[data-iv-key]')];
  const started = links.find((link) => link.dataset['ivState'] === 'started');
  const unseen = links.find((link) => link.dataset['ivState'] === 'new');
  const target = started ?? unseen ?? links[0];
  if (target !== undefined) {
    cta.href = target.href;
    const title = target.querySelector('.iv-exercise-title')?.textContent;
    if (title !== undefined && title !== '') cta.title = title;
  }
}

function wireTrackFilters(root: HTMLElement): void {
  const buttons = [...root.querySelectorAll<HTMLButtonElement>('[data-iv-filter]')];
  if (buttons.length === 0) return;
  const emptyNotice = document.getElementById('iv-filter-empty');
  const resetFilterBtn = document.getElementById('iv-filter-reset');
  const sections = [...root.querySelectorAll<HTMLElement>('.iv-level-section')];
  const jumpLinks = [...root.querySelectorAll<HTMLAnchorElement>('.iv-jump-links a[href^="#"]')];
  const allLinks = [...root.querySelectorAll<HTMLElement>('.iv-exercises > li [data-iv-key]')];
  const counts: Readonly<Record<FilterMode, number>> = {
    all: allLinks.length,
    open: allLinks.filter((el) => (el.dataset['ivState'] ?? 'new') !== 'done').length,
    done: allLinks.filter((el) => el.dataset['ivState'] === 'done').length,
    review: allLinks.filter((el) => el.dataset['ivReview'] === 'true').length,
  };
  for (const btn of buttons) {
    const mode = btn.dataset['ivFilter'] as FilterMode | undefined;
    if (mode !== undefined) btn.textContent = `${btn.textContent} (${String(counts[mode])})`;
  }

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
    if (emptyNotice !== null) {
      emptyNotice.hidden = visibleCount > 0;
      const msgEl = emptyNotice.querySelector<HTMLElement>('.iv-answer-hint');
      if (msgEl !== null && visibleCount === 0) {
        msgEl.textContent = mode === 'review'
          ? (root.dataset['ivReviewEmpty'] ?? root.dataset['ivFilterEmpty'] ?? '')
          : (root.dataset['ivFilterEmpty'] ?? '');
      }
    }
  };

  for (const btn of buttons) {
    btn.addEventListener('click', () => {
      const mode = btn.dataset['ivFilter'] as FilterMode | undefined;
      if (mode !== undefined) apply(mode);
    });
  }
  resetFilterBtn?.addEventListener('click', () => { apply('all'); });
}

function wireProgressBackup(root: HTMLElement, catalog: readonly CatalogItem[]): void {
  const exportBtn = document.getElementById('iv-progress-export');
  const importInput = document.getElementById('iv-progress-import') as HTMLInputElement | null;
  const resetBtn = document.getElementById('iv-progress-reset');
  const statusEl = document.getElementById('iv-progress-status');
  if (exportBtn === null || importInput === null || resetBtn === null) return;
  const backupMenu = exportBtn.closest<HTMLDetailsElement>('.iv-stories-backup-menu');
  if (backupMenu !== null) {
    document.addEventListener('keydown', (event) => {
      if (event.key === 'Escape' && backupMenu.open) {
        backupMenu.open = false;
        backupMenu.querySelector<HTMLElement>('summary')?.focus();
      }
    });
    document.addEventListener('click', (event) => {
      if (backupMenu.open && !backupMenu.contains(event.target as Node)) backupMenu.open = false;
    });
  }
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
    if (statusEl !== null) statusEl.textContent = labels['ivExported'] ?? 'Exported.';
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
        if (count === 0) {
          if (statusEl !== null) statusEl.textContent = labels['ivImportEmpty'] ?? 'No matching entries found.';
          return;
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
  wireTrackNextCta(root);
  const catalog = (readJson('iv-catalog') as readonly CatalogItem[] | undefined) ?? [];
  if (catalog.length > 0) {
    renderStartStrip(root, catalog, load);
    wireOverviewLevelFilter(root, catalog, load);
    wireProgressBackup(root, catalog);
  }
}

main();
