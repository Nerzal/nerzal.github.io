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

/** Interviews have no options to pick from: the learner writes an answer first, then the options appear. */
export function answerFirst(stepId: string, ask: AnswerQuestion, content: HTMLElement, context: StepContext): AnswerFirst {
  const { kind, question, questionsInContent = false } = ask;
  // Prompts like "Which statements hold?" refer to the options; without them there is nothing to answer.
  if (kind !== 'choose' && question === undefined && !questionsInContent) return { element: content, answer: () => undefined, rating: () => null };
  const stored = context.results.get(stepId);
  const fieldId = `iv-answer-${stepId}`;
  const field = element('textarea', { id: fieldId, class: 'iv-answer-field', rows: '5' });
  const timer = element('p', { class: 'iv-answer-time', 'aria-live': 'off' });
  let typed: string | undefined;

  if (stored !== undefined) {
    const previous = stored.answer === undefined ? null : element('div', { class: 'iv-answer iv-answer--done' }, [
      element('h3', { class: 'iv-answer-title' }, [context.labels.yourAnswer]),
      element('p', { class: 'iv-answer-text' }, [stored.answer]),
    ]);
    return { element: element('div', {}, [previous, content]), answer: () => undefined, rating: () => null };
  }

  const started = Date.now();
  const tick = window.setInterval(() => {
    if (!timer.isConnected) {
      window.clearInterval(tick);
      return;
    }
    timer.textContent = format(context.labels.answerTime, { time: formatDuration(Math.floor((Date.now() - started) / 1000)) });
  }, 1000);

  if (questionsInContent) content.classList.add('iv-answer-pending'); else content.hidden = true;
  const reveal = (keep: boolean): void => {
    window.clearInterval(tick);
    const text = field.value.trim();
    typed = keep && text !== '' ? text : undefined;
    field.readOnly = true;
    if (typed === undefined) panel.hidden = true;
    actionsRow.remove();
    timer.remove();
    content.hidden = false;
    content.classList.remove('iv-answer-pending');
    content.before(panel);
  };
  const showButton = element('button', { type: 'button', class: 'iv-button iv-button--primary' }, [context.labels.showOptions]);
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
    timer,
    actionsRow,
  ]);

  return {
    element: element('div', {}, questionsInContent ? [content, panel] : [panel, content]),
    answer: () => typed,
    rating(result: StepResult): HTMLElement | null {
      if (typed === undefined) return null;
      const status = element('p', { class: 'iv-rate-status', role: 'status' });
      const choices: readonly [SelfRating, string][] = [['full', context.labels.rateFull], ['partial', context.labels.ratePartial], ['none', context.labels.rateNone]];
      const buttons = choices.map(([value, label]) => {
        const rateButton = element('button', { type: 'button', class: 'iv-button iv-button--secondary' }, [label]);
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
