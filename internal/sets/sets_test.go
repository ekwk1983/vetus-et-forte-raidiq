package sets

import (
	"reflect"
	"testing"
)

// fake game data: set 1 "Old" (items 1-8, bonuses at 2,3,4,6), set 2 "New"
// (items 11-15, bonuses at 2,4), set 3 "Odd" (items 21-23, bonus at 3 only),
// set 4 in item data with no bonus definition.
type fake struct{}

func (fake) SetOf(id int32) (int32, string, bool) {
	switch {
	case id >= 1 && id <= 8:
		return 1, "Old", true
	case id >= 11 && id <= 15:
		return 2, "New", true
	case id >= 21 && id <= 23:
		return 3, "Odd", true
	case id == 31:
		return 4, "Undefined", true
	}
	return 0, "", false
}

func (fake) Thresholds(id int32) ([]int32, bool) {
	switch id {
	case 1:
		return []int32{2, 3, 4, 6}, true
	case 2:
		return []int32{2, 4}, true
	case 3:
		return []int32{3}, true
	}
	return nil, false
}

func one(t *testing.T, tr Transition, setID int32) Change {
	t.Helper()
	for _, c := range tr.Changes {
		if c.SetID == setID {
			return c
		}
	}
	t.Fatalf("no change for set %d in %+v", setID, tr)
	return Change{}
}

func TestBreakSixKeepFour(t *testing.T) {
	c := one(t, Compare(fake{}, []int32{1, 2, 3, 4, 5, 6, 100}, []int32{1, 2, 3, 4, 5, 200, 100}), 1)
	if !reflect.DeepEqual(c.Lost, []int32{6}) || !reflect.DeepEqual(c.Retained, []int32{2, 3, 4}) || len(c.Gained) != 0 {
		t.Fatalf("got %+v", c)
	}
	if c.NextAfter != 6 || c.NeededAfter != 1 {
		t.Fatalf("next threshold: %+v", c)
	}
}

func TestBreakFour(t *testing.T) {
	c := one(t, Compare(fake{}, []int32{1, 2, 3, 4}, []int32{1, 2, 3, 99}), 1)
	if !reflect.DeepEqual(c.Lost, []int32{4}) || !reflect.DeepEqual(c.Retained, []int32{2, 3}) {
		t.Fatalf("got %+v", c)
	}
}

func TestCompleteNewTwoAndFour(t *testing.T) {
	c := one(t, Compare(fake{}, []int32{11, 99}, []int32{11, 12}), 2)
	if !reflect.DeepEqual(c.Gained, []int32{2}) || c.NextAfter != 4 || c.NeededAfter != 2 {
		t.Fatalf("two-piece: %+v", c)
	}
	c = one(t, Compare(fake{}, []int32{11, 12, 13, 99}, []int32{11, 12, 13, 14}), 2)
	if !reflect.DeepEqual(c.Gained, []int32{4}) || !reflect.DeepEqual(c.Retained, []int32{2}) {
		t.Fatalf("four-piece: %+v", c)
	}
}

func TestTradeOldForNew(t *testing.T) {
	tr := Compare(fake{}, []int32{1, 2, 3, 4, 11}, []int32{1, 2, 3, 12, 11})
	if !tr.LosesBonus() || !tr.GainsBonus() {
		t.Fatalf("want both a loss and a gain: %+v", tr)
	}
	if c := one(t, tr, 1); !reflect.DeepEqual(c.Lost, []int32{4}) {
		t.Fatalf("old: %+v", c)
	}
	if c := one(t, tr, 2); !reflect.DeepEqual(c.Gained, []int32{2}) {
		t.Fatalf("new: %+v", c)
	}
}

func TestSeveralSetsAtOnce(t *testing.T) {
	st := Evaluate(fake{}, []int32{1, 2, 3, 4, 11, 12, 21})
	if !reflect.DeepEqual(st[1].Active, []int32{2, 3, 4}) || !reflect.DeepEqual(st[2].Active, []int32{2}) || len(st[3].Active) != 0 {
		t.Fatalf("got %+v", st)
	}
	if st[3].Next != 3 || st[3].Needed != 2 {
		t.Fatalf("odd threshold: %+v", st[3])
	}
}

func TestPieceWithoutBonusChange(t *testing.T) {
	tr := Compare(fake{}, []int32{99}, []int32{21})
	c := one(t, tr, 3)
	if tr.GainsBonus() || tr.LosesBonus() || c.PiecesAfter != 1 || c.NeededAfter != 2 {
		t.Fatalf("got %+v", c)
	}
}

func TestSameItemTwiceCountsOnce(t *testing.T) {
	if st := Evaluate(fake{}, []int32{11, 11}); st[2].Pieces != 1 {
		t.Fatalf("got %+v", st[2])
	}
}

func TestUndefinedBonusesAreFlagged(t *testing.T) {
	c := one(t, Compare(fake{}, []int32{99}, []int32{31}), 4)
	if c.BonusesKnown {
		t.Fatalf("set with no bonus definition must not claim known bonuses: %+v", c)
	}
}

func TestNoChange(t *testing.T) {
	if tr := Compare(fake{}, []int32{1, 2, 50}, []int32{1, 2, 60}); !tr.Empty() {
		t.Fatalf("got %+v", tr)
	}
}
