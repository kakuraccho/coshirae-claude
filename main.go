package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// console は対話入力の窓口。pty 実行中の転送と各プロンプトで同じ Reader を共有し、
// ReadDeadline を使えるよう nonblocking で開き直した stdin を持つ。
type console struct {
	fd int
	f  *os.File
	in *bufio.Reader
}

func newConsole() *console {
	fd := int(os.Stdin.Fd())
	_ = syscall.SetNonblock(fd, true)
	f := os.NewFile(uintptr(fd), "/dev/stdin")
	return &console{fd: fd, f: f, in: bufio.NewReader(f)}
}

func (c *console) restore() {
	_ = syscall.SetNonblock(c.fd, false)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 2 {
		return fmt.Errorf("使い方: coshirae <ファイル名.c>")
	}
	target := os.Args[1]
	if filepath.Ext(target) != ".c" {
		return fmt.Errorf("%s: .c ファイルを指定してください", target)
	}
	src, err := os.ReadFile(target)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s というファイルは存在しません", target)
		}
		return err
	}
	info, err := os.Stat(target)
	if err != nil {
		return err
	}

	c := newConsole()
	defer c.restore()

	cfg, err := LoadConfig(c.in)
	if err != nil {
		return err
	}
	report := ReportName(target)

	if strings.HasPrefix(strings.TrimSpace(string(src)), "/*") {
		fmt.Println("警告: このファイルには既に先頭コメントが付いているようです。")
		if !confirm(c.in, "続行しますか? (y/n): ") {
			return fmt.Errorf("中断しました")
		}
	}

	tmpDir, err := os.MkdirTemp("", "coshirae-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	bin, err := Compile(target, tmpDir)
	if err != nil {
		return err
	}

	var runs []string
	for {
		fmt.Println("---- 実行開始 ----")
		result, err := RunCapture(bin, c)
		if err != nil {
			return err
		}
		fmt.Println("---- 実行終了 ----")
		runs = append(runs, result)
		if !confirm(c.in, "もう一度実行しますか? (y/n): ") {
			break
		}
	}

	header := BuildHeader(cfg.StudentID, cfg.Name, report)
	footer := BuildFooter(runs)
	out := Insert(string(src), header, footer)

	fmt.Println("\n===== プレビュー =====")
	fmt.Print(out)
	fmt.Println("======================")
	if !confirm(c.in, fmt.Sprintf("%s に書き込みますか? (y/n): ", target)) {
		return fmt.Errorf("書き込みを中止しました")
	}
	if err := os.WriteFile(target, []byte(out), info.Mode()); err != nil {
		return err
	}
	fmt.Println("完了しました。")
	return nil
}

func confirm(in *bufio.Reader, prompt string) bool {
	fmt.Print(prompt)
	line, err := in.ReadString('\n')
	if err != nil && line == "" {
		return false
	}
	ans := strings.ToLower(strings.TrimSpace(line))
	return ans == "y" || ans == "yes"
}
