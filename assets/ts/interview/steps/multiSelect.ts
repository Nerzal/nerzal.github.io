import { element } from '../dom';
import { format } from '../labels';
import type { MultiSelectStep } from '../types';
import type { StepRenderer } from './context';
import { actions, button, createFeedback, dataTables, optionGroups } from './shared';

export const renderMultiSelect: StepRenderer<MultiSelectStep> = (step, context) => {
  const feedback = createFeedback(context);
  const groups = optionGroups(step.groups, `${context.exercise.id}/${step.id}`, context);
  const checkButton = button(context.labels.check, 'primary', () => {
    const result = groups.check();
    checkButton.hidden = true;
    feedback.show(format(context.labels.correctlyJudged, result), result.correct === result.total ? 'good' : 'neutral');
    context.complete({ stepId: step.id, earned: result.correct, possible: result.total });
  });
  return element('div', { class: 'iv-step iv-step--select' }, [
    context.diagram(step.diagram),
    dataTables(step.tables ?? [], context),
    groups.element,
    feedback.element,
    actions(checkButton),
  ]);
};
