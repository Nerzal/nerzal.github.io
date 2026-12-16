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

/** Contract for assets/interview/quiz/system-design-scenarios.json: a problem, four candidate components, one fits. */
export interface QuizScenario {
  readonly id: string;
  readonly title: Localized;
  readonly prompt: Localized;
  /** Exactly one correct: the component (or pair) that solves the problem best. */
  readonly options: readonly QuizOption[];
  /** The full solution; the nodes listed in gap are hidden until the answer is checked. */
  readonly diagram: Diagram;
  readonly gap: readonly string[];
}

/**
 * The scenario diagram before the answer: gap nodes become "?" boxes, and every label that names
 * or describes the missing component (its note, labels on its edges, the title) is dropped.
 */
export function diagramWithGap(diagram: Diagram, gap: readonly string[], caption: Localized): Diagram {
  const hidden = new Set(gap);
  const unknown: Localized = { en: '?', de: '?' };
  return {
    title: caption,
    layers: diagram.layers,
    nodes: diagram.nodes.map((node) => (hidden.has(node.id) ? { id: node.id, label: unknown, kind: 'gap' } : node)),
    edges: diagram.edges.map((edge) => (hidden.has(edge.from) || hidden.has(edge.to)
      ? { from: edge.from, to: edge.to, ...(edge.dashed === undefined ? {} : { dashed: edge.dashed }) }
      : edge)),
  };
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
