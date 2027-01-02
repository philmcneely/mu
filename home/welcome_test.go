package home

import (
	"strings"
	"testing"

	"mu/agent/brief"
)

func TestWelcomeImage(t *testing.T) {
	page := welcomeHTML(false, brief.Entry{}, "/images/daily/today", `Lake "Windermere"`)
	for _, want := range []string{"Image of the day", `alt="Lake &#34;Windermere&#34;"`, `href="/login"`} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Count(page, `href="/login"`) != 1 || strings.Contains(page, "data-demo-form") {
		t.Error("unexpected assistant controls")
	}
	if strings.Contains(welcomeHTML(true, brief.Entry{}, "", ""), "Image of the day") {
		t.Error("caption without an image")
	}
}
