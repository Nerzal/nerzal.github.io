/** Static texts of the story bank page: competencies, questions, UI strings and the read-only gocloak example. */
import type { Competency } from './domain/stories';
import type { Localized } from './types';

export interface Question {
  readonly id: string;
  readonly text: Localized;
  /** Competencies whose stories can answer it; empty when the answer is not a story. */
  readonly competencies: readonly Competency[];
}

export const competencyNames: Readonly<Record<Competency, Localized>> = {
  conflict: { en: 'Conflict', de: 'Konflikt' },
  failure: { en: 'Failure', de: 'Fehler' },
  leadership: { en: 'Leadership / ownership', de: 'Führung / Verantwortung' },
  performance: { en: 'Performance', de: 'Performance' },
  tradeoff: { en: 'Trade-off', de: 'Abwägung' },
  customer: { en: 'Customer / user impact', de: 'Wirkung auf Nutzer' },
  learning: { en: 'Learning', de: 'Lernen' },
  ambiguity: { en: 'Ambiguity', de: 'Unklare Anforderungen' },
};

export const questions: readonly Question[] = [
  { id: 'disagree', competencies: ['conflict', 'tradeoff'], text: { en: 'Tell me about a time you disagreed with a technical decision.', de: 'Erzähl von einem Mal, als du einer technischen Entscheidung widersprochen hast.' } },
  { id: 'failure', competencies: ['failure', 'learning'], text: { en: 'Tell me about a failure. What did you learn?', de: 'Erzähl von einem Fehlschlag. Was hast du daraus gelernt?' } },
  { id: 'performance', competencies: ['performance'], text: { en: 'Describe a performance problem you solved.', de: 'Beschreibe ein Performance-Problem, das du gelöst hast.' } },
  { id: 'tradeoff', competencies: ['tradeoff'], text: { en: 'Describe a trade-off you made and how you decided.', de: 'Beschreibe eine Abwägung, die du getroffen hast, und wie du entschieden hast.' } },
  { id: 'not-build', competencies: ['tradeoff', 'ambiguity'], text: { en: 'Tell me about something you chose not to build.', de: 'Erzähl von etwas, das du bewusst nicht gebaut hast.' } },
  { id: 'unclear', competencies: ['ambiguity'], text: { en: 'How did you work with unclear requirements?', de: 'Wie bist du mit unklaren Anforderungen umgegangen?' } },
  { id: 'incident', competencies: ['failure', 'customer'], text: { en: 'Walk me through a production incident.', de: 'Führ mich durch einen Produktionsvorfall.' } },
  { id: 'mentoring', competencies: ['leadership'], text: { en: 'Tell me about a time you mentored someone or gave a hard code review.', de: 'Erzähl von einem Mal, als du jemanden begleitet oder ein schwieriges Code-Review gegeben hast.' } },
  { id: 'leaving', competencies: [], text: { en: 'Why are you leaving your current job?', de: 'Warum verlässt du deinen aktuellen Job?' } },
  { id: 'company', competencies: [], text: { en: 'Why this company?', de: 'Warum dieses Unternehmen?' } },
  { id: 'proud', competencies: ['customer', 'leadership', 'performance'], text: { en: 'What are you most proud of?', de: 'Worauf bist du am meisten stolz?' } },
  { id: 'ai', competencies: ['learning'], text: { en: 'How do you use AI tools in your work?', de: 'Wie nutzt du KI-Werkzeuge in deiner Arbeit?' } },
];

export const deepDiveQuestions: readonly { readonly id: string; readonly text: Localized }[] = [
  { id: 'design', text: { en: 'Why did you design it this way?', de: 'Warum hast du es so entworfen?' } },
  { id: 'change', text: { en: 'What would you change today?', de: 'Was würdest du heute ändern?' } },
  { id: 'bug', text: { en: 'What was the hardest bug?', de: 'Was war der schwierigste Bug?' } },
  { id: 'measure', text: { en: 'How did you measure that it works or is fast enough?', de: 'Wie hast du gemessen, dass es funktioniert oder schnell genug ist?' } },
  { id: 'not-built', text: { en: 'What did you deliberately not build?', de: 'Was hast du bewusst nicht gebaut?' } },
  { id: 'breaking', text: { en: 'How do you handle breaking changes?', de: 'Wie gehst du mit Breaking Changes um?' } },
  { id: 'users', text: { en: 'Who uses it, and how do you know?', de: 'Wer nutzt es, und woher weißt du das?' } },
  { id: 'testing', text: { en: 'How do you test it?', de: 'Wie testest du es?' } },
  { id: 'tradeoff', text: { en: 'What was the biggest trade-off?', de: 'Was war die größte Abwägung?' } },
  { id: 'learned', text: { en: 'What did you learn from it?', de: 'Was hast du daraus gelernt?' } },
];

