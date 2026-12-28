-- Written by the RaidIQ companion. Data only; do not edit. See docs/results-file.md.
RaidIQ_Results = {
  ["characters"] = {
    ["Player-9999-0TEST001"] = {
      ["best"] = {
        ["changes"] = {
          {
            ["from"] = "Soulforge Greathelm",
            ["slot"] = "head",
            ["to"] = "Thaloruun, Crown of the Wild King",
            ["toId"] = 278488,
          },
          {
            ["from"] = "Onyxia Tooth Pendant",
            ["slot"] = "neck",
            ["to"] = "Gorget of Remorse",
            ["toId"] = 278475,
          },
          {
            ["from"] = "Soulforge Breastplate",
            ["slot"] = "chest",
            ["to"] = "Convergence Plate",
            ["toId"] = 278500,
          },
          {
            ["from"] = "Soulforge Bracers",
            ["slot"] = "wrist",
            ["to"] = "Armplates of Dominion",
            ["toId"] = 278685,
          },
          {
            ["from"] = "Huntmaster's Gauntlets",
            ["slot"] = "hands",
            ["to"] = "Talons of the Iron Raven",
            ["toId"] = 279503,
          },
          {
            ["from"] = "Soulforge Legplates",
            ["slot"] = "legs",
            ["to"] = "Mortal King Legguards",
            ["toId"] = 278486,
          },
          {
            ["from"] = "Channeler's Ring",
            ["slot"] = "finger2",
            ["to"] = "Band of Fallen Ambition",
            ["toId"] = 280212,
          },
          {
            ["from"] = "Blackhand's Breadth",
            ["slot"] = "trinket1",
            ["to"] = "Right Tusk of Umbrinoth",
            ["toId"] = 280573,
          },
        },
        ["note"] = "Best configuration evaluated, not a proven optimum: the best clear single-item upgrade in each slot among the candidates simulated, then simulated together as one loadout. Second-best ring and trinket pairings and cross-slot set trade-offs were not searched. MythicSim gave no figure for this combination (unsupported: MythicSim could not prepare the request: {\"prepared\":false,\"refusal\":{\"code\":\"unknown_item\",\"reason\":\"no item with id 280573\"}}).",
        ["pct"] = {
          ["wowsims"] = 5.46,
        },
      },
      ["computedAt"] = "2026-12-28T12:20:56Z",
      ["engines"] = {
        {
          ["baselineDps"] = 930.34,
          ["id"] = "wowsims",
          ["iterations"] = 25000,
          ["name"] = "WoWSims",
          ["stdErr"] = 0.28,
          ["version"] = "3081201d834c",
        },
        {
          ["baselineDps"] = 941.42,
          ["id"] = "mythicsim",
          ["iterations"] = 25000,
          ["name"] = "MythicSim",
          ["stdErr"] = 0.27,
          ["version"] = "forever-rust-prototype-0.1.0 source-a667dce8492bd9fb94269a9f864289cb74006775 git-02a5dd8769c5",
        },
      },
      ["gearHash"] = "abcd1234",
      ["items"] = {
        {
          ["classIds"] = {
            "immediate_upgrade",
            "personal_bis",
          },
          ["classes"] = {
            "Immediate upgrade",
            "Personal BiS",
          },
          ["direction"] = "upgrade",
          ["dps"] = {
            ["mythicsim"] = 14.7,
            ["wowsims"] = 16.9,
          },
          ["enchantNote"] = "carries over Arcanum of Rapidity",
          ["err"] = {
            ["mythicsim"] = 0.09,
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Mortal King Legguards in place of Soulforge Legplates changes your simulated DPS by +1.82% (+16.9 DPS) in WoWSims and +1.56% (+14.7 DPS) in MythicSim. It is an upgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is the best item simulated for this slot. Enchant: carries over Arcanum of Rapidity.",
          ["itemId"] = 278486,
          ["itemLevel"] = 72,
          ["name"] = "Mortal King Legguards",
          ["pct"] = {
            ["mythicsim"] = 1.56,
            ["wowsims"] = 1.82,
          },
          ["replaces"] = "Soulforge Legplates",
          ["replacesId"] = 226972,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "legs",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "confirmed_upgrade",
          ["verdictText"] = "Confirmed upgrade",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "immediate_upgrade",
            "personal_bis",
            "published_bis_candidate",
          },
          ["classes"] = {
            "Immediate upgrade",
            "Personal BiS",
            "Published BiS candidate",
          },
          ["direction"] = "upgrade",
          ["dps"] = {
            ["mythicsim"] = 9.2,
            ["wowsims"] = 12.1,
          },
          ["enchantNote"] = "carries over Arcanum of Rapidity",
          ["err"] = {
            ["mythicsim"] = 0.09,
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Thaloruun, Crown of the Wild King in place of Soulforge Greathelm changes your simulated DPS by +1.30% (+12.1 DPS) in WoWSims and +0.98% (+9.2 DPS) in MythicSim. It is an upgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). It is the best item simulated for this slot. Enchant: carries over Arcanum of Rapidity.",
          ["itemId"] = 278488,
          ["itemLevel"] = 75,
          ["name"] = "Thaloruun, Crown of the Wild King",
          ["pct"] = {
            ["mythicsim"] = 0.98,
            ["wowsims"] = 1.3,
          },
          ["replaces"] = "Soulforge Greathelm",
          ["replacesId"] = 226976,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "head",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "confirmed_upgrade",
          ["verdictText"] = "Confirmed upgrade",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "immediate_upgrade",
            "personal_bis",
            "published_bis_candidate",
          },
          ["classes"] = {
            "Immediate upgrade",
            "Personal BiS",
            "Published BiS candidate",
          },
          ["direction"] = "upgrade",
          ["dps"] = {
            ["mythicsim"] = 7,
            ["wowsims"] = 8,
          },
          ["err"] = {
            ["mythicsim"] = 0.09,
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Band of Fallen Ambition in place of Channeler's Ring changes your simulated DPS by +0.86% (+8.0 DPS) in WoWSims and +0.74% (+7.0 DPS) in MythicSim. It is an upgrade now. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). It is the best item simulated for this slot.",
          ["itemId"] = 280212,
          ["itemLevel"] = 72,
          ["name"] = "Band of Fallen Ambition",
          ["pct"] = {
            ["mythicsim"] = 0.74,
            ["wowsims"] = 0.86,
          },
          ["replaces"] = "Channeler's Ring",
          ["replacesId"] = 272406,
          ["slot"] = "finger2",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "confirmed_upgrade",
          ["verdictText"] = "Confirmed upgrade",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "immediate_upgrade",
            "personal_bis",
          },
          ["classes"] = {
            "Immediate upgrade",
            "Personal BiS",
          },
          ["direction"] = "upgrade",
          ["dps"] = {
            ["mythicsim"] = 4.3,
            ["wowsims"] = 6.2,
          },
          ["enchantNote"] = "carries over Enchant Bracer - Greater Spellpower",
          ["err"] = {
            ["mythicsim"] = 0.09,
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Armplates of Dominion in place of Soulforge Bracers changes your simulated DPS by +0.67% (+6.2 DPS) in WoWSims and +0.46% (+4.3 DPS) in MythicSim. It is an upgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is the best item simulated for this slot. Enchant: carries over Enchant Bracer - Greater Spellpower.",
          ["itemId"] = 278685,
          ["itemLevel"] = 75,
          ["name"] = "Armplates of Dominion",
          ["pct"] = {
            ["mythicsim"] = 0.46,
            ["wowsims"] = 0.67,
          },
          ["replaces"] = "Soulforge Bracers",
          ["replacesId"] = 226970,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "wrist",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "confirmed_upgrade",
          ["verdictText"] = "Confirmed upgrade",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "immediate_upgrade",
            "personal_bis",
            "published_bis_candidate",
          },
          ["classes"] = {
            "Immediate upgrade",
            "Personal BiS",
            "Published BiS candidate",
          },
          ["direction"] = "upgrade",
          ["dps"] = {
            ["mythicsim"] = 3.8,
            ["wowsims"] = 5.5,
          },
          ["enchantNote"] = "carries over Enchant Chest - Stats",
          ["err"] = {
            ["mythicsim"] = 0.09,
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Convergence Plate in place of Soulforge Breastplate changes your simulated DPS by +0.59% (+5.5 DPS) in WoWSims and +0.41% (+3.8 DPS) in MythicSim. It is an upgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is listed in WoWSims Phase 1 Holy Shock preset (wowsims/forever@3081201d834c). It is the best item simulated for this slot. Enchant: carries over Enchant Chest - Stats.",
          ["itemId"] = 278500,
          ["itemLevel"] = 75,
          ["name"] = "Convergence Plate",
          ["pct"] = {
            ["mythicsim"] = 0.41,
            ["wowsims"] = 0.59,
          },
          ["replaces"] = "Soulforge Breastplate",
          ["replacesId"] = 226973,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "chest",
          ["source"] = "drop: Anara Chillwind, Hyjal Summit",
          ["verdict"] = "confirmed_upgrade",
          ["verdictText"] = "Confirmed upgrade",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "immediate_upgrade",
            "personal_bis",
            "published_bis_candidate",
          },
          ["classes"] = {
            "Immediate upgrade",
            "Personal BiS",
            "Published BiS candidate",
          },
          ["direction"] = "upgrade",
          ["dps"] = {
            ["mythicsim"] = 3.2,
            ["wowsims"] = 4.7,
          },
          ["enchantNote"] = "carries over Enchant Gloves - Holy Power",
          ["err"] = {
            ["mythicsim"] = 0.09,
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Talons of the Iron Raven in place of Huntmaster's Gauntlets changes your simulated DPS by +0.51% (+4.7 DPS) in WoWSims and +0.34% (+3.2 DPS) in MythicSim. It is an upgrade now. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). It is the best item simulated for this slot. Enchant: carries over Enchant Gloves - Holy Power.",
          ["itemId"] = 279503,
          ["itemLevel"] = 75,
          ["name"] = "Talons of the Iron Raven",
          ["pct"] = {
            ["mythicsim"] = 0.34,
            ["wowsims"] = 0.51,
          },
          ["replaces"] = "Huntmaster's Gauntlets",
          ["replacesId"] = 278277,
          ["slot"] = "hands",
          ["source"] = "drop: Cache of the Warden, The Barrow Deeps",
          ["verdict"] = "confirmed_upgrade",
          ["verdictText"] = "Confirmed upgrade",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "immediate_upgrade",
            "personal_bis",
          },
          ["classes"] = {
            "Immediate upgrade",
            "Personal BiS",
          },
          ["direction"] = "upgrade",
          ["dps"] = {
            ["mythicsim"] = 3,
            ["wowsims"] = 3.8,
          },
          ["enchantNote"] = "carries over Enchant Necklace - Spell Power",
          ["err"] = {
            ["mythicsim"] = 0.09,
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Gorget of Remorse in place of Onyxia Tooth Pendant changes your simulated DPS by +0.40% (+3.8 DPS) in WoWSims and +0.32% (+3.0 DPS) in MythicSim. It is an upgrade now. It is the best item simulated for this slot. Enchant: carries over Enchant Necklace - Spell Power.",
          ["itemId"] = 278475,
          ["itemLevel"] = 72,
          ["name"] = "Gorget of Remorse",
          ["pct"] = {
            ["mythicsim"] = 0.32,
            ["wowsims"] = 0.4,
          },
          ["replaces"] = "Onyxia Tooth Pendant",
          ["replacesId"] = 18404,
          ["slot"] = "neck",
          ["source"] = "drop: Nythus the Dreambound, Hyjal Summit",
          ["verdict"] = "confirmed_upgrade",
          ["verdictText"] = "Confirmed upgrade",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "future_set_progression",
          },
          ["classes"] = {
            "Future set progression",
          },
          ["direction"] = "unclear",
          ["dps"] = {
            ["mythicsim"] = 0.9,
            ["wowsims"] = 3.8,
          },
          ["enchantNote"] = "carries over Enchant Chest - Stats",
          ["err"] = {
            ["mythicsim"] = 0.04,
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Justice Breastplate in place of Soulforge Breastplate changes your simulated DPS by +0.41% (+3.8 DPS) in WoWSims and +0.10% (+0.9 DPS) in MythicSim. The result is not clear enough to call. The engines do not both give a clear answer. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. Justice Battlegear goes from 0 to 1 pieces; 1 more for the 2-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Chest - Stats.",
          ["itemId"] = 280928,
          ["itemLevel"] = 72,
          ["name"] = "Justice Breastplate",
          ["pct"] = {
            ["mythicsim"] = 0.1,
            ["wowsims"] = 0.41,
          },
          ["replaces"] = "Soulforge Breastplate",
          ["replacesId"] = 226973,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece; Justice Battlegear 0 to 1",
          ["slot"] = "chest",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "insufficient_confidence",
          ["verdictText"] = "Not enough confidence",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "immediate_upgrade",
            "personal_bis",
          },
          ["classes"] = {
            "Immediate upgrade",
            "Personal BiS",
          },
          ["direction"] = "upgrade",
          ["dps"] = {
            ["wowsims"] = 2.1,
          },
          ["err"] = {
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "Right Tusk of Umbrinoth in place of Blackhand's Breadth changes your simulated DPS by +0.23% (+2.1 DPS) in WoWSims. It is an upgrade now. Only one engine was available, so this is not cross-checked. It is the best item simulated for this slot.",
          ["itemId"] = 280573,
          ["itemLevel"] = 72,
          ["name"] = "Right Tusk of Umbrinoth",
          ["pct"] = {
            ["wowsims"] = 0.23,
          },
          ["replaces"] = "Blackhand's Breadth",
          ["replacesId"] = 13965,
          ["slot"] = "trinket1",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "immediate_upgrade",
            "temporary_upgrade",
          },
          ["classes"] = {
            "Immediate upgrade",
            "Temporary upgrade",
          },
          ["direction"] = "upgrade",
          ["dps"] = {
            ["mythicsim"] = 1.4,
            ["wowsims"] = 2.1,
          },
          ["enchantNote"] = "carries over Arcanum of Rapidity",
          ["err"] = {
            ["mythicsim"] = 0.04,
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "Justice Leggings in place of Soulforge Legplates changes your simulated DPS by +0.23% (+2.1 DPS) in WoWSims and +0.15% (+1.4 DPS) in MythicSim. It is an upgrade now. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. Justice Battlegear goes from 0 to 1 pieces; 1 more for the 2-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Mortal King Legguards simulated higher for this slot, so treat this as a temporary upgrade. Enchant: carries over Arcanum of Rapidity.",
          ["itemId"] = 280927,
          ["itemLevel"] = 72,
          ["name"] = "Justice Leggings",
          ["pct"] = {
            ["mythicsim"] = 0.15,
            ["wowsims"] = 0.23,
          },
          ["replaces"] = "Soulforge Legplates",
          ["replacesId"] = 226972,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece; Justice Battlegear 0 to 1",
          ["slot"] = "legs",
          ["source"] = "drop: Cache of the Warden, The Barrow Deeps",
          ["verdict"] = "confirmed_upgrade",
          ["verdictText"] = "Confirmed upgrade",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "immediate_upgrade",
            "temporary_upgrade",
          },
          ["classes"] = {
            "Immediate upgrade",
            "Temporary upgrade",
          },
          ["direction"] = "upgrade",
          ["dps"] = {
            ["mythicsim"] = 1.8,
            ["wowsims"] = 1.5,
          },
          ["err"] = {
            ["mythicsim"] = 0.04,
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "Signet of Darkhallow in place of Channeler's Ring changes your simulated DPS by +0.16% (+1.5 DPS) in WoWSims and +0.19% (+1.8 DPS) in MythicSim. It is an upgrade now. Band of Fallen Ambition simulated higher for this slot, so treat this as a temporary upgrade.",
          ["itemId"] = 278981,
          ["itemLevel"] = 72,
          ["name"] = "Signet of Darkhallow",
          ["pct"] = {
            ["mythicsim"] = 0.19,
            ["wowsims"] = 0.16,
          },
          ["replaces"] = "Channeler's Ring",
          ["replacesId"] = 272406,
          ["slot"] = "finger2",
          ["source"] = "drop: Cache of the Warden, The Barrow Deeps",
          ["verdict"] = "confirmed_upgrade",
          ["verdictText"] = "Confirmed upgrade",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "immediate_upgrade",
            "temporary_upgrade",
            "near_bis",
            "published_bis_candidate",
          },
          ["classes"] = {
            "Immediate upgrade",
            "Temporary upgrade",
            "Near-BiS",
            "Published BiS candidate",
          },
          ["direction"] = "upgrade",
          ["dps"] = {
            ["mythicsim"] = 1.3,
            ["wowsims"] = 1.5,
          },
          ["enchantNote"] = "carries over Enchant Necklace - Spell Power",
          ["err"] = {
            ["mythicsim"] = 0.04,
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "Locket of Forbidden Love in place of Onyxia Tooth Pendant changes your simulated DPS by +0.16% (+1.5 DPS) in WoWSims and +0.14% (+1.3 DPS) in MythicSim. It is an upgrade now. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). Gorget of Remorse simulated higher for this slot, so treat this as a temporary upgrade. Enchant: carries over Enchant Necklace - Spell Power.",
          ["itemId"] = 279498,
          ["itemLevel"] = 75,
          ["name"] = "Locket of Forbidden Love",
          ["pct"] = {
            ["mythicsim"] = 0.14,
            ["wowsims"] = 0.16,
          },
          ["replaces"] = "Onyxia Tooth Pendant",
          ["replacesId"] = 18404,
          ["slot"] = "neck",
          ["source"] = "drop: Darlissa, The Barrow Deeps",
          ["verdict"] = "confirmed_upgrade",
          ["verdictText"] = "Confirmed upgrade",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "published_bis_candidate",
          },
          ["classes"] = {
            "Published BiS candidate",
          },
          ["direction"] = "unclear",
          ["dps"] = {
            ["mythicsim"] = -1,
            ["wowsims"] = 2.1,
          },
          ["enchantNote"] = "carries over Enchant Chest - Stats",
          ["err"] = {
            ["mythicsim"] = 0.04,
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "Warplate of Burden in place of Soulforge Breastplate changes your simulated DPS by +0.23% (+2.1 DPS) in WoWSims and -0.11% (-1.0 DPS) in MythicSim. The result is not clear enough to call. The engines do not both give a clear answer. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). Enchant: carries over Enchant Chest - Stats.",
          ["itemId"] = 278452,
          ["itemLevel"] = 72,
          ["name"] = "Warplate of Burden",
          ["pct"] = {
            ["mythicsim"] = -0.11,
            ["wowsims"] = 0.23,
          },
          ["replaces"] = "Soulforge Breastplate",
          ["replacesId"] = 226973,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "chest",
          ["source"] = "drop: Nythus the Dreambound, Hyjal Summit",
          ["verdict"] = "insufficient_confidence",
          ["verdictText"] = "Not enough confidence",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "not_evaluated",
          },
          ["classes"] = {
            "Not yet evaluated",
          },
          ["direction"] = "negligible",
          ["dps"] = {
            ["mythicsim"] = -0.2,
            ["wowsims"] = 0.7,
          },
          ["enchantNote"] = "carries over Enchant Bracer - Greater Spellpower",
          ["err"] = {
            ["mythicsim"] = 0.04,
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "Bracers of Borrowed Power in place of Soulforge Bracers changes your simulated DPS by +0.08% (+0.7 DPS) in WoWSims and -0.02% (-0.2 DPS) in MythicSim. The difference is too small to matter. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Bracer - Greater Spellpower.",
          ["itemId"] = 280211,
          ["itemLevel"] = 72,
          ["name"] = "Bracers of Borrowed Power",
          ["pct"] = {
            ["mythicsim"] = -0.02,
            ["wowsims"] = 0.08,
          },
          ["replaces"] = "Soulforge Bracers",
          ["replacesId"] = 226970,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "wrist",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "negligible",
          ["verdictText"] = "Negligible difference",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "not_evaluated",
          },
          ["classes"] = {
            "Not yet evaluated",
          },
          ["direction"] = "negligible",
          ["dps"] = {
            ["mythicsim"] = 0.6,
            ["wowsims"] = -0.3,
          },
          ["enchantNote"] = "carries over Enchant Necklace - Spell Power",
          ["err"] = {
            ["mythicsim"] = 0.04,
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "King's Covenant in place of Onyxia Tooth Pendant changes your simulated DPS by -0.03% (-0.3 DPS) in WoWSims and +0.06% (+0.6 DPS) in MythicSim. The difference is too small to matter. Enchant: carries over Enchant Necklace - Spell Power.",
          ["itemId"] = 278495,
          ["itemLevel"] = 72,
          ["name"] = "King's Covenant",
          ["pct"] = {
            ["mythicsim"] = 0.06,
            ["wowsims"] = -0.03,
          },
          ["replaces"] = "Onyxia Tooth Pendant",
          ["replacesId"] = 18404,
          ["slot"] = "neck",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "negligible",
          ["verdictText"] = "Negligible difference",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "not_evaluated",
          },
          ["classes"] = {
            "Not yet evaluated",
          },
          ["direction"] = "negligible",
          ["dps"] = {
            ["mythicsim"] = -0.2,
            ["wowsims"] = 0.4,
          },
          ["err"] = {
            ["mythicsim"] = 0.04,
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "Warbelt of the Wildlord in place of Girdle of the Drowned changes your simulated DPS by +0.05% (+0.4 DPS) in WoWSims and -0.02% (-0.2 DPS) in MythicSim. The difference is too small to matter.",
          ["itemId"] = 279497,
          ["itemLevel"] = 75,
          ["name"] = "Warbelt of the Wildlord",
          ["pct"] = {
            ["mythicsim"] = -0.02,
            ["wowsims"] = 0.05,
          },
          ["replaces"] = "Girdle of the Drowned",
          ["replacesId"] = 278424,
          ["slot"] = "waist",
          ["source"] = "drop: Elder Tangleclaw, The Barrow Deeps",
          ["verdict"] = "negligible",
          ["verdictText"] = "Negligible difference",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "not_evaluated",
          },
          ["classes"] = {
            "Not yet evaluated",
          },
          ["direction"] = "negligible",
          ["dps"] = {
            ["mythicsim"] = -0.7,
            ["wowsims"] = -0.8,
          },
          ["enchantNote"] = "carries over Enchant Bracer - Greater Spellpower",
          ["err"] = {
            ["mythicsim"] = 0.04,
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "Vambraces of Echoing Stone in place of Soulforge Bracers changes your simulated DPS by -0.08% (-0.8 DPS) in WoWSims and -0.07% (-0.7 DPS) in MythicSim. The difference is too small to matter. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Bracer - Greater Spellpower.",
          ["itemId"] = 279494,
          ["itemLevel"] = 75,
          ["name"] = "Vambraces of Echoing Stone",
          ["pct"] = {
            ["mythicsim"] = -0.07,
            ["wowsims"] = -0.08,
          },
          ["replaces"] = "Soulforge Bracers",
          ["replacesId"] = 226970,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "wrist",
          ["source"] = "drop: Amethrax, The Barrow Deeps",
          ["verdict"] = "negligible",
          ["verdictText"] = "Negligible difference",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "not_evaluated",
          },
          ["classes"] = {
            "Not yet evaluated",
          },
          ["direction"] = "negligible",
          ["dps"] = {
            ["mythicsim"] = -1.1,
            ["wowsims"] = -0.8,
          },
          ["err"] = {
            ["mythicsim"] = 0.04,
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "Band of the Bound Wyrm in place of Channeler's Ring changes your simulated DPS by -0.09% (-0.8 DPS) in WoWSims and -0.12% (-1.1 DPS) in MythicSim. The difference is too small to matter.",
          ["itemId"] = 278395,
          ["itemLevel"] = 72,
          ["name"] = "Band of the Bound Wyrm",
          ["pct"] = {
            ["mythicsim"] = -0.12,
            ["wowsims"] = -0.09,
          },
          ["replaces"] = "Channeler's Ring",
          ["replacesId"] = 272406,
          ["slot"] = "finger2",
          ["source"] = "drop: Nythus the Dreambound, Hyjal Summit",
          ["verdict"] = "negligible",
          ["verdictText"] = "Negligible difference",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "not_evaluated",
          },
          ["classes"] = {
            "Not yet evaluated",
          },
          ["direction"] = "unclear",
          ["dps"] = {
            ["mythicsim"] = -2.8,
            ["wowsims"] = 0.3,
          },
          ["err"] = {
            ["mythicsim"] = 0.09,
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "Pit Lord Pauldrons in place of Soulforge Spaulders changes your simulated DPS by +0.04% (+0.3 DPS) in WoWSims and -0.30% (-2.8 DPS) in MythicSim. The result is not clear enough to call. The engines do not both give a clear answer. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number.",
          ["itemId"] = 278613,
          ["itemLevel"] = 72,
          ["name"] = "Pit Lord Pauldrons",
          ["pct"] = {
            ["mythicsim"] = -0.3,
            ["wowsims"] = 0.04,
          },
          ["replaces"] = "Soulforge Spaulders",
          ["replacesId"] = 226969,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "shoulder",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "insufficient_confidence",
          ["verdictText"] = "Not enough confidence",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -1.4,
          },
          ["enchantNote"] = "carries over Enchant Boots - Greater Agility",
          ["err"] = {
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "Blackthorne Boots in place of Soulforge Warboots changes your simulated DPS by -0.15% (-1.4 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Boots - Greater Agility.",
          ["itemId"] = 278501,
          ["itemLevel"] = 75,
          ["name"] = "Blackthorne Boots",
          ["pct"] = {
            ["wowsims"] = -0.15,
          },
          ["replaces"] = "Soulforge Warboots",
          ["replacesId"] = 226974,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "feet",
          ["source"] = "drop: Elder Minderel, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "published_bis_candidate",
          },
          ["classes"] = {
            "Published BiS candidate",
          },
          ["direction"] = "unclear",
          ["dps"] = {
            ["mythicsim"] = -3,
            ["wowsims"] = 0,
          },
          ["enchantNote"] = "carries over Enchant Bracer - Greater Spellpower",
          ["err"] = {
            ["mythicsim"] = 0.09,
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "Destructive Bindings in place of Soulforge Bracers changes your simulated DPS by -0.00% (-0.0 DPS) in WoWSims and -0.32% (-3.0 DPS) in MythicSim. The result is not clear enough to call. The engines do not both give a clear answer. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). Enchant: carries over Enchant Bracer - Greater Spellpower.",
          ["itemId"] = 278948,
          ["itemLevel"] = 72,
          ["name"] = "Destructive Bindings",
          ["pct"] = {
            ["mythicsim"] = -0.32,
            ["wowsims"] = 0,
          },
          ["replaces"] = "Soulforge Bracers",
          ["replacesId"] = 226970,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "wrist",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "insufficient_confidence",
          ["verdictText"] = "Not enough confidence",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
            "published_bis_candidate",
          },
          ["classes"] = {
            "Current downgrade",
            "Published BiS candidate",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -1.7,
          },
          ["err"] = {
            ["wowsims"] = 0.04,
          },
          ["explanation"] = "Pauldrons of Shattered Summits in place of Soulforge Spaulders changes your simulated DPS by -0.18% (-1.7 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). With your current gear it still simulates lower.",
          ["itemId"] = 278915,
          ["itemLevel"] = 72,
          ["name"] = "Pauldrons of Shattered Summits",
          ["pct"] = {
            ["wowsims"] = -0.18,
          },
          ["replaces"] = "Soulforge Spaulders",
          ["replacesId"] = 226969,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "shoulder",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -3.2,
          },
          ["enchantNote"] = "carries over Arcanum of Rapidity",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Legwraps of Gathering Flame in place of Soulforge Legplates changes your simulated DPS by -0.35% (-3.2 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Arcanum of Rapidity.",
          ["itemId"] = 278970,
          ["itemLevel"] = 72,
          ["name"] = "Legwraps of Gathering Flame",
          ["pct"] = {
            ["wowsims"] = -0.35,
          },
          ["replaces"] = "Soulforge Legplates",
          ["replacesId"] = 226972,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "legs",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -3.6,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Ring of Root and Star in place of Channeler's Ring changes your simulated DPS by -0.38% (-3.6 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked.",
          ["itemId"] = 278506,
          ["itemLevel"] = 75,
          ["name"] = "Ring of Root and Star",
          ["pct"] = {
            ["wowsims"] = -0.38,
          },
          ["replaces"] = "Channeler's Ring",
          ["replacesId"] = 272406,
          ["slot"] = "finger2",
          ["source"] = "drop: Council of Thorns, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -4.4,
          },
          ["enchantNote"] = "carries over Enchant Necklace - Spell Power",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Hunter's Trophy in place of Onyxia Tooth Pendant changes your simulated DPS by -0.47% (-4.4 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Enchant: carries over Enchant Necklace - Spell Power.",
          ["itemId"] = 278980,
          ["itemLevel"] = 72,
          ["name"] = "Hunter's Trophy",
          ["pct"] = {
            ["wowsims"] = -0.47,
          },
          ["replaces"] = "Onyxia Tooth Pendant",
          ["replacesId"] = 18404,
          ["slot"] = "neck",
          ["source"] = "drop: Cache of the Warden, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -5.6,
          },
          ["enchantNote"] = "carries over Enchant Bracer - Greater Spellpower",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Bracers of Unending Watch in place of Soulforge Bracers changes your simulated DPS by -0.60% (-5.6 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Bracer - Greater Spellpower.",
          ["itemId"] = 278978,
          ["itemLevel"] = 72,
          ["name"] = "Bracers of Unending Watch",
          ["pct"] = {
            ["wowsims"] = -0.6,
          },
          ["replaces"] = "Soulforge Bracers",
          ["replacesId"] = 226970,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "wrist",
          ["source"] = "drop: Cache of the Warden, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -5.6,
          },
          ["enchantNote"] = "carries over Enchant Cloak - Agility",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Drape of the Black March in place of Arcanoweave Cloak changes your simulated DPS by -0.61% (-5.6 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Enchant: carries over Enchant Cloak - Agility.",
          ["itemId"] = 278917,
          ["itemLevel"] = 72,
          ["name"] = "Drape of the Black March",
          ["pct"] = {
            ["wowsims"] = -0.61,
          },
          ["replaces"] = "Arcanoweave Cloak",
          ["replacesId"] = 272411,
          ["slot"] = "back",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -5.7,
          },
          ["enchantNote"] = "carries over Enchant Bracer - Greater Spellpower",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Kindred Bands in place of Soulforge Bracers changes your simulated DPS by -0.62% (-5.7 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Bracer - Greater Spellpower.",
          ["itemId"] = 278499,
          ["itemLevel"] = 75,
          ["name"] = "Kindred Bands",
          ["pct"] = {
            ["wowsims"] = -0.62,
          },
          ["replaces"] = "Soulforge Bracers",
          ["replacesId"] = 226970,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "wrist",
          ["source"] = "drop: Sylvestris Dusksong, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -5.8,
          },
          ["enchantNote"] = "carries over Enchant Boots - Greater Agility",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Boots of Emerald Lightning in place of Soulforge Warboots changes your simulated DPS by -0.62% (-5.8 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Boots - Greater Agility.",
          ["itemId"] = 278444,
          ["itemLevel"] = 72,
          ["name"] = "Boots of Emerald Lightning",
          ["pct"] = {
            ["wowsims"] = -0.62,
          },
          ["replaces"] = "Soulforge Warboots",
          ["replacesId"] = 226974,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "feet",
          ["source"] = "drop: Nythus the Dreambound, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
            "published_bis_candidate",
          },
          ["classes"] = {
            "Current downgrade",
            "Published BiS candidate",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -6.7,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Worldbreaker Belt in place of Girdle of the Drowned changes your simulated DPS by -0.72% (-6.7 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. It is listed in WoWSims Phase 1 Unsealed Wrath preset (wowsims/forever@3081201d834c). With your current gear it still simulates lower.",
          ["itemId"] = 278989,
          ["itemLevel"] = 72,
          ["name"] = "Worldbreaker Belt",
          ["pct"] = {
            ["wowsims"] = -0.72,
          },
          ["replaces"] = "Girdle of the Drowned",
          ["replacesId"] = 278424,
          ["slot"] = "waist",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -7.6,
          },
          ["enchantNote"] = "carries over Enchant Bracer - Greater Spellpower",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Nightwarden Bindings in place of Soulforge Bracers changes your simulated DPS by -0.82% (-7.6 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Bracer - Greater Spellpower.",
          ["itemId"] = 278977,
          ["itemLevel"] = 72,
          ["name"] = "Nightwarden Bindings",
          ["pct"] = {
            ["wowsims"] = -0.82,
          },
          ["replaces"] = "Soulforge Bracers",
          ["replacesId"] = 226970,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "wrist",
          ["source"] = "drop: Cache of the Warden, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -7.6,
          },
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Left Tusk of Umbrinoth in place of Blackhand's Breadth changes your simulated DPS by -0.82% (-7.6 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked.",
          ["itemId"] = 278990,
          ["itemLevel"] = 72,
          ["name"] = "Left Tusk of Umbrinoth",
          ["pct"] = {
            ["wowsims"] = -0.82,
          },
          ["replaces"] = "Blackhand's Breadth",
          ["replacesId"] = 13965,
          ["slot"] = "trinket1",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -7.7,
          },
          ["enchantNote"] = "carries over Enchant Gloves - Holy Power",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Starbreaker Gauntlets in place of Huntmaster's Gauntlets changes your simulated DPS by -0.83% (-7.7 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Enchant: carries over Enchant Gloves - Holy Power.",
          ["itemId"] = 278496,
          ["itemLevel"] = 75,
          ["name"] = "Starbreaker Gauntlets",
          ["pct"] = {
            ["wowsims"] = -0.83,
          },
          ["replaces"] = "Huntmaster's Gauntlets",
          ["replacesId"] = 278277,
          ["slot"] = "hands",
          ["source"] = "drop: Bandalar, Summit Guardian, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -8.3,
          },
          ["enchantNote"] = "carries over Enchant Bracer - Greater Spellpower",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Bracers of the Unmade King in place of Soulforge Bracers changes your simulated DPS by -0.89% (-8.3 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Bracer - Greater Spellpower.",
          ["itemId"] = 280208,
          ["itemLevel"] = 72,
          ["name"] = "Bracers of the Unmade King",
          ["pct"] = {
            ["wowsims"] = -0.89,
          },
          ["replaces"] = "Soulforge Bracers",
          ["replacesId"] = 226970,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "wrist",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -8.5,
          },
          ["enchantNote"] = "carries over Enchant Gloves - Holy Power",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Gloves of Stolen Divinity in place of Huntmaster's Gauntlets changes your simulated DPS by -0.91% (-8.5 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Enchant: carries over Enchant Gloves - Holy Power.",
          ["itemId"] = 280209,
          ["itemLevel"] = 72,
          ["name"] = "Gloves of Stolen Divinity",
          ["pct"] = {
            ["wowsims"] = -0.91,
          },
          ["replaces"] = "Huntmaster's Gauntlets",
          ["replacesId"] = 278277,
          ["slot"] = "hands",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
            "future_set_progression",
          },
          ["classes"] = {
            "Current downgrade",
            "Future set progression",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -8.7,
          },
          ["enchantNote"] = "carries over Arcanum of Rapidity",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Justice Legplates in place of Soulforge Legplates changes your simulated DPS by -0.94% (-8.7 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. Justice Armor goes from 0 to 1 pieces; 1 more for the 2-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Arcanum of Rapidity.",
          ["itemId"] = 280933,
          ["itemLevel"] = 72,
          ["name"] = "Justice Legplates",
          ["pct"] = {
            ["wowsims"] = -0.94,
          },
          ["replaces"] = "Soulforge Legplates",
          ["replacesId"] = 226972,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece; Justice Armor 0 to 1",
          ["slot"] = "legs",
          ["source"] = "drop: Cache of the Warden, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -8.7,
          },
          ["enchantNote"] = "carries over Enchant Bracer - Greater Spellpower",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Sky-Shorn Bracers in place of Soulforge Bracers changes your simulated DPS by -0.94% (-8.7 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Bracer - Greater Spellpower.",
          ["itemId"] = 278473,
          ["itemLevel"] = 72,
          ["name"] = "Sky-Shorn Bracers",
          ["pct"] = {
            ["wowsims"] = -0.94,
          },
          ["replaces"] = "Soulforge Bracers",
          ["replacesId"] = 226970,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "wrist",
          ["source"] = "drop: Nythus the Dreambound, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -8.8,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Mantle of Malignant Ascension in place of Soulforge Spaulders changes your simulated DPS by -0.95% (-8.8 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number.",
          ["itemId"] = 279482,
          ["itemLevel"] = 72,
          ["name"] = "Mantle of Malignant Ascension",
          ["pct"] = {
            ["wowsims"] = -0.95,
          },
          ["replaces"] = "Soulforge Spaulders",
          ["replacesId"] = 226969,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "shoulder",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -9.1,
          },
          ["enchantNote"] = "carries over Enchant Bracer - Greater Spellpower",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Dream Prison Shackles in place of Soulforge Bracers changes your simulated DPS by -0.97% (-9.1 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Bracer - Greater Spellpower.",
          ["itemId"] = 278507,
          ["itemLevel"] = 75,
          ["name"] = "Dream Prison Shackles",
          ["pct"] = {
            ["wowsims"] = -0.97,
          },
          ["replaces"] = "Soulforge Bracers",
          ["replacesId"] = 226970,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "wrist",
          ["source"] = "drop: Nythus the Dreambound, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -9.1,
          },
          ["enchantNote"] = "carries over Enchant Chest - Stats",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Ritualforged Breastplate in place of Soulforge Breastplate changes your simulated DPS by -0.98% (-9.1 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Chest - Stats.",
          ["itemId"] = 280210,
          ["itemLevel"] = 72,
          ["name"] = "Ritualforged Breastplate",
          ["pct"] = {
            ["wowsims"] = -0.98,
          },
          ["replaces"] = "Soulforge Breastplate",
          ["replacesId"] = 226973,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "chest",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -9.3,
          },
          ["enchantNote"] = "carries over Enchant Boots - Greater Agility",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Footpads of Final Judgment in place of Soulforge Warboots changes your simulated DPS by -1.00% (-9.3 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Boots - Greater Agility.",
          ["itemId"] = 278976,
          ["itemLevel"] = 72,
          ["name"] = "Footpads of Final Judgment",
          ["pct"] = {
            ["wowsims"] = -1,
          },
          ["replaces"] = "Soulforge Warboots",
          ["replacesId"] = 226974,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "feet",
          ["source"] = "drop: Cache of the Warden, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -9.5,
          },
          ["enchantNote"] = "carries over Enchant Boots - Greater Agility",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Boots of Hidden Tracks in place of Soulforge Warboots changes your simulated DPS by -1.02% (-9.5 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Boots - Greater Agility.",
          ["itemId"] = 278503,
          ["itemLevel"] = 75,
          ["name"] = "Boots of Hidden Tracks",
          ["pct"] = {
            ["wowsims"] = -1.02,
          },
          ["replaces"] = "Soulforge Warboots",
          ["replacesId"] = 226974,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "feet",
          ["source"] = "drop: Old Gloomlurker, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -9.6,
          },
          ["enchantNote"] = "carries over Enchant Cloak - Agility",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Cloak of Wild Majesty in place of Arcanoweave Cloak changes your simulated DPS by -1.03% (-9.6 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Enchant: carries over Enchant Cloak - Agility.",
          ["itemId"] = 280205,
          ["itemLevel"] = 72,
          ["name"] = "Cloak of Wild Majesty",
          ["pct"] = {
            ["wowsims"] = -1.03,
          },
          ["replaces"] = "Arcanoweave Cloak",
          ["replacesId"] = 272411,
          ["slot"] = "back",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
            "future_set_progression",
          },
          ["classes"] = {
            "Current downgrade",
            "Future set progression",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -9.9,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Bark of the Scale in place of Blackhand's Breadth changes your simulated DPS by -1.06% (-9.9 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Scale of the Gods goes from 0 to 1 pieces; 1 more for the 2-piece bonus.",
          ["itemId"] = 278476,
          ["itemLevel"] = 72,
          ["name"] = "Bark of the Scale",
          ["pct"] = {
            ["wowsims"] = -1.06,
          },
          ["replaces"] = "Blackhand's Breadth",
          ["replacesId"] = 13965,
          ["setChange"] = "Scale of the Gods 0 to 1",
          ["slot"] = "trinket1",
          ["source"] = "drop: Nythus the Dreambound, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -9.9,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Wild God's Favor in place of Blackhand's Breadth changes your simulated DPS by -1.06% (-9.9 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked.",
          ["itemId"] = 278487,
          ["itemLevel"] = 72,
          ["name"] = "Wild God's Favor",
          ["pct"] = {
            ["wowsims"] = -1.06,
          },
          ["replaces"] = "Blackhand's Breadth",
          ["replacesId"] = 13965,
          ["slot"] = "trinket1",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -9.9,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Wild God's Blessing in place of Blackhand's Breadth changes your simulated DPS by -1.06% (-9.9 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked.",
          ["itemId"] = 291869,
          ["itemLevel"] = 72,
          ["name"] = "Wild God's Blessing",
          ["pct"] = {
            ["wowsims"] = -1.06,
          },
          ["replaces"] = "Blackhand's Breadth",
          ["replacesId"] = 13965,
          ["slot"] = "trinket1",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -9.9,
          },
          ["enchantNote"] = "carries over Enchant Boots - Greater Agility",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Broodweaver's Sabatons in place of Soulforge Warboots changes your simulated DPS by -1.07% (-9.9 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Boots - Greater Agility.",
          ["itemId"] = 279496,
          ["itemLevel"] = 75,
          ["name"] = "Broodweaver's Sabatons",
          ["pct"] = {
            ["wowsims"] = -1.07,
          },
          ["replaces"] = "Soulforge Warboots",
          ["replacesId"] = 226974,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "feet",
          ["source"] = "drop: Khalith the Dreadspinner, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -10,
          },
          ["enchantNote"] = "carries over Enchant Bracer - Greater Spellpower",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Stillwind's Bindings in place of Soulforge Bracers changes your simulated DPS by -1.08% (-10.0 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Bracer - Greater Spellpower.",
          ["itemId"] = 278502,
          ["itemLevel"] = 75,
          ["name"] = "Stillwind's Bindings",
          ["pct"] = {
            ["wowsims"] = -1.08,
          },
          ["replaces"] = "Soulforge Bracers",
          ["replacesId"] = 226970,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "wrist",
          ["source"] = "drop: Tracker Stillwind, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -10.4,
          },
          ["enchantNote"] = "carries over Enchant Gloves - Holy Power",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Grips of Tortured Worlds in place of Huntmaster's Gauntlets changes your simulated DPS by -1.12% (-10.4 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Enchant: carries over Enchant Gloves - Holy Power.",
          ["itemId"] = 278923,
          ["itemLevel"] = 72,
          ["name"] = "Grips of Tortured Worlds",
          ["pct"] = {
            ["wowsims"] = -1.12,
          },
          ["replaces"] = "Huntmaster's Gauntlets",
          ["replacesId"] = 278277,
          ["slot"] = "hands",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -10.4,
          },
          ["enchantNote"] = "carries over Enchant Gloves - Holy Power",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Mooncrusher Handguards in place of Huntmaster's Gauntlets changes your simulated DPS by -1.12% (-10.4 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Enchant: carries over Enchant Gloves - Holy Power.",
          ["itemId"] = 278924,
          ["itemLevel"] = 72,
          ["name"] = "Mooncrusher Handguards",
          ["pct"] = {
            ["wowsims"] = -1.12,
          },
          ["replaces"] = "Huntmaster's Gauntlets",
          ["replacesId"] = 278277,
          ["slot"] = "hands",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -10.7,
          },
          ["enchantNote"] = "carries over Enchant Gloves - Holy Power",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Gloves of Bitter Service in place of Huntmaster's Gauntlets changes your simulated DPS by -1.15% (-10.7 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Enchant: carries over Enchant Gloves - Holy Power.",
          ["itemId"] = 278464,
          ["itemLevel"] = 72,
          ["name"] = "Gloves of Bitter Service",
          ["pct"] = {
            ["wowsims"] = -1.15,
          },
          ["replaces"] = "Huntmaster's Gauntlets",
          ["replacesId"] = 278277,
          ["slot"] = "hands",
          ["source"] = "drop: Nythus the Dreambound, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -10.8,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Deepburn Mantle in place of Soulforge Spaulders changes your simulated DPS by -1.16% (-10.8 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number.",
          ["itemId"] = 278946,
          ["itemLevel"] = 72,
          ["name"] = "Deepburn Mantle",
          ["pct"] = {
            ["wowsims"] = -1.16,
          },
          ["replaces"] = "Soulforge Spaulders",
          ["replacesId"] = 226969,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "shoulder",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -11.3,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Darklash Girdle in place of Girdle of the Drowned changes your simulated DPS by -1.22% (-11.3 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked.",
          ["itemId"] = 278951,
          ["itemLevel"] = 72,
          ["name"] = "Darklash Girdle",
          ["pct"] = {
            ["wowsims"] = -1.22,
          },
          ["replaces"] = "Girdle of the Drowned",
          ["replacesId"] = 278424,
          ["slot"] = "waist",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -11.3,
          },
          ["enchantNote"] = "carries over Enchant Chest - Stats",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Dreambound Husk in place of Soulforge Breastplate changes your simulated DPS by -1.22% (-11.3 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Chest - Stats.",
          ["itemId"] = 278429,
          ["itemLevel"] = 72,
          ["name"] = "Dreambound Husk",
          ["pct"] = {
            ["wowsims"] = -1.22,
          },
          ["replaces"] = "Soulforge Breastplate",
          ["replacesId"] = 226973,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "chest",
          ["source"] = "drop: Nythus the Dreambound, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -11.6,
          },
          ["enchantNote"] = "carries over Arcanum of Rapidity",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Chaps of Faded Reverie in place of Soulforge Legplates changes your simulated DPS by -1.25% (-11.6 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Arcanum of Rapidity.",
          ["itemId"] = 278408,
          ["itemLevel"] = 72,
          ["name"] = "Chaps of Faded Reverie",
          ["pct"] = {
            ["wowsims"] = -1.25,
          },
          ["replaces"] = "Soulforge Legplates",
          ["replacesId"] = 226972,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "legs",
          ["source"] = "drop: Nythus the Dreambound, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
            "future_set_progression",
          },
          ["classes"] = {
            "Current downgrade",
            "Future set progression",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -12,
          },
          ["enchantNote"] = "carries over Arcanum of Rapidity",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Justice Legguards in place of Soulforge Legplates changes your simulated DPS by -1.29% (-12.0 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. Justice Battleplate goes from 0 to 1 pieces; 1 more for the 2-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Arcanum of Rapidity.",
          ["itemId"] = 280940,
          ["itemLevel"] = 72,
          ["name"] = "Justice Legguards",
          ["pct"] = {
            ["wowsims"] = -1.29,
          },
          ["replaces"] = "Soulforge Legplates",
          ["replacesId"] = 226972,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece; Justice Battleplate 0 to 1",
          ["slot"] = "legs",
          ["source"] = "drop: Cache of the Warden, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -12.6,
          },
          ["enchantNote"] = "carries over Enchant Bracer - Greater Spellpower",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Shackles of Lost Sisters in place of Soulforge Bracers changes your simulated DPS by -1.36% (-12.6 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Bracer - Greater Spellpower.",
          ["itemId"] = 278505,
          ["itemLevel"] = 75,
          ["name"] = "Shackles of Lost Sisters",
          ["pct"] = {
            ["wowsims"] = -1.36,
          },
          ["replaces"] = "Soulforge Bracers",
          ["replacesId"] = 226970,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "wrist",
          ["source"] = "drop: Kathris, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -13.1,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Drake Root Pauldrons in place of Soulforge Spaulders changes your simulated DPS by -1.40% (-13.1 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number.",
          ["itemId"] = 278394,
          ["itemLevel"] = 72,
          ["name"] = "Drake Root Pauldrons",
          ["pct"] = {
            ["wowsims"] = -1.4,
          },
          ["replaces"] = "Soulforge Spaulders",
          ["replacesId"] = 226969,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "shoulder",
          ["source"] = "drop: Nythus the Dreambound, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -13.3,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Astraea's Promise in place of Channeler's Ring changes your simulated DPS by -1.43% (-13.3 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked.",
          ["itemId"] = 278498,
          ["itemLevel"] = 75,
          ["name"] = "Astraea's Promise",
          ["pct"] = {
            ["wowsims"] = -1.43,
          },
          ["replaces"] = "Channeler's Ring",
          ["replacesId"] = 272406,
          ["slot"] = "finger2",
          ["source"] = "drop: Vaelorian, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -13.3,
          },
          ["enchantNote"] = "carries over Arcanum of Rapidity",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Lucid Slumber Leggings in place of Soulforge Legplates changes your simulated DPS by -1.43% (-13.3 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Arcanum of Rapidity.",
          ["itemId"] = 278448,
          ["itemLevel"] = 72,
          ["name"] = "Lucid Slumber Leggings",
          ["pct"] = {
            ["wowsims"] = -1.43,
          },
          ["replaces"] = "Soulforge Legplates",
          ["replacesId"] = 226972,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "legs",
          ["source"] = "drop: Nythus the Dreambound, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -13.7,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Darkened Apotheosis Signet in place of Channeler's Ring changes your simulated DPS by -1.47% (-13.7 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked.",
          ["itemId"] = 280213,
          ["itemLevel"] = 72,
          ["name"] = "Darkened Apotheosis Signet",
          ["pct"] = {
            ["wowsims"] = -1.47,
          },
          ["replaces"] = "Channeler's Ring",
          ["replacesId"] = 272406,
          ["slot"] = "finger2",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -14,
          },
          ["enchantNote"] = "carries over Enchant Gloves - Holy Power",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Legionmaster's Handgrips in place of Huntmaster's Gauntlets changes your simulated DPS by -1.51% (-14.0 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Enchant: carries over Enchant Gloves - Holy Power.",
          ["itemId"] = 278988,
          ["itemLevel"] = 72,
          ["name"] = "Legionmaster's Handgrips",
          ["pct"] = {
            ["wowsims"] = -1.51,
          },
          ["replaces"] = "Huntmaster's Gauntlets",
          ["replacesId"] = 278277,
          ["slot"] = "hands",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -15,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Dreamless Sky Epaulets in place of Soulforge Spaulders changes your simulated DPS by -1.62% (-15.0 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number.",
          ["itemId"] = 278441,
          ["itemLevel"] = 72,
          ["name"] = "Dreamless Sky Epaulets",
          ["pct"] = {
            ["wowsims"] = -1.62,
          },
          ["replaces"] = "Soulforge Spaulders",
          ["replacesId"] = 226969,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "shoulder",
          ["source"] = "drop: Nythus the Dreambound, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -15.6,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Skullforged Pauldrons in place of Soulforge Spaulders changes your simulated DPS by -1.68% (-15.6 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number.",
          ["itemId"] = 278925,
          ["itemLevel"] = 72,
          ["name"] = "Skullforged Pauldrons",
          ["pct"] = {
            ["wowsims"] = -1.68,
          },
          ["replaces"] = "Soulforge Spaulders",
          ["replacesId"] = 226969,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "shoulder",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
            "future_set_progression",
          },
          ["classes"] = {
            "Current downgrade",
            "Future set progression",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -16,
          },
          ["enchantNote"] = "carries over Enchant Chest - Stats",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Justice Tunic in place of Soulforge Breastplate changes your simulated DPS by -1.72% (-16.0 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. Justice Armor goes from 0 to 1 pieces; 1 more for the 2-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Chest - Stats.",
          ["itemId"] = 280934,
          ["itemLevel"] = 72,
          ["name"] = "Justice Tunic",
          ["pct"] = {
            ["wowsims"] = -1.72,
          },
          ["replaces"] = "Soulforge Breastplate",
          ["replacesId"] = 226973,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece; Justice Armor 0 to 1",
          ["slot"] = "chest",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -16.6,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Defiance Waistcord in place of Girdle of the Drowned changes your simulated DPS by -1.79% (-16.6 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked.",
          ["itemId"] = 278986,
          ["itemLevel"] = 72,
          ["name"] = "Defiance Waistcord",
          ["pct"] = {
            ["wowsims"] = -1.79,
          },
          ["replaces"] = "Girdle of the Drowned",
          ["replacesId"] = 278424,
          ["slot"] = "waist",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -16.8,
          },
          ["enchantNote"] = "carries over Enchant Chest - Stats",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Warhide Vest in place of Soulforge Breastplate changes your simulated DPS by -1.81% (-16.8 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Chest - Stats.",
          ["itemId"] = 278973,
          ["itemLevel"] = 72,
          ["name"] = "Warhide Vest",
          ["pct"] = {
            ["wowsims"] = -1.81,
          },
          ["replaces"] = "Soulforge Breastplate",
          ["replacesId"] = 226973,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "chest",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -17,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Cord of Ancient Burden in place of Girdle of the Drowned changes your simulated DPS by -1.82% (-17.0 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked.",
          ["itemId"] = 278497,
          ["itemLevel"] = 75,
          ["name"] = "Cord of Ancient Burden",
          ["pct"] = {
            ["wowsims"] = -1.82,
          },
          ["replaces"] = "Girdle of the Drowned",
          ["replacesId"] = 278424,
          ["slot"] = "waist",
          ["source"] = "drop: Ancient of Decay, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -17.4,
          },
          ["enchantNote"] = "carries over Enchant Necklace - Spell Power",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Umbrinoth's Heart in place of Onyxia Tooth Pendant changes your simulated DPS by -1.87% (-17.4 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Enchant: carries over Enchant Necklace - Spell Power.",
          ["itemId"] = 278913,
          ["itemLevel"] = 72,
          ["name"] = "Umbrinoth's Heart",
          ["pct"] = {
            ["wowsims"] = -1.87,
          },
          ["replaces"] = "Onyxia Tooth Pendant",
          ["replacesId"] = 18404,
          ["slot"] = "neck",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -17.7,
          },
          ["enchantNote"] = "carries over Enchant Chest - Stats",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Demonhide Harness in place of Soulforge Breastplate changes your simulated DPS by -1.90% (-17.7 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Chest - Stats.",
          ["itemId"] = 278608,
          ["itemLevel"] = 72,
          ["name"] = "Demonhide Harness",
          ["pct"] = {
            ["wowsims"] = -1.9,
          },
          ["replaces"] = "Soulforge Breastplate",
          ["replacesId"] = 226973,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "chest",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -18,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Final Bloom Spaulders in place of Soulforge Spaulders changes your simulated DPS by -1.94% (-18.0 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number.",
          ["itemId"] = 278481,
          ["itemLevel"] = 72,
          ["name"] = "Final Bloom Spaulders",
          ["pct"] = {
            ["wowsims"] = -1.94,
          },
          ["replaces"] = "Soulforge Spaulders",
          ["replacesId"] = 226969,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "shoulder",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -18.3,
          },
          ["enchantNote"] = "carries over Enchant Gloves - Holy Power",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Chillhowl's Dominion in place of Huntmaster's Gauntlets changes your simulated DPS by -1.97% (-18.3 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Enchant: carries over Enchant Gloves - Holy Power.",
          ["itemId"] = 279493,
          ["itemLevel"] = 75,
          ["name"] = "Chillhowl's Dominion",
          ["pct"] = {
            ["wowsims"] = -1.97,
          },
          ["replaces"] = "Huntmaster's Gauntlets",
          ["replacesId"] = 278277,
          ["slot"] = "hands",
          ["source"] = "drop: Chillhowl, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -18.5,
          },
          ["enchantNote"] = "carries over Arcanum of Rapidity",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Leggings of Overwhelming Power in place of Soulforge Legplates changes your simulated DPS by -1.99% (-18.5 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Arcanum of Rapidity.",
          ["itemId"] = 279495,
          ["itemLevel"] = 75,
          ["name"] = "Leggings of Overwhelming Power",
          ["pct"] = {
            ["wowsims"] = -1.99,
          },
          ["replaces"] = "Soulforge Legplates",
          ["replacesId"] = 226972,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "legs",
          ["source"] = "drop: Well of Sorrow, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -18.7,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Legion Commander Mantle in place of Soulforge Spaulders changes your simulated DPS by -2.01% (-18.7 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number.",
          ["itemId"] = 278922,
          ["itemLevel"] = 72,
          ["name"] = "Legion Commander Mantle",
          ["pct"] = {
            ["wowsims"] = -2.01,
          },
          ["replaces"] = "Soulforge Spaulders",
          ["replacesId"] = 226969,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "shoulder",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -20,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Paradox Band in place of Channeler's Ring changes your simulated DPS by -2.15% (-20.0 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked.",
          ["itemId"] = 279499,
          ["itemLevel"] = 75,
          ["name"] = "Paradox Band",
          ["pct"] = {
            ["wowsims"] = -2.15,
          },
          ["replaces"] = "Channeler's Ring",
          ["replacesId"] = 272406,
          ["slot"] = "finger2",
          ["source"] = "drop: Del'lynar's Effects, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -20.4,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Waistguard of the Inexorable in place of Girdle of the Drowned changes your simulated DPS by -2.19% (-20.4 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked.",
          ["itemId"] = 278944,
          ["itemLevel"] = 72,
          ["name"] = "Waistguard of the Inexorable",
          ["pct"] = {
            ["wowsims"] = -2.19,
          },
          ["replaces"] = "Girdle of the Drowned",
          ["replacesId"] = 278424,
          ["slot"] = "waist",
          ["source"] = "drop: Cache of the Warden, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -22.2,
          },
          ["enchantNote"] = "carries over Enchant Chest - Stats",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Warden's Resolve in place of Soulforge Breastplate changes your simulated DPS by -2.38% (-22.2 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Chest - Stats.",
          ["itemId"] = 278979,
          ["itemLevel"] = 72,
          ["name"] = "Warden's Resolve",
          ["pct"] = {
            ["wowsims"] = -2.38,
          },
          ["replaces"] = "Soulforge Breastplate",
          ["replacesId"] = 226973,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece",
          ["slot"] = "chest",
          ["source"] = "drop: Cache of the Warden, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
            "future_set_progression",
          },
          ["classes"] = {
            "Current downgrade",
            "Future set progression",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -22.5,
          },
          ["enchantNote"] = "carries over Enchant Chest - Stats",
          ["err"] = {
            ["wowsims"] = 0.09,
          },
          ["explanation"] = "Justice Chestguard in place of Soulforge Breastplate changes your simulated DPS by -2.42% (-22.5 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Soulforge Armor goes from 6 to 5 pieces: you lose the 6-piece bonus and keep the 2-, 3- and 4-piece bonus. Justice Battleplate goes from 0 to 1 pieces; 1 more for the 2-piece bonus. The simulation ran the whole loadout, so the set change is already in the number. Enchant: carries over Enchant Chest - Stats.",
          ["itemId"] = 280941,
          ["itemLevel"] = 72,
          ["name"] = "Justice Chestguard",
          ["pct"] = {
            ["wowsims"] = -2.42,
          },
          ["replaces"] = "Soulforge Breastplate",
          ["replacesId"] = 226973,
          ["setChange"] = "Soulforge Armor 6 to 5, loses 6-piece; Justice Battleplate 0 to 1",
          ["slot"] = "chest",
          ["source"] = "drop: Valdrus Blackthorne, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -24.3,
          },
          ["enchantNote"] = "carries over Enchant Necklace - Spell Power",
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Gharalis' Nightmare in place of Onyxia Tooth Pendant changes your simulated DPS by -2.62% (-24.3 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked. Enchant: carries over Enchant Necklace - Spell Power.",
          ["itemId"] = 278504,
          ["itemLevel"] = 75,
          ["name"] = "Gharalis' Nightmare",
          ["pct"] = {
            ["wowsims"] = -2.62,
          },
          ["replaces"] = "Onyxia Tooth Pendant",
          ["replacesId"] = 18404,
          ["slot"] = "neck",
          ["source"] = "drop: Gharalis the Abyssal, Hyjal Summit",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "Hyjal Summit",
          },
        },
        {
          ["classIds"] = {
            "current_downgrade",
          },
          ["classes"] = {
            "Current downgrade",
          },
          ["direction"] = "downgrade",
          ["dps"] = {
            ["wowsims"] = -27,
          },
          ["err"] = {
            ["wowsims"] = 0.1,
          },
          ["explanation"] = "Fallen World Girdle in place of Girdle of the Drowned changes your simulated DPS by -2.90% (-27.0 DPS) in WoWSims. It is a downgrade now. Only one engine was available, so this is not cross-checked.",
          ["itemId"] = 278926,
          ["itemLevel"] = 72,
          ["name"] = "Fallen World Girdle",
          ["pct"] = {
            ["wowsims"] = -2.9,
          },
          ["replaces"] = "Girdle of the Drowned",
          ["replacesId"] = 278424,
          ["slot"] = "waist",
          ["source"] = "drop: Umbrinoth, The Barrow Deeps",
          ["verdict"] = "single_engine",
          ["verdictText"] = "Single engine only",
          ["zones"] = {
            "The Barrow Deeps",
          },
        },
      },
      ["name"] = "Waza",
      ["notes"] = {
        "Each percentage is against that engine's own baseline. The two engines share ancestry, so agreement is strong evidence, not proof.",
        "Each item was simulated alone in place of the worn item, with the worn enchant carried over where it fits.",
      },
      ["preset"] = "Raid boss, single target, 4 minutes, judgements kept up by other paladins",
      ["realm"] = "Wuwu",
      ["sets"] = {
        "Soulforge Armor: 6 pieces (bonuses active at 2, 3, 4, 6)",
      },
      ["skippedCount"] = 30,
      ["snapshotAt"] = "2026-12-28T08:30:00Z",
      ["status"] = "complete",
      ["statusText"] = "20 items that were not clear downgrades in WoWSims were cross-checked in MythicSim. Clear downgrades were simulated in WoWSims only.",
    },
  },
  ["companionVersion"] = "0.1.0",
  ["generatedAt"] = "2026-12-28T12:20:56Z",
  ["schema"] = 1,
}
