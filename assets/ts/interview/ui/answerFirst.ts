import { element } from '../dom';
import type { SelfRating, StepResult } from '../domain/progress';
import { format } from '../labels';
import type { StepContext } from '../steps/context';

export type AnswerKind = 'choose' | 'judge' | 'weigh';

export interface AnswerFirst {
  readonly element: HTMLElement;
  /** The typed answer, or undefined when the learner skipped or the step was answered before. */
  answer(): string | undefined;
  /** Self-rating buttons shown after the check; they store the rating with the step result. */
  rating(result: StepResult): HTMLElement | null;
}

function promptFor(kind: AnswerKind, context: StepContext): string {
  if (kind === 'choose') return context.labels.answerFirstChoose;
  return kind === 'judge' ? context.labels.answerFirstJudge : context.labels.answerFirstWeigh;
}

export function formatDuration(seconds: number): string {
  return `${String(Math.floor(seconds / 60))}:${String(seconds % 60).padStart(2, '0')}`;
}

export interface AnswerQuestion {
  readonly kind: AnswerKind;
  /** Open question shown above the text field. */
  readonly question?: string | undefined;
  /** The content already shows the questions (group titles, code lines); only its options are hidden. */
  readonly questionsInContent?: boolean;
}

function readDraft(key: string): string {
  try {
    return window.sessionStorage.getItem(key) ?? '';
  } catch {
    return '';
  }
}

function writeDraft(key: string, value: string): void {
  try {
    if (value === '') window.sessionStorage.removeItem(key);
    else window.sessionStorage.setItem(key, value);
  } catch {
    // private mode or storage disabled
  }
}

/** Interviews have no options to pick from: the learner writes an answer first, then the options appear. */
export function answerFirst(stepId: string, ask: AnswerQuestion, content: HTMLElement, context: StepContext): AnswerFirst {
  const { kind, question, questionsInContent = false } = ask;
  // Prompts like "Which statements hold?" refer to the options; without them there is nothing to answer.
  if (kind !== 'choose' && question === undefined && !questionsInContent) return { element: content, answer: () => undefined, rating: () => null };
  const stored = context.results.get(stepId);
  if (!context.interviewMode && stored === undefined) return { element: content, answer: () => undefined, rating: () => null };
  const draftKey = `interview:draft:${context.exercise.id}:${stepId}`;
  const fieldId = `iv-answer-${stepId}`;
  const field = element('textarea', { id: fieldId, class: 'iv-answer-field', rows: '5' });
  let typed: string | undefined;

  if (stored !== undefined) {
    const previous = stored.answer === undefined ? null : element('div', { class: 'iv-answer iv-answer--done' }, [
      element('h3', { class: 'iv-answer-title' }, [context.labels.yourAnswer]),
      element('p', { class: 'iv-answer-text' }, [stored.answer]),
    ]);
    return { element: element('div', {}, [previous, content]), answer: () => undefined, rating: () => null };
  }

  field.value = readDraft(draftKey);
  field.addEventListener('input', () => { writeDraft(draftKey, field.value); });

  let tick: number | undefined;
  const timerStatus = element('span', { class: 'iv-answer-time', 'aria-live': 'off' }, [context.labels.timerHint]);
  const timerButton = element('button', { type: 'button', class: 'iv-button iv-button--ghost iv-timer-btn' }, [context.labels.timerStart]);
  timerButton.addEventListener('click', () => {
    timerButton.hidden = true;
    const started = Date.now();
    const targetSeconds = 120;
    const update = (): void => {
      if (!timerStatus.isConnected) {
        window.clearInterval(tick);
        return;
      }
      const elapsed = Math.floor((Date.now() - started) / 1000);
      const remaining = targetSeconds - elapsed;
      if (remaining <= 0) {
        window.clearInterval(tick);
        timerStatus.textContent = context.labels.answerTimeUp;
        return;
      }
      timerStatus.textContent = format(context.labels.answerTime, { time: formatDuration(remaining) });
    };
    update();
    tick = window.setInterval(update, 1000);
  });
  const timerRow = element('div', { class: 'iv-answer-meta' }, [timerStatus, timerButton]);

  if (questionsInContent) content.classList.add('iv-answer-pending'); else content.hidden = true;
  const reveal = (keep: boolean): void => {
    window.clearInterval(tick);
    const text = field.value.trim();
    typed = keep && text !== '' ? text : undefined;
    writeDraft(draftKey, '');
    actionsRow.remove();
    timerRow.remove();
    if (typed === undefined) {
      panel.hidden = true;
    } else {
      panel.classList.add('iv-answer--done');
      panel.replaceChildren(
        element('h3', { class: 'iv-answer-title' }, [context.labels.yourAnswer]),
        element('p', { class: 'iv-answer-text' }, [typed]),
      );
    }
    content.hidden = false;
    content.classList.remove('iv-answer-pending');
    const firstFocusable = content.querySelector<HTMLElement>('input:not([disabled]), button:not([disabled]), [tabindex="0"]');
    firstFocusable?.focus();
  };
  const isApple = /Mac|iPhone|iPad|iPod/.test(navigator.userAgent);
  const shortcutText = isApple ? '⌘+Enter' : context.labels.shortcutHint;
  const showButton = element('button', {
    type: 'button',
    class: 'iv-button iv-button--primary',
    title: shortcutText,
  }, [context.labels.showOptions, ' ', element('kbd', { class: 'iv-kbd' }, [shortcutText])]);
  showButton.addEventListener('click', () => {
    reveal(true);
  });
  const skipButton = element('button', { type: 'button', class: 'iv-button iv-button--ghost' }, [context.labels.skipAnswer]);
  skipButton.addEventListener('click', () => {
    reveal(false);
  });
  const actionsRow = element('div', { class: 'iv-actions' }, [showButton, skipButton]);
  const panel = element('div', { class: 'iv-answer' }, [
    element('label', { class: 'iv-answer-title', for: fieldId }, [context.labels.answerFirstTitle]),
    question === undefined ? null : element('p', { class: 'iv-answer-question' }, [question]),
    element('p', { class: 'iv-answer-hint' }, [promptFor(kind, context)]),
    field,
    timerRow,
    actionsRow,
  ]);

  return {
    // Keep panel in one stable position above options (no scroll-disrupting teleport on reveal).
    element: element('div', {}, [panel, content]),
    answer: () => typed,
    rating(result: StepResult): HTMLElement | null {
      if (typed === undefined) return null;
      const status = element('p', { class: 'iv-rate-status', role: 'status' });
      const choices: readonly [SelfRating, string][] = [['full', context.labels.rateFull], ['partial', context.labels.ratePartial], ['none', context.labels.rateNone]];
      const buttons = choices.map(([value, label]) => {
        const rateButton = element('button', { type: 'button', class: 'iv-button iv-button--secondary', 'aria-pressed': 'false' }, [label]);
        rateButton.addEventListener('click', () => {
          context.complete({ ...result, selfRating: value });
          for (const other of buttons) other.setAttribute('aria-pressed', String(other === rateButton));
          status.textContent = format(context.labels.rated, { rating: label });
        });
        return rateButton;
      });
      return element('div', { class: 'iv-rate' }, [
        element('p', { class: 'iv-rate-title' }, [context.labels.rateTitle]),
        element('div', { class: 'iv-actions' }, buttons),
        status,
      ]);
    },
  };
}
