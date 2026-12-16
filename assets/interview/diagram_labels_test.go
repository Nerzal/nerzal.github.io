// Layout gate for architecture diagrams: no edge label may overlap another edge label, sit on a node box or leave the drawing.
// It re-implements the layout of assets/ts/interview/ui/diagram.ts (wide and narrow variant); change both together.
package interview_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

type diagramMetrics struct {
	name                                       string
	width, nodeWidth, gap, labelSize, noteSize float64
	rowGap                                     float64
}

// Same values as WIDE and NARROW in diagram.ts.
var diagramLayouts = []diagramMetrics{
	{name: "wide", width: 600, nodeWidth: 170, gap: 40, labelSize: 14, noteSize: 12, rowGap: 64},
	{name: "narrow", width: 340, nodeWidth: 152, gap: 12, labelSize: 13, noteSize: 11, rowGap: 48},
}

const (
	diagramPadding     = 10
	diagramLineHeight  = 1.25
	averageGlyphWidth  = 0.56
	glyphAscent        = 0.923
	glyphBoxHeight     = 1.137
	unknownGlyphWidth  = 60
	glyphWidthsPerMill = 100
)

// Advance widths (per 100 em) of the site's sans-serif font, measured in Chrome; they turn label text into pixel widths.
var glyphWidths = func() map[rune]float64 {
	characters := " \"#%()*+,-./0123456789:;<=>?ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz~ÄÖÜßãäöü→'!&@[]"
	widths := strings.Fields("28 35 56 89 33 33 39 58 28 33 28 28 56 56 56 56 56 56 56 56 56 56 28 28 58 58 58 56 67 67 72 72 67 61 78 72 28 50 67 56 83 72 78 67 78 72 67 61 72 67 94 67 67 61 56 56 56 50 56 56 28 56 56 22 22 50 22 83 56 56 56 56 33 50 28 56 50 72 50 50 50 58 67 78 72 61 56 56 56 56 100 19 28 67 102 28 28")
	table := map[rune]float64{}
	index := 0
	for _, character := range characters {
		var width float64
		fmt.Sscan(widths[index], &width)
		table[character] = width
		index++
	}
	return table
}()

type box struct{ x, y, width, height float64 }

func (a box) overlaps(b box) bool {
	return a.x < b.x+b.width && b.x < a.x+a.width && a.y < b.y+b.height && b.y < a.y+a.height
}

type placedNode struct{ x, y, height float64 }

func TestDiagramLabelsDoNotCollide(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("*", "*", "exercise.json"))
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, filepath.Join("quiz", "system-design.json"), filepath.Join("quiz", "system-design-scenarios.json"))
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var document any
		if err := json.Unmarshal(content, &document); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		for path, chart := range findDiagrams(document, "") {
			for _, language := range []string{"en", "de"} {
				for _, metrics := range diagramLayouts {
					for _, problem := range labelCollisions(chart, language, metrics) {
						t.Errorf("%s%s (%s, %s): %s", file, path, language, metrics.name, problem)
					}
				}
			}
		}
	}
}

func findDiagrams(value any, path string) map[string]diagram {
	found := map[string]diagram{}
	switch typed := value.(type) {
	case map[string]any:
		_, hasLayers := typed["layers"]
		_, hasNodes := typed["nodes"]
		_, hasEdges := typed["edges"]
		if hasLayers && hasNodes && hasEdges {
			encoded, _ := json.Marshal(typed)
			var chart diagram
			if json.Unmarshal(encoded, &chart) == nil {
				found[path] = chart
			}
		}
		for key, child := range typed {
			maps.Copy(found, findDiagrams(child, path+"/"+key))
		}
	case []any:
		for index, child := range typed {
			maps.Copy(found, findDiagrams(child, fmt.Sprintf("%s/%d", path, index)))
		}
	}
	return found
}

func pick(text localized, language string) string {
	if language == "de" {
		return text.De
	}
	return text.En
}

func textWidth(text string, fontSize float64) float64 {
	total := 0.0
	for _, character := range text {
		width, known := glyphWidths[character]
		if !known {
			width = unknownGlyphWidth
		}
		total += width
	}
	return total / glyphWidthsPerMill * fontSize
}

var hyphenSplit = regexp.MustCompile(`[^-]*-|[^-]+$`)

// wrapLines mirrors wrapText/hyphenParts in diagram.ts; only the number of lines matters here.
func wrapLines(text string, maxCharacters int) int {
	var words []string
	for word := range strings.FieldsSeq(text) {
		if utf8.RuneCountInString(word) <= maxCharacters || !strings.Contains(word, "-") {
			words = append(words, word)
			continue
		}
		words = append(words, hyphenSplit.FindAllString(word, -1)...)
	}
	lines, current := 0, ""
	for _, word := range words {
		joiner := " "
		if current == "" || strings.HasSuffix(current, "-") {
			joiner = ""
		}
		candidate := current + joiner + word
		if utf8.RuneCountInString(candidate) > maxCharacters && current != "" {
			lines++
			current = word
		} else {
			current = candidate
		}
	}
	if current != "" {
		lines++
	}
	return lines
}

