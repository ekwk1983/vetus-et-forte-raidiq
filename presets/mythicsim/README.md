# MythicSim templates

Copied unchanged from sage3648/mythicsim-forever-engine (MIT) at revision 02a5dd8769c5.

- `retribution_paladin.request.json`: `fixtures/paladin/retribution-paladin-unsealed-wrath-command-echoes.request.json`,
  a request in the shape the MythicSim application sends. RaidIQ keeps its raid buffs, boss
  debuffs, consumables and target, and replaces race, name, talents, gear, professions,
  rotation, fight length, iterations and seed. The fixture's own rotation (kept under the
  rotation id `template`) is the Unsealed Wrath seal-twisting rotation.
- `rotations/*.apl.json`: `presets/paladin/retribution/*.apl.json`, the rotations the
  MythicSim site offers ("Basic Ret" is its default, "Seal of Command" the slow two-hander one).
