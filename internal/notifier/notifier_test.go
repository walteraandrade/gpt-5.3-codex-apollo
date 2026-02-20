package notifier

import (
	"bytes"
	"strings"
	"testing"

	"github.com/walter/apollo/internal/models"
)

func TestNotify_fallbackWritesToWriter(t *testing.T) {
	var buf bytes.Buffer
	n := New(false, true)
	n.FallbackWriter = &buf
	c := models.Commit{Hash: "h1", Subject: "fix bug", Author: "alice"}
	if err := n.Notify(c); err != nil {
		t.Fatalf("Notify: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "review") || !strings.Contains(out, "fix bug") {
		t.Errorf("expected review message with subject; got %q", out)
	}
}

func TestNotify_includesCommitInfo(t *testing.T) {
	var buf bytes.Buffer
	n := New(false, true)
	n.FallbackWriter = &buf
	c := models.Commit{Hash: "abc", Subject: "subject", Author: "Author", Branch: "main"}
	n.Notify(c)
	if !strings.Contains(buf.String(), "subject") || !strings.Contains(buf.String(), "Author") {
		t.Errorf("fallback should include subject and author: %q", buf.String())
	}
}
