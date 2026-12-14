import { element, uniqueId } from '../dom';
import { evaluateGroups, optionKey, seededShuffle } from '../domain/evaluate';
import { format } from '../labels';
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

export interface GroupsView {
  readonly element: HTMLElement;
  /** Reveals right/wrong per option and returns how many options were judged correctly. */
  check(): { correct: number; total: number };
}

export function optionGroups(groups: readonly OptionGroup[], seed: string, context: StepContext): GroupsView {
  const selected = new Set<string>();
  const inputs: HTMLInputElement[] = [];
  const whyByKey = new Map<string, { item: HTMLElement; correct: boolean; why: string }>();

  const fieldsets = groups.map((group, groupIndex) => {
    const legendText = group.title !== undefined
      ? context.text(group.title)
      : group.codeLine !== undefined ? format(context.labels.lineLabel, { line: group.codeLine.line }) : String(groupIndex + 1);
    const code = group.codeLine === undefined ? null : renderCode(
      context.files.lines(group.codeLine.file),
      { label: legendText, onlyLines: [group.codeLine.line], docs: context.docs },
      context.labels,
    );
    const items = seededShuffle(group.options, `${seed}/${group.id}`).map((option) => {
      const key = optionKey(group.id, option.id);
      const id = uniqueId('iv-option');
      const input = element('input', { type: 'checkbox', id, class: 'iv-check' });
      input.addEventListener('change', () => {
        if (input.checked) selected.add(key); else selected.delete(key);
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
    return element('fieldset', { class: 'iv-group' }, [
      element('legend', {}, [legendText]),
      code,
      element('ul', { class: 'iv-options' }, items),
    ]);
  });

  return {
    element: element('div', { class: 'iv-groups' }, fieldsets),
    check(): { correct: number; total: number } {
      const verdicts = evaluateGroups(groups, selected);
      for (const input of inputs) input.disabled = true;
      for (const verdict of verdicts) {
        const entry = whyByKey.get(verdict.optionId);
        if (entry === undefined) continue;
        entry.item.classList.add(verdict.judgedCorrectly ? 'iv-option--right' : 'iv-option--wrong');
        const verdictText = verdict.judgedCorrectly ? context.labels.optionCorrect : context.labels.optionWrong;
        const truth = entry.correct ? context.labels.shouldSelect : context.labels.shouldNotSelect;
        entry.item.append(element('p', { class: 'iv-why' }, [
          element('strong', {}, [`${verdictText}: ${truth}. `]),
          entry.why,
        ]));
      }
      return { correct: verdicts.filter((verdict) => verdict.judgedCorrectly).length, total: verdicts.length };
    },
  };
}
