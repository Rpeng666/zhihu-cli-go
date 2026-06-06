package display

import (
	"strings"
	"testing"
)

func TestStripHTML(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"<b>hello</b>", "hello"},
		{"<p>foo <em>bar</em></p>", "foo bar"},
		{"plain text", "plain text"},
		{"<a href=\"x\">link</a>", "link"},
		{"&lt;escaped&gt;", "<escaped>"},
		{"  spaces  ", "spaces"},
	}
	for _, tc := range tests {
		got := StripHTML(tc.in)
		if got != tc.want {
			t.Errorf("StripHTML(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		in     string
		maxLen int
		want   string
	}{
		{"hello", 10, "hello"},
		{"hello world", 5, "hell…"},
		{"你好世界", 3, "你好…"},
		{"", 5, ""},
	}
	for _, tc := range tests {
		got := Truncate(tc.in, tc.maxLen)
		if got != tc.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", tc.in, tc.maxLen, got, tc.want)
		}
	}
}

func TestFormatCount(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{0, "0"},
		{999, "999"},
		{10000, "1.0万"},
		{12345, "1.2万"},
		{100000000, "1.0亿"},
		{250000000, "2.5亿"},
	}
	for _, tc := range tests {
		got := FormatCount(tc.n)
		if got != tc.want {
			t.Errorf("FormatCount(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}

func TestStatsLine(t *testing.T) {
	got := StatsLine("回答", "100", "粉丝", "200")
	if !strings.Contains(got, "100") || !strings.Contains(got, "200") {
		t.Errorf("StatsLine missing values: %q", got)
	}
}

func TestDivider(t *testing.T) {
	d := Divider(10)
	// strip ANSI codes and check for ─ characters
	stripped := stripANSI(d)
	if !strings.Contains(stripped, "─") {
		t.Errorf("Divider should contain ─, got %q", stripped)
	}
}

// stripANSI removes ANSI escape sequences for testing.
func stripANSI(s string) string {
	var result strings.Builder
	skip := false
	for _, r := range s {
		if r == '\x1b' {
			skip = true
		}
		if !skip {
			result.WriteRune(r)
		}
		if skip && r == 'm' {
			skip = false
		}
	}
	return result.String()
}
