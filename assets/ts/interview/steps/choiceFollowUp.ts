import { element } from '../dom';
import { format } from '../labels';
import type { ChoiceFollowUpStep } from '../types';
import type { StepRenderer } from './context';
import { actions, button, createFeedback, optionGroups } from './shared';
import { choiceContent } from './singleChoice';
import { answerFirst } from '../ui/answerFirst';

export const renderChoiceFollowUp: StepRenderer<ChoiceFollowUpStep> = (step, context) => {
  const choiceId = context.results.get(step.choiceStep)?.choiceId;
  const source = context.exercise.steps.find((candidate) => candidate.id === step.choiceStep);
  const choice = source?.type === 'single-choice' ? source.choices.find((candidate) => candidate.id === choiceId) : undefined;
  const groups = choiceId === undefined ? undefined : step.groupsByChoice[choiceId];
  if (choice === undefined || groups === undefined) throw new Error(`step ${step.id}: no choice made in ${step.choiceStep}`);

  const feedback = createFeedback(context);
  const view = optionGroups(groups, `${context.exercise.id}/${step.id}`, context);
  const checkButton = button(context.labels.check, 'primary', () => {
    const result = view.check();
    checkButton.hidden = true;
    feedback.show(format(context.labels.correctlyJudged, result), result.correct === result.total ? 'good' : 'neutral');
    const stepResult = { stepId: step.id, earned: result.correct, possible: result.total, answer: gate.answer() };
    context.complete(stepResult);
    options.append(gate.rating(stepResult) ?? '');
  });
  const options = element('div', {}, [view.element, feedback.element, actions(checkButton)]);
  const gate = answerFirst(step.id, {
    kind: 'weigh',
    question: step.openPrompt === undefined ? undefined : context.text(step.openPrompt),
    questionsInContent: groups.some((group) => group.title !== undefined || group.codeLine !== undefined),
  }, options, context);
  return element('div', { class: 'iv-step iv-split' }, [
    element('aside', { class: 'iv-split-code', 'aria-label': context.labels.yourChoice }, [
      element('h3', { class: 'iv-choice-title' }, [`${context.labels.yourChoice}: ${context.text(choice.title)}`]),
      choiceContent(choice, context),
    ]),
    element('div', { class: 'iv-split-main' }, [gate.element]),
  ]);
};
