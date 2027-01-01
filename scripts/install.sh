#!/bin/sh
# --base-url is the repository URL. --dest names a new portable executable.
set -eu
umask 077
export LC_ALL=C
fail() { printf '%s\n' "$*" >&2; exit 1; }

base=https://github.com/kangapp/EvoSpec
tag=
dest=./evospec
install_cli=no
allow_http=no
while [ "$#" -gt 0 ]; do
    case "$1" in
        --version|--dest|--base-url)
            [ "$#" -gt 1 ] && [ -n "$2" ] || fail "$1 缺少值"
            case "$1" in
                --version) tag=$2 ;;
                --dest) dest=$2 ;;
                --base-url) base=$2 ;;
            esac
            shift ;;
        --install-cli) install_cli=yes ;;
        --allow-insecure-http) allow_http=yes ;;
        *) fail "未知参数 $1" ;;
    esac
    shift
done

case "$(uname -s)-$(uname -m)" in
    Darwin-arm64) platform=darwin-arm64 ;;
    Darwin-x86_64) platform=darwin-amd64 ;;
    Linux-x86_64) platform=linux-amd64 ;;
    Linux-aarch64|Linux-arm64) platform=linux-arm64 ;;
    *) fail "不支持当前系统或架构，Windows 请用 install.ps1" ;;
esac
protocols='=https'
case "$base" in
    https://?*) ;;
    http://?*) [ "$allow_http" = yes ] || fail "仅允许 HTTPS"
        protocols='=http,https' ;;
    *) fail "无效的仓库地址" ;;
esac
if [ -n "$tag" ]; then
    case "$tag" in *[!v0-9.]*) fail "版本格式应为 vX.Y.Z" ;; esac
    printf '%s\n' "$tag" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || fail "版本格式应为 vX.Y.Z"
    url=${base%/}/releases/download/$tag
else
    url=${base%/}/releases/latest/download
fi
case "$dest" in /*) ;; *) dest=$(pwd -P)/$dest ;; esac
[ ! -e "$dest" ] && [ ! -L "$dest" ] || fail "拒绝覆盖 $dest"
tmp=$(mktemp -d "${dest%/*}/.evospec-XXXXXXXX")
cleanup() {
    if [ "$published" = yes ]; then rm -f "$dest"; fi
    rm -rf "$tmp"
}
published=no
trap cleanup EXIT
trap 'exit 1' HUP INT TERM
download() {
    curl -q --fail --silent --show-error --globoff --location --max-redirs 5 \
        --proto "$protocols" --proto-redir "$protocols" --output "$2" --url "$url/$1"
}

printf '%s\n' '同源 SHA256SUMS 仅证完整性不证发布者身份。请确认下载来源可信。'
download SHA256SUMS "$tmp/sums"
# Resolve latest only from a unique, exact platform filename in the manifest.
record=$(awk -v os="$platform" -v version="${tag#v}" '
    { sub(/\r$/, "") }
    $2 ~ ("^evospec-[0-9]+[.][0-9]+[.][0-9]+-" os "$") &&
    (version == "" || $2 == "evospec-" version "-" os) {
        count++
        if (NF == 2 && length($1) == 64 && $1 ~ /^[0-9a-fA-F]+$/) record = tolower($1) " " $2
    }
    END { if (count != 1 || record == "") exit 1; print record }
' "$tmp/sums") || fail "SHA256SUMS 缺少唯一有效的平台文件记录（若未指定版本，请传 --version vX.Y.Z 指向主程序发布页）"
name=${record#* }
expected=${record%% *}
download "$name" "$tmp/bin"
if command -v sha256sum >/dev/null 2>&1; then
    actual=$(sha256sum < "$tmp/bin")
else
    actual=$(shasum -a 256 < "$tmp/bin")
fi
[ "${actual%% *}" = "$expected" ] || fail "SHA-256 校验失败，已停止安装"
chmod 700 "$tmp/bin"
# Same-volume hard link publishes atomically and refuses existing files.
ln "$tmp/bin" "$dest"
published=yes
rm "$tmp/bin"
"$dest" --version
if [ "$install_cli" = yes ]; then "$dest" install cli --path skip; fi
published=no
printf '已核验 %s\n下一步可运行 "%s" check。启用项目请另行确认。\n' "$dest" "$dest"
