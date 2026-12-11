#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
prefix=${LATTICE_INSTALL_DIR:-"$HOME/.local/bin"}
version=dev
alias_requested=false
force=false

while (($#)); do
  case "$1" in
    --prefix) (($# >= 2)) || { echo '--prefix requires a path' >&2; exit 2; }; prefix=$2; shift 2 ;;
    --version) (($# >= 2)) || { echo '--version requires a value' >&2; exit 2; }; version=$2; shift 2 ;;
    --alias) alias_requested=true; shift ;;
    --force) force=true; shift ;;
    --help) echo 'Usage: scripts/install.sh [--prefix DIR] [--version VERSION] [--alias] [--force]'; exit 0 ;;
    *) echo "unknown option: $1" >&2; exit 2 ;;
  esac
done

[[ $version =~ ^[a-zA-Z0-9._+-]+$ ]] || { echo 'version contains unsupported characters' >&2; exit 2; }
[[ $prefix = /* ]] || { echo 'prefix must be an absolute path' >&2; exit 2; }
if [[ -e $prefix/lattice || -L $prefix/lattice ]] && [[ $force != true ]]; then
  echo "lattice already exists at $prefix/lattice; pass --force to replace it" >&2
  exit 2
fi
command -v go >/dev/null || { echo 'Go is required to build lattice' >&2; exit 2; }
build_dir=$(mktemp -d)
trap 'rm -rf "$build_dir"' EXIT
(
  cd "$root"
  GOWORK=off go build -trimpath -tags sqlite_fts5 -ldflags "-X main.engineVersion=$version" -o "$build_dir/lattice" ./cmd/lattice
)
mkdir -p "$prefix"
install -m 0755 "$build_dir/lattice" "$prefix/.lattice.new.$$"
mv -f "$prefix/.lattice.new.$$" "$prefix/lattice"
if [[ $alias_requested = true ]]; then
  if [[ ! -e $prefix/lat && ! -L $prefix/lat ]]; then
    ln -s lattice "$prefix/lat"
  elif [[ -L $prefix/lat && $(readlink "$prefix/lat") = lattice ]]; then
    :
  else
    echo "lat alias already exists at $prefix/lat; left it unchanged" >&2
  fi
fi
"$prefix/lattice" --json version
