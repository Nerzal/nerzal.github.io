import { element } from '../dom';
import { seededShuffle } from '../domain/evaluate';
import { format } from '../labels';
import type { Choice, Exercise, SingleChoiceStep } from '../types';
import { renderCode } from '../ui/code';
import type { StepContext, StepRenderer } from './context';
import { actions, button, createFeedback, prose, shortcutKbd } from './shared';
import { answerFirst } from '../ui/answerFirst';

const SWIPE_DISTANCE = 50;

export function choiceContent(choice: Choice, context: StepContext): HTMLElement {
  const content = choice.file !== undefined
    ? renderCode(context.files.lines(choice.file), { label: context.text(choice.title), docs: context.docs }, context.labels)
    : choice.body === undefined ? null : prose(context.text(choice.body));
  return element('div', { class: 'iv-choice-body' }, [context.diagram(choice.diagram), content]);
}

/** The code an earlier mark-lines step showed; prose answers ("what does it print?") are about that code. */
export function exerciseCodeFile(exercise: Exercise, stepId: string): string | undefined {
  const index = exercise.steps.findIndex((step) => step.id === stepId);
  return exercise.steps.slice(0, Math.max(0, index)).reverse().find((step) => step.type === 'mark-lines')?.file;
}

export const renderSingleChoice: StepRenderer<SingleChoiceStep> = (step, context) => {
  const { labels } = context;
  const feedback = createFeedback(context);
  const previousChoiceId = context.results.get(step.id)?.choiceId;
  const entries: { choice: Choice; card: HTMLElement; tab: HTMLButtonElement; heading: HTMLElement; chooseButton: HTMLButtonElement; explanation: HTMLElement }[] = [];
  let selectedEntry: (typeof entries)[number] | undefined;
  let activeIndex = 0;

  const position = element('span', { class: 'iv-carousel-position', 'aria-live': 'polite' });
  const previousButton = button('←', 'secondary', () => { show(activeIndex - 1, false); });
  const nextButton = button('→', 'secondary', () => { show(activeIndex + 1, false); });
  previousButton.setAttribute('aria-label', labels.previousChoice);
  nextButton.setAttribute('aria-label', labels.nextChoice);

  // Authoring order puts the valid choice first in almost every step, so the shown order is shuffled per exercise and step.
  const shuffled = seededShuffle(step.choices, `${context.exercise.id}/${step.id}`);
  shuffled.forEach((choice, index) => {
    const letter = String.fromCharCode(65 + index);
    const tabId = `iv-choice-tab-${step.id}-${choice.id}`;
    const panelId = `iv-choice-panel-${step.id}-${choice.id}`;
    const explanation = element('p', { class: 'iv-explanation', hidden: true }, [context.text(choice.explanation)]);
    const heading = element('h3', { class: 'iv-choice-title iv-choice-title--selectable' }, [`${letter}. ${context.text(choice.title)}`]);
    const card = element('section', { class: 'iv-choice', role: 'tabpanel', id: panelId, 'aria-labelledby': tabId }, [heading, choiceContent(choice, context), explanation]);
    const chooseButton = button(labels.choose, 'secondary', () => {
      select(entry);
    });
    chooseButton.setAttribute('aria-pressed', 'false');
    chooseButton.setAttribute('aria-label', `${labels.choose}: ${context.text(choice.title)}`);
    heading.addEventListener('click', () => {
      if (!chooseButton.disabled) select(entry);
    });
    card.append(element('div', { class: 'iv-actions' }, [chooseButton]));
    const tab = element('button', {
      type: 'button', role: 'tab', id: tabId, class: 'iv-carousel-tab', 'aria-controls': panelId, 'aria-label': `${letter}. ${context.text(choice.title)}`, title: context.text(choice.title),
    }, [letter]);
    tab.addEventListener('click', () => { show(index, false); });
    tab.addEventListener('keydown', (event) => {
      const target = { ArrowRight: index + 1, ArrowLeft: index - 1, Home: 0, End: shuffled.length - 1 }[event.key];
      if (target === undefined || event.altKey) return;
      event.preventDefault();
      show(target, true);
    });
    const entry = { choice, card, tab, heading, chooseButton, explanation };
    entries.push(entry);
  });

  /** One answer at a time keeps it next to the code above; arrows, letter tabs and swipes move between answers. */
  function show(index: number, focusTab: boolean): void {
    activeIndex = (index + entries.length) % entries.length;
    entries.forEach((entry, entryIndex) => {
      const active = entryIndex === activeIndex;
      entry.card.hidden = !active;
      entry.tab.setAttribute('aria-selected', String(active));
      entry.tab.tabIndex = active ? 0 : -1;
    });
    position.textContent = format(labels.choiceOf, { current: activeIndex + 1, total: entries.length });
    if (focusTab) entries[activeIndex]?.tab.focus();
  }

  function select(target: (typeof entries)[number]): void {
    selectedEntry = target;
    for (const entry of entries) {
      const active = entry === target;
      entry.card.classList.toggle('iv-choice--selected', active);
      entry.tab.classList.toggle('iv-carousel-tab--selected', active);
      entry.chooseButton.setAttribute('aria-pressed', String(active));
      entry.chooseButton.textContent = active ? labels.chosen : labels.choose;
    }
    feedback.markStale();
  }

  function revealChoice(chosen: (typeof entries)[number], record: boolean): void {
    for (const entry of entries) {
      entry.chooseButton.disabled = true;
      entry.chooseButton.hidden = true;
      entry.heading.classList.remove('iv-choice-title--selectable');
      entry.card.classList.remove('iv-choice--selected');
      entry.tab.classList.remove('iv-carousel-tab--selected');
      entry.explanation.hidden = false;
      if (entry.choice.valid) entry.tab.classList.add('iv-carousel-tab--valid');
    }
    chosen.card.classList.add('iv-choice--chosen', chosen.choice.valid ? 'iv-choice--valid' : 'iv-choice--invalid');
    chosen.tab.classList.add('iv-carousel-tab--chosen', chosen.choice.valid ? 'iv-carousel-tab--valid' : 'iv-carousel-tab--invalid');
    chosen.heading.append(element('span', { class: 'iv-badge' }, [labels.yourChoice]));
    show(entries.indexOf(chosen), false);
    checkButton.hidden = true;
    feedback.show(chosen.choice.valid ? labels.correctChoice : labels.wrongChoice, chosen.choice.valid ? 'good' : 'bad', record);
    if (record) {
      const stepResult = { stepId: step.id, earned: chosen.choice.valid ? 1 : 0, possible: 1, choiceId: chosen.choice.id, answer: gate.answer() };
      context.complete(stepResult);
      options.append(gate.rating(stepResult) ?? '');
    }
  }

  const checkButton = button(labels.check, 'primary', () => {
    if (selectedEntry === undefined) {
      feedback.show(labels.nothingSelected, 'neutral');
      return;
    }
    revealChoice(selectedEntry, true);
  });
  checkButton.append(' ', shortcutKbd(labels.shortcutHint));

  const viewport = element('div', { class: 'iv-carousel-viewport' }, entries.map((entry) => entry.card));
  let swipeStart: { x: number; y: number } | undefined;
  viewport.addEventListener('pointerdown', (event) => { swipeStart = { x: event.clientX, y: event.clientY }; });
  viewport.addEventListener('pointerup', (event) => {
    if (swipeStart === undefined) return;
    const deltaX = event.clientX - swipeStart.x;
    const deltaY = event.clientY - swipeStart.y;
    swipeStart = undefined;
    if (Math.abs(deltaX) > SWIPE_DISTANCE && Math.abs(deltaX) > Math.abs(deltaY) * 1.5) show(activeIndex + (deltaX < 0 ? 1 : -1), false);
  });

  const carousel = element('div', { class: 'iv-carousel' }, [
    element('div', { class: 'iv-carousel-bar' }, [
      element('div', { class: 'iv-carousel-tabs', role: 'tablist', 'aria-label': labels.choicesNav }, entries.map((entry) => entry.tab)),
      element('div', { class: 'iv-carousel-nav' }, [previousButton, position, nextButton]),
    ]),
    viewport,
  ]);
  show(0, false);

  const codeFile = step.choices.some((choice) => choice.file !== undefined) ? undefined : exerciseCodeFile(context.exercise, step.id);
  const code = codeFile === undefined ? null : element('div', { class: 'iv-choice-context' }, [
    renderCode(context.files.lines(codeFile), { label: codeFile, docs: context.docs }, labels),
  ]);

  const options = element('div', {}, [carousel, feedback.element, actions(checkButton)]);
  const gate = answerFirst(step.id, { kind: 'choose' }, options, context);

  // When revisiting a completed step via Back/stepper, show the recorded choice and explanations read-only.
  if (previousChoiceId !== undefined) {
    const previous = entries.find((entry) => entry.choice.id === previousChoiceId);
    if (previous !== undefined) revealChoice(previous, false);
  }

  return element('div', { class: 'iv-step iv-step--choice' }, [context.diagram(step.diagram), code, gate.element]);
};
