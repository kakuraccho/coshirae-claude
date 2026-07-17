package main

import "testing"

func TestReportName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"r3-1.c", "r3-1"},
		{"print/c3/r10-2.c", "r10-2"},
		{"main.c", "main"},
	}
	for _, c := range cases {
		if got := ReportName(c.in); got != c.want {
			t.Errorf("ReportName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestBuildHeader(t *testing.T) {
	got := BuildHeader("19", "小林結志", "r3-1")
	want := "/*\n * 19 小林結志\n * r3-1\n */\n"
	if got != want {
		t.Errorf("BuildHeader = %q, want %q", got, want)
	}
}

func TestBuildFooterSingleRun(t *testing.T) {
	got := BuildFooter([]string{"a = 73\n良"})
	want := "/*\n * a = 73\n * 良\n */\n"
	if got != want {
		t.Errorf("BuildFooter = %q, want %q", got, want)
	}
}

func TestBuildFooterMultipleRuns(t *testing.T) {
	got := BuildFooter([]string{"a = 73\n良", "a = 91\n優"})
	want := "/*\n * a = 73\n * 良\n *\n * a = 91\n * 優\n */\n"
	if got != want {
		t.Errorf("BuildFooter = %q, want %q", got, want)
	}
}

func TestBuildFooterBlankLineInRun(t *testing.T) {
	got := BuildFooter([]string{"x\n\ny"})
	want := "/*\n * x\n *\n * y\n */\n"
	if got != want {
		t.Errorf("BuildFooter = %q, want %q", got, want)
	}
}

func TestIsAlreadyCommented(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"/*\n * old\n */\nint main(void){}\n", true},
		{"\n\n/* x */\n", true},
		{"#include <stdio.h>\n", false},
		{"// 行コメントは対象外\n", false},
		{"", false},
	}
	for _, c := range cases {
		if got := IsAlreadyCommented(c.in); got != c.want {
			t.Errorf("IsAlreadyCommented(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestNormalizeSession(t *testing.T) {
	got := NormalizeSession("a = 73\r\n良\r\n")
	want := "a = 73\n良"
	if got != want {
		t.Errorf("NormalizeSession = %q, want %q", got, want)
	}
}

func TestInsert(t *testing.T) {
	src := "#include <stdio.h>\n\nint main(void) { return 0; }\n"
	header := BuildHeader("19", "小林結志", "r3-1")
	footer := BuildFooter([]string{"a = 73\n良", "a = 91\n優"})
	got := Insert(src, header, footer)
	want := `/*
 * 19 小林結志
 * r3-1
 */

#include <stdio.h>

int main(void) { return 0; }

/*
 * a = 73
 * 良
 *
 * a = 91
 * 優
 */
`
	if got != want {
		t.Errorf("Insert = %q, want %q", got, want)
	}
}
