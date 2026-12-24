package dialogs

import (
	"fmt"
	"strings"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/cellbuf"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	ext "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var requestParser = goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser()

type MarkdownStyles struct {
	Body, Heading, Code, Muted, Link lipgloss.Style
}

type requestDocument struct {
	MarkdownStyles
	source  []byte
	summary bool
}

// Escape after decoding entities too. Only the manager's styles may emit
// terminal control sequences, even for pasted HTML and link destinations.
func safeText(t []byte) string {
	t = util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(t)))
	return presentation.EscapeControls(string(t))
}

func (d requestDocument) inline(parent ast.Node, style lipgloss.Style) string {
	var out strings.Builder
	for child := parent.FirstChild(); child != nil; child = child.NextSibling() {
		switch n := child.(type) {
		case *ast.Text:
			out.WriteString(style.Render(safeText(n.Value(d.source))))
			if n.SoftLineBreak() || n.HardLineBreak() {
				out.WriteByte('\n')
			}
		case *ast.String:
			out.WriteString(style.Render(safeText(n.Value)))
		case *ast.Emphasis:
			emphasis := style.Italic(true)
			if n.Level == 2 {
				emphasis = style.Bold(true)
			}
			out.WriteString(d.inline(n, emphasis))
		case *ext.Strikethrough:
			out.WriteString(d.inline(n, style.Strikethrough(true)))
		case *ext.TaskCheckBox:
			if n.IsChecked {
				out.WriteString("☑ ")
			} else {
				out.WriteString("☐ ")
			}
		case *ast.CodeSpan:
			var raw strings.Builder
			for c := n.FirstChild(); c != nil; c = c.NextSibling() {
				raw.Write(c.(*ast.Text).Value(d.source))
			}
			out.WriteString(d.Code.Render(presentation.EscapeControlsInline(raw.String())))
		case *ast.Link:
			label := d.inline(n, d.Link)
			out.WriteString(label)
			url := presentation.EscapeControlsInline(string(n.Destination))
			if !d.summary && url != "" && url != ansi.Strip(label) {
				out.WriteString(d.Muted.Render(" (" + url + ")"))
			}
		case *ast.AutoLink:
			out.WriteString(d.Link.Render(presentation.EscapeControlsInline(string(n.Label(d.source)))))
		case *ast.RawHTML:
			out.WriteString(style.Render(presentation.EscapeControls(string(n.Segments.Value(d.source)))))
		default:
			out.WriteString(d.inline(n, style))
		}
	}
	return out.String()
}

func wrapRequest(s string, width int) []string {
	return strings.Split(cellbuf.Wrap(s, max(2, width), ""), "\n")
}

func (d requestDocument) blocks(parent ast.Node, width int) []string {
	var lines []string
	for node := parent.FirstChild(); node != nil; node = node.NextSibling() {
		if len(lines) > 0 && node.HasBlankPreviousLines() {
			lines = append(lines, "")
		}
		switch n := node.(type) {
		case *ast.Heading:
			lines = append(lines, wrapRequest(d.inline(n, d.Heading), width)...)
		case *ast.List:
			num := n.Start
			for item := n.FirstChild(); item != nil; item = item.NextSibling() {
				prefix := "• "
				if n.IsOrdered() {
					prefix = fmt.Sprintf("%d. ", num)
					num++
				}
				indent := ansi.StringWidth(prefix)
				for i, line := range d.blocks(item, max(width-indent, 2)) {
					if i == 0 {
						lines = append(lines, d.Heading.Render(prefix)+line)
					} else {
						lines = append(lines, strings.Repeat(" ", indent)+line)
					}
				}
			}
		case *ast.Blockquote:
			for _, line := range d.blocks(n, max(2, width-2)) {
				lines = append(lines, d.Muted.Render("│ ")+line)
			}
		case *ast.FencedCodeBlock, *ast.CodeBlock, *ast.HTMLBlock:
			raw := strings.TrimSuffix(string(n.Lines().Value(d.source)), "\n")
			for line := range strings.SplitSeq(ansi.Hardwrap(raw, max(2, width-2), true), "\n") {
				lines = append(lines, d.Muted.Render("│ ")+d.Code.Render(line))
			}
		case *ast.ThematicBreak:
			lines = append(lines, d.Muted.Render(strings.Repeat("─", width)))
		case *ext.Table:
			lines = append(lines, d.table(n, width)...)
		default:
			lines = append(lines, wrapRequest(d.inline(n, d.Body), width)...)
		}
	}
	return lines
}

