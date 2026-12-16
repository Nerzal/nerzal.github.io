import { element, uniqueId } from '../dom';
import { seededShuffle } from '../domain/evaluate';
import { format } from '../labels';
import type { Choice, Exercise, SingleChoiceStep } from '../types';
import { renderCode } from '../ui/code';
import type { StepContext, StepRenderer } from './context';
import { actions, button, createFeedback, prose, shortcutKbd } from './shared';
import { answerFirst } from '../ui/answerFirst';

const SWIPE_DISTANCE = 50;

export function choiceContent(choice: Choice, context: StepContext, answerFormat?: SingleChoiceStep['answerFormat']): HTMLElement {
  let content: HTMLElement | null = null;
  if (choice.file !== undefined) {
    content = renderCode(context.files.lines(choice.file), { label: context.text(choice.title), docs: context.docs }, context.labels);
  } else if (choice.body !== undefined) {
    content = answerFormat === 'output'
      ? element('div', { class: 'iv-output' }, [context.text(choice.body)])
      : prose(context.text(choice.body));
  }
  return element('div', { class: 'iv-choice-body' }, [context.diagram(choice.diagram), content]);
}

/** The code an earlier mark-lines step showed; prose answers ("what does it print?") are about that code. */
export function exerciseCodeFile(exercise: Exercise, stepId: string): string | undefined {
  const index = exercise.steps.findIndex((step) => step.id === stepId);
  return exercise.steps.slice(0, Math.max(0, index)).reverse().find((step) => step.type === 'mark-lines')?.file;
}

interface AnswerView {
  readonly choice: Choice;
  readonly element: HTMLElement;
  setSelected(selected: boolean): void;
  reveal(chosen: boolean): void;
}

interface AnswerLayout {
  readonly element: HTMLElement;
  readonly answers: readonly AnswerView[];
  /** Brings an answer into view, e.g. the chosen one after checking. */
  focusAnswer(answer: AnswerView): void;
}

function letterOf(index: number): string {
  return String.fromCharCode(65 + index);
}

/** Short answers (output, a sentence): all visible side by side; the whole card is one radio option. */
function answerList(choices: readonly Choice[], step: SingleChoiceStep, context: StepContext, onSelect: (answer: AnswerView) => void): AnswerLayout {
  const name = uniqueId('iv-answer');
  const answers = choices.map((choice, index): AnswerView => {
    const id = uniqueId('iv-answer-option');
    const input = element('input', { type: 'radio', id, name, class: 'iv-answer-radio', value: choice.id });
    const explanation = element('p', { class: 'iv-explanation', hidden: true }, [context.text(choice.explanation)]);
    const badge = element('span', { class: 'iv-badge', hidden: true }, [context.labels.yourChoice]);
    const card = element('li', { class: 'iv-answer' }, [
      input,
      element('label', { for: id, class: 'iv-answer-label' }, [
        element('span', { class: 'iv-answer-head' }, [
          element('span', { class: 'iv-answer-letter', 'aria-hidden': 'true' }, [letterOf(index)]),
          element('span', { class: 'iv-answer-title' }, [context.text(choice.title)]),
          badge,
        ]),
        choiceContent(choice, context, step.answerFormat),
      ]),
      explanation,
    ]);
    const view: AnswerView = {
      choice,
      element: card,
      setSelected(selected) {
        input.checked = selected;
        card.classList.toggle('iv-answer--selected', selected);
      },
      reveal(chosen) {
        input.disabled = true;
        explanation.hidden = false;
        card.classList.remove('iv-answer--selected');
        if (choice.valid) card.classList.add('iv-answer--valid');
        if (chosen && !choice.valid) card.classList.add('iv-answer--invalid');
        if (chosen) badge.hidden = false;
      },
    };
    input.addEventListener('change', () => { onSelect(view); });
    return view;
  });
  return {
    element: element('ul', { class: 'iv-answers', role: 'radiogroup', 'aria-label': context.text(step.prompt) }, answers.map((answer) => answer.element)),
    answers,
    focusAnswer() { /* every answer is already visible */ },
  };
}

