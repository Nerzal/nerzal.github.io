import { element, uniqueId } from '../dom';
import { evaluateGroups, optionKey, seededShuffle } from '../domain/evaluate';
import { format, type Labels } from '../labels';
import type { DataTable, OptionGroup } from '../types';
import { renderCode } from '../ui/code';
import type { StepContext } from './context';

export interface Feedback {
  readonly element: HTMLElement;
  show(message: string, tone: 'neutral' | 'good' | 'bad'): void;
  markStale(): void;
}

/** Visible feedback that dims instead of vanishing when the answer changes, so the last hint stays readable. */
export function createFeedback(context: StepContext): Feedback {
  const paragraph = element('p', { class: 'iv-feedback', hidden: true });
  return {
    element: paragraph,
    show(message, tone): void {
      paragraph.hidden = false;
      paragraph.textContent = message;
      paragraph.className = `iv-feedback iv-feedback--${tone}`;
      context.announce(message);
    },
    markStale(): void {
      paragraph.classList.add('iv-feedback--stale');
    },
  };
}

export function button(label: string, variant: 'primary' | 'secondary', onClick: () => void): HTMLButtonElement {
  const created = element('button', { type: 'button', class: `iv-button iv-button--${variant}` }, [label]);
  created.addEventListener('click', onClick);
  return created;
}

export function actions(...children: readonly (HTMLElement | null)[]): HTMLElement {
  return element('div', { class: 'iv-actions' }, children);
}

export function prose(text: string): HTMLElement {
  return element('div', { class: 'iv-prose' }, text.split('\n\n').map((paragraph) => element('p', {}, [paragraph])));
}

export function dataTables(tables: readonly DataTable[], context: StepContext): HTMLElement | null {
  if (tables.length === 0) return null;
  return element('div', { class: 'iv-tables' }, tables.map((table) => {
    const head = element('tr', {}, table.columns.map((column) => element('th', { scope: 'col' }, [column])));
    const rows = table.rows.map((row) => element('tr', {}, row.map((cell) => element('td', {}, [cell]))));
    return element('figure', { class: 'iv-table' }, [
      element('figcaption', {}, [context.text(table.title)]),
      element('div', { class: 'iv-table-scroll', tabindex: '0', role: 'region', 'aria-label': context.text(table.title) }, [
        element('table', {}, [element('thead', {}, [head]), element('tbody', {}, rows)]),
      ]),
      element('p', { class: 'iv-source' }, [context.text(table.source)]),
    ]);
  }));
}

function verdictLabel(judgedCorrectly: boolean, optionCorrect: boolean, labels: Labels): string {
  if (judgedCorrectly) return optionCorrect ? labels.verdictRightSelected : labels.verdictRightSkipped;
  return optionCorrect ? labels.verdictMissed : labels.verdictFalsePick;
}

export interface GroupsRunner {
  readonly element: HTMLElement;
}

/**
 * Renders option groups with per-group checking when there are multiple groups (keeping working-memory load <= 4-5 items),
 * blocking empty submits, and showing clear non-double-negative verdicts.
 */
