import { linkifyText } from './ui/linkify';
import { element } from './dom';
import { localProgressStore, restarted, withBestScore, withResult, type Progress, type StepResult } from './domain/progress';
import { format, type Labels } from './labels';
import { renderChoiceFollowUp } from './steps/choiceFollowUp';
import type { RelatedLink, StepContext } from './steps/context';
import { renderMarkLines } from './steps/markLines';
import { renderMultiSelect } from './steps/multiSelect';
import { renderPickFrames } from './steps/pickFrames';
import { renderPickNodes } from './steps/pickNodes';
import { renderSingleChoice } from './steps/singleChoice';
import { formatScore, renderSummary } from './steps/summary';
import { button, shortcutKbd } from './steps/shared';
import type { Exercise, FlameProfile, Language, Localized, Step } from './types';
import type { SourceFiles } from './ui/code';
import { renderDiagram } from './ui/diagram';
import type { DocPanel } from './ui/docs';

export interface AppDependencies {
  readonly root: HTMLElement;
  readonly exercise: Exercise;
  readonly language: Language;
  readonly labels: Labels;
  readonly files: SourceFiles;
  readonly docs: DocPanel;
  readonly profile: FlameProfile | undefined;
  readonly assets: ReadonlyMap<string, string>;
  readonly nextExercise?: RelatedLink | undefined;
  readonly track?: RelatedLink | undefined;
}

function renderStep(step: Step, context: StepContext): HTMLElement {
  switch (step.type) {
    case 'mark-lines': return renderMarkLines(step, context);
    case 'multi-select': return renderMultiSelect(step, context);
    case 'single-choice': return renderSingleChoice(step, context);
    case 'choice-followup': return renderChoiceFollowUp(step, context);
    case 'pick-frames': return renderPickFrames(step, context);
    case 'pick-nodes': return renderPickNodes(step, context);
    case 'summary': return renderSummary(step, context);
  }
}

export function confirmButton(label: string, confirmLabel: string, variant: 'primary' | 'secondary', onConfirm: () => void): HTMLButtonElement {
  let armed = false;
  const btn = button(label, variant, () => {
    if (!armed) {
      armed = true;
      btn.textContent = confirmLabel;
      btn.classList.add('iv-button--armed');
      return;
    }
    armed = false;
    btn.textContent = label;
    btn.classList.remove('iv-button--armed');
    onConfirm();
  });
  btn.addEventListener('blur', () => {
    armed = false;
    btn.textContent = label;
    btn.classList.remove('iv-button--armed');
  });
  return btn;
}

