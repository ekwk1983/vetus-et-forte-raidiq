# RaidIQ upgrade report: Waza-Wuwu (retribution paladin)

Generated 2026-12-28T09:22:37Z. Preset: Raid boss, single target, 4 minutes, judgements kept up by other paladins. Snapshot source: reconstructed. Loadout 5a5994ec406b65b7.

## Baseline

| Engine | DPS | Std. error | Iterations | Seed | Engine version |
|---|---:|---:|---:|---:|---|
| WoWSims | 930.34 | 0.28 | 25000 | 20261228 | 3081201d834c |
| MythicSim | 941.42 | 0.27 | 25000 | 20261228 | forever-rust-prototype-0.1.0 source-a667dce8492bd9fb94269a9f864289cb74006775 git-02a5dd8769c5 |

Worn sets: Soulforge Armor 6 pieces (bonuses at [2 3 4 6] active)

## Candidates

| Item | Slot | Replaces | WoWSims | MythicSim | Verdict | Classification | Set change |
|---|---|---|---:|---:|---|---|---|
| Wyr'raendor, the Rotcleaver | mainHand | The Blackrock Slicer | +3.79% ± 0.10 | +2.89% ± 0.09 | confirmed upgrade | immediate upgrade, personal bis | - |
| Drazhuul, Harvester of Empires | mainHand | The Blackrock Slicer | +3.17% ± 0.10 | +2.43% ± 0.09 | confirmed upgrade | immediate upgrade, temporary upgrade, published bis candidate | - |
| Mortal King Legguards | legs | Soulforge Legplates | +1.82% ± 0.10 | +1.56% ± 0.09 | confirmed upgrade | immediate upgrade, personal bis | Soulforge Armor 6→5, loses 6-piece |
| Undertow Legplates | legs | Soulforge Legplates | +1.27% ± 0.10 | +1.18% ± 0.09 | confirmed upgrade | immediate upgrade, temporary upgrade, published bis candidate | Soulforge Armor 6→5, loses 6-piece |
| Thaloruun, Crown of the Wild King | head | Soulforge Greathelm | +1.30% ± 0.10 | +0.98% ± 0.09 | confirmed upgrade | immediate upgrade, personal bis, published bis candidate | Soulforge Armor 6→5, loses 6-piece |
| Direclaw Greaves | feet | Soulforge Warboots | +0.93% ± 0.10 | +0.85% ± 0.09 | confirmed upgrade | immediate upgrade, personal bis, published bis candidate | Soulforge Armor 6→5, loses 6-piece |
| Band of Fallen Ambition | finger2 | Channeler's Ring | +0.86% ± 0.10 | +0.74% ± 0.09 | confirmed upgrade | immediate upgrade, personal bis, published bis candidate | - |
| Armplates of Dominion | wrist | Soulforge Bracers | +0.67% ± 0.10 | +0.46% ± 0.09 | confirmed upgrade | immediate upgrade, personal bis | Soulforge Armor 6→5, loses 6-piece |
| Destructive Bindings | wrist | Soulforge Bracers | -0.00% ± 0.04 | -0.32% ± 0.09 | insufficient confidence | published bis candidate | Soulforge Armor 6→5, loses 6-piece |
| Pauldrons of Shattered Summits | shoulder | Soulforge Spaulders | -0.18% ± 0.04 | -0.78% ± 0.09 | confirmed downgrade | current downgrade, published bis candidate | Soulforge Armor 6→5, loses 6-piece |
| Worldbreaker Belt | waist | Girdle of the Drowned | -0.72% ± 0.10 | -0.72% ± 0.09 | confirmed downgrade | current downgrade, published bis candidate | - |
| Deepburn Mantle | shoulder | Soulforge Spaulders | -1.16% ± 0.10 | -1.08% ± 0.09 | confirmed downgrade | current downgrade | Soulforge Armor 6→5, loses 6-piece |
| Justice Spaulders (item 280929) | shoulder | Soulforge Spaulders | -1.22% ± 0.10 | -1.39% ± 0.09 | confirmed downgrade | current downgrade, future set progression | Soulforge Armor 6→5, loses 6-piece; Justice Battlegear 0→1 |
| Justice Spaulders (item 273910) | shoulder | Soulforge Spaulders | -1.51% ± 0.10 | -1.57% ± 0.09 | confirmed downgrade | current downgrade, future set progression | Soulforge Armor 6→5, loses 6-piece; Justice Battlegear 0→1 |

## Best configuration evaluated

Best configuration evaluated, not a proven optimum: the best clear single-item upgrade in each slot among the candidates simulated, then simulated together as one loadout. Second-best ring and trinket pairings and cross-slot set trade-offs were not searched.

- head: Soulforge Greathelm -> Thaloruun, Crown of the Wild King
- wrist: Soulforge Bracers -> Armplates of Dominion
- legs: Soulforge Legplates -> Mortal King Legguards
- feet: Soulforge Warboots -> Direclaw Greaves
- finger2: Channeler's Ring -> Band of Fallen Ambition
- mainHand: The Blackrock Slicer -> Wyr'raendor, the Rotcleaver

WoWSims: 930.34 -> 1037.56 DPS, +11.53% simulated together (± 0.04). The single-item gains add up to +9.35%, which is not the same thing.

MythicSim: 941.42 -> 1031.58 DPS, +9.58% simulated together (± 0.04). The single-item gains add up to +7.49%, which is not the same thing.

Set change: Soulforge Armor 6 -> 2 pieces, lost [3 4 6], gained [], kept [2].


## Why

