#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
version=
output_dir=
allow_dirty=false
while (($#)); do
  case "$1" in
    --version) (($# >= 2)) || exit 2; version=$2; shift 2 ;;
    --output-dir) (($# >= 2)) || exit 2; output_dir=$2; shift 2 ;;
    --allow-dirty) allow_dirty=true; shift ;;
    --help) echo 'Usage: scripts/package.sh --version VERSION --output-dir DIR [--allow-dirty]'; exit 0 ;;
    *) echo "unknown option: $1" >&2; exit 2 ;;
  esac
done
[[ $version =~ ^[a-zA-Z0-9._+-]+$ && $output_dir = /* ]] || { echo 'version and absolute output directory required' >&2; exit 2; }
if [[ $allow_dirty != true && -n $(git -C "$root" status --porcelain) ]]; then
  echo 'source tree is dirty; refuse release packaging (use --allow-dirty for an internal candidate)' >&2
  exit 2
fi
goos=$(go env GOOS)
goarch=$(go env GOARCH)
name="lattice_${version}_${goos}_${goarch}"
archive="$output_dir/$name.tar.gz"
[[ ! -e $archive && ! -e $archive.sha256 ]] || { echo "package already exists: $archive" >&2; exit 2; }
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
(
  cd "$root"
  GOWORK=off go build -trimpath -tags sqlite_fts5 -ldflags "-X main.engineVersion=$version" -o "$work/lattice" ./cmd/lattice
)
cat > "$work/README.install.txt" <<EOF
Lattice $version candidate for $goos/$goarch
Inspect with ./lattice --json version before installation.
Install with: install -m 0755 lattice /absolute/bin/lattice
The optional lat alias may be created only when that name is free.
CGO and a compatible SQLite runtime are required by this host build.
EOF
mkdir -p "$output_dir"
tar -czf "$archive" -C "$work" lattice README.install.txt
shasum -a 256 "$archive" > "$archive.sha256"
echo "$archive"
