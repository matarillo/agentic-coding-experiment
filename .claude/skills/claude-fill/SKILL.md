---
name: claude-fill
description: musiclog の「Claude Code で補完」。data/claude-fill/ の依頼 CSV にある YouTube の動画タイトルから曲名とアーティスト名を判定し、直すべき行だけを結果 CSV に書き出す。
argument-hint: "[依頼ファイルのパスまたはバッチ名]"
disable-model-invocation: true
allowed-tools: Read Bash(go -C backend run ./cmd/musiclog claude-fill apply -dry-run *)
---

# Claude Code で補完

musiclog が推定に自信を持てなかった記録について、曲名とアーティスト名を判定する。パスはリポジトリのルートを基準にする。

## 対象

引数: $ARGUMENTS

- 引数は `data/claude-fill/20261213-193512-request.csv` のような依頼ファイルのパスか、`20261213-193512` のようなバッチ名。
- 引数がなければ、`data/claude-fill/` で結果ファイル（`<バッチ名>-result.csv`）がまだない依頼ファイルのうち最新のものを使う。
- 結果ファイルがすでにある場合は、上書きしてよいかユーザーに確認してから進める。

## 節約のための制約

- 読むのは依頼ファイルだけ。リポジトリの他のファイル、URL の先、Web 検索は使わない。
- 依頼ファイルは1回で読む。行ごとの考察は書かず、結果ファイルと最後の要約だけを出力する。
- 判定は自分の知識と、動画タイトル・チャンネル名から言えることに限る。確信が持てなければ推測で埋めず `skip` にする。

## 依頼ファイルの列

`id,url,source_title,channel,title,artist,locked,reasons`

- `source_title` は YouTube の動画タイトル、`channel` はチャンネル名（空なら不明）。
- `title`・`artist` は musiclog が保存済みの推定結果。
- `locked` に `title` や `artist` があれば、その欄はユーザーが入力した値なので変えない。結果にはその値をそのまま書く。
- `reasons` は疑わしい理由。`not_song`（曲以外の動画らしい）、`cover`（カバー・演奏動画）、`multi`（複数曲・公演）、`split`（区切りが曖昧）、`reversed`（曲名側がチャンネル名と一致）、`label`（名義に説明や作品名）、`noise`（曲名に動画の注記）、`channel`（名義がチャンネル名だけ）。

## 判定の方針

運用に合わせてこの節を書き換えてよい。

- **曲名**: 曲の正式な題名だけにする。`Official Video`、`MV`、`Lyric Video`、`【公式】`、映像の説明、公開日などの注記は除く。`Remix`、`Re-recording`、`Acoustic ver.` など別の録音を示す表記と、`feat.` 以降は曲名に残す。
- **アーティスト**: 動画で歌唱・演奏している人やグループ。カバーや演奏動画では演奏者とし、原曲のアーティストは `note` に書く。レーベル名、番組名、作品名、動画の種類は名義にしない。
- **表記**: 動画タイトルにある表記を使う。日本語とローマ字などの併記は、日本のアーティストと曲なら日本語の表記を1つ選ぶ。
- **曲以外・複数曲**: 解説、告知、予告編、ニュース、メドレー、公演全体などで1曲に決まらなければ `skip` にし、`note` に動画の種類を書く。
- **今の値で正しい行は書かない。** 結果ファイルにない行は「変更不要」として扱われる。

## 結果ファイル

依頼ファイルと同じフォルダに `<バッチ名>-result.csv` を UTF-8 で書く。

```csv
id,action,title,artist,note
12,update,ときめきpart1,スピッツ,曲名と名義を入れ替え
15,skip,,,アニメの予告編
```

- `action` は `update`（`title` と `artist` の両方を書く）か `skip`（曲名とアーティストは空でよい）。
- カンマ、引用符、改行を含む値は `"` で囲み、値の中の `"` は `""` と重ねる。
- `note` は短く書く（判断の根拠や原曲の情報）。不要なら空欄。

## 書いた後の確認

次のコマンドで形式を検証する。記録はまだ変更されない。

```sh
go -C backend run ./cmd/musiclog claude-fill apply -dry-run <バッチ名>
```

`形式エラー` の行があれば結果ファイルを直して再実行する。最後に、反映可能・手動確認・変更不要の件数と結果ファイルのパスを報告し、反映は補完待ち画面の「Claude Code で確認」か `go -C backend run ./cmd/musiclog claude-fill apply <バッチ名>` で行うと伝える。自分では反映しない。
