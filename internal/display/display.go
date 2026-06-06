// Package display provides terminal rendering utilities using lipgloss.
package display

import (
	"fmt"
	"regexp"
	"strings"
	"html"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
)

var (
	styleTitle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))   // cyan
	styleAccent  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("4"))   // blue
	styleSuccess = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("2"))   // green
	styleError   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("1"))   // red
	styleWarning = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("3"))   // yellow
	styleDim     = lipgloss.NewStyle().Faint(true)
	styleBold    = lipgloss.NewStyle().Bold(true)
	styleNumber  = lipgloss.NewStyle().Foreground(lipgloss.Color("5"))              // magenta

	stylePanel = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("6")).
		Padding(0, 1)

	styleHeader = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("0")).
		Background(lipgloss.Color("6")).
		Padding(0, 1)

	reHTML = regexp.MustCompile(`<[^>]+>`)
)

// StripHTML removes HTML tags and unescapes entities.
func StripHTML(s string) string {
	s = reHTML.ReplaceAllString(s, "")
	s = html.UnescapeString(strings.TrimSpace(s))
	// Zhihu injects this placeholder text inside <a> tags with missing/empty hrefs.
	s = strings.ReplaceAll(s, "缺少URL，展示不友好", "")
	return strings.TrimSpace(s)
}

// Truncate cuts s to maxLen runes, appending "…" if truncated.
func Truncate(s string, maxLen int) string {
	if utf8.RuneCountInString(s) <= maxLen {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxLen-1]) + "…"
}

// FormatCount converts large numbers to Chinese shorthand (万/亿).
func FormatCount(n int) string {
	switch {
	case n >= 100_000_000:
		return fmt.Sprintf("%.1f亿", float64(n)/100_000_000)
	case n >= 10_000:
		return fmt.Sprintf("%.1f万", float64(n)/10_000)
	default:
		return fmt.Sprintf("%d", n)
	}
}

// StatsLine builds a "▸ val  Label ▸ val  Label" inline string.
func StatsLine(pairs ...any) string {
	// pairs: label, value, label, value ...
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		label := fmt.Sprintf("%v", pairs[i])
		val := fmt.Sprintf("%v", pairs[i+1])
		parts = append(parts, styleNumber.Render(val)+" "+styleDim.Render(label))
	}
	return strings.Join(parts, styleDim.Render("  ▸  "))
}

// Title renders a styled section title.
func Title(s string) string { return styleTitle.Render(s) }

// Accent renders accented text.
func Accent(s string) string { return styleAccent.Render(s) }

// Bold renders bold text.
func Bold(s string) string { return styleBold.Render(s) }

// Dim renders dimmed text.
func Dim(s string) string { return styleDim.Render(s) }

// Panel wraps content in a rounded border panel.
func Panel(content string) string { return stylePanel.Render(content) }

// Header renders a header bar.
func Header(s string) string { return styleHeader.Render(s) }

// PrintSuccess prints a success message.
func PrintSuccess(msg string) { fmt.Println(styleSuccess.Render("✓ " + msg)) }

// PrintError prints an error message.
func PrintError(msg string) { fmt.Println(styleError.Render("✗ " + msg)) }

// PrintWarning prints a warning message.
func PrintWarning(msg string) { fmt.Println(styleWarning.Render("⚠ " + msg)) }

// PrintInfo prints an info message.
func PrintInfo(msg string) { fmt.Println(styleDim.Render("  " + msg)) }

// PrintHint prints a hint in dim style.
func PrintHint(msg string) { fmt.Println(styleDim.Render("→ " + msg)) }

// AuthorName returns name, or "匿名用户" if empty.
func AuthorName(name string) string {
	if name == "" {
		return "匿名用户"
	}
	return name
}

// Divider returns a horizontal rule string.
func Divider(width int) string {
	return styleDim.Render(strings.Repeat("─", width))
}

// NumberedList renders a numbered list with title.
func NumberedList(title string, items []string) {
	fmt.Println(Header("  " + title + "  "))
	for i, item := range items {
		num := styleNumber.Render(fmt.Sprintf("%2d", i+1))
		fmt.Printf("%s  %s\n", num, item)
	}
}

// Table is a simple terminal table builder.
type Table struct {
	title   string
	headers []string
	rows    [][]string
	widths  []int
}

// NewTable creates a new Table with the given title and column headers.
func NewTable(title string, headers ...string) *Table {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = utf8.RuneCountInString(h)
	}
	return &Table{title: title, headers: headers, widths: widths}
}

// AddRow appends a row to the table. Cells are auto-truncated to fit.
func (t *Table) AddRow(cells ...string) {
	row := make([]string, len(t.headers))
	for i := range t.headers {
		if i < len(cells) {
			row[i] = cells[i]
		}
		w := utf8.RuneCountInString(row[i])
		if w > t.widths[i] {
			t.widths[i] = w
		}
	}
	t.rows = append(t.rows, row)
}

// Render prints the table to stdout.
func (t *Table) Render() {
	if t.title != "" {
		fmt.Println(Header("  " + t.title + "  "))
	}

	// header row
	var hParts []string
	for i, h := range t.headers {
		cell := padRight(h, t.widths[i])
		hParts = append(hParts, styleBold.Render(cell))
	}
	fmt.Println(strings.Join(hParts, styleDim.Render("  │  ")))
	fmt.Println(Divider(totalWidth(t.widths)))

	// data rows
	for _, row := range t.rows {
		var parts []string
		for i := range t.headers {
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			parts = append(parts, padRight(cell, t.widths[i]))
		}
		fmt.Println(strings.Join(parts, styleDim.Render("  │  ")))
	}
}

func padRight(s string, width int) string {
	n := utf8.RuneCountInString(s)
	if n >= width {
		return s
	}
	return s + strings.Repeat(" ", width-n)
}

func totalWidth(widths []int) int {
	total := 0
	for _, w := range widths {
		total += w + 5
	}
	return total
}
