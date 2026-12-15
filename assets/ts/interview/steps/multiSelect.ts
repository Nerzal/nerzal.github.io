import { element } from '../dom';
import type { MultiSelectStep } from '../types';
import { answerFirst } from '../ui/answerFirst';
import type { StepRenderer } from './context';
import { dataTables, optionGroupsRunner } from './shared';

export const renderMultiSelect: StepRenderer<MultiSelectStep> = (step, context) => {
  const options = element('div', {});
  const gate = answerFirst(step.id, {
    kind: 'judge',
    question: step.openPrompt === undefined ? undefined : context.text(step.openPrompt),
    questionsInContent: step.groups.some((group) => group.title !== undefined || group.codeLine !== undefined),
  }, options, context);
  const runner = optionGroupsRunner(step.groups, `${context.exercise.id}/${step.id}`, context, (result) => {
    const stepResult = { stepId: step.id, earned: result.correct, possible: result.total, answer: gate.answer() };
    context.complete(stepResult);
    options.append(gate.rating(stepResult) ?? '');
  });
  options.append(runner.element);
  return element('div', { class: 'iv-step iv-step--select' }, [
    context.diagram(step.diagram),
    dataTables(step.tables ?? [], context),
    gate.element,
  ]);
};
