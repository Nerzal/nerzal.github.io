/**
 * System design quiz, two question kinds mixed in one round. Term: pick the problem it solves, then judge which
 * trade-offs apply. Scenario: pick the component that fills the gap in a diagram. Nothing is stored.
 */
import { element, readJson, uniqueId } from './dom';
import { seededShuffle } from './domain/evaluate';
import { diagramWithGap, judgeOptions, topicScore, type OptionJudgement, type QuizOption, type QuizScenario, type QuizTopic } from './domain/quiz';
import { format, labelsByLanguage } from './labels';
import type { Language, Localized } from './types';
import { renderDiagram } from './ui/diagram';

const ui = {
  topicProgress: { en: 'Question {current} of {total}', de: 'Frage {current} von {total}' },
  score: { en: 'Score: {earned} of {possible}', de: 'Punkte: {earned} von {possible}' },
  problemPrompt: { en: 'Which problem does this solve?', de: 'Welches Problem löst das?' },
  diagramAfter: { en: 'The architecture diagram appears after you check, because it would give the answer away.', de: 'Das Architekturdiagramm erscheint nach dem Prüfen, vorher würde es die Antwort verraten.' },
  tradeoffPrompt: { en: 'Which drawbacks and trade-offs does it bring? One to four apply.', de: 'Welche Nachteile und Trade-offs bringt es mit? Eins bis vier treffen zu.' },
  problemRight: { en: 'Right, that is the problem it solves.', de: 'Richtig, genau das Problem löst es.' },
  problemWrong: { en: 'Not this one. The marked answer is the problem it solves.', de: 'Das nicht. Die markierte Antwort ist das Problem, das es löst.' },
  pickOne: { en: 'Pick one answer first.', de: 'Wähle zuerst eine Antwort.' },
  solvedBy: { en: 'Solves this', de: 'Löst das' },
  notThis: { en: 'Not this', de: 'Nicht das' },
  nextTerm: { en: 'Next question', de: 'Nächste Frage' },
  scenarioPrompt: { en: 'Which component belongs in the gap?', de: 'Welche Komponente gehört in die Lücke?' },
  scenarioCaption: { en: 'The box with the question mark is missing', de: 'Der Kasten mit dem Fragezeichen fehlt' },
  scenarioRight: { en: 'Right, that fits best.', de: 'Richtig, das passt am besten.' },
  scenarioWrong: { en: 'Not the best fit. The diagram now shows the marked answer in place.', de: 'Nicht die beste Wahl. Das Diagramm zeigt jetzt die markierte Antwort an ihrem Platz.' },
  fitsBest: { en: 'Fits best', de: 'Passt am besten' },
  weakerFit: { en: 'Weaker fit', de: 'Passt schlechter' },
  doneTitle: { en: 'Done', de: 'Geschafft' },
  doneText: { en: 'You scored {earned} of {possible} points. Right problem or component: {problems} of {total}.', de: 'Du hast {earned} von {possible} Punkten. Problem oder Komponente richtig: {problems} von {total}.' },
  weakHeading: { en: 'Worth another look', de: 'Lohnt einen zweiten Blick' },
  again: { en: 'New round', de: 'Neue Runde' },
} as const satisfies Record<string, Localized>;

type UiKey = keyof typeof ui;

/** Half terms, half scenarios per round; a new round draws a new sample from all 108 questions. */
const QUESTIONS_PER_KIND = 10;

type QuizItem = { readonly kind: 'term'; readonly topic: QuizTopic } | { readonly kind: 'scenario'; readonly scenario: QuizScenario };

interface TopicResult {
  readonly title: Localized;
  readonly earned: number;
  readonly possible: number;
  readonly problemSolved: boolean;
}

