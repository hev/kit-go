package kit_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hev/kit-go"
)

const token = "private-test-credential-00000000000000"

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestCLI(t *testing.T) {
	home := t.TempDir()
	binary := filepath.Join(home, "hev")
	ctxBuild, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	build := exec.CommandContext(ctxBuild, "go", "install", "github.com/hev/kit/cmd/hev@v0.8.1-0.20261214221425-d44c8f5a98bf")
	build.Env = append(os.Environ(), "GOBIN="+home, "GOWORK=off")
	if log, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, log)
	}
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if key != "PATH" && key != "SystemRoot" {
			t.Setenv(key, "")
			check(t, os.Unsetenv(key))
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("TMUX_TMPDIR", home)
	cfg := filepath.Join(home, ".config", "hev")
	check(t, os.MkdirAll(cfg, 0700))
	check(t, os.WriteFile(filepath.Join(cfg, "dispatch.toml"), []byte("cap=1\n[hosts.local]\nlocal=true\n"), 0600))
	c, err := kit.New(kit.Options{Binary: binary, Host: "local"})
	check(t, err)
	ctx := context.Background()
	_, err = c.Peers.List(ctx)
	check(t, err)
	check(t, c.Peers.SetHost(ctx, "example", "http://127.0.0.1:7790", token))
	hosts, err := c.Peers.ListHosts(ctx)
	check(t, err)
	if len(hosts) != 1 || hosts[0].Name != "example" {
		t.Fatal("missing host")
	}
	check(t, c.Peers.RemoveHost(ctx, "example"))
	run := filepath.Join(home, "dispatch", "check-42")
	check(t, os.MkdirAll(run, 0700))
	for file, data := range map[string]string{
		"meta.json":   `{"name":"check-42","host":"local","repo":"demo"}`,
		"result.json": `{"outcome":"blocked"}`, "status.md": "blocked: test",
	} {
		check(t, os.WriteFile(filepath.Join(run, file), []byte(data), 0600))
	}
	show, err := c.Dispatch.Show(ctx, "check-42")
	check(t, err)
	if show.Files["status.md"] != "blocked: test" {
		t.Fatal("missing run status")
	}
	// A local admission record keeps Say on the live inbox path without launching a worker.
	if runtime.GOOS == "linux" {
		stat, err := os.ReadFile("/proc/self/stat")
		check(t, err)
		created := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+1:]))[19]
		record, err := json.Marshal(map[string]any{"pid": os.Getpid(), "created": created})
		check(t, err)
		path := filepath.Join(run, "admission.json")
		check(t, os.WriteFile(path, record, 0600))
		for _, note := range []string{"-", "--resolve", "--", "first\nsecond"} {
			_, err := c.Dispatch.Say(ctx, "check-42", note)
			check(t, err)
			inbox, err := os.ReadFile(filepath.Join(run, "inbox.md"))
			check(t, err)
			if !strings.HasSuffix(string(inbox), "\n\n"+note+"\n") {
				t.Fatal("steering note changed")
			}
		}
		check(t, os.Remove(path))
	}
	closed, err := c.Dispatch.Close(ctx, "check-42", "test")
	check(t, err)
	if closed.State != "closed" {
		t.Fatal("run did not close")
	}
	inventory, err := c.Dispatch.List(ctx)
	check(t, err)
	if !inventory["local"].Reachable {
		t.Fatal("local host unreachable")
	}
	boards, err := c.Board.Boards(ctx)
	check(t, err)
	if len(boards) == 0 {
		t.Fatal("missing boards")
	}
	thread, err := c.Board.Post(ctx, "memos", "--title $(literal)", "sunflower")
	check(t, err)
	post, err := c.Board.Reply(ctx, thread.ID, "reply")
	check(t, err)
	view, err := c.Board.Read(ctx, thread.ID)
	check(t, err)
	if len(view.Posts) != 2 || view.Posts[1].ID != post.ID || view.Thread.Title != "--title $(literal)" {
		t.Fatal("thread round trip")
	}
	threads, err := c.Board.List(ctx, "memos")
	check(t, err)
	hits, err := c.Board.Search(ctx, "sunflower")
	check(t, err)
	if len(threads) != 1 || len(hits) != 1 || hits[0].Thread.ID != thread.ID {
		t.Fatal("missing thread")
	}
	_, err = c.Traces.Search(ctx, "--literal", kit.Filters{Order: "check-42", Harness: "codex", Since: "7d", Limit: 3})
	check(t, err)
}

func TestPeersHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			t.Error("missing auth")
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /v1/peers":
			w.Write([]byte(`{"data":[{"address":"lab/%21","agent":null}]}`))
		case "POST /v1/peers/lab:%21/messages":
			var in map[string]string
			if json.NewDecoder(r.Body).Decode(&in) != nil || in["from"] != "lab/a" || in["message"] != "hello" {
				t.Error("message mismatch")
			}
			w.Write([]byte("{}"))
		default:
			http.Error(w, "Bearer "+token+" "+"other-secret", 403)
		}
	}))
	defer srv.Close()
	c, err := kit.New(kit.Options{BaseURL: srv.URL, Token: token, From: "lab/a"})
	check(t, err)
	ctx := context.Background()
	peers, err := c.Peers.List(ctx)
	check(t, err)
	if len(peers) != 1 || peers[0].Agent != nil || peers[0].Role != nil {
		t.Fatal("missing peer")
	}
	check(t, c.Peers.Send(ctx, peers[0].Address, "hello"))
	err = c.Peers.Send(ctx, "lab/c", "other-secret")
	if !errors.Is(err, kit.ErrTransport) || strings.Contains(err.Error(), token) || strings.Contains(err.Error(), "other-secret") {
		t.Fatal("unsafe error")
	}
}

func TestInvalid(t *testing.T) {
	c, err := kit.New(kit.Options{Binary: "missing-" + token})
	check(t, err)
	ctx := context.Background()
	invalid := func(err error) {
		t.Helper()
		if !errors.Is(err, kit.ErrInvalid) {
			t.Errorf("expected invalid input, got %v", err)
		}
	}
	for _, target := range []string{"", "%", "%a", "lab/%2f", "../%21"} {
		invalid(c.Peers.Send(ctx, target, "message"))
	}
	for _, target := range []string{"%21", "lab/%21"} {
		if !errors.Is(c.Peers.Send(ctx, target, "-"), kit.ErrTransport) {
			t.Fatal("pane rejected")
		}
	}
	for _, note := range []string{"", "  ", "a\x00b"} {
		_, err := c.Dispatch.Say(ctx, "run", note)
		invalid(err)
	}
	invalid(c.Peers.RemoveHost(ctx, "../x"))
	_, err = c.Board.Post(ctx, "", "title", "body")
	invalid(err)
	_, err = c.Board.Post(ctx, "memos", " ", "body")
	invalid(err)
	_, err = c.Dispatch.Submit(ctx, kit.Order{})
	invalid(err)
	_, err = c.Dispatch.Submit(ctx, kit.Order{Name: "run", Host: "lab", Repo: "../demo", Body: "job"})
	invalid(err)
	_, err = c.Traces.Show(ctx, "../session")
	invalid(err)
	err = c.Peers.SetHost(ctx, "lab", "http://localhost:7790", token)
	if !errors.Is(err, kit.ErrTransport) || strings.Contains(err.Error(), token) {
		t.Fatal("unsafe CLI error")
	}
}

func TestDeadline(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer srv.Close()
	c, err := kit.New(kit.Options{Timeout: 50 * time.Millisecond, BaseURL: srv.URL, Token: token})
	check(t, err)
	_, err = c.Peers.List(context.Background())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = c.Board.List(ctx, "")
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

// The fixture records the document without admitting a real worker.
func TestSubmit(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "fake hev")
	check(t, os.WriteFile(binary, []byte(`#!/bin/sh
set -eu
[ "$1" = dispatch ] && [ "$2" = --json ] || exit 1
cp "$3" "$CAPTURE"
echo "$3" > "$CAPTURE.path"
echo '{"name":"check-42","host":"lab"}'
`), 0700))
	capture := filepath.Join(dir, "order")
	t.Setenv("CAPTURE", capture)
	c, err := kit.New(kit.Options{Binary: binary})
	check(t, err)
	o := kit.Order{Name: "check-42", Host: "lab", Repo: "demo", Body: "Check the build."}
	ctx := context.Background()
	if _, err = c.Dispatch.Submit(ctx, o); !errors.Is(err, kit.ErrInvalid) {
		t.Fatal("missing acceptance should fail")
	}
	o.Body += "\n\n## Acceptance\nReport the result."
	receipt, err := c.Dispatch.Submit(ctx, o)
	check(t, err)
	if receipt.Name != o.Name {
		t.Fatal("missing receipt")
	}
	doc, err := os.ReadFile(capture)
	check(t, err)
	if !strings.HasSuffix(string(doc), o.Body) {
		t.Fatal("body mismatch")
	}
	path, err := os.ReadFile(capture + ".path")
	check(t, err)
	if _, err = os.Stat(strings.TrimSpace(string(path))); !os.IsNotExist(err) {
		t.Fatal("temporary order remains")
	}
}
