# How to read the RaidIQ best in slot list

The percent beside an item is not a fixed score for that item. It is what your damage does if you swap that one item
into the gear you are wearing right now, and it changes every time your gear changes.

## Short version

- Each row answers one question: "If I change only this slot today, what happens to my damage?"
- The rows do not add up. Taking three items does not give you the three percents added together.
- After you get any new item, scan again and simulate again. Other slots can move up, move down, or show a different
  best item.
- Use the list to pick your next item, not to plan your whole final set.

## What the percent means

RaidIQ takes everything you have equipped, swaps in one item, and runs the fight again on both engines (WoWSims and
MythicSim). The percent is the change in damage from that single swap.

- A plus means that swap raises your damage. A minus means it lowers it.
- Everything else stays as you wear it now: your other items, enchants, talents and set bonuses.
- If the swap breaks a set bonus you have, the loss is already taken off the percent. The **Set cost** column shows
  how much was taken off.
- The two engines are separate programs. When both agree, the row says "Confirmed upgrade".

## Why you must scan again after every new item

The value of a stat is not fixed. It depends on how much of every other stat you already have. Blizzard gives each
item a budget of stats and bonuses, so every item you gain or lose moves your totals, and that changes what each stat
is worth to you.

- Hit is worth a lot until you reach the hit cap. Past the cap, more hit does nothing.
- Set bonuses switch on and off as you add or drop pieces.
- So one new item can change the percent on every other row, and can change which item is best for a slot.

The list you see was worked out against the gear you wore at your last scan. Once you equip something new, that list
is out of date. Equip the item, let the addon take a new snapshot, press **Simulate now** in the companion, then
`/reload`.

## Three examples from our own results

All figures are real results from the guild sheet, simulated on 28 December 2026 with WoWSims. The preset was a
single-target raid boss, 4 minutes.

### Example 1: hit from a set bonus (Hwh, Survival Hunter)

Hwh wears Devilsaur Gauntlets and Devilsaur Leggings. The 2-piece bonus gives 2% hit.

| Swap | Item by itself | Loss of the 2% hit | Shown on the list |
| --- | --- | --- | --- |
| Talons of the Iron Raven for Devilsaur Gauntlets | +1.34% | -0.84% | +0.50% |

The gloves look like a small upgrade only because Hwh needs that 2% hit today. If Hwh later loots an item with hit in
another slot and reaches the hit cap, the Devilsaur bonus is no longer needed. The loss shrinks toward zero and the
gloves move up toward +1.34%. The same goes the other way: gain hit somewhere, and an item with less hit and more of
another stat becomes the better pick in a different slot.

### Example 2: one swap changes five other rows (Waza, Retribution Paladin)

Waza wears six Soulforge pieces and has the 6-piece bonus. Every row that replaces a Soulforge piece has 0.80% taken
off for breaking it.

| Slot | Best item | Shown today | By itself, once the bonus is already broken |
| --- | --- | --- | --- |
| Legs | Mortal King Legguards | +1.82% | +2.61% |
| Head | Thaloruun, Crown of the Wild King | +1.30% | +2.09% |
| Feet | Direclaw Greaves | +0.93% | +1.72% |
| Wrist | Armplates of Dominion | +0.67% | +1.46% |
| Chest | Convergence Plate | +0.59% | +1.39% |

The bonus can only be lost once. If Waza takes the legs, the 0.80% is paid there. After that, the other four rows no
longer carry that loss, so they all rise. The right-hand column is a guide only, because the new legs also change the
stat totals. Only a new scan gives the true figures.

### Example 3: a set that is not switched on yet (Hwh, Survival Hunter)

Hwh has no Wildstalker pieces. The 2-piece bonus gives 1% attack and casting speed. Today every Wildstalker item is
judged as a first piece, with no bonus.

| Slot | Item | Shown today |
| --- | --- | --- |
| Shoulder | Wildstalker's Spaulders | +1.40% |
| Feet | Wildstalker's Greaves | +0.48% |
| Legs | Wildstalker's Legguards | -0.15% |
| Hands | Wildstalker's Gauntlets | -0.30% |

The legs and hands rows also break the Devilsaur bonus from Example 1, so they already have 0.84% taken off.

Once Hwh equips the Spaulders, any other Wildstalker item becomes the second piece and switches the bonus on. Its
percent will go up at the next scan, and an item that reads as a small loss today can turn into a gain. The list
cannot show that until the first piece is equipped and scanned.

## Fact check: best in slot lists on websites

A website list is one full set, worked out as if you wore every piece at the same time. It is correct for that full
set, and only for that full set.

- **Why those lists keep changing.** Many full sets land within a tiny margin of each other. Each time the list is
  worked out again, a slightly different combination can come out on top. The change is usually marginal, not a real
  shift in which gear is good.
- **Why they do not fit you today.** You do not collect a full set at once. You gain one item at a time, and which one
  depends on drops. Until you wear the whole set, an item from that list may not be your best next pick, because its
  value depends on the other pieces being there.
- **What follows from that.** Your best in slot list is personal. It is relative to what you have equipped right now,
  and it changes as you gear up.

RaidIQ answers the question you face each raid: "With the gear I wear today, which single item helps me most?" A
website list answers a different one: "What is the best full set if I had everything?"

## How to use the list

1. Open the **Best in slot** page and look at the **Get** column. #1 is the biggest gain you can make with one swap
   today.
2. Check the **Set cost** column. A number there means the swap breaks a set bonus, and the loss is already inside the
   percent.
3. Go for the top items. When you get one, equip it.
4. Let the addon take a new snapshot, press **Simulate now** in the companion, then `/reload`.
5. Read the list again. The order may have changed, and so may the best item for some slots.

Things to avoid:

- Do not add the percents together to work out a full set.
- Do not pass on an item because it was low on a list from before your last upgrade. Scan again first.
- Do not treat a small plus or minus as certain. Rows marked "Confirmed upgrade" have both engines in agreement; other
  rows are weaker evidence.