function start(root: HTMLElement, topics: readonly QuizTopic[], scenarios: readonly QuizScenario[]): void {
  const language: Language = root.dataset['lang'] === 'de' ? 'de' : 'en';
  const labels = labelsByLanguage[language];
  const text = (value: Localized): string => value[language];
  const say = (key: UiKey): string => ui[key][language];
  const live = element('p', { class: 'iv-visually-hidden', role: 'status', 'aria-live': 'polite' });
  const stage = element('div', { class: 'iv-quiz-stage' });
  root.replaceChildren(stage, live);

  let order: readonly QuizItem[] = [];
  let results: TopicResult[] = [];
  let seed = '';

  const announce = (message: string): void => {
    live.textContent = message;
  };

  function newRound(): void {
    // A fresh seed per round keeps answer positions from being memorised across rounds.
    seed = `${Date.now().toString(36)}${Math.random().toString(36).slice(2)}`;
    const items: readonly QuizItem[] = [
      ...seededShuffle(topics, `${seed}/terms`).slice(0, QUESTIONS_PER_KIND).map((topic): QuizItem => ({ kind: 'term', topic })),
      ...seededShuffle(scenarios, `${seed}/scenarios`).slice(0, QUESTIONS_PER_KIND).map((scenario): QuizItem => ({ kind: 'scenario', scenario })),
    ];
    order = seededShuffle(items, seed);
    results = [];
    showTopic(0);
  }

  function optionList(options: readonly QuizOption[], type: 'radio' | 'checkbox', seedKey: string): { list: HTMLElement; selected: () => ReadonlySet<string>; reveal: (judgements: readonly OptionJudgement[], badge: (judgement: OptionJudgement) => string, tone: (judgement: OptionJudgement) => 'right' | 'wrong' | undefined) => void } {
    const name = uniqueId('iv-quiz');
    const entries = seededShuffle(options, `${seed}/${seedKey}`).map((option, index) => {
      const id = uniqueId('iv-option');
      const input = element('input', { type, id, name, class: 'iv-answer-radio', value: option.id });
      const item = element('li', { class: 'iv-answer' }, [input, element('label', { for: id, class: 'iv-answer-label' }, [
        element('span', { class: 'iv-answer-head' }, [
          element('span', { class: 'iv-answer-letter', 'aria-hidden': 'true' }, [String.fromCharCode(65 + index)]),
          element('span', { class: 'iv-answer-text' }, [text(option.text)]),
        ]),
      ])]);
      return { option, input, item };
    });
    // Radios uncheck silently, so every change repaints the whole group.
    const paintSelection = (): void => {
      for (const entry of entries) entry.item.classList.toggle('iv-answer--selected', entry.input.checked);
    };
    for (const entry of entries) entry.input.addEventListener('change', paintSelection);
    return {
      list: element('ul', { class: `iv-answers iv-answers--stack iv-answers--${type}` }, entries.map((entry) => entry.item)),
      selected: () => new Set(entries.filter((entry) => entry.input.checked).map((entry) => entry.option.id)),
      reveal(judgements, badge, tone) {
        for (const entry of entries) {
          entry.input.disabled = true;
          entry.item.classList.remove('iv-answer--selected');
          const judgement = judgements.find((candidate) => candidate.option.id === entry.option.id);
          if (judgement === undefined) continue;
          const verdict = tone(judgement);
          if (verdict !== undefined) entry.item.classList.add(verdict === 'right' ? 'iv-answer--valid' : 'iv-answer--invalid');
          entry.item.append(element('p', { class: 'iv-why' }, [
            element('span', { class: verdict === undefined ? 'iv-verdict-badge' : `iv-verdict-badge iv-verdict-badge--${verdict}` }, [badge(judgement)]),
            ' ',
            text(entry.option.why),
          ]));
        }
      },
    };
  }

  function feedbackLine(): { element: HTMLElement; show: (message: string, tone: 'neutral' | 'good' | 'bad') => void } {
    const paragraph = element('p', { class: 'iv-feedback', hidden: true });
    return {
      element: paragraph,
      show(message, tone) {
        paragraph.hidden = false;
        paragraph.textContent = message;
        paragraph.className = `iv-feedback iv-feedback--${tone}`;
        announce(message);
      },
    };
  }

  function actionButton(label: string, variant: 'primary' | 'secondary', onClick: () => void): HTMLButtonElement {
    const created = element('button', { type: 'button', class: `iv-button iv-button--${variant}` }, [label]);
    created.addEventListener('click', onClick);
    return created;
  }

  function scoreText(): string {
    const earned = results.reduce((sum, result) => sum + result.earned, 0);
    const possible = results.reduce((sum, result) => sum + result.possible, 0);
    return format(say('score'), { earned, possible });
  }

  function showTopic(index: number): void {
    const next = order[index];
    if (next === undefined) {
      showResults();
      return;
    }
    const header = element('div', { class: 'iv-quiz-meta' }, [
      element('span', {}, [format(say('topicProgress'), { current: index + 1, total: order.length })]),
      element('span', {}, [scoreText()]),
    ]);
    const progress = element('progress', { class: 'iv-quiz-progress', max: String(order.length), value: String(index), 'aria-hidden': 'true' });
    const card = next.kind === 'term' ? termCard(next.topic, index, header) : scenarioCard(next.scenario, index, header);
    stage.replaceChildren(element('section', { class: 'iv-quiz-card' }, [header, progress, ...card.children]));
    if (index > 0) {
      card.heading.focus({ preventScroll: true });
      stage.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }
  }

  function nextButtonFor(index: number): HTMLButtonElement {
    const created = actionButton(index + 1 < order.length ? say('nextTerm') : labels.finish, 'primary', () => {
      showTopic(index + 1);
    });
    created.hidden = true;
    return created;
  }

  function scenarioCard(scenario: QuizScenario, index: number, header: HTMLElement): { heading: HTMLElement; children: readonly HTMLElement[] } {
    const heading = element('h2', { class: 'iv-quiz-term', tabindex: '-1' }, [text(scenario.title)]);
    const diagramHost = element('div', {}, [renderDiagram(diagramWithGap(scenario.diagram, scenario.gap, ui.scenarioCaption), { language, labels })]);
    const choices = optionList(scenario.options, 'radio', `${scenario.id}/options`);
    const feedback = feedbackLine();
    const nextButton = nextButtonFor(index);
    const check = actionButton(labels.check, 'primary', () => {
      const selected = choices.selected();
      if (selected.size === 0) {
        feedback.show(say('pickOne'), 'neutral');
        return;
      }
      const judgements = judgeOptions(scenario.options, selected);
      choices.reveal(
        judgements,
        (judgement) => (judgement.option.correct ? say('fitsBest') : say('weakerFit')),
        (judgement) => (judgement.option.correct ? 'right' : judgement.selected ? 'wrong' : undefined),
      );
      const solved = judgements.every((judgement) => judgement.judgedCorrectly);
      results = [...results, { title: scenario.title, earned: solved ? 1 : 0, possible: 1, problemSolved: solved }];
      feedback.show(say(solved ? 'scenarioRight' : 'scenarioWrong'), solved ? 'good' : 'bad');
      diagramHost.replaceChildren(renderDiagram(scenario.diagram, { language, labels }));
      header.lastElementChild?.replaceChildren(scoreText());
      check.hidden = true;
      nextButton.hidden = false;
      nextButton.focus();
    });
    return {
      heading,
      children: [
        heading,
        element('p', { class: 'iv-quiz-scenario' }, [text(scenario.prompt)]),
        diagramHost,
        element('fieldset', { class: 'iv-quiz-group' }, [
          element('legend', { class: 'iv-quiz-prompt' }, [say('scenarioPrompt')]),
          choices.list,
          feedback.element,
          element('div', { class: 'iv-actions' }, [check, nextButton]),
        ]),
      ],
    };
  }

  function termCard(topic: QuizTopic, index: number, header: HTMLElement): { heading: HTMLElement; children: readonly HTMLElement[] } {
    const heading = element('h2', { class: 'iv-quiz-term', tabindex: '-1' }, [text(topic.term)]);

    const problems = optionList(topic.problems, 'radio', `${topic.id}/problems`);
    const problemFeedback = feedbackLine();
    const diagramHost = element('div');
    const diagramNote = element('p', { class: 'iv-quiz-hint' }, [say('diagramAfter')]);
    const tradeoffHost = element('div');
    const problemCheck = actionButton(labels.check, 'primary', () => {
      const selected = problems.selected();
      if (selected.size === 0) {
        problemFeedback.show(say('pickOne'), 'neutral');
        return;
      }
      const judgements = judgeOptions(topic.problems, selected);
      // Radio semantics: the right answer is green, a wrong pick red, untouched wrong answers stay neutral.
      problems.reveal(
        judgements,
        (judgement) => (judgement.option.correct ? say('solvedBy') : say('notThis')),
        (judgement) => (judgement.option.correct ? 'right' : judgement.selected ? 'wrong' : undefined),
      );
      const solved = judgements.every((judgement) => judgement.judgedCorrectly);
      problemFeedback.show(say(solved ? 'problemRight' : 'problemWrong'), solved ? 'good' : 'bad');
      problemCheck.hidden = true;
      diagramNote.hidden = true;
      if (topic.diagram !== undefined) diagramHost.replaceChildren(renderDiagram(topic.diagram, { language, labels }));
      showTradeoffs(judgements);
    });

    function showTradeoffs(problemJudgements: readonly OptionJudgement[]): void {
      const tradeoffs = optionList(topic.tradeoffs, 'checkbox', `${topic.id}/tradeoffs`);
      const tradeoffFeedback = feedbackLine();
      const nextButton = nextButtonFor(index);
      const tradeoffCheck = actionButton(labels.check, 'primary', () => {
        const selected = tradeoffs.selected();
        if (selected.size === 0) {
          tradeoffFeedback.show(labels.nothingSelected, 'neutral');
          return;
        }
        const judgements = judgeOptions(topic.tradeoffs, selected);
        tradeoffs.reveal(judgements, (judgement) => {
          if (judgement.judgedCorrectly) return judgement.selected ? labels.verdictRightSelected : labels.verdictRightSkipped;
          return judgement.option.correct ? labels.verdictMissed : labels.verdictFalsePick;
        }, (judgement) => (judgement.judgedCorrectly ? 'right' : 'wrong'));
        const score = topicScore(problemJudgements, judgements);
        results = [...results, { title: topic.term, ...score, problemSolved: problemJudgements.every((judgement) => judgement.judgedCorrectly) }];
        const correct = judgements.filter((judgement) => judgement.judgedCorrectly).length;
        tradeoffFeedback.show(format(labels.correctlyJudged, { correct, total: judgements.length }), correct === judgements.length ? 'good' : 'neutral');
        tradeoffCheck.hidden = true;
        nextButton.hidden = false;
        header.lastElementChild?.replaceChildren(scoreText());
        nextButton.focus();
      });
      tradeoffHost.replaceChildren(element('fieldset', { class: 'iv-quiz-group' }, [
        element('legend', { class: 'iv-quiz-prompt' }, [say('tradeoffPrompt')]),
        tradeoffs.list,
        tradeoffFeedback.element,
        element('div', { class: 'iv-actions' }, [tradeoffCheck, nextButton]),
      ]));
    }

    return {
      heading,
      children: [
        heading,
        element('fieldset', { class: 'iv-quiz-group' }, [
          element('legend', { class: 'iv-quiz-prompt' }, [say('problemPrompt')]),
          problems.list,
          problemFeedback.element,
          element('div', { class: 'iv-actions' }, [problemCheck]),
          topic.diagram === undefined ? null : diagramNote,
        ]),
        diagramHost,
        tradeoffHost,
      ],
    };
  }

  function showResults(): void {
    const earned = results.reduce((sum, result) => sum + result.earned, 0);
    const possible = results.reduce((sum, result) => sum + result.possible, 0);
    const problemsSolved = results.filter((result) => result.problemSolved).length;
    const weak = results.filter((result) => !result.problemSolved || result.earned < result.possible - 1);
    const heading = element('h2', { class: 'iv-quiz-term', tabindex: '-1' }, [say('doneTitle')]);
    stage.replaceChildren(element('section', { class: 'iv-quiz-card' }, [
      heading,
      element('p', {}, [format(say('doneText'), { earned, possible, problems: problemsSolved, total: results.length })]),
      weak.length === 0 ? null : element('h3', { class: 'iv-section-label' }, [say('weakHeading')]),
      weak.length === 0 ? null : element('ul', { class: 'iv-quiz-weak' }, weak.map((result) => element('li', {}, [
        `${text(result.title)} (${String(result.earned)}/${String(result.possible)})`,
      ]))),
      element('div', { class: 'iv-actions' }, [actionButton(say('again'), 'primary', newRound)]),
    ]));
    heading.focus({ preventScroll: true });
    stage.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }

  newRound();
}

function main(): void {
  const root = document.getElementById('iv-quiz');
  const topics = readJson('iv-quiz-data') as readonly QuizTopic[] | undefined;
  const scenarios = (readJson('iv-quiz-scenarios') as readonly QuizScenario[] | undefined) ?? [];
  if (root === null || topics === undefined || topics.length === 0) return;
  start(root, topics, scenarios);
}

main();
