export interface StepResult {
  readonly stepId: string;
  readonly earned: number;
  readonly possible: number;
  /** Set by single-choice steps; choice-followup steps read it. */
  readonly choiceId?: string;
  /** Set by multi-select / choice-followup steps so revisiting shows prior selections read-only. */
  readonly selectedKeys?: readonly string[];
  /** What the learner typed before seeing the options; kept out of earned/possible. */
  readonly answer?: string | undefined;
  readonly selfRating?: SelfRating;
}

export type SelfRating = 'full' | 'partial' | 'none';

export interface Progress {
  readonly version: 1;
  readonly stepIndex: number;
  readonly results: readonly StepResult[];
  readonly bestScore?: { readonly earned: number; readonly possible: number };
  readonly updatedAt?: number;
}

export const emptyProgress: Progress = { version: 1, stepIndex: 0, results: [] };

export interface ProgressStore {
  load(): Progress;
  save(progress: Progress): boolean;
}

function isProgress(value: unknown): value is Progress {
  if (typeof value !== 'object' || value === null) return false;
  const candidate = value as Partial<Progress>;
  return candidate.version === 1 && typeof candidate.stepIndex === 'number' && Array.isArray(candidate.results);
}

/** localStorage can be missing or throw (private mode, quota); progress is a convenience, so failures are ignored. */
export function localProgressStore(key: string): ProgressStore {
  return {
    load(): Progress {
      try {
        const parsed: unknown = JSON.parse(window.localStorage.getItem(key) ?? 'null');
        return isProgress(parsed) ? parsed : emptyProgress;
      } catch {
        return emptyProgress;
      }
    },
    save(progress: Progress): boolean {
      try {
        window.localStorage.setItem(key, JSON.stringify({ ...progress, updatedAt: Date.now() }));
        return true;
      } catch {
        return false;
      }
    },
  };
}

/** Clears answers but keeps the best score, which is the only thing worth remembering across attempts. */
export function restarted(progress: Progress): Progress {
  return progress.bestScore === undefined ? emptyProgress : { ...emptyProgress, bestScore: progress.bestScore };
}

export function totalScore(results: readonly StepResult[]): { earned: number; possible: number } {
  return results.reduce(
    (sum, result) => ({ earned: sum.earned + result.earned, possible: sum.possible + result.possible }),
    { earned: 0, possible: 0 },
  );
}

export function withResult(progress: Progress, result: StepResult): Progress {
  return { ...progress, results: [...progress.results.filter((item) => item.stepId !== result.stepId), result] };
}

export function withBestScore(progress: Progress): Progress {
  const current = totalScore(progress.results);
  const best = progress.bestScore;
  const isBetter = best === undefined || current.earned / Math.max(1, current.possible) > best.earned / Math.max(1, best.possible);
  return isBetter ? { ...progress, bestScore: current } : progress;
}

const reviewIntervalMs = 14 * 24 * 60 * 60 * 1000;

/** True when any step was rated partial/none, best score < 100%, or the last completed run is older than 14 days. */
export function needsReview(progress: Progress, now = Date.now()): boolean {
  if (progress.results.some((result) => result.selfRating === 'partial' || result.selfRating === 'none')) return true;
  if (progress.bestScore !== undefined && progress.bestScore.possible > 0 && progress.bestScore.earned < progress.bestScore.possible) return true;
  if (progress.bestScore !== undefined && progress.updatedAt !== undefined && now - progress.updatedAt > reviewIntervalMs) return true;
  return false;
}