const uiTexts = {
  newStory: { en: 'Add story', de: 'Story hinzufügen' },
  storiesTitle: { en: 'Your stories', de: 'Deine Stories' },
  storiesHint: { en: 'Aim for 5 to 7 stories. One story can answer several questions, so tag the competencies it shows.', de: 'Plane 5 bis 7 Stories ein. Eine Story kann mehrere Fragen beantworten, markiere deshalb die Kompetenzen, die sie zeigt.' },
  noStories: { en: 'No stories yet. Add the first one.', de: 'Noch keine Stories. Lege die erste an.' },
  untitled: { en: 'Untitled story', de: 'Story ohne Titel' },
  title: { en: 'Title', de: 'Titel' },
  situation: { en: 'Situation', de: 'Situation' },
  task: { en: 'Task', de: 'Aufgabe' },
  action: { en: 'Action', de: 'Handlung' },
  result: { en: 'Result', de: 'Ergebnis' },
  evidence: { en: 'Numbers and evidence', de: 'Zahlen und Belege' },
  different: { en: 'What I would do differently', de: 'Was ich anders machen würde' },
  hintTitle: { en: 'A short name you recognise under pressure.', de: 'Ein kurzer Name, den du unter Druck wiedererkennst.' },
  hintSituation: { en: 'Context in two sentences: team, system, what was at stake.', de: 'Kontext in zwei Sätzen: Team, System, was auf dem Spiel stand.' },
  hintTask: { en: 'Your part, not the whole team\'s. What were you responsible for?', de: 'Dein Anteil, nicht der des ganzen Teams. Wofür warst du verantwortlich?' },
  hintAction: { en: 'What you did, in "I" sentences, with the reason behind each step.', de: 'Was du getan hast, in Ich-Sätzen, mit dem Grund hinter jedem Schritt.' },
  hintResult: { en: 'Include a number: time, cost, error rate, users.', de: 'Nenne eine Zahl: Zeit, Kosten, Fehlerrate, Nutzer.' },
  hintResultMissing: { en: 'No number in the result yet. Add one, even a rough one.', de: 'Im Ergebnis steht noch keine Zahl. Ergänze eine, auch eine grobe.' },
  hintEvidence: { en: 'Where the numbers come from: benchmark, dashboard, ticket, post-mortem.', de: 'Woher die Zahlen stammen: Benchmark, Dashboard, Ticket, Post-Mortem.' },
  hintDifferent: { en: 'One honest sentence. Interviewers ask for it.', de: 'Ein ehrlicher Satz. Interviewer fragen danach.' },
  competencies: { en: 'Competencies this story shows', de: 'Kompetenzen, die diese Story zeigt' },
  remove: { en: 'Delete', de: 'Löschen' },
  removeConfirm: { en: 'Really delete?', de: 'Wirklich löschen?' },
  coverageTitle: { en: 'Question coverage', de: 'Abdeckung der Fragen' },
  coverageHint: { en: 'A question is covered when one of your stories carries a matching competency tag.', de: 'Eine Frage ist abgedeckt, wenn eine deiner Stories ein passendes Kompetenz-Tag trägt.' },
  covered: { en: 'Covered by: {titles}', de: 'Abgedeckt durch: {titles}' },
  uncovered: { en: 'No story yet', de: 'Noch keine Story' },
  addStoryForQuestion: { en: 'Add story for this', de: 'Story dafür anlegen' },
  notAStory: { en: 'Prepare a short answer, no story needed', de: 'Bereite eine kurze Antwort vor, keine Story nötig' },
  practiceTitle: { en: 'Practice', de: 'Üben' },
  practiceHint: { en: 'Get a random question, answer in two minutes (typed or aloud), then compare with your story.', de: 'Du bekommst eine zufällige Frage, antwortest in zwei Minuten (getippt oder laut) und vergleichst mit deiner Story.' },
  practiceStart: { en: 'Practice a question', de: 'Frage üben' },
  practiceNext: { en: 'Next question', de: 'Nächste Frage' },
  practiceStop: { en: 'End practice', de: 'Übung beenden' },
  practiceReveal: { en: 'Show my story', de: 'Meine Story zeigen' },
  practiceAnswer: { en: 'Your answer (optional, or say it aloud)', de: 'Deine Antwort (optional, oder sag sie laut)' },
  timeLeft: { en: '{time} left', de: 'Noch {time}' },
  timeUp: { en: 'Time is up. Wrap up in one sentence.', de: 'Die Zeit ist um. Komm in einem Satz zum Schluss.' },
  noMatchingStory: { en: 'No story with a matching tag. Add or tag one, then try again.', de: 'Keine Story mit passendem Tag. Lege eine an oder tagge eine, dann versuch es noch einmal.' },
  lastRating: { en: 'Last time: {rating}', de: 'Letztes Mal: {rating}' },
  deepTitle: { en: 'Project deep-dive', de: 'Projekt-Deep-Dive' },
  deepHint: { en: 'Interviewers pick one project from your CV and drill down. Prepare these ten questions for your best one.', de: 'Interviewer wählen ein Projekt aus deinem Lebenslauf und bohren nach. Bereite diese zehn Fragen für dein bestes Projekt vor.' },
  backupTitle: { en: 'Backup', de: 'Sicherung' },
  backupHint: { en: 'Everything stays in this browser. Export a file before you clear site data or switch devices.', de: 'Alles bleibt in diesem Browser. Exportiere eine Datei, bevor du Website-Daten löschst oder das Gerät wechselst.' },
  export: { en: 'Export JSON', de: 'JSON exportieren' },
  exported: { en: 'Stories exported as JSON.', de: 'Stories als JSON heruntergeladen.' },
  import: { en: 'Import JSON', de: 'JSON importieren' },
  imported: { en: 'Imported {count} stories.', de: '{count} Stories importiert.' },
  importFailed: { en: 'This file is not a story bank export.', de: 'Diese Datei ist kein Export der Story-Sammlung.' },
  saving: { en: 'Saving…', de: 'Speichere…' },
  saved: { en: 'Saved in this browser.', de: 'In diesem Browser gespeichert.' },
  saveFailed: { en: 'Browser storage is blocked — use Backup → Export JSON.', de: 'Speichern im Browser blockiert – nutze Sicherung → JSON exportieren.' },
  exampleBadge: { en: 'Example', de: 'Beispiel' },
  exampleTitle: { en: 'Worked example: gocloak', de: 'Ausgearbeitetes Beispiel: gocloak' },
  exampleHint: { en: 'Read-only. gocloak is the open-source Keycloak client for Go that I maintain. The numbers come from the linked posts.', de: 'Nur lesbar. gocloak ist der Open-Source-Keycloak-Client für Go, den ich pflege. Die Zahlen stammen aus den verlinkten Beiträgen.' },
  exampleStory: { en: 'Story: a performance problem', de: 'Story: ein Performance-Problem' },
  exampleDeep: { en: 'Deep-dive answers', de: 'Deep-Dive-Antworten' },
  sources: { en: 'Sources', de: 'Quellen' },
} as const satisfies Record<string, Localized>;

