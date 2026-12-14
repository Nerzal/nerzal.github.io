import type { Finding, Lever, OptionGroup } from '../types';

export interface MarkEvaluation {
  readonly foundFindingIds: readonly string[];
  readonly extraLines: readonly number[];
  readonly solved: boolean;
}

export function evaluateMarks(findings: readonly Finding[], selectedLines: ReadonlySet<number>): MarkEvaluation {
  const foundFindingIds = findings
    .filter((finding) => finding.acceptedLines.some((line) => selectedLines.has(line)))
    .map((finding) => finding.id);
  const acceptedLines = new Set(findings.flatMap((finding) => finding.acceptedLines));
  const extraLines = [...selectedLines].filter((line) => !acceptedLines.has(line)).sort((left, right) => left - right);
  return { foundFindingIds, extraLines, solved: foundFindingIds.length === findings.length && extraLines.length === 0 };
}

export interface LeverEvaluation {
  readonly foundLeverIds: readonly string[];
  readonly extraFrames: readonly string[];
  readonly solved: boolean;
}

export function evaluateLevers(levers: readonly Lever[], selectedFrames: ReadonlySet<string>): LeverEvaluation {
  const foundLeverIds = levers
    .filter((lever) => lever.frames.some((frame) => selectedFrames.has(frame)))
    .map((lever) => lever.id);
  const leverFrames = new Set(levers.flatMap((lever) => lever.frames));
  const extraFrames = [...selectedFrames].filter((frame) => !leverFrames.has(frame));
  return { foundLeverIds, extraFrames, solved: foundLeverIds.length === levers.length && extraFrames.length === 0 };
}

/** Points for a find-the-spots step: full marks on the first try, one point less per retry, none after reveal. */
export function attemptScore(possible: number, attempts: number, revealed: boolean): number {
  return revealed ? 0 : Math.max(0, possible - Math.max(0, attempts - 1));
}

export interface OptionVerdict {
  readonly optionId: string;
  readonly selected: boolean;
  readonly judgedCorrectly: boolean;
}

export function evaluateGroups(
  groups: readonly OptionGroup[],
  selectedOptionKeys: ReadonlySet<string>,
): readonly OptionVerdict[] {
  return groups.flatMap((group) =>
    group.options.map((option) => {
      const selected = selectedOptionKeys.has(optionKey(group.id, option.id));
      return { optionId: optionKey(group.id, option.id), selected, judgedCorrectly: selected === option.correct };
    }),
  );
}

export function optionKey(groupId: string, optionId: string): string {
  return `${groupId}/${optionId}`;
}

/** Deterministic shuffle so option order differs from the authoring order but stays stable across reloads. */
export function seededShuffle<T>(items: readonly T[], seed: string): T[] {
  let state = 2166136261;
  for (let index = 0; index < seed.length; index += 1) state = Math.imul(state ^ seed.charCodeAt(index), 16777619);
  const random = (): number => {
    state = Math.imul(state ^ (state >>> 15), 2246822519);
    state = Math.imul(state ^ (state >>> 13), 3266489917);
    return ((state ^= state >>> 16) >>> 0) / 4294967296;
  };
  const shuffled = [...items];
  for (let index = shuffled.length - 1; index > 0; index -= 1) {
    const swapIndex = Math.floor(random() * (index + 1));
    const current = shuffled[index] as T;
    shuffled[index] = shuffled[swapIndex] as T;
    shuffled[swapIndex] = current;
  }
  return shuffled;
}
