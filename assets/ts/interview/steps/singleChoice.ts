import { element } from '../dom';
import { seededShuffle } from '../domain/evaluate';
import type { Choice, SingleChoiceStep } from '../types';
import { renderCode } from '../ui/code';
import type { StepContext, StepRenderer } from './context';
import { actions, button, createFeedback, prose, shortcutKbd } from './shared';
import { answerFirst } from '../ui/answerFirst';

export function choiceContent(choice: Choice, context: StepContext): HTMLElement {
  const content = choice.file !== undefined
    ? renderCode(context.files.lines(choice.file), { label: context.text(choice.title), docs: context.docs }, context.labels)
    : choice.body === undefined ? null : prose(context.text(choice.body));
  return element('div', { class: 'iv-choice-body' }, [context.diagram(choice.diagram), content]);
}

export const renderSingleChoice: StepRenderer<SingleChoiceStep> = (step, context) => {
  const feedback = createFeedback(context);
  const previousChoiceId = context.results.get(step.id)?.choiceId;
  const entries: { choice: Choice; card: HTMLElement; heading: HTMLElement; chooseButton: HTMLButtonElement; explanation: HTMLElement }[] = [];
  let selectedEntry: (typeof entries)[number] | undefined;

  // Authoring order puts the valid choice first in almost every step, so the shown order is shuffled per exercise and step.
  const cards = seededShuffle(step.choices, `${context.exercise.id}/${step.id}`).map((choice, index) => {
    const explanation = element('p', { class: 'iv-explanation', hidden: true }, [context.text(choice.explanation)]);
    const heading = element('h3', { class: 'iv-choice-title iv-choice-title--selectable' }, [`${String.fromCharCode(65 + index)}. ${context.text(choice.title)}`]);
    const card = element('section', { class: 'iv-choice' }, [heading, choiceContent(choice, context), explanation]);
    const chooseButton = button(context.labels.choose, 'secondary', () => {
      select(entry);
    });
    chooseButton.setAttribute('aria-pressed', 'false');
    chooseButton.setAttribute('aria-label', `${context.labels.choose}: ${context.text(choice.title)}`);
    heading.addEventListener('click', () => {
      if (!chooseButton.disabled) select(entry);
    });
    card.append(element('div', { class: 'iv-actions' }, [chooseButton]));
    const entry = { choice, card, heading, chooseButton, explanation };
    entries.push(entry);
    return card;
  });

  function select(target: (typeof entries)[number]): void {
    selectedEntry = target;
    for (const entry of entries) {
      const active = entry === target;
      entry.card.classList.toggle('iv-choice--selected', active);
      entry.chooseButton.setAttribute('aria-pressed', String(active));
      entry.chooseButton.textContent = active ? context.labels.chosen : context.labels.choose;
    }
    feedback.markStale();
  }

  function revealChoice(chosen: (typeof entries)[number], record: boolean): void {
    for (const entry of entries) {
      entry.chooseButton.disabled = true;
      entry.heading.classList.remove('iv-choice-title--selectable');
      entry.card.classList.remove('iv-choice--selected');
      entry.explanation.hidden = false;
    }
    chosen.card.classList.add('iv-choice--chosen', chosen.choice.valid ? 'iv-choice--valid' : 'iv-choice--invalid');
    chosen.heading.append(element('span', { class: 'iv-badge' }, [context.labels.yourChoice]));
    checkButton.hidden = true;
    feedback.show(chosen.choice.valid ? context.labels.correctChoice : context.labels.wrongChoice, chosen.choice.valid ? 'good' : 'bad', record);
    if (record) {
      const stepResult = { stepId: step.id, earned: chosen.choice.valid ? 1 : 0, possible: 1, choiceId: chosen.choice.id, answer: gate.answer() };
      context.complete(stepResult);
      options.append(gate.rating(stepResult) ?? '');
    }
  }

  const checkButton = button(context.labels.check, 'primary', () => {
    if (selectedEntry === undefined) {
      feedback.show(context.labels.nothingSelected, 'neutral');
      return;
    }
    revealChoice(selectedEntry, true);
  });
  checkButton.append(' ', shortcutKbd(context.labels.shortcutHint));

  const options = element('div', {}, [element('div', { class: 'iv-choices' }, cards), feedback.element, actions(checkButton)]);
  const gate = answerFirst(step.id, { kind: 'choose' }, options, context);

  // When revisiting a completed step via Back/stepper, show the recorded choice and explanations read-only.
  if (previousChoiceId !== undefined) {
    const previous = entries.find((entry) => entry.choice.id === previousChoiceId);
    if (previous !== undefined) revealChoice(previous, false);
  }

  return element('div', { class: 'iv-step iv-step--choice' }, [context.diagram(step.diagram), gate.element]);
};
