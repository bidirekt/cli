#!/bin/sh
set -eu

releases=https://github.com/bidirekt/cli/releases
releases_api=https://api.github.com/repos/bidirekt/cli/releases
usage="usage: install.sh [-b <dir>] [vX.Y.Z]"

fail() {
  printf '%s\n' "$@" >&2
  exit 1
}

bin_dir=$HOME/.local/bin
while getopts b: flag; do
  case $flag in
    b) bin_dir=$OPTARG ;;
    *) fail "$usage" ;;
  esac
done
shift $((OPTIND - 1))
[ $# -le 1 ] || fail "$usage"
version=${1:-}

os=$(uname -s)
case $os in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  *) fail "no build for OS $os: bidirekt is built for Linux and macOS" ;;
esac
arch=$(uname -m)
case $arch in
  x86_64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) fail "no build for architecture $arch: bidirekt is built for x86_64 and arm64" ;;
esac

if [ -z "$version" ]; then
  latest=$(curl -sSfL -o /dev/null -w '%{url_effective}' "$releases/latest") ||
    fail "could not resolve the latest release from $releases/latest"
  case $latest in
    "$releases"/tag/*) version=${latest#"$releases"/tag/} ;;
    *)
      # releases/latest skips pre-releases; the API lists them too, newest first.
      newest_release=$(curl -sSfL "$releases_api?per_page=1") ||
        fail "could not list the releases from $releases_api"
      newest_tag=$(printf '%s' "$newest_release" | tr ',' '\n' | sed -n 's/.*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p')
      [ -n "$newest_tag" ] || fail "no release published at $releases"
      fail "only pre-releases are published at $releases. Install the newest one with:" \
        "  curl -sSfL https://raw.githubusercontent.com/bidirekt/cli/main/install.sh | sh -s -- $newest_tag"
      ;;
  esac
fi
case $version in
  v[0-9]*.[0-9]*.[0-9]*) ;;
  [0-9]*.[0-9]*.[0-9]*) version=v$version ;;
  *) fail "invalid version \"$version\": expected vX.Y.Z" ;;
esac

archive=bidirekt_${version#v}_${os}_${arch}.tar.gz
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
# dash and busybox ash skip the EXIT trap when a signal kills the shell.
trap 'exit 1' HUP INT TERM

for file in "$archive" checksums.txt; do
  curl -sSfL -o "$tmp/$file" "$releases/download/$version/$file" ||
    fail "could not download $releases/download/$version/$file"
done

if command -v cosign >/dev/null 2>&1; then
  bundle=checksums.txt.sigstore.json
  status=$(curl -sSL -o "$tmp/$bundle" -w '%{http_code}' "$releases/download/$version/$bundle") ||
    fail "could not download $releases/download/$version/$bundle"
  case $status in
    200)
      cosign_output=$(cosign verify-blob --bundle "$tmp/$bundle" \
        --certificate-identity "https://github.com/bidirekt/cli/.github/workflows/release.yml@refs/tags/$version" \
        --certificate-oidc-issuer https://token.actions.githubusercontent.com \
        "$tmp/checksums.txt" 2>&1) ||
        fail "$cosign_output" "the signature of checksums.txt does not match the bidirekt/cli release workflow, nothing was installed"
      ;;
    404) printf 'release %s is not signed; checked the sha256 only\n' "$version" ;;
    *) fail "could not download $releases/download/$version/$bundle: HTTP $status" ;;
  esac
fi

expected=$(awk -v name="$archive" '$2 == name { print $1 }' "$tmp/checksums.txt")
if command -v sha256sum >/dev/null 2>&1; then
  actual=$(sha256sum "$tmp/$archive")
elif command -v shasum >/dev/null 2>&1; then
  actual=$(shasum -a 256 "$tmp/$archive")
else
  fail "sha256sum or shasum is required to verify the download"
fi
[ "${actual%% *}" = "$expected" ] ||
  fail "checksum of $archive does not match checksums.txt, nothing was installed"

tar -xzf "$tmp/$archive" -C "$tmp" bidirekt
mkdir -p "$bin_dir"
mv "$tmp/bidirekt" "$bin_dir/bidirekt"
printf 'bidirekt %s installed to %s\n' "${version#v}" "$bin_dir/bidirekt"

case :$PATH: in
  *:"$bin_dir":*) ;;
  *) printf '%s\n' "$bin_dir is not on your PATH. Add it in your shell profile:" "  export PATH=\"$bin_dir:\$PATH\"" ;;
esac
