# 曲名とアーティスト名の補完の仕組み

musiclog は YouTube の動画タイトルとチャンネル名から、決まった文字列処理で曲名とアーティスト名を推定する。音声の解析や、Facebook の投稿文・メモ・タグを使った推定は行わない。

**入力済みの値を残したいときは「補完待ち」の「まとめて取得」を使う。** 詳細画面の「もう一度取得」は、手入力した欄も含めて両方の候補を入れ替える。

## いつ補完し、何を保存するか

| 操作 | 曲名・アーティスト名の扱い | 保存のタイミング |
| --- | --- | --- |
| ホームで URL を記録 | 詳細画面が開くと自動で取得する | 先に URL を保存し、取得に成功すると推定結果も自動保存する |
| Facebook から取り込む | 両方とも空欄で保存する。YouTube のチャンネルと再生リストは最初から補完対象外になる | 取り込み時は YouTube に問い合わせない。後から「まとめて取得」を実行する |
| 補完待ちで「まとめて取得」 | 空欄だけを埋める。片方が入力済みならその値を残す。推定に自信がない記録は [Claude Code の確認候補](#claude-code-で補完)にも加える | 取得できた記録から1件ずつ自動保存する |
| 補完待ちで「取得できるか確認」 | 曲名・アーティスト名・取得元の動画タイトルは変更しない | アクセス拒否、動画が見つからない、再生不可のいずれかに該当する場合に対象外の理由を保存する |
| 詳細で「URL から取得」「もう一度取得」 | 取得に成功すると編集中の両方の欄を置き換える | 結果を確認し、「変更を保存」か「保存して戻る」で確定する。未保存のまま共有に進む場合も先に保存される |
| 補完待ちの表で手入力 | 編集した内容を反映する | 入力欄から離れると保存する。日本語入力の変換中を除き、Enter でも欄を離れられる |

保存済みの記録を開くだけでは再取得しない。詳細で URL を書き換えると、取得元の動画タイトルは消えるが、曲名とアーティスト名は残る。新しい URL に合わせて推定し直すには「URL から取得」を押す。

## Spotify Web API の設定

1. Spotify Premium のアカウントで [Developer Dashboard](https://developer.spotify.com/dashboard) を開き、Web API を利用するアプリを作成する。Redirect URI の入力には [公式手順](https://developer.spotify.com/documentation/web-api/tutorials/getting-started) の `http://127.0.0.1:3000/callback` を使える。musiclog は Client Credentials Flow を使うため、コールバックは発生しない。
2. アプリの設定で Client ID と Client Secret を確認する。起動中の Go サーバーを停止し、リポジトリのルートから PowerShell で以下を実行する。秘密情報はファイルやチャットに貼り付けず、入力を求められたときに端末で入力する。

```powershell
$env:SPOTIFY_CLIENT_ID = Read-Host 'Client ID'
$env:SPOTIFY_CLIENT_SECRET = [System.Net.NetworkCredential]::new('', (Read-Host 'Client Secret' -AsSecureString)).Password
Set-Location backend
go run ./cmd/musiclog
```

3. 「補完待ち」で Spotify の対象件数を確認する。「取得できるか確認」で取得可能か試し、「まとめて取得」で空欄を埋める。どちらも YouTube の対象行も処理する。別の PowerShell で起動するときは環境変数を再設定する。

`open.spotify.com/track/楽曲ID` と `open.spotify.com/intl-ja/track/楽曲ID` など、地域指定の有無に対応する。共有時のクエリは無視する。Go サーバーが [Get Track](https://developer.spotify.com/documentation/web-api/reference/get-track) を日本市場（`market=JP`）で呼び出す。曲名と取得元タイトルには楽曲名を、アーティスト欄には全アーティスト名をカンマ区切りで入れる。Claude Code の確認候補には加えない。

設定不足、取得失敗、利用制限のときは行にエラーを表示し、補完待ちに残す。利用制限時は Spotify の指定時間（指定がなければ30秒）を過ぎてから再度実行する。アルバム、プレイリスト、アーティストの URL は手入力で補完する。

## YouTube への問い合わせ

ブラウザは YouTube 系の URL をローカルの `POST /api/metadata` に渡す。サーバーは次の形式から、半角英数字・ハイフン・アンダースコアで構成される11文字の動画 ID を取り出す。

| URL の形式 | 動画 ID の取得元 |
| --- | --- |
| `youtube.com/watch?v=abcdefghijk` | クエリの `v` |
| `youtu.be/abcdefghijk` | パスの先頭部分 |
| `youtube.com/shorts/abcdefghijk`、`/embed/…`、`/live/…` | 種別の直後のパス |
| `youtube.com/attribution_link?u=%2Fwatch%3Fv%3Dabcdefghijk` | `u` に含まれる相対 URL `/watch?v=…` の `v` |

`youtube.com` の各形式は `music.youtube.com`、`m.youtube.com`、`youtube-nocookie.com` でも認識する。ホスト名の先頭の `www.` は取り除く。

サーバーは動画 ID から `https://www.youtube.com/watch?v=動画ID` を組み立てて YouTube の oEmbed に問い合わせる。元の URL の再生開始位置や追跡用パラメーター、メモ、タグ、Facebook の投稿文は送らない。保存してある URL はそのまま残る。

oEmbed が HTTP 401 を返した場合、または HTTP 200 の JSON にタイトルがないか空白だけの場合は、同じ動画 ID の再生ページも取得する。問い合わせの制限時間は2回の通信を合わせて8秒。

再生ページ内の `ytInitialPlayerResponse.playabilityStatus.status` が `OK` で、`videoDetails.videoId` が対象と一致し、タイトルが空でなければ、`videoDetails.title` と `videoDetails.author` を使う。埋め込み再生が禁止されていても、この条件を満たせば通常と同じルールで補完できる。

## 動画タイトルの読み取り方

元の動画タイトルを「取得元の動画タイトル」として保持し、次の順で曲名とアーティスト名を推定する。

### 1. 曲名を囲む括弧がある場合

`「」`、`『』`、`〈〉`、`《》`、引用符などの対応する組を探す。括弧の中を曲名とし、閉じ括弧より後ろの映像説明などは使わない。曲名の中の丸括弧や区切り記号は残す。

開き括弧より前をアーティスト名とし、末尾の空白・ハイフン・ダッシュ・スラッシュを除く。名前の途中のハイフンは残す。名前が空ならチャンネル名を使う。

### 2. 曲名を囲む括弧がない場合

末尾の丸括弧や角括弧内に `official`、`music video`、`mv`、`lyrics`、`audio`、`公式` のいずれかを含む場合、英字の大小を問わず、その注記を1つ取り除く。

- ハイフンやダッシュ（`-`、`－`、`–`、`—`、`―` など）は「アーティスト名 - 曲名」と読む。
- スラッシュ（`/`、`／`）は「曲名 / アーティスト名」と読む。
- 空白なしでも分割する。区切り候補が複数あるときは、名前に含まれる記号を避けるため、空白に接する記号を優先する。
- 区切りが3か所あり、前後の2組の片方だけにひらがな・カタカナ・漢字があれば、その組を使う。例えば英語が先に書かれていても日本語側を選ぶ。

分割できない場合は、注記を除いたタイトル全体を曲名にする。チャンネル名をアーティスト名に使うときは、末尾の ` - Topic` を取り除く。

| 動画タイトル | 推定した曲名 | 推定したアーティスト名 |
| --- | --- | --- |
| ん・フェニ「ラウドおじいちゃん」Music Video | ラウドおじいちゃん | ん・フェニ |
| レキシ -「GOEMON feat. ビッグ門左衛門 (三浦大知)」 Music Video (YouTube ver.) | GOEMON feat. ビッグ門左衛門 (三浦大知) | レキシ |
| 紫 今 - ウワサのあの子 / Mulasaki Ima - That Classmate (MUSIC VIDEO) | ウワサのあの子 | 紫 今 |
| 青のすみか / キタニタツヤ - Where Our Blue Is / Tatsuya Kitani | 青のすみか | キタニタツヤ |

投稿者が逆の順で書いた場合や、曲名そのものに区切り記号がある場合は誤判定することがある。詳細画面で元の動画タイトルと見比べて修正できる。保存済みの内容を新しい規則で推定し直すには「もう一度取得」を使う。

## 補完待ちと補完対象外

「補完待ち」には、曲名かアーティスト名の少なくとも一方が空で、一括処理の対象外に設定されていない記録が並ぶ。空白だけの欄も空とみなす。未対応の URL は手入力で補完できる。

YouTube の `/@ハンドル`、`/channel/ID`、`/user/名前`、`/c/名前` と、これらに続く `/featured`、`/videos`、`/shorts` などのチャンネル内タブは、URL から判定して「補完対象外」の「チャンネル」に表示する。既存の記録にもすぐ適用され、YouTube への問い合わせは発生しない。`/shorts/動画ID` は個別動画として扱う。

YouTube の `/playlist?list=再生リストID` と、動画 ID がない `/watch?list=再生リストID` は同様に「再生リスト」に分類する。`/watch?v=動画ID&list=再生リストID` や `youtu.be/動画ID?list=再生リストID` は個別動画として補完する。

チャンネルや再生リストは「詳細を編集」で個別動画の URL に変更すると補完できる。元の URL のまま曲名とアーティスト名を手入力して保存すると、補完対象外の一覧からも外れる。

「まとめて取得」と「取得できるか確認」は、ボタンを押した時点の補完待ちのうち、YouTube の動画と Spotify の楽曲を一覧順に1件ずつ処理する。「さらに表示」でまだ表示していない行も含む。「停止」を押すと現在の1件を終えて停止する。画面を離れても後続の処理は止まり、保存済みの結果は残る。

| YouTube の応答 | 一括処理での扱い |
| --- | --- |
| 動画情報を取得できた | 「まとめて取得」は空欄を補完して保存する。「取得できるか確認」は「取得可能」と表示するだけで、次回も補完できる |
| HTTP 403 | 「アクセス拒否（403）」として補完対象外にする（`video_forbidden`） |
| HTTP 404 または 410 | 「動画が見つかりません」として補完対象外にする（`video_missing`） |
| oEmbed が HTTP 401 またはタイトル欠落で、再生ページの判定が `UNPLAYABLE` | 「再生不可」として補完対象外にする（`video_unplayable`） |
| ログイン要求、再生ページの解析失敗、動画 ID の不一致、HTTP 429、通信障害、タイムアウトなど | 補完待ちに残す。エラーは行ごとに表示し、次の記録に進む |

下段の「補完対象外」は理由別に絞り込める。対象外の記録は次回から両方の操作と補完待ち件数の集計から外れる。記録・メモ・タグは残り、ホームからも開ける。403 は YouTube が動画情報へのアクセスを拒否したことを示し、動画が削除されたかどうかは判別できない。新規記録時や詳細画面での個別取得に失敗しただけでは移動しない。

問い合わせ結果による除外は、下段の「補完待ちに戻す」で解除できる。詳細で URL を変更して保存したときや、個別に再取得して結果を保存したときも解除される。解除時点で曲名とアーティスト名がそろっていれば補完は不要なので、補完待ちには表示しない。

## Claude Code で補完

上の文字列処理で推定に自信を持てない記録は、Claude Code に判定させてから反映できる。Claude Code は Pro などのサブスクリプションで動かし、musiclog から AI の API は呼ばない。

### 確認候補にする条件

「まとめて取得」で空欄を埋めた記録のうち、次のいずれかに当てはまるものを候補にする。推定結果はいったんそのまま保存する。

| 理由コード | 判定の手がかり |
| --- | --- |
| `not_song` | 動画タイトルに予告・PV・講座・解説・インタビュー・reaction などがある |
| `cover` | カバー、〜てみた、plays、mashup など、演奏者と原曲の名義が分かれる可能性がある |
| `multi` | メドレー、アルバム、ツアー、公演、Tiny Desk など複数曲の可能性がある |
| `split` | 括弧の対応が崩れた、区切りが2か所または4か所以上、`|`・`#`・`by` がある、区切りがなく全角や連続の空白がある |
| `reversed` | 曲名側にチャンネル名が含まれ、アーティスト側には含まれない |
| `label` | アーティストに `【】`・`MV`・作品名（TVアニメ、映画など）がある、40文字を超える、タイトルに OP・ED・CM・主題歌がある |
| `noise` | 曲名に Official、MV、Lyrics、公式などの注記が残っている |
| `channel` | 動画タイトルにアーティスト名がなく、チャンネル名を使った。末尾が ` - Topic` のチャンネルは YouTube がリリース情報から作るので除く |

手元で確認した 808 件では、確信度が低いと判断した 370 件の約8割が候補になり、問題がないと判断した 271 件のうち候補になったのは3件だった。この確認時はチャンネル名が分からない記録が多かったため、`reversed` と `channel` は実際の「まとめて取得」でより多く働く。

### 運用の流れ

1. **依頼ファイル**: 「まとめて取得」が候補を `data/claude-fill/<開始日時>-request.csv` に1件ずつ追記する。保存済みの記録から候補を探すには `backend/` で `go run ./cmd/musiclog claude-fill export` を実行する。チャンネル名は保存していないため、`reversed` と `channel` では判定しない。動画タイトルにアーティスト名がない記録の多くは、名義が確かな ` - Topic` チャンネルのものだからである。以前の依頼ファイルに同じ URL で載った記録は、反映・手動確認・手入力の後も書き出さない。`-limit 100` で件数を絞れる。
2. **判定**: リポジトリで Claude Code を起動し、`/claude-fill data/claude-fill/<開始日時>-request.csv` を実行する。手順と判定方針は [.claude/skills/claude-fill/SKILL.md](../.claude/skills/claude-fill/SKILL.md) にある。Claude Code は直すべき行だけを `<開始日時>-result.csv` に書き、`apply -dry-run` で形式を確かめる。結果にない行は変更不要として扱う。
3. **反映**: 補完待ちの画面下部「Claude Code で確認」で「内容を確認」を押し、反映する行を選ぶ。CLI では `go run ./cmd/musiclog claude-fill apply <開始日時>` で反映可能な行をすべて反映する。先に `-dry-run` で内容だけを表示できる。`claude-fill status` はファイルごとの状況を一覧する。

依頼ファイルの列は `id,url,source_title,channel,title,artist,locked,reasons`、結果ファイルの列は `id,action,title,artist,note`。`action` は `update` か `skip`。どちらも UTF-8 の CSV で、依頼ファイルは表計算ソフトで開けるよう BOM を付ける。メモ、タグ、記録日は書き出さない。

### 反映の安全策

- 依頼時と比べて URL・曲名・アーティストのどれかが変わった記録は「競合」として反映しない。手で直した内容を上書きしないため。
- 「まとめて取得」の前に入力済みだった欄は `locked` に記録し、Claude Code の提案があっても元の値を残す。
- `skip` の行は「手動確認」として表示し、詳細画面で直せる。直すと「反映済み」になる。
- 同じ結果を2回反映しても、2回目は「反映済み」になるだけで変更しない。
- CLI で反映したときは、開いている画面を再読み込みする。古い内容のまま保存すると、競合のメッセージが表示される。

## 関連する実装

- [URL のサービス判定と API 呼び出し](../frontend/src/model.ts) の `service`、`lookup`
- [動画 ID の抽出と動画情報の取得](../backend/internal/metadata/youtube.go) の `VideoID`、`Lookup`
- [タイトルの分割](../backend/internal/metadata/title.go) の `parse`、`quotedSong`、`splitSong`
- [詳細画面と補完待ちの処理](../frontend/src/features/records/Edit.tsx) の `Detail`、`Fill`
- [確認候補の判定](../backend/internal/metadata/review.go) の `Review`
- [依頼・結果ファイルと反映](../backend/internal/claudefill/) の `Append`、`Preview`、`Apply`、`Candidates`、CLI の `Command`
- [判定結果の確認画面](../frontend/src/features/metadata/ClaudeFill.tsx) の `ClaudeFill`
