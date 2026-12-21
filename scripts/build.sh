#!/bin/sh
# Developer build only. The generated binaries are standalone.
set -eu
cd "$(dirname "$0")/.."
export GOWORK=off CGO_ENABLED=0
unset GOOS GOARCH
go version
go mod verify
go vet ./...
go test -count=1 ./...

version=$(cat resources/VERSION)
out=dist
if [ -L "$out" ]; then
    echo "请使用独立的 dist 目录" >&2
    exit 1
fi
mkdir -p "$out"
stage=$(mktemp -d "$out/.build-XXXXXXXX")
trap 'rm -rf "$stage"' EXIT
trap 'exit 1' HUP INT TERM

go run -mod=readonly ./scripts/baseline > "$stage/evospec-$version-resources.json"
for pair in darwin-arm64 darwin-amd64 linux-amd64 linux-arm64 windows-amd64; do
    os=$(printf '%s' "$pair" | cut -d- -f1)
    arch=$(printf '%s' "$pair" | cut -d- -f2)
    target=evospec-$version-$pair
    if [ "$os" = windows ]; then target=$target.exe; fi
    echo "构建 $target"
    GOOS=$os GOARCH=$arch go build -mod=readonly -trimpath -buildvcs=false -ldflags="-s -w" -o "$stage/$target" ./cmd/evospec
done
(
    cd "$stage"
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum evospec-* > SHA256SUMS
        sha256sum -c SHA256SUMS
    else
        shasum -a 256 evospec-* > SHA256SUMS
        shasum -a 256 -c SHA256SUMS
    fi
)
for file in "$stage"/evospec-* "$stage"/SHA256SUMS; do
    mv -f "$file" "$out/"
done
echo "本地候选程序已生成。正式发布前需按平台实测并重新核对最终文件的签名和摘要。"
