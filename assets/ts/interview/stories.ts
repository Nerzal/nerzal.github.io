/** Story bank page: 4 focused tabs (Stories, Coverage, Practice, Deep-Dive), debounced save status, full backup. */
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

/** localStorage can be missing or throw (private mode, quota); returns false when persistence fails. */
function writeJsonToStorage(key: string, value: unknown): boolean {
  try {
    window.localStorage.setItem(key, JSON.stringify(value));
    return true;
  } catch {
    return false;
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

  let lastSaveOk = true;
  const saveStore = (next: StoryStore): boolean => {
    store = next;
    lastSaveOk = writeJsonToStorage(storiesKey, store);
    return lastSaveOk;
  };
  const updateStory = (id: string, change: Partial<Story>): boolean => (
    saveStore({ ...store, stories: store.stories.map((story) => (story.id === id ? { ...story, ...change } : story)) })
  );

  const storiesHost = element('div', { class: 'iv-story-list' });
  const coverageHost = element('div');
  const practiceHost = element('div');
  const status = element('p', { class: 'iv-save-status', role: 'status', 'aria-live': 'polite' });

  let statusTimer: number | undefined;
  const announceSaved = (): void => {
    window.clearTimeout(statusTimer);
    if (!lastSaveOk) {
      status.textContent = say('saveFailed');
      status.classList.add('iv-hint--warn');
      return;
    }
    status.classList.remove('iv-hint--warn');
    status.textContent = say('saving');
    statusTimer = window.setTimeout(() => {
      status.textContent = say('saved');
    }, 1000);
  };

  const storyTitle = (story: Story): string => (story.title.trim() === '' ? say('untitled') : story.title.trim());

  const fieldBlock = (story: Story, field: StoryField, hintKey: UiKey): HTMLElement => {
    const id = `iv-story-${story.id}-${field}`;
    const initialMissingNumber = field === 'result' && story.result.trim() !== '' && !hasNumber(story.result);
    const hint = element('p', { class: initialMissingNumber ? 'iv-answer-hint iv-hint--warn' : 'iv-answer-hint' }, [say(initialMissingNumber ? 'hintResultMissing' : hintKey)]);
    const input = element(field === 'title' ? 'input' : 'textarea', { id, class: field === 'title' ? 'iv-story-input' : 'iv-answer-field', ...(field === 'title' ? { type: 'text', maxlength: '120' } : { rows: field === 'evidence' || field === 'different' ? '2' : '3' }) });
    input.value = story[field];
    input.addEventListener('input', () => {
      updateStory(story.id, { [field]: input.value });
      if (field === 'result') {
        const missing = input.value.trim() !== '' && !hasNumber(input.value);
        hint.textContent = say(missing ? 'hintResultMissing' : 'hintResult');
        hint.classList.toggle('iv-hint--warn', missing);
      }
      if (field === 'title') summaryLabel(story.id).textContent = storyTitle({ ...story, title: input.value });
      announceSaved();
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
        announceSaved();
      });
      return element('label', { class: 'iv-story-tag' }, [box, ' ', competencyNames[competency][language]]);
    }),
  ]);

  const deleteButton = (story: Story): HTMLElement => {
    const btn = element('button', { type: 'button', class: 'iv-button iv-button--ghost' }, [say('remove')]);
    let armed = false;
    btn.addEventListener('click', () => {
      if (!armed) {
        armed = true;
        btn.textContent = say('removeConfirm');
        btn.classList.add('iv-button--armed');
        return;
      }
      saveStore({ ...store, stories: store.stories.filter((candidate) => candidate.id !== story.id) });
      renderStories();
      renderCoverage();
      updateTabCounts();
    });
    btn.addEventListener('blur', () => {
      armed = false;
      btn.textContent = say('remove');
      btn.classList.remove('iv-button--armed');
    });
    return btn;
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
    const tagsBar = !isStory ? null : element('div', { class: 'iv-cover-tags' }, question.competencies.map((comp) => (
      element('span', { class: 'iv-cover-tag' }, [competencyNames[comp][language]])
    )));
    const quickAdd = state !== 'missing' ? null : (() => {
      const btn = element('button', { type: 'button', class: 'iv-button iv-button--secondary iv-cover-add' }, [say('addStoryForQuestion')]);
      btn.addEventListener('click', () => {
        const story: Story = { ...newStory(newId()), tags: [...question.competencies] };
        saveStore({ ...store, stories: [...store.stories, story] });
        selectTab(0);
        renderStories(story.id);
        renderCoverage();
        updateTabCounts();
      });
      return btn;
    })();
    return element('li', { class: `iv-cover iv-cover--${state}` }, [
      element('div', {}, [
        element('span', { class: 'iv-cover-question' }, [question.text[language]]),
        tagsBar,
      ]),
      element('div', { class: 'iv-cover-status' }, [
        element('span', { class: 'iv-cover-detail' }, [detail]),
        quickAdd,
      ]),
    ]);
  };

  const renderCoverage = (): void => {
    coverageHost.replaceChildren(element('ul', { class: 'iv-cover-list' }, questions.map(coverageRow)));
    updateTabCounts();
  };

  const starFields = (source: Readonly<Record<StoryField, string>>): HTMLElement => element('dl', { class: 'iv-star' }, (['situation', 'task', 'action', 'result', 'evidence', 'different'] as const).flatMap((field) => (
    source[field].trim() === '' ? [] : [element('dt', {}, [say(field)]), element('dd', {}, [source[field]])]
  )));

  // Practice: weighted toward unrated / missed / partial questions so weak spots get drilled more often.
  let lastQuestionId = '';
  const pickQuestion = (): Question => {
    const candidates = questions.filter((question) => question.id !== lastQuestionId);
    const pool = candidates.flatMap((question) => {
      const rating = ratings[question.id];
      const weight = rating === undefined || rating === 'none' ? 3 : rating === 'partial' ? 2 : 1;
      return Array.from({ length: weight }, () => question);
    });
    const picked = pool[Math.floor(Math.random() * pool.length)];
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
        : element('div', { class: 'iv-compare-stories' }, [
          element('div', { class: 'iv-answer iv-answer--done' }, [element('h3', { class: 'iv-answer-title' }, [storyTitle(first)]), starFields(first)]),
          ...matching.slice(1).map((extra) => element('details', { class: 'iv-story' }, [
            element('summary', { class: 'iv-story-summary' }, [storyTitle(extra)]),
            starFields(extra),
          ])),
        ]);
    const ratingStatus = element('p', { class: 'iv-rate-status', role: 'status' });
    const choices = [['full', labels.rateFull], ['partial', labels.ratePartial], ['none', labels.rateNone]] as const;
    const buttons = choices.map(([value, label]) => {
      const btn = element('button', { type: 'button', class: 'iv-button iv-button--secondary', 'aria-pressed': String(ratings[question.id] === value) }, [label]);
      btn.addEventListener('click', () => {
        ratings = { ...ratings, [question.id]: value };
        writeJsonToStorage(practiceKey, ratings);
        for (const other of buttons) other.setAttribute('aria-pressed', String(other === btn));
        ratingStatus.textContent = format(labels.rated, { rating: label });
      });
      return btn;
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

  let activePracticeTimer: number | undefined;
  const stopPractice = (clearUi: boolean): void => {
    window.clearInterval(activePracticeTimer);
    activePracticeTimer = undefined;
    if (clearUi) {
      practiceHost.replaceChildren();
      startButton.hidden = false;
      startButton.focus();
    }
  };

  const runPractice = (): void => {
    stopPractice(false);
    const question = pickQuestion();
    lastQuestionId = question.id;
    const previous = ratings[question.id];
    const timer = element('p', { class: 'iv-answer-time', 'aria-live': 'off' });
    const field = element('textarea', { id: 'iv-practice-field', class: 'iv-answer-field', rows: '5' });
    const started = Date.now();
    activePracticeTimer = window.setInterval(() => {
      if (!timer.isConnected) {
        stopPractice(false);
        return;
      }
      const left = practiceSeconds - Math.floor((Date.now() - started) / 1000);
      timer.textContent = left > 0 ? format(say('timeLeft'), { time: formatDuration(left) }) : say('timeUp');
    }, 1000);
    timer.textContent = format(say('timeLeft'), { time: formatDuration(practiceSeconds) });
    const revealButton = element('button', { type: 'button', class: 'iv-button iv-button--primary' }, [say('practiceReveal')]);
    const nextButton = element('button', { type: 'button', class: 'iv-button iv-button--secondary' }, [say('practiceNext')]);
    const stopButton = element('button', { type: 'button', class: 'iv-button iv-button--ghost' }, [say('practiceStop')]);
    const actionsRow = element('div', { class: 'iv-actions' }, [revealButton, nextButton, stopButton]);
    const panel = element('div', { class: 'iv-answer' }, [
      element('p', { class: 'iv-practice-question' }, [question.text[language]]),
      previous === undefined ? null : element('p', { class: 'iv-answer-hint' }, [format(say('lastRating'), { rating: ratingLabel(previous) })]),
      element('label', { class: 'iv-answer-hint', for: 'iv-practice-field' }, [say('practiceAnswer')]),
      field,
      timer,
      actionsRow,
    ]);
    revealButton.addEventListener('click', () => {
      stopPractice(false);
      timer.remove();
      revealButton.remove();
      field.readOnly = true;
      const compared = compareView(question);
      panel.append(compared);
      const firstBtn = compared.querySelector<HTMLButtonElement>('.iv-rate button');
      firstBtn?.focus();
    });
    nextButton.addEventListener('click', () => {
      stopPractice(false);
      runPractice();
    });
    stopButton.addEventListener('click', () => {
      stopPractice(true);
    });
    startButton.hidden = true;
    practiceHost.replaceChildren(panel);
    field.focus();
  };

  const startButton = element('button', { type: 'button', class: 'iv-button iv-button--primary' }, [say('practiceStart')]);
  startButton.addEventListener('click', runPractice);

  const deepDive = (): HTMLElement => element('div', { class: 'iv-deep' }, deepDiveQuestions.map((question) => {
    const id = `iv-deep-${question.id}`;
    const currentVal = store.deepDive[question.id] ?? '';
    const field = element('textarea', { id, class: 'iv-answer-field', rows: '3' });
    field.value = currentVal;
    const dot = element('span', { class: currentVal.trim() !== '' ? 'iv-deep-dot iv-deep-dot--filled' : 'iv-deep-dot', 'aria-hidden': 'true' });
    field.addEventListener('input', () => {
      saveStore({ ...store, deepDive: { ...store.deepDive, [question.id]: field.value } });
      dot.classList.toggle('iv-deep-dot--filled', field.value.trim() !== '');
      updateTabCounts();
      announceSaved();
    });
    return element('details', { class: 'iv-story iv-deep-item' }, [
      element('summary', { class: 'iv-story-summary' }, [dot, ' ', question.text[language]]),
      element('div', { class: 'iv-story-field' }, [
        element('label', { class: 'iv-sr', for: id }, [question.text[language]]),
        field,
      ]),
    ]);
  }));

  const backup = (): HTMLElement => {
    const exportButton = element('button', { type: 'button', class: 'iv-button iv-button--secondary' }, [say('export')]);
    exportButton.addEventListener('click', () => {
      const payload = { ...store, ratings };
      const url = URL.createObjectURL(new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json' }));
      const link = element('a', { href: url, download: 'interview-stories.json' });
      link.click();
      URL.revokeObjectURL(url);
      status.classList.remove('iv-hint--warn');
      status.textContent = say('exported');
    });
    const fileInput = element('input', { type: 'file', accept: 'application/json,.json', id: 'iv-import', class: 'iv-visually-hidden' });
    fileInput.addEventListener('change', () => {
      const file = fileInput.files?.[0];
      if (file === undefined) return;
      void file.text().then((content) => {
        let raw: unknown;
        let imported: StoryStore | undefined;
        try {
          raw = JSON.parse(content) as unknown;
          imported = parseStore(raw);
        } catch {
          imported = undefined;
        }
        if (imported === undefined) {
          status.textContent = say('importFailed');
          return;
        }
        saveStore(mergedStore(store, imported));
        if (typeof raw === 'object' && raw !== null && 'ratings' in raw) {
          const importedRatings = parsePractice((raw as { ratings?: unknown }).ratings);
          ratings = { ...ratings, ...importedRatings };
          writeJsonToStorage(practiceKey, ratings);
        }
        renderStories();
        renderCoverage();
        deepHost.replaceChildren(deepDive());
        updateTabCounts();
        status.textContent = format(say('imported'), { count: imported.stories.length });
      });
      fileInput.value = '';
    });
    const menu = element('details', { class: 'iv-stories-backup-menu' }, [
      element('summary', { class: 'iv-button iv-button--ghost iv-util-btn' }, [`${say('backupTitle')} ▾`]),
      element('div', { class: 'iv-stories-backup-body' }, [
        element('p', { class: 'iv-answer-hint' }, [say('backupHint')]),
        element('div', { class: 'iv-actions' }, [
          exportButton,
          element('label', { class: 'iv-button iv-button--secondary', for: 'iv-import' }, [say('import')]),
          fileInput,
        ]),
      ]),
    ]);
    document.addEventListener('keydown', (event) => {
      if (event.key === 'Escape' && menu.open) {
        menu.open = false;
        menu.querySelector<HTMLElement>('summary')?.focus();
      }
    });
    document.addEventListener('click', (event) => {
      if (menu.open && !menu.contains(event.target as Node)) menu.open = false;
    });
    return menu;
  };

  const exampleStoryCard = (): HTMLElement => element('details', { class: 'iv-story iv-example-inline' }, [
    element('summary', { class: 'iv-story-summary' }, [
      element('span', { class: 'iv-level-chip iv-level--beginner' }, [say('exampleBadge')]),
      ' ',
      `${say('exampleStory')}: ${exampleStory.title[language]}`,
    ]),
    element('p', { class: 'iv-answer-hint' }, [say('exampleHint')]),
    starFields({
      title: '', situation: exampleStory.situation[language], task: exampleStory.task[language], action: exampleStory.action[language],
      result: exampleStory.result[language], evidence: exampleStory.evidence[language], different: exampleStory.different[language],
    }),
    element('p', { class: 'iv-answer-hint' }, [
      `${say('sources')}: `,
      ...exampleSources.flatMap((source, index) => [index === 0 ? '' : ' · ', element('a', { href: `${linkPrefix}${source.path}` }, [source.title[language]])]),
    ]),
  ]);

  const exampleDeepCard = (): HTMLElement => element('details', { class: 'iv-story iv-example-inline' }, [
    element('summary', { class: 'iv-story-summary' }, [
      element('span', { class: 'iv-level-chip iv-level--beginner' }, [say('exampleBadge')]),
      ' ',
      say('exampleDeep'),
    ]),
    element('dl', { class: 'iv-star' }, exampleDeepDive.flatMap((entry) => [
      element('dt', {}, [deepDiveQuestions.find((question) => question.id === entry.id)?.text[language] ?? entry.id]),
      element('dd', {}, [entry.answer[language]]),
    ])),
  ]);

  const addButton = element('button', { type: 'button', class: 'iv-button iv-button--primary' }, [say('newStory')]);
  addButton.addEventListener('click', () => {
    const story = newStory(newId());
    saveStore({ ...store, stories: [...store.stories, story] });
    renderStories(story.id);
    renderCoverage();
    updateTabCounts();
  });
  const deepHost = element('div', {}, [deepDive()]);

  const tabDefs = [
    {
      id: 'stories',
      titleKey: 'storiesTitle' as UiKey,
      hintKey: 'storiesHint' as UiKey,
      content: [exampleStoryCard(), storiesHost, element('div', { class: 'iv-actions' }, [addButton])],
    },
    {
      id: 'coverage',
      titleKey: 'coverageTitle' as UiKey,
      hintKey: 'coverageHint' as UiKey,
      content: [coverageHost],
    },
    {
      id: 'practice',
      titleKey: 'practiceTitle' as UiKey,
      hintKey: 'practiceHint' as UiKey,
      content: [element('div', { class: 'iv-actions' }, [startButton]), practiceHost],
    },
    {
      id: 'deep',
      titleKey: 'deepTitle' as UiKey,
      hintKey: 'deepHint' as UiKey,
      content: [exampleDeepCard(), deepHost],
    },
  ];

  const tabButtons: HTMLButtonElement[] = [];
  const tabPanels: HTMLElement[] = [];
  const countSpans = new Map<string, HTMLElement>();

  const selectTab = (index: number, focus = false): void => {
    if (tabDefs[index]?.id !== 'practice') stopPractice(false);
    tabButtons.forEach((btn, idx) => {
      const active = idx === index;
      btn.setAttribute('aria-selected', String(active));
      btn.tabIndex = active ? 0 : -1;
      const panel = tabPanels[idx];
      if (panel !== undefined) panel.hidden = !active;
    });
    if (focus) tabButtons[index]?.focus();
  };

  const tabList = element('div', { class: 'iv-tabs', role: 'tablist', 'aria-label': say('storiesTitle') }, tabDefs.map((def, idx) => {
    const countSpan = element('span', { class: 'iv-tab-count' });
    countSpans.set(def.id, countSpan);
    const btn = element('button', {
      type: 'button',
      role: 'tab',
      id: `iv-tab-${def.id}`,
      'aria-controls': `iv-tabpanel-${def.id}`,
      'aria-selected': String(idx === 0),
      tabindex: idx === 0 ? '0' : '-1',
      class: 'iv-tab',
    }, [say(def.titleKey), countSpan]);
    btn.addEventListener('click', () => { selectTab(idx); });
    btn.addEventListener('keydown', (event) => {
      if (event.key === 'ArrowRight') {
        event.preventDefault();
        selectTab((idx + 1) % tabDefs.length, true);
      } else if (event.key === 'ArrowLeft') {
        event.preventDefault();
        selectTab((idx - 1 + tabDefs.length) % tabDefs.length, true);
      } else if (event.key === 'Home') {
        event.preventDefault();
        selectTab(0, true);
      } else if (event.key === 'End') {
        event.preventDefault();
        selectTab(tabDefs.length - 1, true);
      }
    });
    tabButtons.push(btn);
    return btn;
  }));

  for (const [idx, def] of tabDefs.entries()) {
    const panel = element('section', {
      role: 'tabpanel',
      id: `iv-tabpanel-${def.id}`,
      'aria-labelledby': `iv-tab-${def.id}`,
      class: 'iv-stories-section',
      hidden: idx !== 0,
    }, [
      element('p', { class: 'iv-answer-hint' }, [say(def.hintKey)]),
      ...def.content,
    ]);
    tabPanels.push(panel);
  }

  function updateTabCounts(): void {
    const storiesCount = countSpans.get('stories');
    if (storiesCount !== undefined) storiesCount.textContent = store.stories.length > 0 ? ` (${String(store.stories.length)})` : '';
    const storyQuestions = questions.filter((q) => q.competencies.length > 0);
    const coveredCount = storyQuestions.filter((q) => storiesFor(q.competencies, store.stories).length > 0).length;
    const coverageCount = countSpans.get('coverage');
    if (coverageCount !== undefined) coverageCount.textContent = ` (${String(coveredCount)}/${String(storyQuestions.length)})`;
    const deepFilled = deepDiveQuestions.filter((q) => (store.deepDive[q.id] ?? '').trim() !== '').length;
    const deepCount = countSpans.get('deep');
    if (deepCount !== undefined) deepCount.textContent = deepFilled > 0 ? ` (${String(deepFilled)}/${String(deepDiveQuestions.length)})` : '';
  }

  renderStories();
  renderCoverage();
  updateTabCounts();

  const topBar = element('div', { class: 'iv-stories-topbar' }, [tabList, element('div', { class: 'iv-stories-utils' }, [status, backup()])]);
  root.replaceChildren(topBar, ...tabPanels);
}

const root = document.getElementById('iv-stories');
if (root !== null) start(root);
