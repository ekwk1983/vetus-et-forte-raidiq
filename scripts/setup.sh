#!/usr/bin/env bash
# Fetches the pinned engines and prepares them for RaidIQ. Run from the repo root.
# Needs: git, Go 1.27+. The MythicSim engine also needs Rust 1.100.1 (optional).
set -euo pipefail
WOWSIMS_REV=e1c20d155a2fde6d464bc6ec6a6201cea15168b6 # short form is what reports show
WOWSIMS_SHORT=e1c20d155a2f
MYTHIC_REV=f4e200697e54dcaa82abfe834b37398d552cf0bb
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

# The engine's own CLI, for running a request by hand.
(cd engines/wowsims-forever && go build -tags with_db -o ../../bin/wowsimcli ./cmd/wowsimcli)

# The template of every damage spec, from the engine project's own published
# defaults. Also writes presets/wowsims/SOURCES.md and testdata/specs.
go run -tags with_db ./tools/mkwowsims

REV=$(git -C engines/wowsims-forever rev-parse --short=12 HEAD)
go build -tags with_db -ldflags "-X raidiq/internal/engine/wowsims.Version=$REV" -o bin/raidiq ./cmd/raidiq
go build -tags with_db -ldflags "-H windowsgui -X raidiq/internal/engine/wowsims.Version=$REV" -o bin/raidiq-companion.exe ./cmd/raidiq-companion
echo "built bin/raidiq against wowsims/forever@$REV"

# Optional second engine. Needs rustup with toolchain 1.100.1 (on Windows without
# Visual Studio: host x86_64-pc-windows-gnu). Skipped when cargo is missing.
if command -v cargo >/dev/null 2>&1 || [ -x "$HOME/.cargo/bin/cargo" ]; then
  PATH="$HOME/.cargo/bin:$PATH"
  (cd engines/mythicsim-engine && cargo build --locked --release -j 4)
  go run ./tools/mkmythicsim   # request templates and rotations of every damage spec
  echo "built the MythicSim engine; set RAIDIQ_MYTHICSIM_REV=$(git -C engines/mythicsim-engine rev-parse --short=12 HEAD) so reports show its revision"
else
  echo "cargo not found: MythicSim engine not built; reports will be single-engine"
fi
