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

# What changed, for the companion's "What's new" and the release page: RaidIQ's own notes (release-notes.txt, if
# there) and each engine's change list since the engines of the last published release. For the first release,
# or to override, set RAIDIQ_PREV_WOWSIMS and RAIDIQ_PREV_MYTHICSIM.
NOTES=out/release/notes-$VERSION.txt
PREV=$(gh release download --pattern raidiq-update.json --output - 2>/dev/null || true)
PREV_WS=${RAIDIQ_PREV_WOWSIMS:-$(printf '%s' "$PREV" | sed -n 's/.*"wowsims": *"\([0-9a-f]*\)".*/\1/p')}
PREV_MS=${RAIDIQ_PREV_MYTHICSIM:-$(printf '%s' "$PREV" | sed -n 's/.*"mythicsim": *"\([0-9a-f]*\)".*/\1/p')}
engine_notes() { # name, folder, previous revision, new revision
  if [ -z "$3" ] || [ "$3" = "$4" ]; then echo "$1: no change ($4)"; return; fi
  if ! git -C "$2" cat-file -e "$3^{commit}" 2>/dev/null; then echo "$1: now at $4 (the earlier revision $3 is not in this checkout)"; return; fi
  echo "$1: $(git -C "$2" rev-list --count --no-merges "$3..HEAD") changes ($3 to $4)"
  git -C "$2" log --no-merges --format='- %s' "$3..HEAD"
}
# release-notes.txt lists this version first and the earlier versions after it, each under a line
# "RaidIQ 1.2.3": the companion's What's new window offers them in a list. The engines' changes belong to
# this version, so they go between its section and the earlier ones.
{
  if [ -f release-notes.txt ]; then
    tr -d '\r' < release-notes.txt | awk '/^RaidIQ [0-9]/ { n++ } n < 2 { print }'
    echo
  fi
  engine_notes "WoWSims" engines/wowsims-forever "$PREV_WS" "$WS_REV"
  echo
  engine_notes "MythicSim" engines/mythicsim-engine "$PREV_MS" "$MS_REV"
  if [ -f release-notes.txt ]; then
    echo
    tr -d '\r' < release-notes.txt | awk '/^RaidIQ [0-9]/ { n++ } n >= 2 { print }'
  fi
} > "$NOTES"
go run ./tools/mkrelease -dir "$OUT" -version "$VERSION" -key update-key.local.txt -wowsims "$WS_REV" -mythicsim "$MS_REV" -notes "$NOTES"

if [ "${1:-}" = "--no-upload" ]; then
  echo "not uploaded: $OUT"
  exit 0
fi
{
  echo "Installed companions update themselves from these files (UPDATE NOW). New members: get the installer from the guild."
  echo
  cat "$NOTES"
} > "$NOTES.md"
gh release create "v$VERSION" "$OUT"/* --title "RaidIQ $VERSION" --notes-file "$NOTES.md"
echo "published v$VERSION"
