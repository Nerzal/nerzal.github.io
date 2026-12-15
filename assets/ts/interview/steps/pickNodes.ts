import { element } from '../dom';
import { attemptScore, evaluateLevers } from '../domain/evaluate';
import { format, plural } from '../labels';
import type { PickNodesStep } from '../types';
import { renderDiagram, type NodeHandle } from '../ui/diagram';
import type { StepRenderer } from './context';
import { actions, button, createFeedback, shortcutKbd } from './shared';

/** Tap the components that answer the prompt; both diagram layouts share one selection. */
export const renderPickNodes: StepRenderer<PickNodesStep> = (step, context) => {
  const { labels } = context;
  const selected = new Set<string>();
  const handles: NodeHandle[] = [];
  const feedback = createFeedback(context);
  const statusLine = element('p', { class: 'iv-selection-status' });
  const hintList = element('ul', { class: 'iv-hints', hidden: true });
  const asLevers = step.targets.map((target) => ({ id: target.id, frames: target.nodes, note: target.note }));
  let attempts = 0;
  let finished = false;

  const clearButton = element('button', { type: 'button', class: 'iv-button iv-button--ghost', hidden: true }, [labels.clearSelection]);
  clearButton.addEventListener('click', () => {
    if (finished) return;
    selected.clear();
    for (const handle of handles) {
      handle.target.setAttribute('aria-pressed', 'false');
      handle.target.classList.remove('iv-node--matched', 'iv-node--extra');
    }
    updateSelectionStatus();
    feedback.markStale();
  });

  const updateSelectionStatus = (): void => {
    statusLine.textContent = format(labels.selectedCount, { selected: selected.size, total: step.targets.length });
    clearButton.hidden = selected.size < 2;
  };

  const toggle = (id: string): void => {
    if (finished) return;
    if (selected.has(id)) selected.delete(id); else selected.add(id);
    for (const handle of handles) {
      if (handle.id === id) {
        handle.target.setAttribute('aria-pressed', String(selected.has(id)));
        handle.target.classList.remove('iv-node--matched', 'iv-node--extra');
      }
    }
    updateSelectionStatus();
    feedback.markStale();
  };

  const diagram = renderDiagram(step.diagram, {
    language: context.language,
    labels,
    onNode: (handle) => {
      handles.push(handle);
      handle.target.addEventListener('click', () => { toggle(handle.id); });
      handle.target.addEventListener('keydown', (event) => {
        if (event.key !== 'Enter' && event.key !== ' ') return;
        event.preventDefault();
        toggle(handle.id);
      });
    },
  });

  const checkButton = button(labels.check, 'primary', () => { check(); });
  checkButton.append(' ', shortcutKbd(labels.shortcutHint));
  const revealButton = button(labels.reveal, 'secondary', () => { finish(true, true); });
  revealButton.hidden = true;
  updateSelectionStatus();

  function check(): void {
    if (selected.size === 0) {
      feedback.show(labels.nothingSelected, 'neutral');
      return;
    }
    attempts += 1;
    const evaluation = evaluateLevers(asLevers, selected);
    if (evaluation.solved) {
      finish(false, true);
      return;
    }
    const matchedNodes = new Set(
      step.targets
        .filter((target) => evaluation.foundLeverIds.includes(target.id))
        .flatMap((target) => target.nodes),
    );
    const extraSet = new Set(evaluation.extraFrames);
    for (const handle of handles) {
      handle.target.classList.toggle('iv-node--matched', selected.has(handle.id) && matchedNodes.has(handle.id));
      handle.target.classList.toggle('iv-node--extra', attempts >= 2 && extraSet.has(handle.id));
    }
    const parts = [format(labels.foundNodes, { found: evaluation.foundLeverIds.length, total: step.targets.length })];
    if (evaluation.extraFrames.length > 0) parts.push(plural(evaluation.extraFrames.length, labels.extraNodeOne, labels.extraNodes));
    feedback.show(parts.join(' '), 'bad');
    const hints = step.nodeHints.filter((hint) => hint.nodes.some((node) => selected.has(node)));
    hintList.replaceChildren(...hints.map((hint) => element('li', {}, [context.text(hint.text)])));
    hintList.hidden = hints.length === 0;
    revealButton.hidden = attempts < step.revealAfterAttempts;
  }

  function finish(revealed: boolean, record: boolean): void {
    finished = true;
    const targetNodes = new Set(step.targets.flatMap((target) => target.nodes));
    for (const handle of handles) {
      const isTarget = targetNodes.has(handle.id);
      const wasPicked = selected.has(handle.id);
      handle.target.classList.remove('iv-node--matched', 'iv-node--extra');
      handle.target.removeAttribute('tabindex');
      handle.target.setAttribute('aria-disabled', 'true');
      handle.target.setAttribute('aria-pressed', String(isTarget));
      const baseLabel = handle.target.getAttribute('aria-label') ?? '';
      if (isTarget) {
        handle.target.classList.add('iv-node--target');
        handle.target.setAttribute('aria-label', `${baseLabel}, ${labels.statusCorrect}`);
      } else if (wasPicked) {
        handle.target.classList.add('iv-node--miss');
        handle.target.setAttribute('aria-label', `${baseLabel}, ${labels.statusExtra}`);
      }
    }
    hintList.replaceChildren(...step.targets.map((target) => element('li', {}, [context.text(target.note)])));
    hintList.hidden = false;
    statusLine.hidden = true;
    clearButton.hidden = true;
    checkButton.hidden = true;
    revealButton.hidden = true;
    if (record) {
      const doneMessage = revealed
        ? labels.revealed
        : attempts > 1 ? format(labels.allFoundAttempts, { attempts }) : labels.allFound;
      feedback.show(doneMessage, revealed ? 'neutral' : 'good', true);
      context.complete({ stepId: step.id, earned: attemptScore(step.targets.length, attempts, revealed), possible: step.targets.length });
    }
  }

  if (context.results.has(step.id)) {
    finish(true, false);
  }

  return element('div', { class: 'iv-step iv-step--nodes' }, [
    element('p', { class: 'iv-answer-hint' }, [labels.tapDiagramHint]),
    diagram,
    statusLine,
    feedback.element,
    hintList,
    actions(checkButton, revealButton, clearButton),
  ]);
};
