import type { StepResult } from '../domain/progress';
import type { Labels } from '../labels';
import type { Diagram, Exercise, FlameProfile, Language, Localized, Step } from '../types';
import type { SourceFiles } from '../ui/code';
import type { DocPanel } from '../ui/docs';

export interface RelatedLink {
  readonly url: string;
  readonly title: string;
}

export interface StepContext {
  readonly labels: Labels;
  readonly language: Language;
  readonly exercise: Exercise;
  readonly files: SourceFiles;
  readonly docs: DocPanel;
  readonly profile: FlameProfile | undefined;
  readonly nextExercise?: RelatedLink | undefined;
  readonly track?: RelatedLink | undefined;
  /** Published URL of an exercise file, if the layout published it. */
  assetUrl(path: string): string | undefined;
  readonly results: ReadonlyMap<string, StepResult>;
  readonly interviewMode: boolean;
  text(value: Localized): string;
  diagram(value: Diagram | undefined): HTMLElement | null;
  announce(message: string): void;
  complete(result: StepResult): void;
  restart(): void;
}

export type StepRenderer<S extends Step> = (step: S, context: StepContext) => HTMLElement;
