// Contract for assets/interview/<track>/<NNN-slug>/exercise.json.
// The Go content gate (assets/interview/exercises_test.go) validates the same rules.

export type Language = 'en' | 'de';
export type Localized = Readonly<Record<Language, string>>;
export type Track = 'algorithms' | 'go-internals' | 'code-analysis' | 'profiling' | 'api-design' | 'system-design';
export type Level = 'beginner' | 'intermediate' | 'expert';

export interface Option {
  readonly id: string;
  readonly correct: boolean;
  /** Optional tag shown before the text, e.g. "Pro" / "Con" / "Problem". */
  readonly tag?: Localized;
  readonly text: Localized;
  readonly why: Localized;
}

export interface OptionGroup {
  readonly id: string;
  readonly title?: Localized;
  /** Shows one highlighted code line above the options. Line numbers are 1-based. */
  readonly codeLine?: { readonly file: string; readonly line: number };
  readonly options: readonly Option[];
}

export interface Finding {
  readonly id: string;
  /** Line that is highlighted and annotated after the step. */
  readonly line: number;
  /** All lines that count as finding this problem (includes `line`). */
  readonly acceptedLines: readonly number[];
  readonly note: Localized;
}

export interface MarkLinesStep {
  readonly type: 'mark-lines';
  readonly id: string;
  readonly title: Localized;
  readonly prompt: Localized;
  readonly file: string;
  readonly findings: readonly Finding[];
  readonly revealAfterAttempts: number;
}

/** Static evidence shown above the options, e.g. a heap profile excerpt. Cells are not translated. */
export interface DataTable {
  readonly title: Localized;
  readonly columns: readonly string[];
  readonly rows: readonly (readonly string[])[];
  readonly source: Localized;
}

/** 'gap' is runtime-only: the quiz draws the missing component of a scenario with it. */
export type DiagramNodeKind = 'client' | 'service' | 'store' | 'queue' | 'cache' | 'external' | 'gap';

export interface DiagramNode {
  readonly id: string;
  readonly label: Localized;
  readonly note?: Localized;
  readonly kind?: DiagramNodeKind;
}

export interface DiagramEdge {
  readonly from: string;
  readonly to: string;
  readonly label?: Localized;
  readonly dashed?: boolean;
}

/** Architecture diagram drawn top-down: each layer is one row of at most 3 nodes; edges connect the same or adjacent rows. */
export interface Diagram {
  readonly title: Localized;
  readonly layers: readonly (readonly string[])[];
  readonly nodes: readonly DiagramNode[];
  readonly edges: readonly DiagramEdge[];
}

export interface MultiSelectStep {
  readonly type: 'multi-select';
  readonly id: string;
  readonly title: Localized;
  readonly prompt: Localized;
  /** Open interview question asked before the options appear. */
  readonly openPrompt?: Localized;
  readonly tables?: readonly DataTable[];
  readonly diagram?: Diagram;
  readonly groups: readonly OptionGroup[];
}

export interface Choice {
  readonly id: string;
  readonly valid: boolean;
  readonly title: Localized;
  /** Either a code file or a prose body (system design). */
  readonly file?: string;
  readonly body?: Localized;
  readonly diagram?: Diagram;
  readonly explanation: Localized;
}

export interface SingleChoiceStep {
  readonly type: 'single-choice';
  readonly id: string;
  readonly title: Localized;
  readonly prompt: Localized;
  readonly diagram?: Diagram;
  /** "output": the answer bodies are program output and render like a terminal. */
  readonly answerFormat?: 'output';
  readonly choices: readonly Choice[];
}

/** Multi-select whose options depend on the choice made in `choiceStep`; the chosen code stays visible. */
export interface ChoiceFollowUpStep {
  readonly type: 'choice-followup';
  readonly id: string;
  readonly title: Localized;
  readonly prompt: Localized;
  readonly openPrompt?: Localized;
  readonly choiceStep: string;
  readonly groupsByChoice: Readonly<Record<string, readonly OptionGroup[]>>;
}

export interface Lever {
  readonly id: string;
  readonly frames: readonly string[];
  readonly note: Localized;
}

export interface FrameHint {
  readonly frames: readonly string[];
  readonly text: Localized;
}

export interface PickFramesStep {
  readonly type: 'pick-frames';
  readonly id: string;
  readonly title: Localized;
  readonly prompt: Localized;
  /** Path of a flame.json (see FlameProfile) relative to the exercise folder. */
  readonly profile: string;
  /** Optional `go tool pprof -svg` output, shown after the step is solved. */
  readonly pprofGraph?: string;
  /** Optional raw profile offered for download, to open with `go tool pprof -http`. */
  readonly pprofFile?: string;
  readonly levers: readonly Lever[];
  readonly hints: readonly FrameHint[];
  readonly revealAfterAttempts: number;
}

export interface NodeTarget {
  readonly id: string;
  readonly nodes: readonly string[];
  readonly note: Localized;
}

export interface NodeHint {
  readonly nodes: readonly string[];
  readonly text: Localized;
}

/** Tap the components in a diagram that answer the prompt, e.g. the single point of failure. */
export interface PickNodesStep {
  readonly type: 'pick-nodes';
  readonly id: string;
  readonly title: Localized;
  readonly prompt: Localized;
  readonly diagram: Diagram;
  readonly targets: readonly NodeTarget[];
  readonly nodeHints: readonly NodeHint[];
  readonly revealAfterAttempts: number;
}

export interface ChartRow {
  readonly label: Localized;
  readonly value: number;
  readonly display: string;
  readonly good: boolean;
}

export interface SummaryStep {
  readonly type: 'summary';
  readonly id: string;
  readonly title: Localized;
  readonly modelAnswer: Localized;
  readonly diagram?: Diagram;
  readonly chart?: {
    readonly title: Localized;
    readonly rows: readonly ChartRow[];
    readonly source: Localized;
  };
}

export type Step = MarkLinesStep | MultiSelectStep | SingleChoiceStep | ChoiceFollowUpStep | PickFramesStep | PickNodesStep | SummaryStep;

export interface Exercise {
  readonly id: string;
  readonly track: Track;
  readonly order: number;
  readonly level: Level;
  readonly goVersion: string;
  readonly title: Localized;
  /** One factual sentence, used as meta description. */
  readonly description: Localized;
  readonly intro: Localized;
  /** Identifiers passed to `go doc`, e.g. "regexp.MustCompile"; output lands in docs.json. */
  readonly godoc?: readonly string[];
  readonly steps: readonly Step[];
}

/** Generated from a .pprof file by cmd/pprof2flame. Never edited by hand. */
export interface FlameFrame {
  readonly id: string;
  readonly name: string;
  readonly parent: string | null;
  readonly seconds: number;
  /** true for the exercise's own code and the libraries it calls, false for the Go runtime. */
  readonly own: boolean;
}

export interface FlameProfile {
  readonly totalSeconds: number;
  readonly durationSeconds: number;
  readonly command: string;
  /** Unit of frame values; omitted means seconds (CPU profiles). */
  readonly unit?: string;
  readonly frames: readonly FlameFrame[];
  readonly top: readonly { readonly name: string; readonly flat: string; readonly flatPercent: string; readonly cum: string; readonly cumPercent: string }[];
}

/** Generated by cmd/godoc2json, keyed by the call name as it appears in code (e.g. "MustCompile"). */
export type GoDocs = Readonly<Record<string, { readonly title: string; readonly signature: string; readonly text: string; readonly url: string }>>;
