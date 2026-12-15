/** Story bank page: STAR stories, question coverage, practice, project deep-dive, backup. Everything stays in localStorage. */
import { element } from './dom';
import {
  competencyIds, emptyStore, hasNumber, mergedStore, newStory, parsePractice, parseStore, practiceKey, storiesFor, storiesKey,
  type PracticeRatings, type Story, type StoryField, type StoryStore,
} from './domain/stories';
import { format, labelsByLanguage } from './labels';
import { competencyNames, deepDiveQuestions, exampleDeepDive, exampleSources, exampleStory, questions, ui, type Question, type UiKey } from './storiesContent';
import type { Language } from './types';
import { formatDuration } from './ui/answerFirst';

const practiceSeconds = 120;

function readJsonFromStorage(key: string): unknown {
  try {
    return JSON.parse(window.localStorage.getItem(key) ?? 'null') as unknown;
  } catch {
    return undefined;
  }
}

/** localStorage can be missing or throw (private mode, quota); the page still works for the visit. */
function writeJsonToStorage(key: string, value: unknown): void {
  try {
    window.localStorage.setItem(key, JSON.stringify(value));
  } catch {
    // see function comment
  }
}

function newId(): string {
  return `${Date.now().toString(36)}${Math.random().toString(36).slice(2, 8)}`;
}

