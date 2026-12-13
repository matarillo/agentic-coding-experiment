# 音楽記録アプリ 画面デザイン — プロジェクト全体

エクスポート時点のブラウザタブにあったこのプロジェクトのページ、ファイル、アップロード一覧です。
省略された項目は以下のとおりです。

## 内容

### MVP

- `Main.dc.html` — ホーム画面（URL 入力＋記録一覧）
- `Detail-new.dc.html` — 詳細画面 — 即時キャプチャ直後
- `Detail-edit.dc.html` — 詳細画面 — 入力中（変更あり）
- `Dialog-back.dc.html` — 確認ダイアログ — 戻る（変更あり）
- `Dialog-delete.dc.html` — 確認ダイアログ — 削除

### 全機能

- `Full-Home.dc.html` — ホーム — 検索と絞り込み
- `Full-Search-suggest.dc.html` — 検索 — 入力中の候補
- `Full-Search-results.dc.html` — 検索結果 — タグ＋キーワード＋期間
- `Full-No-results.dc.html` — 検索結果 — 0 件のとき
- `Full-Period.dc.html` — 期間で振り返る
- `Full-Artist.dc.html` — アーティストで探す
- `Full-Detail-auto.dc.html` — 詳細 — 自動取得・タグ候補・共有
- `Full-Share-dialog.dc.html` — Facebook に投稿
- `Full-Fill.dc.html` — 補完待ち — まとめて自動取得
- `Full-Import.dc.html` — Facebook から取り込む

### その他のファイル

- `canvas.json` — キャンバスデータ（ページ構成、各アートボードの位置、メモ、図形）
- `_runtime/` — ブラウザ上でページを実行するためのファイル群（デザインの一部ではない）

## 表示方法

ページを表示するには、このフォルダでローカル Web サーバーを起動し（例: `python3 -I -m http.server`）、そこからアートボードの `.dc.html` ファイルを開いてください。ファイルを直接開くと、ブラウザがスクリプトをブロックして正常に動作しない場合があります。

## このエクスポートから除外された項目

ドット（`.`）で始まる隠しファイルや、エディタが独自用途で保持するファイルはエクスポートに含まれません。
