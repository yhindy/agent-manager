package dialogs

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestRequestMarkdown(t *testing.T) {
	prompt := "Check **latency** and `ping`"
	reply := "## Findings\n\n- **Network** is *fast*.\n- [x] See [report](https://example.org)\n\n> One more\n\n```sh\n  echo '**literal**'\n```\n\n| Tool | Result |\n| --- | --- |\n| Ping | 42 ms |"
	if got := RequestSummary(prompt); got != "Check latency and ping" {
		t.Fatal(got)
	}
	for _, width := range []int{24, 48, 86} {
		lines := (MarkdownStyles{}).Exchange(prompt, reply, width)
		for _, line := range lines {
			if ansi.StringWidth(line) > width {
				t.Errorf("width %d: %q", width, line)
			}
		}
		got := ansi.Strip(strings.Join(lines, "\n"))
		for _, token := range []string{"##", "**latency**", "`ping`", "**Network**", "*fast*", "[report]", "--- |", "```"} {
			if strings.Contains(got, token) {
				t.Errorf("found %q in %s", token, got)
			}
		}
		if width >= 48 {
			for _, want := range []string{"Findings", "• Network", "report", "https://example.org", "│   echo '**literal**'", "42 ms", "┼"} {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q in %s", want, got)
				}
			}
		}
	}
}
func TestRequestMarkdownControls(t *testing.T) {
	got := strings.Join((MarkdownStyles{}).Exchange("hello", "[bad](javascript:alert)\n\n&#27;[2J\n\n\x1b]52;clipboard\x07\n\n`**literal**`\n\n**bold**", 42), "\n")
	if strings.ContainsAny(got, "\x1b\x07") || !strings.Contains(got, "**literal**") || strings.Contains(got, "**bold**") {
		t.Fatal(got)
	}
}
