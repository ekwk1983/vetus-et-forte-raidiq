package wowsims

import (
	"context"
	"fmt"
	"sync"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"

	"raidiq/internal/engine"
	"raidiq/internal/gamedata"
	"raidiq/internal/snapshot"
)

// setlessOffset is added to an item id to name its copy that belongs to no
// set. Real item ids are far below it.
const setlessOffset = 90_000_000

var setlessMu sync.Mutex
var setlessDone = map[int32]bool{}

// setlessCopy registers, once, a copy of an item that is identical except
// that it belongs to no set, and returns the copy's id.
func setlessCopy(id int32) (int32, error) {
	it := gamedata.Load().Item(id)
	if it == nil {
		return 0, &engine.UnsupportedError{Reason: fmt.Sprintf("item %d is not in the WoWSims database", id)}
	}
	setlessMu.Lock()
	defer setlessMu.Unlock()
	cid := id + setlessOffset
	if !setlessDone[id] {
		// The same fields the engine loads for the real item (sim/core/database_load.go), minus the set.
		core.AddToDatabase(&proto.SimDatabase{Items: []*proto.SimItem{{
			Id:               cid,
			Name:             it.Name,
			Type:             it.Type,
			ArmorType:        it.ArmorType,
			WeaponType:       it.WeaponType,
			HandType:         it.HandType,
			RangedWeaponType: it.RangedWeaponType,
			PseudoStats:      it.PseudoStats,
			WeaponSpeed:      it.WeaponSpeed,
			QualityModifier:  it.QualityModifier,
			SpellSchool:      it.SpellSchool,
			Unique:           it.Unique,
			LimitCategory:    it.LimitCategory,
			LimitQuantity:    it.LimitQuantity,
			ClassAllowlist:   it.ClassAllowlist,
			ScalingOptions:   it.ScalingOptions,
			ItemEffects:      it.ItemEffects,
		}}})
		setlessDone[id] = true
	}
	return cid, nil
}

// SimulateSetless simulates the loadout with the item in one slot replaced by
// a copy of itself that counts toward no set. Against the plain loadout this
// isolates what the set bonuses that depend on that piece are worth: the
// item's own stats and effects are unchanged.
func (e *Engine) SimulateSetless(ctx context.Context, req engine.Request, slot string) (*engine.Result, error) {
	if err := checkItems(req.Loadout); err != nil {
		return nil, err
	}
	old, ok := req.Loadout[slot]
	if !ok {
		return nil, fmt.Errorf("wowsims: slot %s is empty", slot)
	}
	cid, err := setlessCopy(old.ItemID)
	if err != nil {
		return nil, err
	}
	lo := snapshot.Loadout{}
	for k, v := range req.Loadout {
		lo[k] = v
	}
	old.ItemID = cid
	lo[slot] = old
	req.Loadout = lo
	return e.simulate(req)
}
