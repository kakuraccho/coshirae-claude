package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/creack/pty"
	"golang.org/x/term"
)

// Compile は gcc でターゲットをコンパイルし、生成したバイナリのパスを返す。
// gcc のエラーはそのまま画面に流れる。
func Compile(target, dir string) (string, error) {
	bin := filepath.Join(dir, "a.out")
	cmd := exec.Command("gcc", "-o", bin, target)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("コンパイルに失敗しました")
	}
	return bin, nil
}

// RunCapture はバイナリを疑似端末(pty)上で実行し、セッション全体を記録して返す。
// 入力は pty がエコーするため、scanf に打ち込んだ値もそのまま記録に残る。
func RunCapture(bin string, c *console) (string, error) {
	cmd := exec.Command(bin)
	ptmx, err := pty.Start(cmd)
	if err != nil {
		return "", err
	}
	defer ptmx.Close()

	// 実端末側のエコーを止め、pty 側のエコーだけを記録に使う。
	// stdin が端末でない場合(パイプ実行)は raw 化できないので無視する。
	oldState, rawErr := term.MakeRaw(c.fd)

	// stdin -> pty への転送。子プロセス終了後は ReadDeadline で読みを中断させる。
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 1024)
		for {
			n, rerr := c.in.Read(buf)
			if n > 0 {
				if _, werr := ptmx.Write(buf[:n]); werr != nil {
					return
				}
			}
			if rerr != nil {
				return
			}
		}
	}()

	// pty -> 画面 + 記録。子プロセスが終了すると読み取りが終わる。
	var rec strings.Builder
	_, _ = io.Copy(io.MultiWriter(os.Stdout, &rec), ptmx)
	_ = cmd.Wait()

	_ = c.f.SetReadDeadline(time.Now())
	<-done
	_ = c.f.SetReadDeadline(time.Time{})

	if rawErr == nil {
		_ = term.Restore(c.fd, oldState)
	}
	return NormalizeSession(rec.String()), nil
}