export type UiKey = keyof typeof uiTexts;
export const ui: Readonly<Record<UiKey, Localized>> = uiTexts;

const posts = {
  pool: { path: '/blog/gocloak-performance-json-v2-http-clients/', title: { en: 'Part 3: json/v2, fasthttp and the connection pool', de: 'Teil 3: json/v2, fasthttp und der Connection-Pool' } },
  numbers: { path: '/blog/gocloak-performance-final-benchmarks/', title: { en: 'Part 4: final benchmark numbers', de: 'Teil 4: die finalen Benchmark-Zahlen' } },
  pprof: { path: '/blog/gocloak-pprof-profiling/', title: { en: 'Part 5: profiling with pprof', de: 'Teil 5: Profiling mit pprof' } },
} as const;

export const exampleSources: readonly { readonly path: string; readonly title: Localized }[] = [posts.pool, posts.numbers, posts.pprof];

export const exampleStory: Readonly<Record<'title' | 'situation' | 'task' | 'action' | 'result' | 'evidence' | 'different', Localized>> = {
  title: { en: 'Parallel calls to Keycloak stalled on connection setup', de: 'Parallele Aufrufe an Keycloak hingen am Verbindungsaufbau' },
  situation: {
    en: 'gocloak talks to Keycloak through resty. resty keeps at most GOMAXPROCS + 1 idle connections per host, so a pod with a CPU limit of 1 keeps two. Under 16 parallel callers over TLS and HTTP/1.1, the client kept opening new connections.',
    de: 'gocloak spricht über resty mit Keycloak. resty hält höchstens GOMAXPROCS + 1 Idle-Verbindungen pro Host, ein Pod mit CPU-Limit 1 behält also zwei. Bei 16 parallelen Aufrufern über TLS und HTTP/1.1 öffnete der Client ständig neue Verbindungen.',
  },
  task: {
    en: 'As the maintainer I had to find out whether the HTTP stack, the JSON engine or the pool settings were worth changing, on a machine where other processes made timings scatter by up to 40 %.',
    de: 'Als Maintainer musste ich herausfinden, ob sich ein Wechsel von HTTP-Stack, JSON-Engine oder Pool-Einstellungen lohnt, auf einer Maschine, auf der andere Prozesse die Zeiten um bis zu 40 % streuen ließen.',
  },
  action: {
    en: 'I built a separate benchmark module and compared old and new only in interleaved A/B runs (both variants alternate, n=10), because sequential runs faked effects. A pprof profile showed TLS handshakes at 27.4 % of CPU with the old pool. I raised both idle limits to 100 in v15.1.0, and I rejected fasthttp: against a real Keycloak it saved only 6 to 10 % on small calls and cannot speak HTTP/2.',
    de: 'Ich habe ein eigenes Benchmark-Modul gebaut und alt gegen neu nur in verschachtelten A/B-Läufen verglichen (beide Varianten im Wechsel, n=10), weil sequentielle Läufe Effekte vortäuschten. Ein pprof-Profil zeigte TLS-Handshakes bei 27,4 % der CPU mit dem alten Pool. In v15.1.0 habe ich beide Idle-Limits auf 100 gesetzt und fasthttp verworfen: Gegen ein echtes Keycloak sparte es nur 6 bis 10 % bei kleinen Aufrufen und kann kein HTTP/2.',
  },
  result: {
    en: 'In the pool benchmark the time per call dropped from 37.2 to 15.8 µs (-57 %), and new connections per 1,000 calls from 33.3 to 0.64 (-98 %). v15.1.0 shipped with no API break.',
    de: 'Im Pool-Benchmark sank die Zeit pro Aufruf von 37,2 auf 15,8 µs (-57 %) und die neuen Verbindungen pro 1.000 Aufrufe von 33,3 auf 0,64 (-98 %). v15.1.0 erschien ohne API-Bruch.',
  },
  evidence: {
    en: 'benchstat medians, interleaved A/B run n=10, Keycloak 26.8.2 in Docker. Details in the three posts below.',
    de: 'benchstat-Mediane, verschachtelter A/B-Lauf mit n=10, Keycloak 26.8.2 in Docker. Details in den drei Beiträgen unten.',
  },
  different: {
    en: 'My first sequential comparison showed -65 % for one decode that the A/B run later put at -32 %. I would start with interleaved runs from day one.',
    de: 'Mein erster sequentieller Vergleich zeigte -65 % bei einem Decode, den der A/B-Lauf später bei -32 % einordnete. Ich würde von Anfang an mit verschachtelten Läufen beginnen.',
  },
};

