import { element } from '../dom';
import { format } from '../labels';
import type { MultiSelectStep } from '../types';
import { answerFirst } from '../ui/answerFirst';
import type { StepRenderer } from './context';
import { actions, button, createFeedback, dataTables, optionGroups } from './shared';

export const renderMultiSelect: StepRenderer<MultiSelectStep> = (step, context) => {
  const feedback = createFeedback(context);
  const groups = optionGroups(step.groups, `${context.exercise.id}/${step.id}`, context);
  const checkButton = button(context.labels.check, 'primary', () => {
    const result = groups.check();
    checkButton.hidden = true;
    feedback.show(format(context.labels.correctlyJudged, result), result.correct === result.total ? 'good' : 'neutral');
    const stepResult = { stepId: step.id, earned: result.correct, possible: result.total, answer: gate.answer() };
    context.complete(stepResult);
    options.append(gate.rating(stepResult) ?? '');
  });
  const options = element('div', {}, [groups.element, feedback.element, actions(checkButton)]);
  const gate = answerFirst(step.id, {
    kind: 'judge',
    question: step.openPrompt === undefined ? undefined : context.text(step.openPrompt),
    questionsInContent: step.groups.some((group) => group.title !== undefined || group.codeLine !== undefined),
  }, options, context);
  return element('div', { class: 'iv-step iv-step--select' }, [
    context.diagram(step.diagram),
    dataTables(step.tables ?? [], context),
    gate.element,
  ]);
};
