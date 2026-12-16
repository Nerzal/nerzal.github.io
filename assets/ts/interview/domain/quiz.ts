import type { Diagram, Localized } from '../types';

// Contract for assets/interview/quiz/system-design.json; assets/interview/quiz_test.go validates the same rules.
export interface QuizOption {
  readonly id: string;
  readonly correct: boolean;
  readonly text: Localized;
  readonly why: Localized;
}

export interface QuizTopic {
  readonly id: string;
  readonly term: Localized;
  /** Exactly one correct: the problem the term solves. */
  readonly problems: readonly QuizOption[];
  /** One to four correct: real drawbacks of the term. */
  readonly tradeoffs: readonly QuizOption[];
  /** Shown after the problem is checked, because it would give the answer away before. */
  readonly diagram?: Diagram;
}

export interface OptionJudgement {
  readonly option: QuizOption;
  readonly selected: boolean;
  readonly judgedCorrectly: boolean;
}

export function judgeOptions(options: readonly QuizOption[], selectedIds: ReadonlySet<string>): readonly OptionJudgement[] {
  return options.map((option) => {
    const selected = selectedIds.has(option.id);
    return { option, selected, judgedCorrectly: selected === option.correct };
  });
}

/** One point for the problem, one per correctly judged trade-off. */
export function topicScore(problem: readonly OptionJudgement[], tradeoffs: readonly OptionJudgement[]): { earned: number; possible: number } {
  const problemSolved = problem.every((judgement) => judgement.judgedCorrectly);
  return {
    earned: (problemSolved ? 1 : 0) + tradeoffs.filter((judgement) => judgement.judgedCorrectly).length,
    possible: 1 + tradeoffs.length,
  };
}
