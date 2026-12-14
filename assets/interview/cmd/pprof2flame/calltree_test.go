package main

import (
	"slices"
	"testing"
)

func sampleStacks() []stack {
	return []stack{
		{[]string{"harness", "root", "compile", "parse"}, 60},
		{[]string{"harness", "root", "compile"}, 20},
		{[]string{"harness", "root", "concat"}, 15},
		{[]string{"harness", "root", "tiny"}, 1},
		{[]string{"bgsweep", "lock"}, 4},
	}
}

func TestBuildTreeAddsUpCumulativeValues(t *testing.T) {
	tree := buildTree(cutAboveRoot(sampleStacks(), "root"))
	if tree.value != 100 || len(tree.children) != 2 {
		t.Fatalf("unexpected tree %+v", tree)
	}
	root := tree.children[0]
	if root.name != "root" || root.value != 96 || root.children[0].name != "compile" || root.children[0].value != 80 {
		t.Fatalf("unexpected root %+v", root)
	}
}

func TestPruneKeepsProtectedLeverAndDropsTinyFrames(t *testing.T) {
	tree := buildTree(cutAboveRoot(sampleStacks(), "root"))
	pruned := pruneBelow(tree, 5, map[string]bool{"concat": true})
	if countNodes(pruned) != 4 { // root, compile, parse, concat — tiny and bgsweep are gone
		t.Fatalf("got %d nodes", countNodes(pruned))
	}
	if countNodes(tree) != 7 {
		t.Fatal("input tree was mutated")
	}
}

func TestPruneToLimitRaisesThreshold(t *testing.T) {
	tree := buildTree(cutAboveRoot(sampleStacks(), "root"))
	pruned := pruneToLimit(tree, 0.01, 3, map[string]bool{})
	if countNodes(pruned) > 3 {
		t.Fatalf("got %d nodes", countNodes(pruned))
	}
}

func TestFlattenDisambiguatesDuplicateIDsByParent(t *testing.T) {
	tree := buildTree([]stack{{[]string{"a", "lock"}, 1}, {[]string{"b", "lock"}, 1}})
	ids := []string{}
	for _, frame := range flatten(tree, ownFunction, 1e9) {
		ids = append(ids, frame.ID)
	}
	if !slices.Equal(ids, []string{"a", "lock", "b", "b-lock"}) {
		t.Fatalf("got %v", ids)
	}
}

func TestTopByFlatCountsCumOncePerStack(t *testing.T) {
	rows := topByFlat([]stack{{[]string{"a", "b", "a", "b"}, 10}}, 1, nil, func(value int64) string { return "x" })
	if rows[0].Name != "b" || rows[0].CumPercent != "100.0%" || rows[0].FlatPercent != "100.0%" {
		t.Fatalf("got %+v", rows[0])
	}
}
