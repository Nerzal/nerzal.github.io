// Content gate for every exercise folder: assets/interview/<track>/<NNN-slug>/exercise.json.
// It enforces the contract in assets/ts/interview/types.ts so broken content fails CI, not the reader.
package interview_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type localized struct {
	En string `json:"en"`
	De string `json:"de"`
}

type option struct {
	ID      string     `json:"id"`
	Correct bool       `json:"correct"`
	Tag     *localized `json:"tag,omitempty"`
	Text    localized  `json:"text"`
	Why     localized  `json:"why"`
}

type codeLine struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

type optionGroup struct {
	ID       string     `json:"id"`
	Title    *localized `json:"title,omitempty"`
	CodeLine *codeLine  `json:"codeLine,omitempty"`
	Options  []option   `json:"options"`
}

type finding struct {
	ID            string    `json:"id"`
	Line          int       `json:"line"`
	AcceptedLines []int     `json:"acceptedLines"`
	Note          localized `json:"note"`
}

type choice struct {
	ID          string     `json:"id"`
	Valid       bool       `json:"valid"`
	Title       localized  `json:"title"`
	File        string     `json:"file,omitempty"`
	Body        *localized `json:"body,omitempty"`
	Diagram     *diagram   `json:"diagram,omitempty"`
	Explanation localized  `json:"explanation"`
}

type lever struct {
	ID     string    `json:"id"`
	Frames []string  `json:"frames"`
	Note   localized `json:"note"`
}

type frameHint struct {
	Frames []string  `json:"frames"`
	Text   localized `json:"text"`
}

type chartRow struct {
	Label   localized `json:"label"`
	Value   float64   `json:"value"`
	Display string    `json:"display"`
	Good    bool      `json:"good"`
}

type chart struct {
	Title  localized  `json:"title"`
	Rows   []chartRow `json:"rows"`
	Source localized  `json:"source"`
}

type dataTable struct {
	Title   localized  `json:"title"`
	Columns []string   `json:"columns"`
	Rows    [][]string `json:"rows"`
	Source  localized  `json:"source"`
}

type diagramNode struct {
	ID    string     `json:"id"`
	Label localized  `json:"label"`
	Note  *localized `json:"note,omitempty"`
	Kind  string     `json:"kind,omitempty"`
}

type diagramEdge struct {
	From   string     `json:"from"`
	To     string     `json:"to"`
	Label  *localized `json:"label,omitempty"`
	Dashed bool       `json:"dashed,omitempty"`
}

type diagram struct {
	Title  localized     `json:"title"`
	Layers [][]string    `json:"layers"`
	Nodes  []diagramNode `json:"nodes"`
	Edges  []diagramEdge `json:"edges"`
}

type nodeTarget struct {
	ID    string    `json:"id"`
	Nodes []string  `json:"nodes"`
	Note  localized `json:"note"`
}

type nodeHint struct {
	Nodes []string  `json:"nodes"`
	Text  localized `json:"text"`
}

type step struct {
	Type   string    `json:"type"`
	ID     string    `json:"id"`
	Title  localized `json:"title"`
	Prompt localized `json:"prompt"`
	// OpenPrompt is the open interview question asked before the options appear.
	OpenPrompt *localized `json:"openPrompt,omitempty"`
	// mark-lines
	File                string    `json:"file,omitempty"`
	Findings            []finding `json:"findings,omitempty"`
	RevealAfterAttempts int       `json:"revealAfterAttempts,omitempty"`
	// multi-select
	Tables  []dataTable   `json:"tables,omitempty"`
	Diagram *diagram      `json:"diagram,omitempty"`
	Groups  []optionGroup `json:"groups,omitempty"`
	// single-choice
	Choices []choice `json:"choices,omitempty"`
	// AnswerFormat "output" renders single-choice bodies as program output.
	AnswerFormat string `json:"answerFormat,omitempty"`
	// choice-followup
	ChoiceStep     string                   `json:"choiceStep,omitempty"`
	GroupsByChoice map[string][]optionGroup `json:"groupsByChoice,omitempty"`
	// pick-frames
	Profile    string      `json:"profile,omitempty"`
	PprofGraph string      `json:"pprofGraph,omitempty"`
	PprofFile  string      `json:"pprofFile,omitempty"`
	Levers     []lever     `json:"levers,omitempty"`
	Hints      []frameHint `json:"hints,omitempty"`
	// pick-nodes
	Targets   []nodeTarget `json:"targets,omitempty"`
	NodeHints []nodeHint   `json:"nodeHints,omitempty"`
	// summary
	ModelAnswer *localized `json:"modelAnswer,omitempty"`
	Chart       *chart     `json:"chart,omitempty"`
}

