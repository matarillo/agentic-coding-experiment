package claudefill

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"
)

const usage = `使い方:
  musiclog claude-fill export [-limit 件数]      保存済みの記録から要確認の候補を依頼ファイルに書き出す
  musiclog claude-fill status                     依頼ファイルごとの判定・反映の状況を表示する
  musiclog claude-fill apply [-dry-run] <バッチ>  判定結果を記録に反映する

<バッチ> は 20261213-193512 のようなバッチ名か、その依頼・結果ファイルのパス。`

var statusLabels = map[string]string{
	StatusReady:    "反映可能",
	StatusManual:   "手動確認",
	StatusDone:     "反映済み",
	StatusConflict: "競合",
	StatusMissing:  "削除済み",
	StatusInvalid:  "形式エラー",
}

// Command runs the claude-fill subcommand of the musiclog CLI.
func Command(db *sql.DB, d Dir, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	fs := flag.NewFlagSet("claude-fill "+args[0], flag.ContinueOnError)
	fs.SetOutput(out)
	limit := fs.Int("limit", 0, "書き出す最大件数（0 は無制限）")
	dry := fs.Bool("dry-run", false, "反映せずに内容だけを表示する")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	switch args[0] {
	case "export":
		items, err := d.Candidates(db, *limit)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			fmt.Fprintln(out, "新しい候補はありません。")
			return nil
		}
		batch := NewBatch(time.Now())
		if err := d.Append(batch, items); err != nil {
			return err
		}
		fmt.Fprintf(out, "%d 件を書き出しました: %s\nClaude Code で /claude-fill %s を実行してください。\n", len(items), d.RequestPath(batch), batch)
		return nil
	case "status":
		batches, err := d.Batches()
		if err != nil {
			return err
		}
		if len(batches) == 0 {
			fmt.Fprintln(out, "依頼ファイルはありません。")
		}
		for _, batch := range batches {
			p, err := d.Preview(db, batch)
			if err != nil {
				fmt.Fprintf(out, "%s  %v\n", batch, err)
				continue
			}
			fmt.Fprintf(out, "%s  %s\n", batch, summary(p))
		}
		return nil
	case "apply":
		if fs.NArg() != 1 {
			return errors.New(usage)
		}
		batch, err := BatchOf(fs.Arg(0))
		if err != nil {
			return err
		}
		p, err := d.Preview(db, batch)
		if err != nil {
			return err
		}
		if !p.Result {
			return fmt.Errorf("結果ファイル %s がまだありません", d.ResultPath(batch))
		}
		for _, row := range p.Rows {
			fmt.Fprintf(out, "%-5s %-6d %s → %s", statusLabels[row.Status], row.ID, pair(row.Before), pair(row.After))
			if row.Note != "" {
				fmt.Fprintf(out, "  （%s）", row.Note)
			}
			if row.Status == StatusInvalid {
				fmt.Fprintf(out, "  [%d 行目]", row.Line)
			}
			fmt.Fprintln(out)
		}
		fmt.Fprintln(out, summary(p))
		if *dry {
			return nil
		}
		n, err := d.Apply(db, batch, nil)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%d 件を反映しました。画面を開いている場合は再読み込みしてください。\n", n)
		return nil
	}
	return errors.New(usage)
}

func pair(p Pair) string {
	return p.Title + " ／ " + p.Artist
}

func summary(p Preview) string {
	if !p.Result {
		return fmt.Sprintf("依頼 %d 件　判定待ち", p.Requested)
	}
	s := fmt.Sprintf("依頼 %d 件　変更不要 %d 件", p.Requested, p.Unchanged)
	for _, status := range []string{StatusReady, StatusManual, StatusDone, StatusConflict, StatusMissing, StatusInvalid} {
		if n := p.Counts[status]; n > 0 {
			s += fmt.Sprintf("　%s %d 件", statusLabels[status], n)
		}
	}
	return s
}
