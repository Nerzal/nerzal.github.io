import type { StepResult } from '../domain/progress';
import type { Labels } from '../labels';
import type { Exercise, FlameProfile, Localized, Step } from '../types';
import type { SourceFiles } from '../ui/code';
import type { DocPanel } from '../ui/docs';

export interface StepContext {
  readonly labels: Labels;
  readonly exercise: Exercise;
  readonly files: SourceFiles;
  readonly docs: DocPanel;
  readonly profile: FlameProfile | undefined;
  readonly results: ReadonlyMap<string, StepResult>;
  text(value: Localized): string;
  announce(message: string): void;
  complete(result: StepResult): void;
  restart(): void;
}

export type StepRenderer<S extends Step> = (step: S, context: StepContext) => HTMLElement;
