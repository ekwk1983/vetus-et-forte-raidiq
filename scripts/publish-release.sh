#!/usr/bin/env bash
# Publishes the files the companion updates itself from, as a release on GitHub.
#
#   scripts/publish-release.sh            build, sign and upload release v<version>
#   scripts/publish-release.sh --no-upload  build and sign into out/release/<version> only
#
# The version is the one in internal/companion/companion.go: raise it first
# (and in the addon, the installer and assets/*.rc), or no companion will see
# the release as newer. Needs update-key.local.txt (see tools/mkrelease) and,
# to upload, the GitHub command line program signed in.
#
# The companion built here never carries the guild invite: the files are
# public. Members keep the invite their installer saved in their settings.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOFLAGS="-mod=mod -p=${RAIDIQ_BUILD_PROCS:-4}"
VERSION=$(sed -n 's/^const Version = "\(.*\)"$/\1/p' internal/companion/companion.go)
[ -n "$VERSION" ] || { echo "error: version not found" >&2; exit 1; }
[ -f update-key.local.txt ] || { echo "error: update-key.local.txt is missing (the release key)" >&2; exit 1; }
WS_REV=$(git -C engines/wowsims-forever rev-parse --short=12 HEAD)
MS_REV=$(git -C engines/mythicsim-engine rev-parse --short=12 HEAD)
ENGINE=engines/mythicsim-engine/target/release/forever-engine.exe
[ -f "$ENGINE" ] || { echo "error: $ENGINE is not built (scripts/setup.sh)" >&2; exit 1; }
OUT=out/release/$VERSION
rm -rf "$OUT" && mkdir -p "$OUT"

if command -v windres >/dev/null; then
  (cd assets && windres -O coff -i companion.rc -o ../cmd/raidiq-companion/rsrc_windows_amd64.syso)
fi
go build -trimpath -tags with_db -ldflags "-H windowsgui -s -w -X raidiq/internal/engine/wowsims.Version=$WS_REV -X raidiq/internal/engine/mythicsim.Rev=$MS_REV" -o "$OUT/raidiq-companion.exe" ./cmd/raidiq-companion
if grep -q 'RIQ1-[A-Za-z0-9_-]\{40,\}' "$OUT/raidiq-companion.exe"; then
  echo "error: the built companion holds an invite line; it must not be published" >&2; exit 1
fi
cp "$ENGINE" "$OUT/"
{
  echo "RaidIQ includes the following third-party software."
  echo
  echo "=== WoWSims Forever (github.com/wowsims/forever), linked into raidiq-companion.exe ==="
  cat engines/wowsims-forever/LICENSE
  echo
  echo "=== MythicSim Forever engine (github.com/sage3648/mythicsim-forever-engine), forever-engine.exe ==="
  cat engines/mythicsim-engine/LICENSE
} > "$OUT/THIRD-PARTY-NOTICES.txt"
go run ./tools/mkrelease -dir "$OUT" -version "$VERSION" -key update-key.local.txt -wowsims "$WS_REV" -mythicsim "$MS_REV"

if [ "${1:-}" = "--no-upload" ]; then
  echo "not uploaded: $OUT"
  exit 0
fi
gh release create "v$VERSION" "$OUT"/* --title "RaidIQ $VERSION" \
  --notes "RaidIQ $VERSION. WoWSims $WS_REV, MythicSim $MS_REV. Installed companions update themselves from these files (UPDATE NOW). New members: get the installer from the guild."
echo "published v$VERSION"