/** Long answers (whole code files): one at a time at full width, switched by letter tabs, arrows, keys or swipe. */
function answerCarousel(choices: readonly Choice[], step: SingleChoiceStep, context: StepContext, onSelect: (answer: AnswerView) => void): AnswerLayout {
  const { labels } = context;
  const tabs: HTMLButtonElement[] = [];
  const cards: HTMLElement[] = [];
  let activeIndex = 0;
  const position = element('span', { class: 'iv-carousel-position', 'aria-live': 'polite' });

  function show(index: number, focusTab: boolean): void {
    activeIndex = (index + choices.length) % choices.length;
    cards.forEach((card, cardIndex) => { card.hidden = cardIndex !== activeIndex; });
    tabs.forEach((tab, tabIndex) => {
      tab.setAttribute('aria-selected', String(tabIndex === activeIndex));
      tab.tabIndex = tabIndex === activeIndex ? 0 : -1;
    });
    position.textContent = format(labels.choiceOf, { current: activeIndex + 1, total: choices.length });
    if (focusTab) tabs[activeIndex]?.focus();
  }

  const answers = choices.map((choice, index): AnswerView => {
    const letter = letterOf(index);
    const tabId = `iv-choice-tab-${step.id}-${choice.id}`;
    const panelId = `iv-choice-panel-${step.id}-${choice.id}`;
    const explanation = element('p', { class: 'iv-explanation', hidden: true }, [context.text(choice.explanation)]);
    const badge = element('span', { class: 'iv-badge', hidden: true }, [labels.yourChoice]);
    const chooseButton = button(labels.choose, 'secondary', () => { onSelect(view); });
    chooseButton.setAttribute('aria-pressed', 'false');
    const card = element('section', { class: 'iv-choice', role: 'tabpanel', id: panelId, 'aria-labelledby': tabId }, [
      element('h3', { class: 'iv-choice-title' }, [`${letter}. ${context.text(choice.title)}`, badge]),
      choiceContent(choice, context, step.answerFormat),
      explanation,
      element('div', { class: 'iv-actions' }, [chooseButton]),
    ]);
    const tab = element('button', {
      type: 'button', role: 'tab', id: tabId, class: 'iv-carousel-tab', 'aria-controls': panelId, 'aria-label': `${letter}. ${context.text(choice.title)}`, title: context.text(choice.title),
    }, [letter]);
    tab.addEventListener('click', () => { show(index, false); });
    tab.addEventListener('keydown', (event) => {
      const target = { ArrowRight: index + 1, ArrowLeft: index - 1, Home: 0, End: choices.length - 1 }[event.key];
      if (target === undefined || event.altKey) return;
      event.preventDefault();
      show(target, true);
    });
    tabs.push(tab);
    cards.push(card);
    const view: AnswerView = {
      choice,
      element: card,
      setSelected(selected) {
        card.classList.toggle('iv-choice--selected', selected);
        tab.classList.toggle('iv-carousel-tab--selected', selected);
        chooseButton.setAttribute('aria-pressed', String(selected));
        chooseButton.textContent = selected ? labels.chosen : labels.choose;
      },
      reveal(chosen) {
        chooseButton.hidden = true;
        explanation.hidden = false;
        card.classList.remove('iv-choice--selected');
        tab.classList.remove('iv-carousel-tab--selected');
        if (choice.valid) tab.classList.add('iv-carousel-tab--valid');
        if (chosen) {
          badge.hidden = false;
          card.classList.add(choice.valid ? 'iv-choice--valid' : 'iv-choice--invalid');
          if (!choice.valid) tab.classList.add('iv-carousel-tab--invalid');
        }
      },
    };
    return view;
  });

  const previousButton = button('←', 'secondary', () => { show(activeIndex - 1, false); });
  const nextButton = button('→', 'secondary', () => { show(activeIndex + 1, false); });
  previousButton.setAttribute('aria-label', labels.previousChoice);
  nextButton.setAttribute('aria-label', labels.nextChoice);

  const viewport = element('div', { class: 'iv-carousel-viewport' }, cards);
  let swipeStart: { x: number; y: number } | undefined;
  viewport.addEventListener('pointerdown', (event) => { swipeStart = { x: event.clientX, y: event.clientY }; });
  viewport.addEventListener('pointerup', (event) => {
    if (swipeStart === undefined) return;
    const deltaX = event.clientX - swipeStart.x;
    const deltaY = event.clientY - swipeStart.y;
    swipeStart = undefined;
    if (Math.abs(deltaX) > SWIPE_DISTANCE && Math.abs(deltaX) > Math.abs(deltaY) * 1.5) show(activeIndex + (deltaX < 0 ? 1 : -1), false);
  });
  show(0, false);

  return {
    element: element('div', { class: 'iv-carousel' }, [
      element('div', { class: 'iv-carousel-bar' }, [
        element('div', { class: 'iv-carousel-tabs', role: 'tablist', 'aria-label': labels.choicesNav }, tabs),
        element('div', { class: 'iv-carousel-nav' }, [previousButton, position, nextButton]),
      ]),
      viewport,
    ]),
    answers,
    focusAnswer(answer) { show(answers.indexOf(answer), false); },
  };
}

