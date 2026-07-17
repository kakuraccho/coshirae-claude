package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Config はヘッダーに使う個人情報。~/.config/coshirae/config.json に保存される。
type Config struct {
	StudentID string `json:"student_id"`
	Name      string `json:"name"`
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "coshirae", "config.json"), nil
}

// LoadConfig は保存済みの設定を読み込む。初回は対話で聞いて保存する。
func LoadConfig(in *bufio.Reader) (Config, error) {
	path, err := configPath()
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		var cfg Config
		if err := json.Unmarshal(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("%s を読み込めません: %w", path, err)
		}
		if cfg.StudentID == "" || cfg.Name == "" {
			return Config{}, fmt.Errorf("%s に student_id と name を設定してください", path)
		}
		return cfg, nil
	case errors.Is(err, fs.ErrNotExist):
		return initConfig(in, path)
	default:
		return Config{}, err
	}
}

func initConfig(in *bufio.Reader, path string) (Config, error) {
	fmt.Println("初回設定: ヘッダーに使う情報を入力してください。")
	var cfg Config
	var err error
	cfg.StudentID, err = ask(in, "出席番号: ")
	if err != nil {
		return Config{}, err
	}
	cfg.Name, err = ask(in, "名前: ")
	if err != nil {
		return Config{}, err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return Config{}, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return Config{}, err
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return Config{}, err
	}
	fmt.Printf("%s に保存しました。\n\n", path)
	return cfg, nil
}

func ask(in *bufio.Reader, prompt string) (string, error) {
	for {
		fmt.Print(prompt)
		line, err := in.ReadString('\n')
		if s := strings.TrimSpace(line); s != "" {
			return s, nil
		}
		if err != nil {
			return "", fmt.Errorf("入力を読み取れませんでした: %w", err)
		}
	}
}
