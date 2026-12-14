package main

import (
	"cmp"
	"slices"
	"strings"
)

// stack is one profile sample: function names from the outermost caller to the leaf.
type stack struct {
	functions []string
	value     int64
}

type node struct {
	name     string
	value    int64
	children []node
}

type flameFrame struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Parent  *string `json:"parent"`
	Seconds float64 `json:"seconds"`
	Own     bool    `json:"own"`
}

type topRow struct {
	Name        string `json:"name"`
	Flat        string `json:"flat"`
	FlatPercent string `json:"flatPercent"`
	Cum         string `json:"cum"`
	CumPercent  string `json:"cumPercent"`
}

func totalValue(stacks []stack) int64 {
	var total int64
	for _, current := range stacks {
		total += current.value
	}
	return total
}

// cutAboveRoot drops the test-harness frames above the function under study; stacks without it stay untouched.
func cutAboveRoot(stacks []stack, rootName string) []stack {
	result := make([]stack, len(stacks))
	for index, current := range stacks {
		result[index] = current
		if position := slices.Index(current.functions, rootName); position > 0 {
			result[index].functions = current.functions[position:]
		}
	}
	return result
}

// buildTree merges the stacks into a call tree; the returned node is a nameless super-root.
func buildTree(stacks []stack) node {
	root := node{}
	for _, current := range stacks {
		root = addStack(root, current.functions, current.value)
	}
	return sortByValue(root)
}

func addStack(parent node, functions []string, value int64) node {
	parent.value += value
	if len(functions) == 0 {
		return parent
	}
	children := slices.Clone(parent.children)
	position := slices.IndexFunc(children, func(child node) bool { return child.name == functions[0] })
	if position < 0 {
		children = append(children, node{name: functions[0]})
		position = len(children) - 1
	}
	children[position] = addStack(children[position], functions[1:], value)
	parent.children = children
	return parent
}

func sortByValue(parent node) node {
	children := make([]node, len(parent.children))
	for index, child := range parent.children {
		children[index] = sortByValue(child)
	}
	slices.SortStableFunc(children, func(left, right node) int {
		return cmp.Or(cmp.Compare(right.value, left.value), strings.Compare(left.name, right.name))
	})
	parent.children = children
	return parent
}

func countNodes(parent node) int {
	count := 0
	for _, child := range parent.children {
		count += 1 + countNodes(child)
	}
	return count
}

func containsName(parent node, names map[string]bool) bool {
	if names[parent.name] {
		return true
	}
	return slices.ContainsFunc(parent.children, func(child node) bool { return containsName(child, names) })
}

// pruneBelow removes subtrees under the threshold unless they contain a protected name; their time stays in the parent's cum.
func pruneBelow(parent node, threshold int64, protected map[string]bool) node {
	var kept []node
	for _, child := range parent.children {
		if child.value >= threshold || containsName(child, protected) {
			kept = append(kept, pruneBelow(child, threshold, protected))
		}
	}
	parent.children = kept
	return parent
}

// pruneToLimit raises the threshold from minimumShare until at most maxFrames remain.
func pruneToLimit(root node, minimumShare float64, maxFrames int, protected map[string]bool) node {
	for share := minimumShare; ; share *= 1.25 {
		pruned := pruneBelow(root, int64(float64(root.value)*share), protected)
		if countNodes(pruned) <= maxFrames {
			return pruned
		}
	}
}

func flatten(root node, ownFunction func(string) bool, divisor float64) []flameFrame {
	var frames []flameFrame
	usedIDs := map[string]bool{}
	var walk func(parent node, parentID *string)
	walk = func(parent node, parentID *string) {
		for _, child := range parent.children {
			id := uniqueID(slug(child.name), parentID, usedIDs)
			usedIDs[id] = true
			frames = append(frames, flameFrame{ID: id, Name: child.name, Parent: parentID, Seconds: roundValue(child.value, divisor), Own: ownFunction(child.name)})
			walk(child, &id)
		}
	}
	walk(root, nil)
	return frames
}

func uniqueID(base string, parentID *string, used map[string]bool) string {
	if !used[base] {
		return base
	}
	if parentID != nil {
		return *parentID + "-" + base
	}
	return base + "-2"
}

func slug(name string) string {
	var builder strings.Builder
	for _, character := range strings.ToLower(name) {
		switch {
		case character >= 'a' && character <= 'z', character >= '0' && character <= '9':
			builder.WriteRune(character)
		case builder.Len() > 0 && !strings.HasSuffix(builder.String(), "-"):
			builder.WriteByte('-')
		}
	}
	return strings.Trim(builder.String(), "-")
}

// ownFunction is false for the Go runtime and its internals, true for the exercise and the packages it calls.
func ownFunction(name string) bool {
	for _, prefix := range []string{"runtime.", "runtime/", "internal/", "sync/atomic."} {
		if strings.HasPrefix(name, prefix) {
			return false
		}
	}
	return true
}

type functionTotals struct{ flat, cum int64 }

func totalsPerFunction(stacks []stack) map[string]functionTotals {
	totals := map[string]functionTotals{}
	for _, current := range stacks {
		seen := map[string]bool{}
		for index, name := range current.functions {
			entry := totals[name]
			if index == len(current.functions)-1 {
				entry.flat += current.value
			}
			if !seen[name] {
				entry.cum += current.value
				seen[name] = true
			}
			totals[name] = entry
		}
	}
	return totals
}

// topByFlat returns the limit largest flat entries plus the extra names, formatted with format.
func topByFlat(stacks []stack, limit int, extraNames []string, format func(int64) string) []topRow {
	totals := totalsPerFunction(stacks)
	total := totalValue(stacks)
	names := make([]string, 0, len(totals))
	for name := range totals {
		names = append(names, name)
	}
	slices.SortFunc(names, func(left, right string) int {
		return cmp.Or(cmp.Compare(totals[right].flat, totals[left].flat), strings.Compare(left, right))
	})
	selected := names[:min(limit, len(names))]
	for _, extra := range extraNames {
		if _, known := totals[extra]; known && !slices.Contains(selected, extra) {
			selected = append(selected, extra)
		}
	}
	rows := make([]topRow, len(selected))
	for index, name := range selected {
		entry := totals[name]
		rows[index] = topRow{Name: name, Flat: format(entry.flat), FlatPercent: percent(entry.flat, total), Cum: format(entry.cum), CumPercent: percent(entry.cum, total)}
	}
	return rows
}
