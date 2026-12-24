package main

import "testing"

func TestStripCommentsKeepsFencedCode(t *testing.T) {
	in := "Before.\n\n```text\n50%% off %%not a comment%%\n```\n\nAfter.\n"
	if got := string(stripComments([]byte(in))); got != in {
		t.Errorf("fenced code changed:\n got %q\nwant %q", got, in)
	}
}

func TestStripCommentsKeepsInlineCode(t *testing.T) {
	in := "Type `%%` twice, then `%%x%%`.\n"
	if got := string(stripComments([]byte(in))); got != in {
		t.Errorf("inline code changed:\n got %q\nwant %q", got, in)
	}
}

// Fail-safe like Obsidian: an unclosed %% hides everything after it.
func TestStripCommentsUnclosedHidesRest(t *testing.T) {
	got := string(stripComments([]byte("Visible.\n\n%% private\nrest\n")))
	if got != "Visible.\n\n\n\n" {
		t.Errorf("got %q", got)
	}
}

func TestStripCommentsHidesFenceInsideComment(t *testing.T) {
	got := string(stripComments([]byte("A\n%%\n```\nsecret\n```\n%%\nB\n")))
	if got != "A\n\n\n\n\n\nB\n" {
		t.Errorf("got %q", got)
	}
}
