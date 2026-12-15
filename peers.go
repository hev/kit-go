package kit

import (
	"context"
	"net/url"
	"regexp"
	"strings"
)

type Peers struct{ t *transport }

type Host struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Source string `json:"source"`
	Grant  bool   `json:"grant"`
	Owner  bool   `json:"owner"`
	Error  string `json:"error,omitempty"`
}
type Peer struct {
	ID      string  `json:"id,omitempty"`
	Address string  `json:"address"`
	Host    string  `json:"host,omitempty"`
	Name    string  `json:"name,omitempty"`
	Session string  `json:"session,omitempty"`
	Agent   *string `json:"agent"`
	State   string  `json:"state"`
	Role    *string `json:"role,omitempty"`
	Cwd     string  `json:"cwd"`
	Branch  string  `json:"branch"`
	Inbox   bool    `json:"inbox"`
}

func (p Peers) List(ctx context.Context) ([]Peer, error) {
	if p.t.api != nil {
		var page struct {
			Data []Peer `json:"data"`
		}
		err := p.t.http(ctx, "GET", "/v1/peers", nil, &page)
		return page.Data, err
	}
	var inventory struct {
		Panes []Peer `json:"panes"`
	}
	err := p.t.cli(ctx, &inventory, "", "peers", "ls", "--json")
	return inventory.Panes, err
}

var hostPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._@-]{0,127}$`)
var panePattern = regexp.MustCompile(`^%[0-9]+$`)

func validHost(s string) bool { return hostPattern.MatchString(s) && !strings.Contains(s, "..") }
func peerName(s string) bool  { return identifier(s) || panePattern.MatchString(s) }

func address(s string, qualified bool) bool {
	host, name, ok := strings.Cut(s, "/")
	if !ok {
		return !qualified && peerName(s)
	}
	return validHost(host) && peerName(name)
}

func (p Peers) Send(ctx context.Context, target, message string) error {
	remote := p.t.api != nil
	if !address(target, remote) || !present(message) {
		return ErrInvalid
	}
	if remote {
		if !address(p.t.from, true) {
			return ErrInvalid
		}
		path := "/v1/peers/" + url.PathEscape(strings.Replace(target, "/", ":", 1)) + "/messages"
		return p.t.http(ctx, "POST", path, map[string]string{"from": p.t.from, "message": message}, nil)
	}
	return p.t.cli(ctx, nil, message, "peers", "send", target, "-")
}

func (p Peers) SetHost(ctx context.Context, name, endpoint, token string) error {
	u, err := url.Parse(endpoint)
	if !validHost(name) || err != nil || u.Hostname() == "" || u.User != nil || strings.ContainsAny(endpoint, "?#") ||
		(u.Scheme != "https" && u.Scheme != "http") || len(token) < 32 || !present(token) || strings.ContainsAny(token, " \t\r\n") {
		return ErrInvalid
	}
	return p.t.cli(ctx, nil, token, "peers", "hosts", "set", name, "--url", endpoint, "--token-file", "-")
}

func (p Peers) ListHosts(ctx context.Context) ([]Host, error) {
	var out []Host
	err := p.t.cli(ctx, &out, "", "peers", "hosts", "ls", "--json")
	for i := range out {
		out[i].Error = diagnostic(out[i].Error)
	}
	return out, err
}

func (p Peers) RemoveHost(ctx context.Context, name string) error {
	if !validHost(name) {
		return ErrInvalid
	}
	return p.t.cli(ctx, nil, "", "peers", "hosts", "rm", name)
}
