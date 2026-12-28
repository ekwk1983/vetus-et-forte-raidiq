# Waza (Wuwu, US) regression fixture

`waza.raidiq.json` is **reconstructed**, not an addon export. The worn items and enchant
names were read on 2026-12-28 from the public MythicSim report
https://www.mythicsim.com/sims/us/wuwu/Waza/968431a8 (Equipped gear tab). Item IDs and
enchant effect IDs were then looked up by exact name and slot in the WoWSims Forever
database (`assets/database/db.json`, revision 3081201d834c). Talents are the string
given in the project brief.

Not known, so left out: character GUID, guild, professions, bags, bank, client build.
The sim runs with no professions, which the report states as a warning.
Replace this file with a real `/raidiq export` as soon as one exists.

`reference-results.json` holds the percentages seen on the public sites, for comparison
only. No code reads them as an answer, and no test asserts a DPS value.
