/** Pure data rules for the story bank: shapes, validation of imported files, coverage. No DOM access. */

export const competencyIds = ['conflict', 'failure', 'leadership', 'performance', 'tradeoff', 'customer', 'learning', 'ambiguity'] as const;
export type Competency = (typeof competencyIds)[number];

export const storyFieldIds = ['title', 'situation', 'task', 'action', 'result', 'evidence', 'different'] as const;
export type StoryField = (typeof storyFieldIds)[number];

export type Story = Readonly<Record<StoryField, string>> & { readonly id: string; readonly tags: readonly Competency[] };

export interface StoryStore {
  readonly version: 1;
  readonly stories: readonly Story[];
  readonly deepDive: Readonly<Record<string, string>>;
}

export type PracticeRatings = Readonly<Record<string, 'full' | 'partial' | 'none'>>;

export const storiesKey = 'interview:stories:v1';
export const practiceKey = 'interview:stories-practice:v1';
export const emptyStore: StoryStore = { version: 1, stories: [], deepDive: {} };

const maxStories = 100;
const maxTextLength = 5000;

export function newStory(id: string): Story {
  return { id, title: '', situation: '', task: '', action: '', result: '', evidence: '', different: '', tags: [] };
}

export function hasNumber(text: string): boolean {
  return /\d/.test(text);
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function text(value: unknown): string {
  return typeof value === 'string' ? value.slice(0, maxTextLength) : '';
}

function parseStory(value: unknown): Story | undefined {
  if (!isRecord(value) || typeof value['id'] !== 'string' || value['id'] === '') return undefined;
  const tags = Array.isArray(value['tags']) ? competencyIds.filter((id) => (value['tags'] as unknown[]).includes(id)) : [];
  return {
    id: value['id'].slice(0, 64),
    title: text(value['title']),
    situation: text(value['situation']),
    task: text(value['task']),
    action: text(value['action']),
    result: text(value['result']),
    evidence: text(value['evidence']),
    different: text(value['different']),
    tags,
  };
}

/** Accepts only the documented shape and copies known fields; anything else in the input is dropped, nothing is executed. */
export function parseStore(value: unknown): StoryStore | undefined {
  if (!isRecord(value) || value['version'] !== 1 || !Array.isArray(value['stories'])) return undefined;
  const stories = value['stories'].slice(0, maxStories).map(parseStory).filter((story): story is Story => story !== undefined);
  const deepDive: Record<string, string> = {};
  if (isRecord(value['deepDive'])) {
    for (const [key, answer] of Object.entries(value['deepDive'])) {
      if (typeof answer === 'string' && answer !== '') deepDive[key.slice(0, 64)] = text(answer);
    }
  }
  return { version: 1, stories, deepDive };
}

/** Imported stories replace stories with the same id and are appended otherwise; typed deep-dive answers win over empty ones. */
export function mergedStore(current: StoryStore, imported: StoryStore): StoryStore {
  const importedById = new Map(imported.stories.map((story) => [story.id, story]));
  const known = new Set(current.stories.map((story) => story.id));
  const stories = [
    ...current.stories.map((story) => importedById.get(story.id) ?? story),
    ...imported.stories.filter((story) => !known.has(story.id)),
  ].slice(0, maxStories);
  return { version: 1, stories, deepDive: { ...current.deepDive, ...imported.deepDive } };
}

export function parsePractice(value: unknown): PracticeRatings {
  if (!isRecord(value)) return {};
  const ratings: Record<string, 'full' | 'partial' | 'none'> = {};
  for (const [key, rating] of Object.entries(value)) {
    if (rating === 'full' || rating === 'partial' || rating === 'none') ratings[key] = rating;
  }
  return ratings;
}

/** Stories whose tags overlap the question's competencies, most specific (first listed competency) first. */
export function storiesFor(competencies: readonly Competency[], stories: readonly Story[]): readonly Story[] {
  const rank = (story: Story): number => {
    const index = competencies.findIndex((competency) => story.tags.includes(competency));
    return index === -1 ? Number.MAX_SAFE_INTEGER : index;
  };
  return stories.filter((story) => rank(story) !== Number.MAX_SAFE_INTEGER).sort((first, second) => rank(first) - rank(second));
}
