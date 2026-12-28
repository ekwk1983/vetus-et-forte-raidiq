#!/usr/bin/env bash
# Fetches the pinned engines and prepares them for RaidIQ. Run from the repo root.
# Needs: git, Go 1.27+. The MythicSim engine also needs Rust 1.100.1 (optional).
set -euo pipefail
WOWSIMS_REV=3081201d834c98a4eaf25e921e2c8ca59fedec1a # short form is what reports show
WOWSIMS_SHORT=3081201d834c
MYTHIC_REV=02a5dd8769c598a4eaf25e921e2c8ca59fedec1a
export DO_NOT_TRACK=1          # the WoWSims CLI sends telemetry unless this is set
export GOFLAGS="${GOFLAGS:--p=4}"  # keep the build off most cores

mkdir -p engines tools/bin bin
printf 'module raidiq.local/engines\n\ngo 1.27.0\n' > engines/go.mod
[ -d engines/wowsims-forever ] || git clone --depth 1 https://github.com/wowsims/forever engines/wowsims-forever
[ -d engines/wowsims-exporter ] || git clone --depth 1 https://github.com/wowsims/exporter engines/wowsims-exporter
[ -d engines/mythicsim-engine ] || git clone --depth 1 https://github.com/sage3648/mythicsim-forever-engine engines/mythicsim-engine
echo "wowsims-forever at $(git -C engines/wowsims-forever rev-parse --short=12 HEAD) (reports were made at $WOWSIMS_SHORT)"
echo "mythicsim-engine at $(git -C engines/mythicsim-engine rev-parse --short=12 HEAD) (site report used ${MYTHIC_REV:0:9})"

# Protobuf Go code, without protoc.
GOBIN="$PWD/tools/bin" go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
(cd tools/genproto && go run . -proto ../../engines/wowsims-forever/proto -out ../../engines/wowsims-forever/sim/core -plugin ../bin/protoc-gen-go)

# The engine's own CLI, used only to print the spec templates.
(cd engines/wowsims-forever && go build -tags with_db -o ../../bin/wowsimcli ./cmd/wowsimcli)
SPEC=engines/wowsims-forever/ui/specs/paladin/retribution
printf 'siml 1\nspec retribution_paladin\nuse "defaults.siml"\nuse "apls/default.apl.siml"\n' > "$SPEC/_raidiq_default.siml"
(cd engines/wowsims-forever && ../../bin/wowsimcli siml parse -json ui/specs/paladin/retribution/_raidiq_default.siml) > presets/wowsims/retribution_paladin.settings.json

REV=$(git -C engines/wowsims-forever rev-parse --short=12 HEAD)
go build -tags with_db -ldflags "-X raidiq/internal/engine/wowsims.Version=$REV" -o bin/raidiq ./cmd/raidiq
go build -tags with_db -ldflags "-H windowsgui -X raidiq/internal/engine/wowsims.Version=$REV" -o bin/raidiq-companion.exe ./cmd/raidiq-companion
echo "built bin/raidiq against wowsims/forever@$REV"

# Optional second engine. Needs rustup with toolchain 1.100.1 (on Windows without
# Visual Studio: host x86_64-pc-windows-gnu). Skipped when cargo is missing.
if command -v cargo >/dev/null 2>&1 || [ -x "$HOME/.cargo/bin/cargo" ]; then
  PATH="$HOME/.cargo/bin:$PATH"
  (cd engines/mythicsim-engine && cargo build --locked --release -j 4)
  mkdir -p presets/mythicsim/rotations
  cp engines/mythicsim-engine/fixtures/paladin/retribution-paladin-unsealed-wrath-command-echoes.request.json presets/mythicsim/retribution_paladin.request.json
  for r in default command; do cp engines/mythicsim-engine/presets/paladin/retribution/$r.apl.json presets/mythicsim/rotations/retribution_paladin.$r.apl.json; done
  echo "built the MythicSim engine; set RAIDIQ_MYTHICSIM_REV=$(git -C engines/mythicsim-engine rev-parse --short=12 HEAD) so reports show its revision"
else
  echo "cargo not found: MythicSim engine not built; reports will be single-engine"
fi
