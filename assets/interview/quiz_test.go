// Content gate for the system design quiz (assets/interview/quiz/system-design.json), rendered by assets/ts/interview/quiz.ts.
package interview_test

import (
	"fmt"
	"regexp"
	"testing"
	"unicode/utf8"
)

type quizTopic struct {
	ID        string    `json:"id"`
	Term      localized `json:"term"`
	Problems  []option  `json:"problems"`
	Tradeoffs []option  `json:"tradeoffs"`
	Diagram   *diagram  `json:"diagram,omitempty"`
}

const (
	minimumQuizTopics   = 50
	minimumQuizDiagrams = 50
)

// Absolute words make wrong options guessable without knowing the topic.
var absoluteWords = regexp.MustCompile(`(?i)\b(always|never|only ever|guaranteed to|completely|immer|nie|niemals|garantiert|vollständig)\b`)

func TestSystemDesignQuiz(t *testing.T) {
	var topics []quizTopic
	if err := decodeStrict("quiz/system-design.json", &topics); err != nil {
		t.Fatal(err)
	}
	for _, problem := range checkQuiz(topics) {
		t.Error(problem)
	}
}

func checkQuiz(topics []quizTopic) []string {
	var problems []string
	report := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	if len(topics) < minimumQuizTopics {
		report("quiz has %d topics, want at least %d", len(topics), minimumQuizTopics)
	}
	seen := map[string]bool{}
	correctCounts := map[int]int{}
	longestCorrect := 0
	diagrams := 0
	for _, topic := range topics {
		if topic.ID == "" || seen[topic.ID] {
			report("topic id %q is empty or duplicate", topic.ID)
		}
		seen[topic.ID] = true
		checkText(report, topic.ID+".term", topic.Term)
		checkQuizOptions(report, topic.ID+".problems", topic.Problems)
		checkQuizOptions(report, topic.ID+".tradeoffs", topic.Tradeoffs)
		if countCorrect(topic.Problems) != 1 {
			report("%s.problems needs exactly 1 correct option", topic.ID)
		}
		tradeoffsCorrect := countCorrect(topic.Tradeoffs)
		if tradeoffsCorrect < 1 {
			report("%s.tradeoffs needs at least 1 correct option", topic.ID)
		}
		correctCounts[tradeoffsCorrect]++
		if topic.Diagram != nil {
			checkDiagram(report, topic.ID+".diagram", *topic.Diagram)
			diagrams++
		}
		if correctIsLongest(topic.Problems) {
			longestCorrect++
		}
	}
	if len(topics) > 0 {
		// Random order would make the correct answer the longest in 25% of topics.
		if longestCorrect*100 > len(topics)*35 {
			report("correct problem is the longest option in %d of %d topics; balance lengths", longestCorrect, len(topics))
		}
		// Topics without a useful picture (e.g. optimistic locking) may skip the diagram; most should have one.
		if diagrams < minimumQuizDiagrams {
			report("only %d topics have a diagram, want at least %d", diagrams, minimumQuizDiagrams)
		}
		for count := 1; count <= 4; count++ {
			if correctCounts[count] < 3 {
				report("only %d topics have %d correct trade-offs; vary the count so it cannot be guessed", correctCounts[count], count)
			}
		}
	}
	return problems
}

func checkQuizOptions(report func(string, ...any), field string, options []option) {
	if len(options) != 4 {
		report("%s needs 4 options, has %d", field, len(options))
	}
	ids := map[string]bool{}
	for _, current := range options {
		prefix := field + "." + current.ID
		if current.ID == "" || ids[current.ID] {
			report("%s: option id is empty or duplicate", prefix)
		}
		ids[current.ID] = true
		checkText(report, prefix+".text", current.Text)
		checkText(report, prefix+".why", current.Why)
		for _, text := range []string{current.Text.En, current.Text.De} {
			if word := absoluteWords.FindString(text); word != "" {
				report("%s.text uses the absolute word %q", prefix, word)
			}
		}
	}
}

func countCorrect(options []option) int {
	count := 0
	for _, current := range options {
		if current.Correct {
			count++
		}
	}
	return count
}

func correctIsLongest(options []option) bool {
	longest := -1
	correct := false
	for _, current := range options {
		length := utf8.RuneCountInString(current.Text.En)
		if length > longest {
			longest, correct = length, current.Correct
		}
	}
	return correct
}
