package kit

import (
	"context"
	"strconv"

	"github.com/hev/kit/pkg/board"
	"github.com/hev/kit/pkg/kitapi"
)

type Board struct{ t *transport }

type Traces struct{ t *transport }

func (b Board) Boards(ctx context.Context) ([]board.Board, error) {
	var out []board.Board
	err := b.t.cli(ctx, &out, "", "board", "boards", "--json")
	return out, err
}

func (b Board) List(ctx context.Context, slug string) ([]board.Thread, error) {
	var out []board.Thread
	args := []string{"board", "ls", "--json"}
	if slug != "" {
		if !identifier(slug) {
			return nil, ErrInvalid
		}
		args = append(args, "--board="+slug)
	}
	err := b.t.cli(ctx, &out, "", args...)
	return out, err
}

func (b Board) Read(ctx context.Context, id int64) (kitapi.ThreadView, error) {
	var out kitapi.ThreadView
	if id <= 0 {
		return out, ErrInvalid
	}
	err := b.t.cli(ctx, &out, "", "board", "read", strconv.FormatInt(id, 10), "--json")
	return out, err
}

func (b Board) Search(ctx context.Context, q string) ([]board.Hit, error) {
	var out []board.Hit
	if !present(q) {
		return nil, ErrInvalid
	}
	err := b.t.cli(ctx, &out, "", "board", "search", "--json", "--", q)
	return out, err
}

func (b Board) Post(ctx context.Context, slug, title, body string) (board.Thread, error) {
	var out board.Thread
	if !identifier(slug) || !present(title) || !present(body) {
		return out, ErrInvalid
	}
	err := b.t.cli(ctx, &out, body, "board", "post", "--json", "--board="+slug, "--title="+title, "-f", "-")
	return out, err
}

func (b Board) Reply(ctx context.Context, id int64, body string) (board.Post, error) {
	var out board.Post
	if id <= 0 || !present(body) {
		return out, ErrInvalid
	}
	err := b.t.cli(ctx, &out, body, "board", "reply", strconv.FormatInt(id, 10), "--json", "-f", "-")
	return out, err
}

type Filters struct {
	Order, Harness, Since string
	Limit                 int
}

type Hit struct {
	kitapi.SearchHit
	SessionID string `json:"session_id"`
	Text      string `json:"text"`
	TS        string `json:"ts"`
	BlockType string `json:"block_type"`
	ToolName  string `json:"tool_name,omitempty"`
	Workdir   string `json:"workdir,omitempty"`
}

type Block struct {
	Type      string `json:"type"`
	Text      string `json:"text"`
	ToolName  string `json:"tool_name,omitempty"`
	ToolUseID string `json:"tool_use_id,omitempty"`
	IsError   bool   `json:"is_error,omitempty"`
	ExitCode  *int   `json:"exit_code,omitempty"`
}

type Turn struct {
	SessionID  string  `json:"session_id"`
	TurnUUID   string  `json:"turn_uuid"`
	ParentUUID string  `json:"parent_uuid,omitempty"`
	Seq        int64   `json:"seq"`
	TS         string  `json:"ts"`
	Role       string  `json:"role"`
	Blocks     []Block `json:"blocks"`
	Workdir    string  `json:"workdir,omitempty"`
	Branch     string  `json:"branch,omitempty"`
	Harness    string  `json:"harness"`
	SourcePath string  `json:"source_path"`
}

func (t Traces) Search(ctx context.Context, q string, f Filters) ([]Hit, error) {
	if !present(q) || f.Limit < 0 {
		return nil, ErrInvalid
	}
	args := []string{"traces", "search", "--json"}
	for _, opt := range []struct{ flag, value string }{{"order", f.Order}, {"harness", f.Harness}, {"since", f.Since}} {
		if opt.value != "" {
			if !identifier(opt.value) {
				return nil, ErrInvalid
			}
			args = append(args, "--"+opt.flag+"="+opt.value)
		}
	}
	if f.Limit > 0 {
		args = append(args, "--limit="+strconv.Itoa(f.Limit))
	}
	var out []Hit
	err := t.t.cli(ctx, &out, "", append(args, "--", q)...)
	return out, err
}

func (t Traces) Show(ctx context.Context, id string) ([]Turn, error) {
	if !identifier(id) {
		return nil, ErrInvalid
	}
	var out []Turn
	err := t.t.cli(ctx, &out, "", "traces", "show", "--json", "--", id)
	return out, err
}