/** Owns progress and step navigation; step renderers only report results through StepContext.complete. */
export function startApp(dependencies: AppDependencies): void {
  const { root, exercise, labels } = dependencies;
  const store = localProgressStore(`interview:${exercise.track}:${exercise.id}:v1`);
  const steps = exercise.steps;
  const text = (value: Localized): string => value[dependencies.language];
  const liveRegion = element('p', { class: 'iv-sr', role: 'status', 'aria-live': 'polite' });
  const stepper = element('ol', { class: 'iv-stepper' });
  const compactStepperSummary = element('summary', { class: 'iv-stepper-compact' });
  const mobileStepperList = element('ol', { class: 'iv-stepper-mobile-list' });
  const mobileStepper = element('details', { class: 'iv-stepper-mobile' }, [compactStepperSummary, mobileStepperList]);
  const modeKey = 'interview:mode';
  let interviewMode = false;
  try {
    interviewMode = window.localStorage.getItem(modeKey) === 'interview';
  } catch {
    // private mode or storage disabled
  }
  const directModeBtn = element('button', {
    type: 'button',
    class: 'iv-mode-btn',
    title: labels.modeDirectHint,
    'aria-pressed': String(!interviewMode),
  }, [labels.modeDirect]);
  const interviewModeBtn = element('button', {
    type: 'button',
    class: 'iv-mode-btn',
    title: labels.modeInterviewHint,
    'aria-pressed': String(interviewMode),
  }, [labels.modeInterview]);
  const setMode = (nextInterview: boolean): void => {
    if (nextInterview === interviewMode) return;
    interviewMode = nextInterview;
    directModeBtn.setAttribute('aria-pressed', String(!interviewMode));
    interviewModeBtn.setAttribute('aria-pressed', String(interviewMode));
    try {
      window.localStorage.setItem(modeKey, interviewMode ? 'interview' : 'direct');
    } catch {
      // private mode or storage disabled
    }
    goTo(progress.stepIndex, false);
  };
  directModeBtn.addEventListener('click', () => { setMode(false); });
  interviewModeBtn.addEventListener('click', () => { setMode(true); });
  const modeSwitch = element('div', { class: 'iv-mode-switch', role: 'group', 'aria-label': labels.modeLabel }, [directModeBtn, interviewModeBtn]);
  const heading = element('h2', { class: 'iv-step-heading', tabindex: '-1' });
  const prompt = element('p', { class: 'iv-prompt' });
  const body = element('div', { class: 'iv-body' });
  // Feedback and explanations appear after a check, so links are added whenever prose enters the step.
  new MutationObserver(() => { linkifyText(body); }).observe(body, { childList: true, subtree: true, characterData: true });
  const backButton = button(`← ${labels.back}`, 'secondary', () => { goTo(progress.stepIndex - 1, true); });
  const nextButton = button(labels.next, 'primary', () => { goTo(progress.stepIndex + 1, true); });
  const navigation = element('div', { class: 'iv-actions iv-actions--nav' }, [backButton, nextButton]);
  const notice = element('p', { class: 'iv-notice', hidden: true });

  let progress: Progress = store.load();
  if (progress.stepIndex >= steps.length || !canResume(progress)) progress = restarted(progress);

  function canResume(candidate: Progress): boolean {
    const done = new Map(candidate.results.map((result) => [result.stepId, result]));
    if (!steps.slice(0, candidate.stepIndex).every((step) => done.has(step.id))) return false;
    for (const step of steps) {
      if (step.type !== 'choice-followup') continue;
      const choiceId = done.get(step.choiceStep)?.choiceId;
      if (choiceId !== undefined && step.groupsByChoice[choiceId] === undefined) return false;
    }
    return true;
  }

  function isReachable(index: number): boolean {
    const done = new Set(progress.results.map((result) => result.stepId));
    return steps.slice(0, index).every((step) => done.has(step.id));
  }

  function save(next: Progress): void {
    progress = next;
    store.save(progress);
  }

  function announce(message: string): void {
    liveRegion.textContent = '';
    window.setTimeout(() => { liveRegion.textContent = message; }, 50);
  }

  function renderStepper(): void {
    const done = new Set(progress.results.map((result) => result.stepId));
    const buildItems = (closeMobile: boolean): HTMLElement[] => steps.map((step, index) => {
      const isCurrent = index === progress.stepIndex;
      const isDone = done.has(step.id);
      const reachable = !isCurrent && isReachable(index);
      const numberSpan = element('span', { class: 'iv-stepper-number' }, [String(index + 1)]);
      let content: (HTMLElement | string)[];
      if (reachable) {
        const stepBtn = element('button', { type: 'button', class: 'iv-stepper-btn' }, [numberSpan, text(step.title)]);
        stepBtn.addEventListener('click', () => {
          if (closeMobile) mobileStepper.open = false;
          goTo(index, true);
        });
        content = [stepBtn];
      } else {
        content = [numberSpan, text(step.title)];
      }
      return element('li', {
        class: isCurrent ? 'iv-stepper-item iv-stepper-item--current' : isDone ? 'iv-stepper-item iv-stepper-item--done' : 'iv-stepper-item',
        'aria-current': isCurrent ? 'step' : undefined,
      }, content);
    });
    stepper.replaceChildren(...buildItems(false));
    mobileStepperList.replaceChildren(...buildItems(true));
    const current = steps[progress.stepIndex];
    compactStepperSummary.textContent = `${format(labels.stepOf, { current: progress.stepIndex + 1, total: steps.length })}${current === undefined ? '' : `: ${text(current.title)}`}`;
  }

  function goTo(index: number, moveFocus: boolean): void {
    const step = steps[index];
    if (step === undefined) return;
    const previousBest = progress.bestScore;
    save(step.type === 'summary' ? withBestScore({ ...progress, stepIndex: index }) : { ...progress, stepIndex: index });
    notice.hidden = true;
    renderStepper();
    heading.textContent = text(step.title);
    prompt.hidden = step.type === 'summary';
    prompt.textContent = step.type === 'summary' ? '' : text(step.prompt);
    backButton.hidden = index === 0;
    // A step answered before a reload renders fresh; its stored result still counts, so the learner can move on.
    nextButton.hidden = !progress.results.some((result) => result.stepId === step.id) || index + 1 >= steps.length;
    navigation.hidden = backButton.hidden && nextButton.hidden;
    root.closest('.iv')?.classList.toggle('iv--active-step', index > 0);
    nextButton.replaceChildren(steps[index + 1]?.type === 'summary' ? labels.finish : labels.next, ' ', shortcutKbd(labels.shortcutHint));
    const context: StepContext = {
      labels,
      language: dependencies.language,
      diagram: (value) => value === undefined ? null : renderDiagram(value, { language: dependencies.language, labels }),
      exercise,
      files: dependencies.files,
      docs: dependencies.docs,
      profile: dependencies.profile,
      nextExercise: dependencies.nextExercise,
      track: dependencies.track,
      assetUrl: (path) => dependencies.assets.get(path),
      results: new Map(progress.results.map((result) => [result.stepId, result])),
      interviewMode,
      text,
      announce,
      complete(result: StepResult): void {
        save(withResult(progress, result));
        renderStepper();
        nextButton.hidden = index + 1 >= steps.length;
        navigation.hidden = backButton.hidden && nextButton.hidden;
      },
      restart(): void {
        save(restarted(progress));
        goTo(0, true);
      },
    };
    dependencies.docs.close();
    body.replaceChildren(renderStep(step, context));
    if (step.type === 'summary' && previousBest !== undefined && progress.bestScore !== undefined) {
      body.prepend(element('p', { class: 'iv-notice' }, [format(labels.bestScore, { score: formatScore(progress.bestScore.earned, progress.bestScore.possible) })]));
    }
    if (moveFocus) heading.focus();
  }

  const panel = element('section', { class: 'iv-panel', 'aria-labelledby': 'iv-step-heading' }, [heading, prompt, body, navigation]);
  // Power-user accelerators: Ctrl/Cmd+Enter triggers primary action; Alt+ArrowLeft/Right steps between reached steps.
  panel.addEventListener('keydown', (event) => {
    const isEditable = event.target instanceof HTMLElement
      && (event.target.isContentEditable || event.target.matches('input, textarea, select'));
    if (event.altKey && !event.ctrlKey && !event.metaKey && !event.shiftKey && !isEditable) {
      if (event.key === 'ArrowLeft' && progress.stepIndex > 0) {
        event.preventDefault();
        goTo(progress.stepIndex - 1, true);
        return;
      }
      if (event.key === 'ArrowRight' && progress.stepIndex + 1 < steps.length && isReachable(progress.stepIndex + 1)) {
        event.preventDefault();
        goTo(progress.stepIndex + 1, true);
        return;
      }
    }
    if (!(event.ctrlKey || event.metaKey) || event.key !== 'Enter') return;
    const primary = [...panel.querySelectorAll<HTMLElement>('button.iv-button--primary, a.iv-button--primary')]
      .find((el) => !el.hidden && !(el instanceof HTMLButtonElement && el.disabled) && el.offsetParent !== null);
    if (primary === undefined) return;
    event.preventDefault();
    primary.click();
  });

  root.replaceChildren(
    element('nav', { class: 'iv-progress', 'aria-label': labels.stepsNav }, [stepper, mobileStepper, modeSwitch]),
    notice,
    panel,
    liveRegion,
  );
  heading.id = 'iv-step-heading';

  const resumed = progress.stepIndex > 0;
  goTo(progress.stepIndex, false);
  if (resumed) {
    notice.textContent = labels.resumeNotice;
    notice.hidden = false;
    notice.append(' ', confirmButton(labels.restart, labels.restartConfirm, 'secondary', () => {
      save(restarted(progress));
      goTo(0, true);
    }));
  }
}