type exercise struct {
	ID          string    `json:"id"`
	Track       string    `json:"track"`
	Order       int       `json:"order"`
	Level       string    `json:"level"`
	GoVersion   string    `json:"goVersion"`
	Title       localized `json:"title"`
	Description localized `json:"description"`
	Intro       localized `json:"intro"`
	Godoc       []string  `json:"godoc,omitempty"`
	Steps       []step    `json:"steps"`
}

type flameProfile struct {
	TotalSeconds    float64 `json:"totalSeconds"`
	DurationSeconds float64 `json:"durationSeconds"`
	Command         string  `json:"command"`
	Unit            string  `json:"unit,omitempty"`
	Frames          []struct {
		ID      string  `json:"id"`
		Name    string  `json:"name"`
		Parent  *string `json:"parent"`
		Seconds float64 `json:"seconds"`
		Own     bool    `json:"own"`
	} `json:"frames"`
	Top []struct {
		Name        string `json:"name"`
		Flat        string `json:"flat"`
		FlatPercent string `json:"flatPercent"`
		Cum         string `json:"cum"`
		CumPercent  string `json:"cumPercent"`
	} `json:"top"`
}

var (
	levels     = map[string]bool{"beginner": true, "intermediate": true, "expert": true}
	tracks     = map[string]bool{"algorithms": true, "go-internals": true, "code-analysis": true, "profiling": true, "api-design": true, "system-design": true}
	folderName = regexp.MustCompile(`^(\d{3})-([a-z0-9]+(?:-[a-z0-9]+)*)$`)
)

func TestExercises(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("*", "*", "exercise.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no exercises found")
	}
	for _, path := range paths {
		t.Run(filepath.ToSlash(filepath.Dir(path)), func(t *testing.T) {
			for _, problem := range checkExercise(path) {
				t.Error(problem)
			}
		})
	}
}