export const renderSingleChoice: StepRenderer<SingleChoiceStep> = (step, context) => {
  const { labels } = context;
  const feedback = createFeedback(context);
  const previousChoiceId = context.results.get(step.id)?.choiceId;
  let selected: AnswerView | undefined;

  const select = (answer: AnswerView): void => {
    selected = answer;
    for (const candidate of layout.answers) candidate.setSelected(candidate === answer);
    feedback.markStale();
  };

  // Authoring order puts the valid choice first in almost every step, so the shown order is shuffled per exercise and step.
  const shuffled = seededShuffle(step.choices, `${context.exercise.id}/${step.id}`);
  const hasCodeAnswers = step.choices.some((choice) => choice.file !== undefined);
  const layout = hasCodeAnswers ? answerCarousel(shuffled, step, context, select) : answerList(shuffled, step, context, select);

  function revealChoice(chosen: AnswerView, record: boolean): void {
    for (const answer of layout.answers) answer.reveal(answer === chosen);
    layout.focusAnswer(chosen);
    checkButton.hidden = true;
    feedback.show(chosen.choice.valid ? labels.correctChoice : labels.wrongChoice, chosen.choice.valid ? 'good' : 'bad', record);
    if (record) {
      const stepResult = { stepId: step.id, earned: chosen.choice.valid ? 1 : 0, possible: 1, choiceId: chosen.choice.id, answer: gate.answer() };
      context.complete(stepResult);
      options.append(gate.rating(stepResult) ?? '');
    }
  }

  const checkButton = button(labels.check, 'primary', () => {
    if (selected === undefined) {
      feedback.show(labels.nothingSelected, 'neutral');
      return;
    }
    revealChoice(selected, true);
  });
  checkButton.append(' ', shortcutKbd(labels.shortcutHint));

  const codeFile = hasCodeAnswers ? undefined : exerciseCodeFile(context.exercise, step.id);
  const code = codeFile === undefined ? null : renderCode(context.files.lines(codeFile), { label: codeFile, docs: context.docs }, labels);

  const options = element('div', { class: 'iv-choice-options' }, [layout.element, feedback.element, actions(checkButton)]);
  const gate = answerFirst(step.id, { kind: 'choose' }, options, context);

  // When revisiting a completed step via Back/stepper, show the recorded choice and explanations read-only.
  if (previousChoiceId !== undefined) {
    const previous = layout.answers.find((answer) => answer.choice.id === previousChoiceId);
    if (previous !== undefined) revealChoice(previous, false);
  }

  return element('div', { class: 'iv-step iv-step--choice' }, [context.diagram(step.diagram), code, gate.element]);
};