export function optionGroupsRunner(
  groups: readonly OptionGroup[],
  seed: string,
  context: StepContext,
  onComplete: (result: { correct: number; total: number }) => void,
): GroupsRunner {
  const { labels } = context;
  const multi = groups.length > 1;
  const groupProgressEl = multi ? element('p', { class: 'iv-group-progress' }) : null;
  const stepFeedback = createFeedback(context);
  let activeIndex = 0;
  let totalCorrect = 0;
  let totalOptions = 0;

  const groupStates = groups.map((group, groupIndex) => {
    const selected = new Set<string>();
    const inputs: HTMLInputElement[] = [];
    const whyByKey = new Map<string, { item: HTMLElement; correct: boolean; why: string }>();
    const localFeedback = createFeedback(context);

    const legendText = group.title !== undefined
      ? context.text(group.title)
      : group.codeLine !== undefined ? format(labels.lineLabel, { line: group.codeLine.line }) : String(groupIndex + 1);
    const code = group.codeLine === undefined ? null : renderCode(
      context.files.lines(group.codeLine.file),
      { label: legendText, onlyLines: [group.codeLine.line], docs: context.docs },
      labels,
    );
    const items = seededShuffle(group.options, `${seed}/${group.id}`).map((option) => {
      const key = optionKey(group.id, option.id);
      const id = uniqueId('iv-option');
      const input = element('input', { type: 'checkbox', id, class: 'iv-check' });
      input.addEventListener('change', () => {
        if (input.checked) selected.add(key); else selected.delete(key);
        localFeedback.markStale();
      });
      inputs.push(input);
      const item = element('li', { class: 'iv-option' }, [
        input,
        element('label', { for: id }, [
          option.tag === undefined ? null : element('span', { class: 'iv-tag' }, [context.text(option.tag)]),
          context.text(option.text),
        ]),
      ]);
      whyByKey.set(key, { item, correct: option.correct, why: context.text(option.why) });
      return item;
    });

    const checkBtn = button(multi ? labels.checkGroup : labels.check, 'primary', () => {
      if (selected.size === 0) {
        localFeedback.show(labels.nothingSelected, 'neutral');
        return;
      }
      const verdicts = evaluateGroups([group], selected);
      for (const input of inputs) input.disabled = true;
      for (const verdict of verdicts) {
        const entry = whyByKey.get(verdict.optionId);
        if (entry === undefined) continue;
        entry.item.classList.add(verdict.judgedCorrectly ? 'iv-option--right' : 'iv-option--wrong');
        const label = verdictLabel(verdict.judgedCorrectly, entry.correct, labels);
        entry.item.append(element('p', { class: 'iv-why' }, [
          element('span', { class: `iv-verdict-badge ${verdict.judgedCorrectly ? 'iv-verdict-badge--right' : 'iv-verdict-badge--wrong'}` }, [label]),
          ' ',
          entry.why,
        ]));
      }
      const correct = verdicts.filter((verdict) => verdict.judgedCorrectly).length;
      const total = verdicts.length;
      totalCorrect += correct;
      totalOptions += total;
      checkBtn.hidden = true;
      fieldset.classList.add('iv-group--checked');
      if (!multi) {
        localFeedback.show(format(labels.correctlyJudged, { correct, total }), correct === total ? 'good' : 'neutral');
        onComplete({ correct: totalCorrect, total: totalOptions });
        return;
      }
      localFeedback.show(format(labels.correctlyJudged, { correct, total }), correct === total ? 'good' : 'neutral');
      if (groupIndex + 1 < groups.length) {
        nextGroupBtn.hidden = false;
      } else {
        if (groupProgressEl !== null) groupProgressEl.hidden = true;
        stepFeedback.show(format(labels.correctlyJudged, { correct: totalCorrect, total: totalOptions }), totalCorrect === totalOptions ? 'good' : 'neutral');
        onComplete({ correct: totalCorrect, total: totalOptions });
      }
    });

    const nextGroupBtn = button(labels.nextGroup, 'primary', () => {
      nextGroupBtn.hidden = true;
      activeIndex = groupIndex + 1;
      revealActiveGroup();
    });
    nextGroupBtn.hidden = true;

    const fieldset = element('fieldset', { class: 'iv-group' }, [
      element('legend', {}, [legendText]),
      code,
      element('ul', { class: 'iv-options' }, items),
      localFeedback.element,
      actions(checkBtn, nextGroupBtn),
    ]);
    return { fieldset };
  });

  function revealActiveGroup(): void {
    groupStates.forEach((state, idx) => {
      state.fieldset.classList.toggle('iv-group--upcoming', multi && idx > activeIndex);
    });
    if (groupProgressEl !== null) {
      groupProgressEl.textContent = format(labels.groupProgress, { current: Math.min(activeIndex + 1, groups.length), total: groups.length });
    }
    const target = groupStates[activeIndex]?.fieldset;
    if (activeIndex > 0 && target !== undefined) {
      target.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    }
  }

  revealActiveGroup();

  return {
    element: element('div', { class: 'iv-groups-wrap' }, [
      groupProgressEl,
      element('div', { class: 'iv-groups' }, groupStates.map((state) => state.fieldset)),
      stepFeedback.element,
    ]),
  };
}
