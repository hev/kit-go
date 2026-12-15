#!/usr/bin/env bash
# Exercise the archived commit through the module proxy protocol before tagging.
set -euo pipefail
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
export GOWORK=off
module=github.com/hev/kit-go
version=v1.0.0-local.$(git rev-parse --short HEAD)
proxy="$dir/proxy/$module/@v"
mkdir -p "$proxy" "$dir/app" "$dir/.config/hev"
git archive --format=zip --prefix="$module@$version/" HEAD > "$proxy/$version.zip"
git show HEAD:go.mod > "$proxy/$version.mod"
printf '{"Version":"%s","Time":"%s"}\n' "$version" "$(git log -1 --format=%cI)" > "$proxy/$version.info"
echo "$version" > "$proxy/list"
# shellcheck disable=SC2016 # Match literal Markdown fences.
sed -n '/^```go$/,/^```$/p' README.md | sed '/^```/d' > "$dir/app/main.go"
GOBIN="$dir" go install github.com/hev/kit/cmd/hev@v0.8.1-0.20261214221425-d44c8f5a98bf
cd "$dir/app"
go mod init example.org/consumer
export GOPROXY="file://$dir/proxy,https://proxy.golang.org" GONOSUMDB="$module"
go get "$module@$version"
go build -o example .
printf 'cap=1\n[hosts.local]\nlocal=true\n' > "$dir/.config/hev/dispatch.toml"
env -i PATH="$dir:$PATH" HOME="$dir" TMUX_TMPDIR="$dir" ./example