func layoutNodes(chart diagram, language string, metrics diagramMetrics) map[string]placedNode {
	nodesByID := map[string]diagramNode{}
	for _, node := range chart.Nodes {
		nodesByID[node.ID] = node
	}
	charactersFor := func(size float64) int {
		return int(math.Floor((metrics.nodeWidth - 2*diagramPadding) / (size * averageGlyphWidth)))
	}
	perRow := max(1, int((metrics.width+metrics.gap)/(metrics.nodeWidth+metrics.gap)))
	placed := map[string]placedNode{}
	top := float64(diagramPadding)
	for _, layer := range chart.Layers {
		var layerNodes []diagramNode
		for _, id := range layer {
			if node, known := nodesByID[id]; known {
				layerNodes = append(layerNodes, node)
			}
		}
		for start := 0; start < len(layerNodes); start += perRow {
			row := layerNodes[start:min(start+perRow, len(layerNodes))]
			heights := make([]float64, len(row))
			rowHeight := 0.0
			for index, node := range row {
				labelLines := wrapLines(pick(node.Label, language), charactersFor(metrics.labelSize))
				noteLines := 0
				if node.Note != nil {
					noteLines = wrapLines(pick(*node.Note, language), charactersFor(metrics.noteSize))
				}
				heights[index] = 2*diagramPadding + (float64(labelLines)*metrics.labelSize+float64(noteLines)*metrics.noteSize)*diagramLineHeight
				rowHeight = math.Max(rowHeight, heights[index])
			}
			rowWidth := float64(len(row))*metrics.nodeWidth + float64(len(row)-1)*metrics.gap
			left := (metrics.width - rowWidth) / 2
			for index, node := range row {
				placed[node.ID] = placedNode{x: left, y: top + (rowHeight-heights[index])/2, height: heights[index]}
				left += metrics.nodeWidth + metrics.gap
			}
			if start+perRow < len(layerNodes) {
				top += rowHeight + math.Round(metrics.rowGap*0.55)
			} else {
				top += rowHeight + metrics.rowGap
			}
		}
	}
	return placed
}

// labelAlong mirrors labelPosition in diagram.ts.
func labelAlong(edge diagramEdge, edges []diagramEdge) float64 {
	fanOut, fanIn := 0, 0
	for _, other := range edges {
		if other.Label == nil {
			continue
		}
		if other.From == edge.From {
			fanOut++
		}
		if other.To == edge.To {
			fanIn++
		}
	}
	if (fanOut > 1) == (fanIn > 1) {
		return 0.5
	}
	if fanOut > 1 {
		return 0.72
	}
	return 0.28
}

type placedLabel struct {
	text string
	area box
}

// edgeLabels mirrors edgeSegment and edgeElement in diagram.ts.
func edgeLabels(chart diagram, placed map[string]placedNode, language string, metrics diagramMetrics) []placedLabel {
	pairs := map[string]bool{}
	for _, edge := range chart.Edges {
		pairs[edge.From+">"+edge.To] = true
	}
	var labels []placedLabel
	for _, edge := range chart.Edges {
		from, fromKnown := placed[edge.From]
		to, toKnown := placed[edge.To]
		if edge.Label == nil || !fromKnown || !toKnown {
			continue
		}
		hasReverse := pairs[edge.To+">"+edge.From]
		position := labelAlong(edge, chart.Edges)
		offset := 0.0
		if hasReverse {
			position = 0.5
			offset = 8
			if edge.From < edge.To {
				offset = -8
			}
		}
		var x1, y1, x2, y2 float64
		sameRow := math.Abs(from.y+from.height/2-(to.y+to.height/2)) < 1
		if sameRow {
			y := from.y + from.height/2 + offset
			y1, y2 = y, y
			if from.x < to.x {
				x1, x2 = from.x+metrics.nodeWidth, to.x
			} else {
				x1, x2 = from.x, to.x+metrics.nodeWidth
			}
		} else {
			x1, x2 = from.x+metrics.nodeWidth/2+offset, to.x+metrics.nodeWidth/2+offset
			if from.y < to.y {
				y1, y2 = from.y+from.height, to.y
			} else {
				y1, y2 = from.y, to.y+to.height
			}
		}
		fontSize := metrics.noteSize
		var x, y float64
		anchor := "middle"
		if y1 == y2 {
			x = (x1 + x2) / 2
			y = math.Min(from.y, to.y) - 4
			if hasReverse && offset > 0 {
				y -= fontSize * 1.4
			}
		} else {
			x = x1 + (x2-x1)*position
			if hasReverse {
				x += offset * 1.5
				anchor = "start"
				if offset < 0 {
					anchor = "end"
				}
			}
			y = y1 + (y2-y1)*position + fontSize/3
		}
		text := pick(*edge.Label, language)
		width := textWidth(text, fontSize)
		left := x - width/2
		switch anchor {
		case "end":
			left = x - width
		case "start":
			left = x
		}
		labels = append(labels, placedLabel{text: text, area: box{x: left, y: y - glyphAscent*fontSize, width: width, height: glyphBoxHeight * fontSize}})
	}
	return labels
}

func labelCollisions(chart diagram, language string, metrics diagramMetrics) []string {
	placed := layoutNodes(chart, language, metrics)
	labels := edgeLabels(chart, placed, language, metrics)
	var problems []string
	for index, label := range labels {
		if label.area.x < 0 || label.area.x+label.area.width > metrics.width || label.area.y < 0 {
			problems = append(problems, fmt.Sprintf("edge label %q leaves the drawing", label.text))
		}
		for _, other := range labels[index+1:] {
			if label.area.overlaps(other.area) {
				problems = append(problems, fmt.Sprintf("edge labels %q and %q overlap", label.text, other.text))
			}
		}
		for _, node := range placed {
			if label.area.overlaps(box{x: node.x, y: node.y, width: metrics.nodeWidth, height: node.height}) {
				problems = append(problems, fmt.Sprintf("edge label %q covers a node; shorten it, drop it or move it into a node note", label.text))
				break
			}
		}
	}
	return problems
}
