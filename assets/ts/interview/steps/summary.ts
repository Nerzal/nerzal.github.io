import { element } from '../dom';
import { totalScore } from '../domain/progress';
import { format } from '../labels';
import type { SummaryStep } from '../types';
import type { StepRenderer } from './context';
import { actions, button } from './shared';

export const renderSummary: StepRenderer<SummaryStep> = (step, context) => {
  const results = [...context.results.values()];
  const total = totalScore(results);
  const scoredSteps = context.exercise.steps.filter((candidate) => candidate.type !== 'summary');
  const scoreCards = scoredSteps.map((scored) => {
    const result = context.results.get(scored.id);
    const earned = result?.earned ?? 0;
    const possible = result?.possible ?? 0;
    const tone = possible > 0 && earned === possible ? 'good' : earned === 0 ? 'bad' : 'neutral';
    return element('li', { class: `iv-score iv-score--${tone}` }, [
      element('span', { class: 'iv-score-title' }, [context.text(scored.title)]),
      element('span', { class: 'iv-score-value' }, [`${String(earned)} / ${String(possible)}`]),
    ]);
  });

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

  return element('div', { class: 'iv-step iv-step--summary' }, [
    element('p', { class: 'iv-total' }, [
      element('span', { class: 'iv-total-label' }, [context.labels.score]),
      element('strong', {}, [`${String(total.earned)} / ${String(total.possible)}`]),
    ]),
    element('ul', { class: 'iv-scores' }, scoreCards),
    element('h3', { class: 'iv-subheading' }, [context.labels.modelAnswer]),
    element('blockquote', { class: 'iv-model-answer' }, [context.text(step.modelAnswer)]),
    context.diagram(step.diagram),
    chart,
    actions(button(context.labels.restart, 'secondary', () => { context.restart(); })),
  ]);
};

export function formatScore(earned: number, possible: number): string {
  return format('{earned} / {possible}', { earned, possible });
}
