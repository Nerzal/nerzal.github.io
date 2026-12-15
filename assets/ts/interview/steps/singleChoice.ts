import { element } from '../dom';
import { seededShuffle } from '../domain/evaluate';
import type { Choice, SingleChoiceStep } from '../types';
import { renderCode } from '../ui/code';
import type { StepContext, StepRenderer } from './context';
import { button, createFeedback, prose } from './shared';
import { answerFirst } from '../ui/answerFirst';

export function choiceContent(choice: Choice, context: StepContext): HTMLElement {
  const content = choice.file !== undefined
    ? renderCode(context.files.lines(choice.file), { label: context.text(choice.title), docs: context.docs }, context.labels)
    : choice.body === undefined ? null : prose(context.text(choice.body));
  return element('div', { class: 'iv-choice-body' }, [context.diagram(choice.diagram), content]);
}

export const renderSingleChoice: StepRenderer<SingleChoiceStep> = (step, context) => {
  const feedback = createFeedback(context);
  const buttons: HTMLButtonElement[] = [];
  const explanations: HTMLElement[] = [];
  // Authoring order puts the valid choice first in almost every step, so the shown order is shuffled per exercise and step.
  const cards = seededShuffle(step.choices, `${context.exercise.id}/${step.id}`).map((choice, index) => {
    const explanation = element('p', { class: 'iv-explanation', hidden: true }, [context.text(choice.explanation)]);
    explanations.push(explanation);
    const heading = element('h3', { class: 'iv-choice-title' }, [`${String.fromCharCode(65 + index)}. ${context.text(choice.title)}`]);
    const card = element('section', { class: 'iv-choice' }, [heading, choiceContent(choice, context), explanation]);
    const chooseButton = button(context.labels.choose, 'secondary', () => {
      for (const other of buttons) other.disabled = true;
      card.classList.add('iv-choice--chosen', choice.valid ? 'iv-choice--valid' : 'iv-choice--invalid');
      heading.append(element('span', { class: 'iv-badge' }, [context.labels.yourChoice]));
      for (const hidden of explanations) hidden.hidden = false;
      feedback.show(choice.valid ? context.labels.correctChoice : context.labels.wrongChoice, choice.valid ? 'good' : 'bad');
      const stepResult = { stepId: step.id, earned: choice.valid ? 1 : 0, possible: 1, choiceId: choice.id, answer: gate.answer() };
      context.complete(stepResult);
      options.append(gate.rating(stepResult) ?? '');
    });
    chooseButton.setAttribute('aria-label', `${context.labels.choose}: ${context.text(choice.title)}`);
    buttons.push(chooseButton);
    card.append(element('div', { class: 'iv-actions' }, [chooseButton]));
    return card;
  });
  const options = element('div', {}, [element('div', { class: 'iv-choices' }, cards), feedback.element]);
  const gate = answerFirst(step.id, { kind: 'choose' }, options, context);
  return element('div', { class: 'iv-step iv-step--choice' }, [context.diagram(step.diagram), gate.element]);
};
