# coshirae

C言語課題の提出用コメントを自動で挿入するツール。

ソースの先頭に「出席番号・名前・レポート名」、末尾に「実行結果」をコメントとして付ける。
実行は疑似端末(pty)上で行うため、`scanf` に打ち込んだ値もそのまま実行結果コメントに残る。

## 使い方

```sh
coshirae r3-1.c
```

1. 初回だけ出席番号と名前を聞かれる(`~/.config/coshirae/config.json` に保存)
2. gcc でコンパイル(エラー時はそのまま表示して終了)
3. プログラムが実行されるので普通に操作する(入力込みで記録される)
4. 「もう一度実行しますか?」で複数パターンの実行結果をまとめられる
5. プレビューを確認して y で書き込み

レポート名はファイル名から拡張子を外したもの(`r3-1.c` → `r3-1`)。

### 出力例

```c
/*
 * 19 小林結志
 * r3-1
 */

#include <stdio.h>
...

/*
 * a = 73
 * 良
 *
 * a = 91
 * 優
 */
```

## インストール

Linux 専用(pty を使うため)。WSL 内で:

```sh
go build -o coshirae .
mkdir -p ~/.local/bin && mv coshirae ~/.local/bin/
```

または `go install github.com/kakuraccho/coshirae@latest`

## 開発

```sh
go test ./...
```