func decodeStrict(path string, target any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func checkExercise(path string) []string {
	var problems []string
	report := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	var content exercise
	if err := decodeStrict(path, &content); err != nil {
		return []string{fmt.Sprintf("exercise.json: %v", err)}
	}
	folder := filepath.Dir(path)
	track := filepath.Base(filepath.Dir(folder))
	match := folderName.FindStringSubmatch(filepath.Base(folder))
	switch {
	case match == nil:
		report("folder %q must look like 001-some-slug", filepath.Base(folder))
	case content.ID != match[2]:
		report("id %q must equal the folder slug %q", content.ID, match[2])
	}
	if !tracks[track] || content.Track != track {
		report("track %q must equal the parent folder %q and be a known track", content.Track, track)
	}
	if !levels[content.Level] {
		report("level %q must be beginner, intermediate or expert", content.Level)
	}
	if content.Order < 1 || !strings.HasPrefix(content.GoVersion, "1.") {
		report("order must be >= 1 and goVersion like 1.27.4")
	}
	checkText(report, "title", content.Title)
	checkText(report, "description", content.Description)
	checkText(report, "intro", content.Intro)
	checkContentPages(report, content, filepath.ToSlash(filepath.Join(track, filepath.Base(folder))))
	if len(content.Godoc) > 0 {
		checkDocs(report, folder, content.Godoc)
	}
	if len(content.Steps) < 2 || content.Steps[len(content.Steps)-1].Type != "summary" {
		report("needs at least two steps and must end with a summary step")
	}

	seenSteps := map[string]step{}
	for _, current := range content.Steps {
		if current.ID == "" || seenSteps[current.ID].ID != "" {
			report("step id %q is empty or duplicated", current.ID)
		}
		checkText(report, current.ID+".title", current.Title)
		checkStep(report, folder, current, seenSteps)
		seenSteps[current.ID] = current
	}
	// The layout embeds one profile under a fixed id, so a second pick-frames step would show the first one's data.
	if frameSteps := len(slices.DeleteFunc(slices.Clone(content.Steps), func(current step) bool { return current.Type != "pick-frames" })); frameSteps > 1 {
		report("has %d pick-frames steps, the page can embed only one profile", frameSteps)
	}
	return problems
}

func checkText(report func(string, ...any), field string, text localized) {
	if strings.TrimSpace(text.En) == "" || strings.TrimSpace(text.De) == "" {
		report("%s needs non-empty en and de text", field)
	}
}

func checkStep(report func(string, ...any), folder string, current step, previous map[string]step) {
	prefix := current.ID
	if current.Type != "summary" {
		checkText(report, prefix+".prompt", current.Prompt)
		if current.OpenPrompt != nil {
			checkText(report, prefix+".openPrompt", *current.OpenPrompt)
		}
	}
	if current.Diagram != nil {
		checkDiagram(report, prefix+".diagram", *current.Diagram)
	}
	switch current.Type {
	case "mark-lines":
		lineCount := fileLines(report, folder, current.File)
		if len(current.Findings) == 0 || current.RevealAfterAttempts < 1 {
			report("%s: needs findings and revealAfterAttempts >= 1", prefix)
		}
		for _, item := range current.Findings {
			checkText(report, prefix+"."+item.ID+".note", item.Note)
			if !slices.Contains(item.AcceptedLines, item.Line) {
				report("%s.%s: acceptedLines must include line %d", prefix, item.ID, item.Line)
			}
			for _, line := range item.AcceptedLines {
				if line < 1 || line > lineCount {
					report("%s.%s: line %d outside %s (%d lines)", prefix, item.ID, line, current.File, lineCount)
				}
			}
		}
	case "multi-select":
		for index, table := range current.Tables {
			checkText(report, fmt.Sprintf("%s.tables[%d].title", prefix, index), table.Title)
			checkText(report, fmt.Sprintf("%s.tables[%d].source", prefix, index), table.Source)
			for _, row := range table.Rows {
				if len(row) != len(table.Columns) {
					report("%s.tables[%d]: row %v does not match %d columns", prefix, index, row, len(table.Columns))
				}
			}
		}
		checkGroups(report, folder, prefix, current.Groups)
	case "single-choice":
		if len(current.Choices) < 2 {
			report("%s: needs at least two choices", prefix)
		}
		if current.AnswerFormat != "" && current.AnswerFormat != "output" {
			report("%s: answerFormat must be empty or \"output\"", prefix)
		}
		valid := 0
		for _, item := range current.Choices {
			if item.Valid {
				valid++
			}
			checkText(report, prefix+"."+item.ID+".title", item.Title)
			checkText(report, prefix+"."+item.ID+".explanation", item.Explanation)
			if item.Diagram != nil {
				checkDiagram(report, prefix+"."+item.ID+".diagram", *item.Diagram)
			}
			switch {
			case item.File != "" && item.Body != nil:
				report("%s.%s: use either file or body", prefix, item.ID)
			case item.File != "":
				fileLines(report, folder, item.File)
			case item.Body != nil:
				checkText(report, prefix+"."+item.ID+".body", *item.Body)
			case item.Diagram != nil:
			default:
				report("%s.%s: needs file, body or diagram", prefix, item.ID)
			}
		}
		if valid == 0 {
			report("%s: needs at least one valid choice", prefix)
		}
	case "choice-followup":
		source, ok := previous[current.ChoiceStep]
		if !ok || source.Type != "single-choice" {
			report("%s: choiceStep %q must be an earlier single-choice step", prefix, current.ChoiceStep)
			return
		}
		for _, item := range source.Choices {
			groups, found := current.GroupsByChoice[item.ID]
			if !found {
				report("%s: groupsByChoice misses choice %q", prefix, item.ID)
				continue
			}
			checkGroups(report, folder, prefix+"."+item.ID, groups)
		}
	case "pick-frames":
		checkFrames(report, folder, prefix, current)
	case "pick-nodes":
		checkNodeTargets(report, prefix, current)
	case "summary":
		if current.ModelAnswer == nil {
			report("%s: summary needs modelAnswer", prefix)
			return
		}
		checkText(report, prefix+".modelAnswer", *current.ModelAnswer)
		if current.Chart != nil {
			checkText(report, prefix+".chart.title", current.Chart.Title)
			checkText(report, prefix+".chart.source", current.Chart.Source)
			for index, row := range current.Chart.Rows {
				checkText(report, fmt.Sprintf("%s.chart.rows[%d].label", prefix, index), row.Label)
			}
		}
	default:
		report("%s: unknown step type %q", prefix, current.Type)
	}
}

func checkGroups(report func(string, ...any), folder, prefix string, groups []optionGroup) {
	if len(groups) == 0 {
		report("%s: needs at least one option group", prefix)
	}
	for _, group := range groups {
		if group.Title != nil {
			checkText(report, prefix+"."+group.ID+".title", *group.Title)
		}
		if group.CodeLine != nil {
			if lines := fileLines(report, folder, group.CodeLine.File); group.CodeLine.Line < 1 || group.CodeLine.Line > lines {
				report("%s.%s: codeLine %d outside %s", prefix, group.ID, group.CodeLine.Line, group.CodeLine.File)
			}
		}
		ids, correct, wrong := map[string]bool{}, 0, 0
		for _, item := range group.Options {
			if ids[item.ID] {
				report("%s.%s: duplicate option id %q", prefix, group.ID, item.ID)
			}
			ids[item.ID] = true
			if item.Correct {
				correct++
			} else {
				wrong++
			}
			checkText(report, prefix+"."+group.ID+"."+item.ID+".text", item.Text)
			checkText(report, prefix+"."+group.ID+"."+item.ID+".why", item.Why)
			if item.Tag != nil {
				checkText(report, prefix+"."+group.ID+"."+item.ID+".tag", *item.Tag)
			}
		}
		if correct == 0 || wrong == 0 {
			report("%s.%s: needs at least one correct and one wrong option", prefix, group.ID)
		}
	}
}

func checkFrames(report func(string, ...any), folder, prefix string, current step) {
	var profile flameProfile
	if err := decodeStrict(filepath.Join(folder, current.Profile), &profile); err != nil {
		report("%s: profile %q: %v", prefix, current.Profile, err)
		return
	}
	known := map[string]bool{}
	for _, frame := range profile.Frames {
		known[frame.ID] = true
	}
	if len(current.Levers) == 0 || current.RevealAfterAttempts < 1 {
		report("%s: needs levers and revealAfterAttempts >= 1", prefix)
	}
	for _, asset := range []string{current.PprofGraph, current.PprofFile} {
		if asset == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(folder, asset)); err != nil {
			report("%s: %v", prefix, err)
		}
	}
	for _, item := range current.Levers {
		checkText(report, prefix+"."+item.ID+".note", item.Note)
		for _, id := range item.Frames {
			if !known[id] {
				report("%s.%s: unknown frame %q", prefix, item.ID, id)
			}
		}
	}
	for index, hint := range current.Hints {
		checkText(report, fmt.Sprintf("%s.hints[%d]", prefix, index), hint.Text)
		for _, id := range hint.Frames {
			if !known[id] {
				report("%s.hints[%d]: unknown frame %q", prefix, index, id)
			}
		}
	}
}