export const exampleDeepDive: readonly { readonly id: string; readonly answer: Localized }[] = [
  {
    id: 'design',
    answer: {
      en: 'gocloak wraps resty and exposes one typed method per Keycloak endpoint. For reading response bodies I rejected wrapping the transport, because that breaks Transport(), SetTLSClientConfig and SetProxy on the resty client.',
      de: 'gocloak kapselt resty und bietet pro Keycloak-Endpunkt eine typisierte Methode. Für das Lesen der Response-Bodies habe ich das Umwickeln des Transports verworfen, weil es Transport(), SetTLSClientConfig und SetProxy am resty-Client bricht.',
    },
  },
  {
    id: 'measure',
    answer: {
      en: 'Every old-against-new number comes from an interleaved A/B run: both variants are compiled once and run alternately for 10 rounds, with the order flipping each round. Allocations are deterministic, so I trust them more than times.',
      de: 'Jede Alt-gegen-neu-Zahl stammt aus einem verschachtelten A/B-Lauf: Beide Varianten werden einmal kompiliert und 10 Runden im Wechsel ausgeführt, die Reihenfolge dreht sich pro Runde. Allokationen sind deterministisch, ihnen traue ich mehr als Zeiten.',
    },
  },
  {
    id: 'not-built',
    answer: {
      en: 'I did not switch to fasthttp (6 to 10 % on small calls against a real Keycloak, no HTTP/2) and I did not call encoding/json/v2 directly. Go 1.27 runs encoding/json on the v2 engine, which already cuts allocations by 40 % on geometric mean without a code change.',
      de: 'Ich bin nicht auf fasthttp gewechselt (6 bis 10 % bei kleinen Aufrufen gegen ein echtes Keycloak, kein HTTP/2) und habe encoding/json/v2 nicht direkt aufgerufen. Go 1.27 betreibt encoding/json auf der v2-Engine, das senkt die Allokationen im geometrischen Mittel schon ohne Code-Änderung um 40 %.',
    },
  },
  {
    id: 'breaking',
    answer: {
      en: 'v15.1.0 has no API break. The direct body read (SetDirectBodyRead, minus 39 % bytes for 1,000 users) is opt-in, because resty\'s OnAfterResponse hooks and SetDebug body logging do not run for those calls.',
      de: 'v15.1.0 hat keinen API-Bruch. Das direkte Lesen des Bodys (SetDirectBodyRead, 39 % weniger Bytes bei 1.000 Nutzern) ist ein Opt-in, weil die OnAfterResponse-Hooks von resty und das Body-Logging von SetDebug für diese Aufrufe nicht laufen.',
    },
  },
];