**Wyr'raendor, the Rotcleaver.** Wyr'raendor, the Rotcleaver in place of The Blackrock Slicer changes your simulated DPS by +3.79% (+35.3 DPS) in WoWSims and +2.89% (+27.2 DPS) in MythicSim. It is an upgrade now. It is the best item simulated for this slot. Enchant: carries over Enchant Weapon - Crusader. Limitation: the item has a proc or on-use effect; the result depends on how each engine models it.

**Drazhuul, Harvester of Empires.** Drazhuul, Harvester of Empires in place of The Blackrock Slicer changes your simulated DPS by +3.17% (+29.5 DPS) in WoWSims and +2.43% (+22.9 DPS) in MythicSim. It is an upgrade now. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). Wyr'raendor, the Rotcleaver simulated higher for this slot, so treat this as a temporary upgrade. Enchant: carries over Enchant Weapon - Crusader.

**Mortal King Legguards.** Mortal King Legguards in place of Soulforge Legplates changes your simulated DPS by +1.82% (+16.9 DPS) in WoWSims and +1.56% (+14.7 DPS) in MythicSim. It is an upgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is the best item simulated for this slot. Enchant: carries over Arcanum of Rapidity.

**Undertow Legplates.** Undertow Legplates in place of Soulforge Legplates changes your simulated DPS by +1.27% (+11.8 DPS) in WoWSims and +1.18% (+11.1 DPS) in MythicSim. It is an upgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). Mortal King Legguards simulated higher for this slot, so treat this as a temporary upgrade. Enchant: carries over Arcanum of Rapidity.

**Thaloruun, Crown of the Wild King.** Thaloruun, Crown of the Wild King in place of Soulforge Greathelm changes your simulated DPS by +1.30% (+12.1 DPS) in WoWSims and +0.98% (+9.2 DPS) in MythicSim. It is an upgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). It is the best item simulated for this slot. Enchant: carries over Arcanum of Rapidity.

**Direclaw Greaves.** Direclaw Greaves in place of Soulforge Warboots changes your simulated DPS by +0.93% (+8.6 DPS) in WoWSims and +0.85% (+8.0 DPS) in MythicSim. It is an upgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). It is the best item simulated for this slot. Enchant: carries over Enchant Boots - Greater Agility.

**Band of Fallen Ambition.** Band of Fallen Ambition in place of Channeler's Ring changes your simulated DPS by +0.86% (+8.0 DPS) in WoWSims and +0.74% (+7.0 DPS) in MythicSim. It is an upgrade now. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). It is the best item simulated for this slot.

**Armplates of Dominion.** Armplates of Dominion in place of Soulforge Bracers changes your simulated DPS by +0.67% (+6.2 DPS) in WoWSims and +0.46% (+4.3 DPS) in MythicSim. It is an upgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is the best item simulated for this slot. Enchant: carries over Enchant Bracer - Greater Spellpower.

**Destructive Bindings.** Destructive Bindings in place of Soulforge Bracers changes your simulated DPS by -0.00% (-0.0 DPS) in WoWSims and -0.32% (-3.0 DPS) in MythicSim. The result is not clear enough to call. The engines do not both give a clear answer. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). Enchant: carries over Enchant Bracer - Greater Spellpower.

**Pauldrons of Shattered Summits.** Pauldrons of Shattered Summits in place of Soulforge Spaulders changes your simulated DPS by -0.18% (-1.7 DPS) in WoWSims and -0.78% (-7.3 DPS) in MythicSim. It is a downgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). With your current gear it still simulates lower.

**Worldbreaker Belt.** Worldbreaker Belt in place of Girdle of the Drowned changes your simulated DPS by -0.72% (-6.7 DPS) in WoWSims and -0.72% (-6.8 DPS) in MythicSim. It is a downgrade now. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). With your current gear it still simulates lower.

**Deepburn Mantle.** Deepburn Mantle in place of Soulforge Spaulders changes your simulated DPS by -1.16% (-10.8 DPS) in WoWSims and -1.08% (-10.2 DPS) in MythicSim. It is a downgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number.

**Justice Spaulders.** Justice Spaulders in place of Soulforge Spaulders changes your simulated DPS by -1.22% (-11.4 DPS) in WoWSims and -1.39% (-13.1 DPS) in MythicSim. It is a downgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. Justice Battlegear goes from 0 to 1 pieces; 1 more for the 2-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Limitation: adds a piece of Justice Battlegear (1 worn, next bonus at 2); whether the completed bonus makes it an upgrade needs a multi-item simulation, which this report does not run.

**Justice Spaulders.** Justice Spaulders in place of Soulforge Spaulders changes your simulated DPS by -1.51% (-14.0 DPS) in WoWSims and -1.57% (-14.8 DPS) in MythicSim. It is a downgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. Justice Battlegear goes from 0 to 1 pieces; 1 more for the 2-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Limitation: adds a piece of Justice Battlegear (1 worn, next bonus at 2); whether the completed bonus makes it an upgrade needs a multi-item simulation, which this report does not run.

## Notes

- Percentages are relative to each engine's own baseline. Raw DPS from different engines is never averaged.
- WoWSims and MythicSim share ancestry (MythicSim's combat rules derive from the WoWSims lineage), so agreement is corroboration, not independent proof.
- Baseline and candidates use the same preset, seed and iteration count. A candidate whose difference is not clear after the screening pass is re-run at the refine count.
- personal_bis, temporary_upgrade and near_bis are relative to the candidates simulated in this report only, and to the best configuration evaluated (a greedy pick, verified by one combined simulation). They are not a global optimum.
- Single-item gains do not add up; see bestConfigurationEvaluated for the simulated combined result.
- Thresholds: a difference is clear at 3 standard errors; below 0.10% it is negligible; near-BiS is within 0.25 percentage points of the slot's best.
