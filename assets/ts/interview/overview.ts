/** Learning progress on the overview and track pages, read from the same localStorage entries the exercises write. */
import { localProgressStore, type Progress } from './domain/progress';

type ExerciseState = 'done' | 'started' | 'new';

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

function keysOf(element: HTMLElement): readonly string[] {
  return (element.dataset['ivKeys'] ?? '').split(' ').filter((key) => key !== '');
}

function markExercise(link: HTMLElement, progress: Progress, labels: DOMStringMap): void {
  const state = exerciseState(progress);
  link.dataset['ivState'] = state;
  if (state === 'new') return;
  const best = progress.bestScore;
  const text = state === 'done' && best !== undefined
    ? fillTemplate(labels['ivDone'] ?? '', { score: best.earned, possible: best.possible })
    : labels['ivStarted'] ?? '';
  const badge = document.createElement('span');
  badge.className = `iv-state iv-state--${state}`;
  badge.textContent = text;
  link.querySelector('.iv-exercise-title')?.append(' ', badge);
}

function showSummary(element: HTMLElement, states: readonly ExerciseState[]): void {
  const done = states.filter((state) => state === 'done').length;
  const started = states.filter((state) => state === 'started').length;
  if (done + started === 0) return;
  const text = element.querySelector('.iv-learn-text');
  if (text !== null) text.textContent = fillTemplate(element.dataset['ivTemplate'] ?? '', { done, started, total: states.length });
  element.style.setProperty('--iv-done', String(percent(done, states.length)));
  element.style.setProperty('--iv-started', String(percent(done + started, states.length)));
  element.hidden = false;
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
}

main();
