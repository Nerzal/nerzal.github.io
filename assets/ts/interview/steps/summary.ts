import { element } from '../dom';
import { totalScore, type SelfRating } from '../domain/progress';
import { format, type Labels } from '../labels';
import type { SummaryStep } from '../types';
import type { StepRenderer } from './context';
import { actions } from './shared';
import { confirmButton } from '../app';

function selfRatingLabel(rating: SelfRating, labels: Labels): string {
  if (rating === 'full') return labels.rateFull;
  return rating === 'partial' ? labels.ratePartial : labels.rateNone;
}

export const renderSummary: StepRenderer<SummaryStep> = (step, context) => {
  const { labels } = context;
  const results = [...context.results.values()];
  const total = totalScore(results);
  const scoredSteps = context.exercise.steps.filter((candidate) => candidate.type !== 'summary');
  const scoreCards = scoredSteps.map((scored) => {
    const result = context.results.get(scored.id);
    const earned = result?.earned ?? 0;
    const possible = result?.possible ?? 0;
    const tone = possible > 0 && earned === possible ? 'good' : earned === 0 ? 'bad' : 'neutral';
    const ratingBadge = result?.selfRating === undefined
      ? null
      : element('span', { class: `iv-rating-pill iv-rating-pill--${result.selfRating}` }, [selfRatingLabel(result.selfRating, labels)]);
    return element('li', { class: `iv-score iv-score--${tone}` }, [
      element('span', { class: 'iv-score-title' }, [context.text(scored.title)]),
      element('span', { class: 'iv-score-right' }, [
        ratingBadge,
        element('span', { class: 'iv-score-value' }, [`${String(earned)} / ${String(possible)}`]),
      ]),
    ]);
  });

  const ownAnswers = scoredSteps
    .map((scored) => {
      const answer = context.results.get(scored.id)?.answer;
      return answer === undefined || answer.trim() === '' ? null : { title: context.text(scored.title), answer };
    })
    .filter((item): item is { title: string; answer: string } => item !== null);

  const ownAnswersBlock = ownAnswers.length === 0 ? null : element('details', { class: 'iv-your-answers', open: true }, [
    element('summary', { class: 'iv-story-summary' }, [labels.yourAnswers]),
    element('dl', { class: 'iv-star' }, ownAnswers.flatMap((item) => [
      element('dt', {}, [item.title]),
      element('dd', {}, [item.answer]),
    ])),
  ]);

  const chart = step.chart === undefined ? null : (() => {
    const max = Math.max(...step.chart.rows.map((row) => row.value));
    return element('figure', { class: 'iv-chart' }, [
      element('figcaption', {}, [context.text(step.chart.title)]),
      element('ul', { class: 'iv-chart-rows' }, step.chart.rows.map((row) => {
        const bar = element('span', { class: row.good ? 'iv-bar iv-bar--good' : 'iv-bar' });
        bar.style.setProperty('--w', (row.value / max * 100).toFixed(2));
        return element('li', { class: 'iv-chart-row' }, [
          element('span', { class: 'iv-chart-label' }, [context.text(row.label)]),
          element('span', { class: 'iv-bar-track' }, [bar]),
          element('span', { class: 'iv-chart-value' }, [row.display]),
        ]);
      })),
      element('p', { class: 'iv-source' }, [context.text(step.chart.source)]),
    ]);
  })();

  const nextLink = context.nextExercise === undefined ? null : element('a', {
    href: context.nextExercise.url,
    class: 'iv-button iv-button--primary',
  }, [`${labels.nextExercise}: ${context.nextExercise.title} →`]);

  const trackLink = context.track === undefined ? null : element('a', {
    href: context.track.url,
    class: 'iv-button iv-button--secondary',
  }, [labels.backToTrack]);

  const restartBtn = confirmButton(labels.restart, labels.restartConfirm, 'secondary', () => { context.restart(); });

  return element('div', { class: 'iv-step iv-step--summary' }, [
    element('p', { class: 'iv-total' }, [
      element('span', { class: 'iv-total-label' }, [labels.score]),
      element('strong', {}, [`${String(total.earned)} / ${String(total.possible)}`]),
    ]),
    element('ul', { class: 'iv-scores' }, scoreCards),
    ownAnswersBlock,
    element('h3', { class: 'iv-subheading' }, [labels.modelAnswer]),
    element('blockquote', { class: 'iv-model-answer' }, [context.text(step.modelAnswer)]),
    context.diagram(step.diagram),
    chart,
    actions(nextLink, trackLink, restartBtn),
  ]);
};

export function formatScore(earned: number, possible: number): string {
  return format('{earned} / {possible}', { earned, possible });
}