func (d requestDocument) table(t *ext.Table, width int) []string {
	var rows [][]string
	sizes := make([]int, len(t.Alignments))
	if len(sizes) == 0 {
		return nil
	}
	for row := t.FirstChild(); row != nil; row = row.NextSibling() {
		style := d.Body
		if len(rows) == 0 {
			style = d.Heading
		}
		var cells []string
		for cell := row.FirstChild(); cell != nil && len(cells) < len(sizes); cell = cell.NextSibling() {
			value := d.inline(cell, style)
			sizes[len(cells)] = max(sizes[len(cells)], ansi.StringWidth(value), 1)
			cells = append(cells, value)
		}
		rows = append(rows, cells)
	}
	var lines []string
	// On a phone-sized terminal show each record vertically.
	if width < len(sizes)*7 {
		for i, row := range rows {
			if i > 0 {
				lines = append(lines, "")
			}
			for _, cell := range row {
				lines = append(lines, wrapRequest(cell, width)...)
			}
		}
		return lines
	}
	spare := width - 3*(len(sizes)-1)
	for i, size := range sizes {
		sizes[i] = min(size, spare/len(sizes))
	}
	for i, row := range rows {
		var columns [][]string
		height := 1
		for j, cell := range row {
			col := wrapRequest(cell, sizes[j])
			columns = append(columns, col)
			height = max(height, len(col))
		}
		for k := 0; k < height; k++ {
			var cells []string
			for j, col := range columns {
				value := ""
				if k < len(col) {
					value = col[k]
				}
				cells = append(cells, presentation.PadRight(value, sizes[j]))
			}
			lines = append(lines, strings.Join(cells, d.Muted.Render(" │ ")))
		}
		if i == 0 {
			var rules []string
			for _, size := range sizes {
				rules = append(rules, strings.Repeat("─", size))
			}
			lines = append(lines, d.Muted.Render(strings.Join(rules, "─┼─")))
		}
	}
	return lines
}

func (styles MarkdownStyles) render(raw string, width int, summary bool) []string {
	raw = strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), "\t", "    ")
	d := requestDocument{styles, []byte(presentation.EscapeControls(raw)), summary}
	root := requestParser.Parse(text.NewReader(d.source))
	lines := d.blocks(root, width)
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, width, "…")
	}
	return lines
}

func RequestSummary(raw string) string {
	if strings.ContainsAny(raw, "*_#[]~\x60>|\\&") {
		raw = ansi.Strip(strings.Join((MarkdownStyles{}).render(raw, 512, true), " "))
	}
	return strings.Join(strings.Fields(presentation.EscapeControlsInline(raw)), " ")
}

func (styles MarkdownStyles) Exchange(prompt, reply string, width int) []string {
	var detail []string
	for _, turn := range []struct{ label, body string }{{"You", prompt}, {"Reply", reply}} {
		if len(detail) > 0 {
			detail = append(detail, "")
		}
		label := styles.Heading.Render(presentation.PadRight(turn.label, 7))
		lines := styles.render(turn.body, max(2, width-7), false)
		if len(lines) == 0 {
			lines = []string{""}
		}
		for _, line := range lines {
			detail = append(detail, label+line)
			label = "       "
		}
	}
	return detail
}
