import { element } from '../dom';
import { attemptScore, evaluateLevers } from '../domain/evaluate';
import { format } from '../labels';
import type { PickNodesStep } from '../types';
import { renderDiagram, type NodeHandle } from '../ui/diagram';
import type { StepRenderer } from './context';
import { actions, button, createFeedback } from './shared';

/** Tap the components that answer the prompt; both diagram layouts share one selection. */
export const renderPickNodes: StepRenderer<PickNodesStep> = (step, context) => {
  const { labels } = context;
  const selected = new Set<string>();
  const handles: NodeHandle[] = [];
  const feedback = createFeedback(context);
  const hintList = element('ul', { class: 'iv-hints', hidden: true });
  const asLevers = step.targets.map((target) => ({ id: target.id, frames: target.nodes, note: target.note }));
  let attempts = 0;
  let finished = false;

  const toggle = (id: string): void => {
    if (finished) return;
    if (selected.has(id)) selected.delete(id); else selected.add(id);
    for (const handle of handles) {
      if (handle.id === id) handle.target.setAttribute('aria-pressed', String(selected.has(id)));
    }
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
  const revealButton = button(labels.reveal, 'secondary', () => { finish(true); });
  revealButton.hidden = true;

  function check(): void {
    if (selected.size === 0) {
      feedback.show(labels.nothingSelected, 'neutral');
      return;
    }
    attempts += 1;
    const evaluation = evaluateLevers(asLevers, selected);
    if (evaluation.solved) {
      finish(false);
      return;
    }
    const parts = [format(labels.foundNodes, { found: evaluation.foundLeverIds.length, total: step.targets.length })];
    if (evaluation.extraFrames.length > 0) parts.push(format(labels.extraNodes, { count: evaluation.extraFrames.length }));
    feedback.show(parts.join(' '), 'bad');
    const hints = step.nodeHints.filter((hint) => hint.nodes.some((node) => selected.has(node)));
    hintList.replaceChildren(...hints.map((hint) => element('li', {}, [context.text(hint.text)])));
    hintList.hidden = hints.length === 0;
    revealButton.hidden = attempts < step.revealAfterAttempts;
  }

  function finish(revealed: boolean): void {
    finished = true;
    const targetNodes = new Set(step.targets.flatMap((target) => target.nodes));
    for (const handle of handles) {
      handle.target.removeAttribute('tabindex');
      handle.target.setAttribute('aria-disabled', 'true');
      handle.target.setAttribute('aria-pressed', String(targetNodes.has(handle.id)));
      if (targetNodes.has(handle.id)) handle.target.classList.add('iv-node--target');
    }
    hintList.replaceChildren(...step.targets.map((target) => element('li', {}, [context.text(target.note)])));
    hintList.hidden = false;
    checkButton.hidden = true;
    revealButton.hidden = true;
    feedback.show(revealed ? labels.revealed : labels.allFound, revealed ? 'neutral' : 'good');
    context.complete({ stepId: step.id, earned: attemptScore(step.targets.length, attempts, revealed), possible: step.targets.length });
  }

  return element('div', { class: 'iv-step iv-step--nodes' }, [
    diagram,
    feedback.element,
    hintList,
    actions(checkButton, revealButton),
  ]);
};
