#!/usr/bin/env bash
# Builds bin/RaidIQ-Setup-<version>.exe: the companion, the MythicSim engine and the
# licence notices, wrapped in the installer. Run from the repository root
# after scripts/setup.sh has built the MythicSim engine.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOFLAGS="-mod=mod -p=${RAIDIQ_BUILD_PROCS:-4}"
WS_REV=$(git -C engines/wowsims-forever rev-parse --short=12 HEAD)
MS_REV=$(git -C engines/mythicsim-engine rev-parse --short=12 HEAD)
P=cmd/raidiq-setup/payload
find "$P" -type f ! -name placeholder.txt -delete 2>/dev/null || mkdir -p "$P"

# Resources (icon, manifest, version) are committed as .syso files; rebuild them when windres is at hand.
if command -v windres >/dev/null; then
  go run ./tools/mkicon assets/raidiq.ico
  (cd assets && windres -O coff -i companion.rc -o ../cmd/raidiq-companion/rsrc_windows_amd64.syso \
             && windres -O coff -i setup.rc -o ../cmd/raidiq-setup/rsrc_windows_amd64.syso)
fi

# The guild's raider invite, when guild-invite.local.txt holds one, is built in so
# that installing is joining. The file is never committed. An officer invite is refused.
INVITE_FLAG=""
if [ -f guild-invite.local.txt ]; then
  INVITE=$(grep -o 'RIQ1-[A-Za-z0-9_-]*' guild-invite.local.txt | head -1)
  B=$(printf '%s' "${INVITE#RIQ1-}" | tr '_-' '/+'); while [ $(( ${#B} % 4 )) -ne 0 ]; do B="$B="; done
  if [ -z "$INVITE" ]; then echo "error: guild-invite.local.txt holds no invite line" >&2; exit 1; fi
  if printf '%s' "$B" | base64 -d 2>/dev/null | grep -q '"o":true'; then
    echo "error: guild-invite.local.txt holds an OFFICER invite; put the raider invite there" >&2; exit 1
  fi
  INVITE_FLAG="-X raidiq/internal/companion.BuiltInInvite=$INVITE"
  echo "guild: raider invite built in"
else
  echo "guild: no guild-invite.local.txt, members paste their invite"
fi

go build -trimpath -tags with_db -ldflags "-H windowsgui -s -w $INVITE_FLAG -X raidiq/internal/engine/wowsims.Version=$WS_REV -X raidiq/internal/engine/mythicsim.Rev=$MS_REV" -o "$P/raidiq-companion.exe" ./cmd/raidiq-companion
ENGINE=engines/mythicsim-engine/target/release/forever-engine.exe
if [ -f "$ENGINE" ]; then cp "$ENGINE" "$P/"; else echo "warning: no MythicSim engine; the installed companion will use WoWSims only" >&2; fi
{
  echo "RaidIQ includes the following third-party software."
  echo
  echo "=== WoWSims Forever (github.com/wowsims/forever), linked into raidiq-companion.exe ==="
  cat engines/wowsims-forever/LICENSE
  echo
  echo "=== MythicSim Forever engine (github.com/sage3648/mythicsim-forever-engine), forever-engine.exe ==="
  cat engines/mythicsim-engine/LICENSE
} > "$P/THIRD-PARTY-NOTICES.txt"

# The file is named after the version, so people can tell installers apart: bin/RaidIQ-Setup-0.4.0.exe
VERSION=$(sed -n 's/^const Version = "\(.*\)"$/\1/p' internal/companion/companion.go)
[ -n "$VERSION" ] || { echo "version not found in internal/companion/companion.go"; exit 1; }
rm -f bin/RaidIQ-Setup.exe bin/RaidIQ-Setup-*.exe
go build -trimpath -ldflags "-H windowsgui -s -w" -o "bin/RaidIQ-Setup-$VERSION.exe" ./cmd/raidiq-setup
ls -la "bin/RaidIQ-Setup-$VERSION.exe"
