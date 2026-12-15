# Kit client for Go

The v1 clients target the Kit CLI JSON and peers HTTP v1 contracts at
[Kit d44c8f5](https://github.com/hev/kit/commit/d44c8f5a98bfe7a8200dd5f79b4a567bf4f73ee8).
Use that revision or a compatible build. The clients version independently.
See [kit-go](https://github.com/hev/kit-go) and
[kit-typescript](https://github.com/hev/kit-typescript) for sources.
Before release, use a local Go workspace with `go work use /path/to/kit-go`
or install the tarball from `npm pack` in kit-typescript.

After release, from your Go 1.26+ module run `go get github.com/hev/kit-go@v1` and install
the matching `hev` binary. Configure dispatch with a workspace and hosts.
This example uses the current user's Kit settings.

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/hev/kit-go"
)

func main() {
    ctx := context.Background()
    c, err := kit.New(kit.Options{})
    if err != nil { log.Fatal(err) }
    peers, err := c.Peers.List(ctx)
    if err != nil { log.Fatal(err) }
    hosts, err := c.Dispatch.List(ctx)
    if err != nil { log.Fatal(err) }
    threads, err := c.Board.List(ctx, "memos")
    if err != nil { log.Fatal(err) }
    hits, err := c.Traces.Search(ctx, "deploy", kit.Filters{Since:"7d", Limit:5})
    if err != nil { log.Fatal(err) }
    fmt.Println(len(peers), len(hosts), len(threads), len(hits))
}
```

Set Binary to an executable path, Workspace and Host to dispatch selectors
and Timeout to a positive time.Duration (default 30 seconds per call).
Earlier context deadlines win. BaseURL and Token together route peer list
and send to Kit v1 over HTTP. Set From to your authorized host/name to send.
For hevd use `c.Peers.SetHost(ctx, name, endpoint, token)` via stdin.

Use errors.Is with kit.ErrInvalid, kit.ErrTransport, context.Canceled
and context.DeadlineExceeded. Errors omit raw diagnostics, credentials and
payloads. Successful data including transcripts may be private.
Kit owns Layer storage and hybrid search or uses Starter Kit files locally.
See [the SDK guide](https://github.com/hev/kit/blob/main/docs/sdk.md) for writes and extensions.

Peer agents can be null and roles can be absent. Check pointers in Go
and use optional chaining in TypeScript. CLI targets include pane IDs
such as `%21` and `lab/%21`. Steering notes travel via stdin, including
literal `-` and text beginning with flags.

## Development and releases

Run `go test ./...` and `GOOS=windows go vet ./...` with Go 1.26+ on
Linux. The contract test installs the pinned CLI into a temporary directory
and uses a fresh home. Update the CLI version in client_test.go alongside
the Kit module when changing compatibility.

Protect main and v1.* tags and require reviewers on the release environment.
After CI, an authorized maintainer tags the reviewed main commit v1.X.Y.
That tag makes the module available to Go consumers. Manually run Release
on the protected tag to rerun CI and create the GitHub release.