func checkDocs(report func(string, ...any), folder string, identifiers []string) {
	docs := map[string]json.RawMessage{}
	if err := decodeStrict(filepath.Join(folder, "docs.json"), &docs); err != nil {
		report("docs.json (generate with go run ./cmd/godoc2json): %v", err)
		return
	}
	for _, identifier := range identifiers {
		parts := strings.Split(identifier, ".")
		if _, ok := docs[parts[len(parts)-1]]; !ok {
			report("docs.json misses %q", identifier)
		}
	}
}

func fileLines(report func(string, ...any), folder, file string) int {
	if file == "" || strings.Contains(file, "..") {
		report("file %q must be a path inside the exercise folder", file)
		return 0
	}
	raw, err := os.ReadFile(filepath.Join(folder, file))
	if err != nil {
		report("file %q: %v", file, err)
		return 0
	}
	return len(strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n"))
}

// The Hugo pages are generated by cmd/contentstubs; this catches a missing or stale page.
func checkContentPages(report func(string, ...any), content exercise, folder string) {
	for _, language := range []string{"en", "de"} {
		page := filepath.Join("..", "..", "content", language, "interview", content.Track, content.ID+".md")
		raw, err := os.ReadFile(page)
		if err != nil {
			report("missing %s page, run go run ./cmd/contentstubs: %v", language, err)
			continue
		}
		for _, wanted := range []string{`exercise: "` + folder + `"`, `level: "` + content.Level + `"`} {
			if !strings.Contains(string(raw), wanted) {
				report("%s page %s is stale (%s), run go run ./cmd/contentstubs", language, page, wanted)
			}
		}
	}
}

// Layout limits keep diagrams readable at 390px: at most 3 nodes per row, short labels, edges between neighbouring rows.
const (
	maxNodesPerLayer = 3
	maxLabelLength   = 28
	maxNoteLength    = 40
)

func checkDiagram(report func(string, ...any), prefix string, chart diagram) {
	checkText(report, prefix+".title", chart.Title)
	layerOf := map[string]int{}
	for index, layer := range chart.Layers {
		if len(layer) == 0 || len(layer) > maxNodesPerLayer {
			report("%s: layer %d has %d nodes, want 1 to %d", prefix, index, len(layer), maxNodesPerLayer)
		}
		for _, id := range layer {
			if _, seen := layerOf[id]; seen {
				report("%s: node %q appears in more than one layer", prefix, id)
			}
			layerOf[id] = index
		}
	}
	defined := map[string]bool{}
	for _, node := range chart.Nodes {
		if defined[node.ID] {
			report("%s: duplicate node %q", prefix, node.ID)
		}
		defined[node.ID] = true
		if _, placed := layerOf[node.ID]; !placed {
			report("%s: node %q is in no layer", prefix, node.ID)
		}
		checkText(report, prefix+"."+node.ID+".label", node.Label)
		checkLength(report, prefix+"."+node.ID+".label", node.Label, maxLabelLength)
		if node.Note != nil {
			checkText(report, prefix+"."+node.ID+".note", *node.Note)
			checkLength(report, prefix+"."+node.ID+".note", *node.Note, maxNoteLength)
		}
		switch node.Kind {
		case "", "client", "service", "store", "queue", "cache", "external":
		default:
			report("%s: node %q has unknown kind %q", prefix, node.ID, node.Kind)
		}
	}
	for id := range layerOf {
		if !defined[id] {
			report("%s: layer lists undefined node %q", prefix, id)
		}
	}
	for _, edge := range chart.Edges {
		from, fromKnown := layerOf[edge.From]
		to, toKnown := layerOf[edge.To]
		if !fromKnown || !toKnown || !defined[edge.From] || !defined[edge.To] {
			report("%s: edge %s->%s references an unknown node", prefix, edge.From, edge.To)
			continue
		}
		if distance := from - to; distance > 1 || distance < -1 {
			report("%s: edge %s->%s skips a layer; add a node in between or move a layer", prefix, edge.From, edge.To)
		}
		if edge.Label != nil {
			field := prefix + ".edge " + edge.From + "->" + edge.To
			checkText(report, field, *edge.Label)
			checkLength(report, field, *edge.Label, maxLabelLength)
		}
	}
}

func checkLength(report func(string, ...any), field string, text localized, limit int) {
	for _, value := range []string{text.En, text.De} {
		if length := len([]rune(value)); length > limit {
			report("%s: %q has %d characters, at most %d fit the diagram", field, value, length, limit)
		}
	}
}

func checkNodeTargets(report func(string, ...any), prefix string, current step) {
	if current.Diagram == nil {
		report("%s: pick-nodes needs a diagram", prefix)
		return
	}
	known := map[string]bool{}
	for _, node := range current.Diagram.Nodes {
		known[node.ID] = true
	}
	if len(current.Targets) == 0 || current.RevealAfterAttempts < 1 {
		report("%s: pick-nodes needs targets and revealAfterAttempts >= 1", prefix)
	}
	targeted := map[string]bool{}
	for _, target := range current.Targets {
		checkText(report, prefix+"."+target.ID+".note", target.Note)
		for _, id := range target.Nodes {
			if !known[id] {
				report("%s.%s: unknown node %q", prefix, target.ID, id)
			}
			targeted[id] = true
		}
	}
	if len(targeted) == len(known) {
		report("%s: every node is a target, so the step cannot be failed", prefix)
	}
	for index, hint := range current.NodeHints {
		checkText(report, fmt.Sprintf("%s.nodeHints[%d]", prefix, index), hint.Text)
		for _, id := range hint.Nodes {
			if !known[id] {
				report("%s.nodeHints[%d]: unknown node %q", prefix, index, id)
			}
		}
	}
}
