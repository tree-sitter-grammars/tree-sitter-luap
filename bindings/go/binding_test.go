package tree_sitter_luap_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_luap "github.com/tree-sitter-grammars/tree-sitter-luap/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_luap.Language())
	if language == nil {
		t.Errorf("Error loading Lua Patterns grammar")
	}
}
