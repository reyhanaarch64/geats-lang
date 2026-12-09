package engine

import (
	"strings"
	"testing"
)

func TestLexerOperatorsStringsAndComments(t *testing.T) {
	source := "let value = .5 + 2.0; // comment\nif value >= 1 && value != 3 || false { print(\"a\\n\\t\\\\\\\"\"); }"
	tokens, err := NewLexer(source).Lex()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, token := range tokens {
		got = append(got, token.Text)
	}
	want := []string{
		"let", "value", "=", ".5", "+", "2.0", ";",
		"if", "value", ">=", "1", "&&", "value", "!=", "3", "||", "false",
		"{", "print", "(", "a\n\t\\\"", ")", ";", "}", "",
	}
	if len(got) != len(want) {
		t.Fatalf("got tokens %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

func TestLexerRejectsInvalidOperatorsAndUnterminatedStrings(t *testing.T) {
	for _, source := range []string{"&", "|", "@", `"unfinished`} {
		if _, err := NewLexer(source).Lex(); err == nil {
			t.Errorf("expected lexer error for %q", source)
		}
	}
	tokens, err := NewLexer("a\n  @").Lex()
	if tokens != nil || err == nil || !strings.Contains(err.Error(), "line 2, column 3") {
		t.Fatalf("expected positioned lexer error, got tokens=%v err=%v", tokens, err)
	}
}

func TestLexerSkipsShebangOnlyAtStartAndTracksLines(t *testing.T) {
	tokens, err := NewLexer("#!/usr/bin/env geats\nlet value = 1;").Lex()
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) < 2 || tokens[0].Text != "let" || tokens[0].Line != 2 {
		t.Fatalf("first token after shebang = %#v, want let on line 2", tokens[0])
	}
	if _, err := NewLexer("let value = 1;\n#!/usr/bin/env geats").Lex(); err == nil {
		t.Fatal("shebang in the middle of a source file should not be ignored")
	}
}

func TestLexerAcceptsShebangWithoutTrailingNewline(t *testing.T) {
	tokens, err := NewLexer("#!/usr/bin/env geats").Lex()
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 1 || tokens[0].Kind != TokenEOF || tokens[0].Line != 1 {
		t.Fatalf("tokens for shebang-only input = %#v", tokens)
	}
}

func TestLexerSkipsMultilineBlockCommentsAndTracksLines(t *testing.T) {
	source := "let first = 1; /* ignored { //\n still inside comment } */\nlet second = 2;"
	tokens, err := NewLexer(source).Lex()
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range tokens {
		if token.Text == "second" {
			if token.Line != 3 {
				t.Fatalf("second token is on line %d, want line 3", token.Line)
			}
			return
		}
	}
	t.Fatal("second token missing after block comment")
}

func TestLexerRejectsUnterminatedBlockComments(t *testing.T) {
	_, err := NewLexer("let value = 1;\n/* unfinished").Lex()
	if err == nil || !strings.Contains(err.Error(), "line 2, column 1") ||
		!strings.Contains(err.Error(), "unterminated block comment") {
		t.Fatalf("expected positioned unterminated block comment error, got %v", err)
	}
}

func TestTemplateInterpolationIgnoresBlockCommentDelimiters(t *testing.T) {
	if _, err := parseProgram("let text = `${1 /* } and // are comment */ + 2}`;", "template-block-comment.gts"); err != nil {
		t.Fatalf("block comment prematurely ended template interpolation: %v", err)
	}
}
