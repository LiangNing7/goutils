#!/usr/bin/env bash
# Exercise either the published module or this checkout, without editing the consumer.
set -euo pipefail
cd "$(dirname "$0")"
export GOWORK=off
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

module=github.com/LiangNing7/goutils
cp go.mod go.sum "$work/"
case "${1:-published}" in
    published) ;;
    local) go mod edit -modfile="$work/go.mod" -replace="$module=$(cd ../.. && pwd)" ;;
    *) echo "usage: bash verify.sh [published|local]" >&2; exit 2 ;;
esac
flags=(-mod=readonly -modfile="$work/go.mod")
go version
go list "${flags[@]}" -m -f '{{.Path}} {{.Version}}{{if .Replace}} (local checkout){{end}}' \
    "$module" k8s.io/{apimachinery,client-go,component-base} github.com/spf13/{pflag,cobra,viper}
for cmd in echo-service echo-once; do
    go list "${flags[@]}" -deps "./cmd/$cmd" >"$work/deps"
    if grep -E '^(github.com/(norastack|LiangNing7)/(controlplane|nora|kai|nexorax)|k8s.io/(kubernetes|apiserver)|sigs.k8s.io/controller-runtime)(/|$)' "$work/deps"; then
        echo "$cmd has an unexpected control plane or product dependency" >&2
        exit 1
    fi
    echo "$cmd packages=$(wc -l <"$work/deps")"
    go build "${flags[@]}" -o "$work/$cmd" "./cmd/$cmd"
done
python3 check.py "$work/echo-service" "$work/echo-once"
