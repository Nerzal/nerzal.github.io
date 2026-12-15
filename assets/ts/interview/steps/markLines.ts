import { element, uniqueId } from '../dom';
import { attemptScore, evaluateMarks } from '../domain/evaluate';
import { format, plural } from '../labels';
import type { MarkLinesStep } from '../types';
import { markPackageQualifiers } from '../ui/code';
import { collectCallSiteDocs, renderDocChips } from '../ui/docs';
import type { StepRenderer } from './context';
import { actions, button, createFeedback } from './shared';

export const renderMarkLines: StepRenderer<MarkLinesStep> = (step, context) => {
  const { labels } = context;
  const lines = context.files.lines(step.file);
  const selected = new Set<number>();
  const rows = new Map<number, { row: HTMLElement; input: HTMLInputElement | null }>();
  const feedback = createFeedback(context);
  const statusLine = element('p', { class: 'iv-selection-status' });
  let attempts = 0;

  const updateSelectionStatus = (): void => {
    statusLine.textContent = format(labels.selectedCount, { selected: selected.size, total: step.findings.length });
  };

  const lineRows = lines.map((html, index) => {
    const number = index + 1;
    const code = element('code', { class: 'iv-src' });
    code.innerHTML = html;
    const isBlank = code.textContent.trim() === '';
    if (isBlank) {
      const row = element('div', { class: 'iv-row' }, [element('span', { class: 'iv-ln' }, [String(number)]), code]);
      rows.set(number, { row, input: null });
      return row;
    }
    const id = uniqueId('iv-line');
    const input = element('input', { type: 'checkbox', id, class: 'iv-pick-input' });
    input.addEventListener('change', () => {
      if (input.checked) selected.add(number); else selected.delete(number);
      row.classList.toggle('iv-row--picked', input.checked);
      row.classList.remove('iv-row--matched', 'iv-row--extra');
      updateSelectionStatus();
      feedback.markStale();
    });
    const row = element('div', { class: 'iv-row iv-row--pickable' }, [
      input,
      element('label', { for: id, class: 'iv-pick' }, [
        element('span', { class: 'iv-pick-box', 'aria-hidden': 'true' }),
        element('span', { class: 'iv-ln' }, [element('span', { class: 'iv-sr' }, [format(labels.lineLabel, { line: '' })]), String(number)]),
        code,
      ]),
    ]);
    rows.set(number, { row, input });
    return row;
  });

  const codeBlock = element('div', { class: 'iv-code iv-code--pick chroma', role: 'group', 'aria-label': step.file }, lineRows);
  markPackageQualifiers(codeBlock);
  const docBar = renderDocChips(collectCallSiteDocs(codeBlock, context.docs), context.docs, labels);
  const checkButton = button(labels.check, 'primary', () => { check(); });
  const revealButton = button(labels.reveal, 'secondary', () => { finish(true, true); });
  revealButton.hidden = true;
  updateSelectionStatus();

  function check(): void {
    if (selected.size === 0) {
      feedback.show(labels.nothingSelected, 'neutral');
      return;
    }
    attempts += 1;
    const evaluation = evaluateMarks(step.findings, selected);
    if (evaluation.solved) {
      finish(false, true);
      return;
    }
    const matchedLines = new Set(
      step.findings
        .filter((finding) => evaluation.foundFindingIds.includes(finding.id))
        .flatMap((finding) => finding.acceptedLines),
    );
    const extraSet = new Set(evaluation.extraLines);
    for (const [number, entry] of rows) {
      entry.row.classList.toggle('iv-row--matched', selected.has(number) && matchedLines.has(number));
      entry.row.classList.toggle('iv-row--extra', attempts >= 2 && extraSet.has(number));
    }
    const parts = [format(labels.foundCount, { found: evaluation.foundFindingIds.length, total: step.findings.length })];
    if (evaluation.extraLines.length > 0) parts.push(plural(evaluation.extraLines.length, labels.extraLineOne, labels.extraLines));
    feedback.show(parts.join(' '), 'bad');
    revealButton.hidden = attempts < step.revealAfterAttempts;
  }

  function finish(revealed: boolean, record: boolean): void {
    const accepted = new Set(step.findings.flatMap((finding) => finding.acceptedLines));
    for (const [number, entry] of rows) {
      entry.row.classList.remove('iv-row--matched', 'iv-row--extra');
      if (entry.input === null) continue;
      if (revealed) entry.input.checked = step.findings.some((finding) => finding.line === number);
      entry.input.disabled = true;
      if (entry.input.checked && !accepted.has(number)) entry.row.classList.add('iv-row--miss');
    }
    for (const finding of step.findings) {
      const entry = rows.get(finding.line);
      if (entry === undefined) continue;
      entry.row.classList.add('iv-row--hit');
      entry.row.after(element('div', { class: 'iv-note', role: 'note' }, [context.text(finding.note)]));
    }
    statusLine.hidden = true;
    checkButton.hidden = true;
    revealButton.hidden = true;
    if (record) {
      const doneMessage = revealed
        ? labels.revealed
        : attempts > 1 ? format(labels.allFoundAttempts, { attempts }) : labels.allFound;
      feedback.show(doneMessage, revealed ? 'neutral' : 'good', true);
      context.complete({
        stepId: step.id,
        earned: attemptScore(step.findings.length, attempts, revealed),
        possible: step.findings.length,
      });
    }
  }

  if (context.results.has(step.id)) {
    finish(true, false);
  }

  return element('div', { class: 'iv-step iv-step--mark' }, [
    codeBlock,
    docBar,
    statusLine,
    feedback.element,
    actions(checkButton, revealButton),
  ]);
};
