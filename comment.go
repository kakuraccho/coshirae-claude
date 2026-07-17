package main

import (
	"path/filepath"
	"strings"
)

// ReportName はターゲットファイル名からレポート名を返す。
// ファイル名から拡張子を外したもの (例: "r3-1.c" -> "r3-1")。
func ReportName(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// BuildHeader は先頭に挿入するコメントブロックを組み立てる。
func BuildHeader(studentID, name, report string) string {
	return "/*\n * " + studentID + " " + name + "\n * " + report + "\n */\n"
}

// BuildFooter は実行結果(複数回分)から末尾のコメントブロックを組み立てる。
// 各回の結果は空のコメント行 " *" で区切る。
func BuildFooter(runs []string) string {
	var b strings.Builder
	b.WriteString("/*\n")
	for i, run := range runs {
		if i > 0 {
			b.WriteString(" *\n")
		}
		for _, line := range strings.Split(run, "\n") {
			line = strings.TrimRight(line, " \t")
			if line == "" {
				b.WriteString(" *\n")
			} else {
				b.WriteString(" * " + line + "\n")
			}
		}
	}
	b.WriteString(" */\n")
	return b.String()
}

// Insert はソースにヘッダーとフッターを挿入したものを返す。
// コードとの間はそれぞれ空行1つになるよう整える。
func Insert(src, header, footer string) string {
	body := strings.TrimLeft(src, "\n")
	body = strings.TrimRight(body, " \t\n")
	return header + "\n" + body + "\n\n" + footer
}

// IsAlreadyCommented はソース先頭に既にコメントブロックが付いているかを返す。
func IsAlreadyCommented(src string) bool {
	return strings.HasPrefix(strings.TrimSpace(src), "/*")
}

// NormalizeSession は pty の記録を平文にする。
// CRLF・CR を LF に直し、末尾の空白と改行を取り除く。
func NormalizeSession(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.TrimRight(s, " \t\n")
}