function start(root: HTMLElement): void {
  const language: Language = root.dataset['lang'] === 'de' ? 'de' : 'en';
  const labels = labelsByLanguage[language];
  const say = (key: UiKey): string => ui[key][language];
  const linkPrefix = language === 'de' ? '/de' : '';
  let store: StoryStore = parseStore(readJsonFromStorage(storiesKey)) ?? emptyStore;
  let ratings: PracticeRatings = parsePractice(readJsonFromStorage(practiceKey));

  const saveStore = (next: StoryStore): void => {
    store = next;
    writeJsonToStorage(storiesKey, store);
  };
  const updateStory = (id: string, change: Partial<Story>): void => {
    saveStore({ ...store, stories: store.stories.map((story) => (story.id === id ? { ...story, ...change } : story)) });
  };

  const storiesHost = element('div', { class: 'iv-story-list' });
  const coverageHost = element('div');
  const practiceHost = element('div');
  const status = element('p', { class: 'iv-answer-hint', role: 'status' });

  const storyTitle = (story: Story): string => (story.title.trim() === '' ? say('untitled') : story.title.trim());

  const fieldBlock = (story: Story, field: StoryField, hintKey: UiKey): HTMLElement => {
    const id = `iv-story-${story.id}-${field}`;
    const hint = element('p', { class: 'iv-answer-hint' }, [say(hintKey)]);
    const input = element(field === 'title' ? 'input' : 'textarea', { id, class: field === 'title' ? 'iv-story-input' : 'iv-answer-field', ...(field === 'title' ? { type: 'text', maxlength: '120' } : { rows: field === 'evidence' || field === 'different' ? '2' : '3' }) });
    input.value = story[field];
    input.addEventListener('input', () => {
      updateStory(story.id, { [field]: input.value });
      if (field === 'result') {
        const missing = !hasNumber(input.value);
        hint.textContent = say(missing ? 'hintResultMissing' : 'hintResult');
        hint.classList.toggle('iv-hint--warn', missing);
      }
      if (field === 'title') summaryLabel(story.id).textContent = storyTitle({ ...story, title: input.value });
      status.textContent = say('saved');
    });
    return element('div', { class: 'iv-story-field' }, [element('label', { class: 'iv-answer-title', for: id }, [say(field)]), hint, input]);
  };

  const summaryLabel = (id: string): HTMLElement => {
    const found = storiesHost.querySelector<HTMLElement>(`[data-story-title="${id}"]`);
    return found ?? element('span');
  };

  const tagBlock = (story: Story): HTMLElement => element('fieldset', { class: 'iv-story-tags' }, [
    element('legend', { class: 'iv-answer-title' }, [say('competencies')]),
    ...competencyIds.map((competency) => {
      const box = element('input', { type: 'checkbox', checked: story.tags.includes(competency) });
      box.addEventListener('change', () => {
        const current = store.stories.find((candidate) => candidate.id === story.id) ?? story;
        const tags = box.checked ? [...current.tags, competency] : current.tags.filter((tag) => tag !== competency);
        updateStory(story.id, { tags });
        renderCoverage();
        status.textContent = say('saved');
      });
      return element('label', { class: 'iv-story-tag' }, [box, ' ', competencyNames[competency][language]]);
    }),
  ]);

  const deleteButton = (story: Story): HTMLElement => {
    const button = element('button', { type: 'button', class: 'iv-button iv-button--ghost' }, [say('remove')]);
    let armed = false;
    button.addEventListener('click', () => {
      if (!armed) {
        armed = true;
        button.textContent = say('removeConfirm');
        return;
      }
      saveStore({ ...store, stories: store.stories.filter((candidate) => candidate.id !== story.id) });
      renderStories();
      renderCoverage();
    });
    button.addEventListener('blur', () => {
      armed = false;
      button.textContent = say('remove');
    });
    return button;
  };

  const storyCard = (story: Story, open: boolean): HTMLElement => element('details', { class: 'iv-story', open }, [
    element('summary', { class: 'iv-story-summary' }, [element('span', { 'data-story-title': story.id }, [storyTitle(story)])]),
    fieldBlock(story, 'title', 'hintTitle'),
    fieldBlock(story, 'situation', 'hintSituation'),
    fieldBlock(story, 'task', 'hintTask'),
    fieldBlock(story, 'action', 'hintAction'),
    fieldBlock(story, 'result', 'hintResult'),
    fieldBlock(story, 'evidence', 'hintEvidence'),
    fieldBlock(story, 'different', 'hintDifferent'),
    tagBlock(story),
    element('div', { class: 'iv-actions' }, [deleteButton(story)]),
  ]);

  const renderStories = (focusId?: string): void => {
    storiesHost.replaceChildren(...(store.stories.length === 0
      ? [element('p', { class: 'iv-answer-hint' }, [say('noStories')])]
      : store.stories.map((story) => storyCard(story, story.id === focusId))));
    if (focusId !== undefined) storiesHost.querySelector<HTMLElement>(`#iv-story-${focusId}-title`)?.focus();
  };

  const coverageRow = (question: Question): HTMLElement => {
    const matching = storiesFor(question.competencies, store.stories);
    const isStory = question.competencies.length > 0;
    const state = !isStory ? 'free' : matching.length > 0 ? 'covered' : 'missing';
    const detail = !isStory
      ? say('notAStory')
      : matching.length > 0 ? format(say('covered'), { titles: matching.map(storyTitle).join(', ') }) : say('uncovered');
    return element('li', { class: `iv-cover iv-cover--${state}` }, [
      element('span', { class: 'iv-cover-question' }, [question.text[language]]),
      element('span', { class: 'iv-cover-detail' }, [detail]),
    ]);
  };

  const renderCoverage = (): void => {
    coverageHost.replaceChildren(element('ul', { class: 'iv-cover-list' }, questions.map(coverageRow)));
  };

  const starFields = (source: Readonly<Record<StoryField, string>>): HTMLElement => element('dl', { class: 'iv-star' }, (['situation', 'task', 'action', 'result', 'evidence', 'different'] as const).flatMap((field) => (
    source[field].trim() === '' ? [] : [element('dt', {}, [say(field)]), element('dd', {}, [source[field]])]
  )));

  // Practice: IOSP split into pick (random), run (timer + answer) and compare (story + rating).
  let lastQuestionId = '';
  const pickQuestion = (): Question => {
    const candidates = questions.filter((question) => question.id !== lastQuestionId);
    const picked = candidates[Math.floor(Math.random() * candidates.length)];
    if (picked === undefined) throw new Error('no practice questions defined');
    return picked;
  };

  const compareView = (question: Question): HTMLElement => {
    const matching = storiesFor(question.competencies, store.stories);
    const first = matching[0];
    const shown = question.competencies.length === 0
      ? null
      : first === undefined
        ? element('p', { class: 'iv-answer-hint' }, [say('noMatchingStory')])
        : element('div', { class: 'iv-answer iv-answer--done' }, [element('h3', { class: 'iv-answer-title' }, [storyTitle(first)]), starFields(first)]);
    const ratingStatus = element('p', { class: 'iv-rate-status', role: 'status' });
    const choices = [['full', labels.rateFull], ['partial', labels.ratePartial], ['none', labels.rateNone]] as const;
    const buttons = choices.map(([value, label]) => {
      const button = element('button', { type: 'button', class: 'iv-button iv-button--secondary', 'aria-pressed': String(ratings[question.id] === value) }, [label]);
      button.addEventListener('click', () => {
        ratings = { ...ratings, [question.id]: value };
        writeJsonToStorage(practiceKey, ratings);
        for (const other of buttons) other.setAttribute('aria-pressed', String(other === button));
        ratingStatus.textContent = format(labels.rated, { rating: label });
      });
      return button;
    });
    return element('div', {}, [
      shown,
      element('div', { class: 'iv-rate' }, [
        element('p', { class: 'iv-rate-title' }, [labels.rateTitle]),
        element('div', { class: 'iv-actions' }, buttons),
        ratingStatus,
      ]),
    ]);
  };

  const ratingLabel = (rating: 'full' | 'partial' | 'none'): string => (rating === 'full' ? labels.rateFull : rating === 'partial' ? labels.ratePartial : labels.rateNone);

  const runPractice = (): void => {
    const question = pickQuestion();
    lastQuestionId = question.id;
    const previous = ratings[question.id];
    const timer = element('p', { class: 'iv-answer-time', 'aria-live': 'off' });
    const field = element('textarea', { id: 'iv-practice-field', class: 'iv-answer-field', rows: '5' });
    const started = Date.now();
    const tick = window.setInterval(() => {
      if (!timer.isConnected) {
        window.clearInterval(tick);
        return;
      }
      const left = practiceSeconds - Math.floor((Date.now() - started) / 1000);
      timer.textContent = left > 0 ? format(say('timeLeft'), { time: formatDuration(left) }) : say('timeUp');
    }, 1000);
    timer.textContent = format(say('timeLeft'), { time: formatDuration(practiceSeconds) });
    const revealButton = element('button', { type: 'button', class: 'iv-button iv-button--primary' }, [say('practiceReveal')]);
    const nextButton = element('button', { type: 'button', class: 'iv-button iv-button--ghost' }, [say('practiceNext')]);
    const actionsRow = element('div', { class: 'iv-actions' }, [revealButton, nextButton]);
    const panel = element('div', { class: 'iv-answer' }, [
      element('p', { class: 'iv-practice-question' }, [question.text[language]]),
      previous === undefined ? null : element('p', { class: 'iv-answer-hint' }, [format(say('lastRating'), { rating: ratingLabel(previous) })]),
      element('label', { class: 'iv-answer-hint', for: 'iv-practice-field' }, [say('practiceAnswer')]),
      field,
      timer,
      actionsRow,
    ]);
    revealButton.addEventListener('click', () => {
      window.clearInterval(tick);
      timer.remove();
      revealButton.remove();
      field.readOnly = true;
      panel.append(compareView(question));
    });
    nextButton.addEventListener('click', () => {
      window.clearInterval(tick);
      runPractice();
    });
    practiceHost.replaceChildren(panel);
    field.focus();
  };

  const startButton = element('button', { type: 'button', class: 'iv-button iv-button--primary' }, [say('practiceStart')]);
  startButton.addEventListener('click', runPractice);

  const deepDive = (): HTMLElement => element('div', { class: 'iv-deep' }, deepDiveQuestions.map((question) => {
    const id = `iv-deep-${question.id}`;
    const field = element('textarea', { id, class: 'iv-answer-field', rows: '3' });
    field.value = store.deepDive[question.id] ?? '';
    field.addEventListener('input', () => {
      saveStore({ ...store, deepDive: { ...store.deepDive, [question.id]: field.value } });
      status.textContent = say('saved');
    });
    return element('div', { class: 'iv-story-field' }, [element('label', { class: 'iv-answer-title', for: id }, [question.text[language]]), field]);
  }));

  const backup = (): HTMLElement => {
    const exportButton = element('button', { type: 'button', class: 'iv-button iv-button--secondary' }, [say('export')]);
    exportButton.addEventListener('click', () => {
      const url = URL.createObjectURL(new Blob([JSON.stringify(store, null, 2)], { type: 'application/json' }));
      const link = element('a', { href: url, download: 'interview-stories.json' });
      link.click();
      URL.revokeObjectURL(url);
    });
    const fileInput = element('input', { type: 'file', accept: 'application/json,.json', id: 'iv-import', class: 'iv-visually-hidden' });
    fileInput.addEventListener('change', () => {
      const file = fileInput.files?.[0];
      if (file === undefined) return;
      void file.text().then((content) => {
        let imported: StoryStore | undefined;
        try {
          imported = parseStore(JSON.parse(content));
        } catch {
          imported = undefined;
        }
        if (imported === undefined) {
          status.textContent = say('importFailed');
          return;
        }
        saveStore(mergedStore(store, imported));
        renderStories();
        renderCoverage();
        deepHost.replaceChildren(deepDive());
        status.textContent = format(say('imported'), { count: imported.stories.length });
      });
      fileInput.value = '';
    });
    return element('div', { class: 'iv-actions' }, [
      exportButton,
      element('label', { class: 'iv-button iv-button--secondary', for: 'iv-import' }, [say('import')]),
      fileInput,
    ]);
  };

  const exampleBlock = (): HTMLElement => element('section', { class: 'iv-example' }, [
    element('h2', { class: 'iv-stories-heading' }, [element('span', { class: 'iv-level-chip iv-level--beginner' }, [say('exampleBadge')]), ' ', say('exampleTitle')]),
    element('p', { class: 'iv-answer-hint' }, [say('exampleHint')]),
    element('details', { class: 'iv-story' }, [
      element('summary', { class: 'iv-story-summary' }, [`${say('exampleStory')}: ${exampleStory.title[language]}`]),
      starFields({
        title: '', situation: exampleStory.situation[language], task: exampleStory.task[language], action: exampleStory.action[language],
        result: exampleStory.result[language], evidence: exampleStory.evidence[language], different: exampleStory.different[language],
      }),
    ]),
    element('details', { class: 'iv-story' }, [
      element('summary', { class: 'iv-story-summary' }, [say('exampleDeep')]),
      element('dl', { class: 'iv-star' }, exampleDeepDive.flatMap((entry) => [
        element('dt', {}, [deepDiveQuestions.find((question) => question.id === entry.id)?.text[language] ?? entry.id]),
        element('dd', {}, [entry.answer[language]]),
      ])),
    ]),
    element('p', { class: 'iv-answer-hint' }, [
      `${say('sources')}: `,
      ...exampleSources.flatMap((source, index) => [index === 0 ? '' : ' · ', element('a', { href: `${linkPrefix}${source.path}` }, [source.title[language]])]),
    ]),
  ]);

  const section = (titleKey: UiKey, hintKey: UiKey, ...content: readonly (HTMLElement | null)[]): HTMLElement => element('section', { class: 'iv-stories-section' }, [
    element('h2', { class: 'iv-stories-heading' }, [say(titleKey)]),
    element('p', { class: 'iv-answer-hint' }, [say(hintKey)]),
    ...content,
  ]);

  const addButton = element('button', { type: 'button', class: 'iv-button iv-button--primary' }, [say('newStory')]);
  addButton.addEventListener('click', () => {
    const story = newStory(newId());
    saveStore({ ...store, stories: [...store.stories, story] });
    renderStories(story.id);
    renderCoverage();
  });
  const deepHost = element('div', {}, [deepDive()]);

  renderStories();
  renderCoverage();
  root.replaceChildren(
    section('storiesTitle', 'storiesHint', storiesHost, element('div', { class: 'iv-actions' }, [addButton])),
    section('coverageTitle', 'coverageHint', coverageHost),
    section('practiceTitle', 'practiceHint', element('div', { class: 'iv-actions' }, [startButton]), practiceHost),
    section('deepTitle', 'deepHint', deepHost),
    section('backupTitle', 'backupHint', backup(), status),
    exampleBlock(),
  );
}

const root = document.getElementById('iv-stories');
if (root !== null) start(root);
