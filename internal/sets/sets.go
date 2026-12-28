// Package sets compares the item sets of two loadouts. It knows nothing about
// any engine: set membership comes from verified set IDs in the game data, and
// bonus thresholds from whatever source implements Catalog. Thresholds are
// arbitrary piece counts, never assumed to be 2/4/6/8.
package sets

import "sort"

// Catalog answers what the game data knows about sets.
type Catalog interface {
	// SetOf returns the set an item belongs to, or ok = false.
	SetOf(itemID int32) (setID int32, name string, ok bool)
	// Thresholds returns the piece counts at which the set grants a bonus,
	// ascending, and whether the bonuses are simulated. known = false means the
	// item data names the set but no bonus definition was found.
	Thresholds(setID int32) (counts []int32, known bool)
}

// State is one set as worn in one loadout.
type State struct {
	SetID        int32   `json:"setId"`
	Name         string  `json:"name"`
	Pieces       int32   `json:"pieces"`
	Active       []int32 `json:"activeBonuses"`          // thresholds reached
	Next         int32   `json:"nextBonusAt,omitempty"`  // next threshold above Pieces, 0 if none
	Needed       int32   `json:"piecesToNext,omitempty"` // Next - Pieces
	BonusesKnown bool    `json:"bonusesKnown"`
}

// Change is what one set does between two loadouts.
type Change struct {
	SetID        int32   `json:"setId"`
	Name         string  `json:"name"`
	PiecesBefore int32   `json:"piecesBefore"`
	PiecesAfter  int32   `json:"piecesAfter"`
	Lost         []int32 `json:"bonusesLost,omitempty"`
	Gained       []int32 `json:"bonusesGained,omitempty"`
	Retained     []int32 `json:"bonusesRetained,omitempty"`
	NextAfter    int32   `json:"nextBonusAt,omitempty"`
	NeededAfter  int32   `json:"piecesToNext,omitempty"`
	BonusesKnown bool    `json:"bonusesKnown"`
}

// Transition is every set whose piece count or bonuses differ.
type Transition struct {
	Changes []Change `json:"changes,omitempty"`
}

func (t Transition) Empty() bool { return len(t.Changes) == 0 }

// LosesBonus and GainsBonus report whether any threshold is crossed.
func (t Transition) LosesBonus() bool {
	for _, c := range t.Changes {
		if len(c.Lost) > 0 {
			return true
		}
	}
	return false
}

func (t Transition) GainsBonus() bool {
	for _, c := range t.Changes {
		if len(c.Gained) > 0 {
			return true
		}
	}
	return false
}

// Evaluate returns the sets worn in a loadout, keyed by set ID. A set counts
// each distinct item once, as the game does.
func Evaluate(cat Catalog, itemIDs []int32) map[int32]State {
	out := map[int32]State{}
	seen := map[int32]bool{}
	for _, id := range itemIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		setID, name, ok := cat.SetOf(id)
		if !ok {
			continue
		}
		st := out[setID]
		st.SetID, st.Name = setID, name
		st.Pieces++
		out[setID] = st
	}
	for id, st := range out {
		counts, known := cat.Thresholds(id)
		st.BonusesKnown = known
		st.Active = []int32{}
		for _, c := range counts {
			if c <= st.Pieces {
				st.Active = append(st.Active, c)
			} else if st.Next == 0 {
				st.Next, st.Needed = c, c-st.Pieces
			}
		}
		out[id] = st
	}
	return out
}

// Compare lists what changes between two loadouts.
func Compare(cat Catalog, before, after []int32) Transition {
	b, a := Evaluate(cat, before), Evaluate(cat, after)
	ids := map[int32]bool{}
	for id := range b {
		ids[id] = true
	}
	for id := range a {
		ids[id] = true
	}
	var order []int32
	for id := range ids {
		order = append(order, id)
	}
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })

	var t Transition
	for _, id := range order {
		sb, sa := b[id], a[id]
		if sb.Pieces == sa.Pieces {
			continue
		}
		c := Change{SetID: id, Name: sa.Name, PiecesBefore: sb.Pieces, PiecesAfter: sa.Pieces,
			NextAfter: sa.Next, NeededAfter: sa.Needed}
		if c.Name == "" {
			c.Name = sb.Name
		}
		_, c.BonusesKnown = cat.Thresholds(id)
		if sa.Pieces == 0 { // no pieces left: next threshold is the first one
			if counts, _ := cat.Thresholds(id); len(counts) > 0 {
				c.NextAfter, c.NeededAfter = counts[0], counts[0]
			}
		}
		inAfter := map[int32]bool{}
		for _, n := range sa.Active {
			inAfter[n] = true
		}
		inBefore := map[int32]bool{}
		for _, n := range sb.Active {
			inBefore[n] = true
			if inAfter[n] {
				c.Retained = append(c.Retained, n)
			} else {
				c.Lost = append(c.Lost, n)
			}
		}
		for _, n := range sa.Active {
			if !inBefore[n] {
				c.Gained = append(c.Gained, n)
			}
		}
		t.Changes = append(t.Changes, c)
	}
	return t
}
