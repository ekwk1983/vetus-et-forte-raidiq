// Package recommend simulates candidate items against a character's worn
// gear and turns the numbers into verdicts, classifications and plain-English
// explanations. Every number in a report comes from an engine run made for
// that report; nothing is estimated from stat weights or item level.
package recommend

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/wowsims/forever/sim/core/proto"

	"raidiq/internal/engine"
	"raidiq/internal/gamedata"
	"raidiq/internal/preset"
	"raidiq/internal/sets"
	"raidiq/internal/snapshot"
)

// Tunable thresholds, stated in every report.
type Thresholds struct {
	Z             float64 `json:"zScore"`           // |difference| must exceed Z standard errors to count as clear
	NegligiblePct float64 `json:"negligiblePct"`    // a clear difference smaller than this is negligible
	TightPct      float64 `json:"tightPct"`         // an unclear difference is negligible when Z standard errors fit inside this
	NearBisPct    float64 `json:"nearBisPctPoints"` // within this many percentage points of the slot's best
}

var DefaultThresholds = Thresholds{Z: 3, NegligiblePct: 0.10, TightPct: 0.15, NearBisPct: 0.25}

// Verdict classes across engines.
const (
	ConfirmedUpgrade       = "confirmed_upgrade"
	ConfirmedDowngrade     = "confirmed_downgrade"
	Negligible             = "negligible"
	Conflicting            = "conflicting"
	InsufficientConfidence = "insufficient_confidence"
	UnsupportedMechanic    = "unsupported_mechanic"
	SingleEngine           = "single_engine"
	NotSimulated           = "not_simulated"
)

// Item classifications; an item can hold several.
const (
	ClassPersonalBis  = "personal_bis"
	ClassPublishedBis = "published_bis_candidate"
	ClassNearBis      = "near_bis"
	ClassTemporary    = "temporary_upgrade"
	ClassFutureSet    = "future_set_progression"
	ClassDowngrade    = "current_downgrade"
	ClassOwned        = "already_owned"
	ClassNotEvaluated = "not_evaluated"
	ClassImmediate    = "immediate_upgrade"
)

type EngineOutcome struct {
	Engine          string  `json:"engine"`
	Status          string  `json:"status"` // ok, unavailable, unsupported, error
	Detail          string  `json:"detail,omitempty"`
	BaselineDPS     float64 `json:"baselineDps,omitempty"`
	CandidateDPS    float64 `json:"candidateDps,omitempty"`
	DeltaDPS        float64 `json:"deltaDps,omitempty"`
	DeltaPct        float64 `json:"deltaPct,omitempty"`
	StdErrDPS       float64 `json:"stdErrDeltaDps,omitempty"`
	StdErrPct       float64 `json:"stdErrDeltaPct,omitempty"`
	Iterations      int32   `json:"iterations,omitempty"`
	Direction       string  `json:"direction,omitempty"` // upgrade, downgrade, negligible, unclear
	EngineVersion   string  `json:"engineVersion,omitempty"`
	GameDataVersion string  `json:"gameDataVersion,omitempty"`
	Seed            int64   `json:"seed,omitempty"`
	SimulatedAt     string  `json:"simulatedAt,omitempty"`
}

type ItemRef struct {
	ItemID int32  `json:"itemId"`
	Name   string `json:"name"`
}

type Recommendation struct {
	ItemID              int32           `json:"itemId"`
	Name                string          `json:"name"`
	Ilvl                int32           `json:"itemLevel,omitempty"`
	Slot                string          `json:"slot"`
	Replaces            *ItemRef        `json:"replaces,omitempty"`
	Sources             []string        `json:"sources,omitempty"`
	Engines             []EngineOutcome `json:"engines"`
	Verdict             string          `json:"verdict"`
	Direction           string          `json:"direction"`
	Classifications     []string        `json:"classifications"`
	PublishedIn         []string        `json:"publishedIn,omitempty"`
	Sets                sets.Transition `json:"setChanges"`
	EnchantNote         string          `json:"enchantNote,omitempty"`
	ExpectedReplacement *ItemRef        `json:"expectedReplacement,omitempty"`
	Limitations         []string        `json:"limitations,omitempty"`
	Explanation         string          `json:"explanation"`
	SetBreak            *SetBreak       `json:"setBreak,omitempty"`
	sortKey             float64
}

// SetBreak splits a result that loses a set bonus into the two things that
// happen at once. CostPct is simulated: the worn loadout with the replaced
// piece no longer counting toward its set, against the worn loadout.
// ItemAlonePct is the net result minus that cost, so it is derived, and it
// ignores any interaction between the new item and the lost bonus.
type SetBreak struct {
	Engine       string  `json:"engine"`
	CostDPS      float64 `json:"costDps"`
	CostPct      float64 `json:"costPct"`
	StdErrPct    float64 `json:"stdErrPct"`
	ItemAlonePct float64 `json:"itemAlonePct"`
	Iterations   int32   `json:"iterations"`
}

// setBreaker is an engine that can simulate a piece as if it belonged to no set.
type setBreaker interface {
	SimulateSetless(ctx context.Context, req engine.Request, slot string) (*engine.Result, error)
}

type Skipped struct {
	ItemID int32  `json:"itemId"`
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

type BestConfig struct {
	Note           string             `json:"note"`
	Changes        []ConfigChange     `json:"changes"`
	Engines        []EngineOutcome    `json:"engines"`
	SumOfSinglePct map[string]float64 `json:"sumOfSingleItemGainsPct"`
	Sets           sets.Transition    `json:"setChanges"`
}

type ConfigChange struct {
	Slot string  `json:"slot"`
	From ItemRef `json:"from"`
	To   ItemRef `json:"to"`
}

type Report struct {
	GeneratedAt     string           `json:"generatedAt"`
	Character       string           `json:"character"`
	Spec            string           `json:"spec"`
	SnapshotSource  string           `json:"snapshotSource"`
	LoadoutHash     string           `json:"loadoutHash"`
	Preset          *preset.Preset   `json:"preset"`
	Mode            string           `json:"mode"`
	Thresholds      Thresholds       `json:"thresholds"`
	Baselines       []*engine.Result `json:"baselines"`
	EnginesMissing  []EngineOutcome  `json:"enginesNotUsed,omitempty"`
	WornSets        []sets.State     `json:"wornSets"`
	Recommendations []Recommendation `json:"recommendations"`
	BestEvaluated   *BestConfig      `json:"bestConfigurationEvaluated,omitempty"`
	Skipped         []Skipped        `json:"skipped,omitempty"`
	Notes           []string         `json:"notes"`
}

type Published struct {
	Lists []struct {
		ID    string  `json:"id"`
		Label string  `json:"label"`
		Items []int32 `json:"items"`
	} `json:"lists"`
	SourceRevision string `json:"sourceRevision"`
}

type Input struct {
	Snapshot   *snapshot.Snapshot
	Preset     *preset.Preset
	Engines    []engine.Engine
	DB         *gamedata.DB
	Candidates []int32
	// Suffixes is the random affix of candidates the player holds or named: item id -> affix id. A candidate
	// that can have an affix and has none here is simulated bare, and says so.
	Suffixes   map[int32]int32
	Published  *Published
	Thresholds Thresholds
	Progress   func(done, total int, name string)
}

type candidate struct {
	item    *proto.UIItem
	name    string // with the affix, when it has one
	slot    string
	loadout snapshot.Loadout
	note    string
}

// classOf maps a snapshot class token to the engine enum.
func classOf(file string) proto.Class {
	return proto.Class(proto.Class_value["Class"+strings.ToUpper(file[:1])+strings.ToLower(file[1:])])
}

// Run simulates the baseline and each candidate on every available engine.
func Run(ctx context.Context, in Input) (*Report, error) {
	th := in.Thresholds
	if th.Z == 0 {
		th = DefaultThresholds
	}
	prof := in.Snapshot.ActiveProfile()
	base := prof.Loadout()
	class := classOf(in.Snapshot.Character.Class.File)
	rep := &Report{
		GeneratedAt:    time.Now().UTC().Format(time.RFC3339),
		Character:      in.Snapshot.Character.Name + "-" + in.Snapshot.Character.Realm,
		Spec:           prof.Spec + " " + strings.ToLower(in.Snapshot.Character.Class.File),
		SnapshotSource: in.Snapshot.Source,
		LoadoutHash:    base.Hash(),
		Preset:         in.Preset,
		Mode:           "actual equipment: each candidate takes the enchant of the item it replaces",
		Thresholds:     th,
	}
	for _, st := range sets.Evaluate(in.DB, base.ItemIDs()) {
		rep.WornSets = append(rep.WornSets, st)
	}
	sort.Slice(rep.WornSets, func(i, j int) bool { return rep.WornSets[i].SetID < rep.WornSets[j].SetID })

	// Baselines, at both iteration tiers, per engine.
	type baseKey struct {
		eng  string
		iter int32
	}
	baselines := map[baseKey]*engine.Result{}
	var live []engine.Engine
	for _, e := range in.Engines {
		r, err := e.Simulate(ctx, engine.Request{Snapshot: in.Snapshot, Loadout: base, Preset: in.Preset, Iterations: in.Preset.Iterations.Refine})
		if err != nil {
			rep.EnginesMissing = append(rep.EnginesMissing, failure(e.ID(), err))
			continue
		}
		baselines[baseKey{e.ID(), in.Preset.Iterations.Refine}] = r
		rep.Baselines = append(rep.Baselines, r)
		if in.Preset.Iterations.Screen != in.Preset.Iterations.Refine {
			s, err := e.Simulate(ctx, engine.Request{Snapshot: in.Snapshot, Loadout: base, Preset: in.Preset, Iterations: in.Preset.Iterations.Screen})
			if err != nil {
				return nil, fmt.Errorf("%s baseline at %d iterations: %w", e.ID(), in.Preset.Iterations.Screen, err)
			}
			baselines[baseKey{e.ID(), in.Preset.Iterations.Screen}] = s
		}
		live = append(live, e)
	}
	if len(live) == 0 {
		return rep, errors.New("no engine produced a baseline; nothing to recommend")
	}

	published := map[int32][]string{}
	if in.Published != nil {
		for _, l := range in.Published.Lists {
			for _, id := range l.Items {
				published[id] = append(published[id], l.Label+" ("+in.Published.SourceRevision+")")
			}
		}
	}
	owned := map[int32]bool{}
	if inv := in.Snapshot.Inventory; inv != nil {
		for _, it := range append(append([]snapshot.Item{}, inv.Bags...), inv.Bank...) {
			owned[it.ItemID] = true
		}
	}
	worn := map[int32]bool{}
	for _, id := range base.ItemIDs() {
		worn[id] = true
	}

	// What breaking the set at one slot costs, simulated once per slot.
	breakCost := map[string]*SetBreak{}
	setBreak := func(slot string) *SetBreak {
		if sb, done := breakCost[slot]; done {
			return sb
		}
		breakCost[slot] = nil
		for _, e := range live {
			br, ok := e.(setBreaker)
			if !ok {
				continue
			}
			iter := in.Preset.Iterations.Refine
			b := baselines[baseKey{e.ID(), iter}]
			c, err := br.SimulateSetless(ctx, engine.Request{Snapshot: in.Snapshot, Loadout: base, Preset: in.Preset, Iterations: iter}, slot)
			if err != nil || b == nil {
				continue
			}
			breakCost[slot] = &SetBreak{Engine: e.ID(), CostDPS: c.DPS - b.DPS, CostPct: (c.DPS - b.DPS) / b.DPS * 100,
				StdErrPct: math.Sqrt(b.StdErr*b.StdErr+c.StdErr*c.StdErr) / b.DPS * 100, Iterations: c.Iterations}
			break
		}
		return breakCost[slot]
	}

	compare := func(e engine.Engine, lo snapshot.Loadout) EngineOutcome {
		run := func(iter int32) (EngineOutcome, bool) {
			b := baselines[baseKey{e.ID(), iter}]
			c, err := e.Simulate(ctx, engine.Request{Snapshot: in.Snapshot, Loadout: lo, Preset: in.Preset, Iterations: iter})
			if err != nil {
				return failure(e.ID(), err), true
			}
			o := EngineOutcome{Engine: e.ID(), Status: "ok", BaselineDPS: b.DPS, CandidateDPS: c.DPS, Iterations: c.Iterations,
				EngineVersion: c.EngineVersion, GameDataVersion: c.GameDataVersion, Seed: c.Seed, SimulatedAt: c.SimulatedAt}
			o.DeltaDPS = c.DPS - b.DPS
			o.DeltaPct = o.DeltaDPS / b.DPS * 100
			// Standard error of a difference of two means. Both runs share a
			// seed, which usually makes the true error smaller; this is the
			// cautious figure.
			o.StdErrDPS = math.Sqrt(b.StdErr*b.StdErr + c.StdErr*c.StdErr)
			o.StdErrPct = o.StdErrDPS / b.DPS * 100
			clear := math.Abs(o.DeltaDPS) >= th.Z*o.StdErrDPS
			switch {
			case clear && math.Abs(o.DeltaPct) < th.NegligiblePct:
				o.Direction = "negligible"
			case clear && o.DeltaDPS > 0:
				o.Direction = "upgrade"
			case clear:
				o.Direction = "downgrade"
			case th.Z*o.StdErrPct <= th.TightPct:
				o.Direction = "negligible"
			default:
				o.Direction = "unclear"
			}
			return o, clear
		}
		o, clear := run(in.Preset.Iterations.Screen)
		if o.Status == "ok" && !clear && in.Preset.Iterations.Refine > in.Preset.Iterations.Screen {
			o, _ = run(in.Preset.Iterations.Refine)
		}
		return o
	}

	// Build candidates.
	var cands []candidate
	seen := map[int32]bool{}
	for _, id := range in.Candidates {
		if seen[id] {
			continue
		}
		seen[id] = true
		it := in.DB.Item(id)
		if it == nil {
			rep.Skipped = append(rep.Skipped, Skipped{id, fmt.Sprintf("item %d", id), "not in the game data"})
			continue
		}
		if worn[id] {
			rep.Skipped = append(rep.Skipped, Skipped{id, it.Name, "already worn"})
			continue
		}
		if ok, why := gamedata.UsableBy(it, class, in.Snapshot.Character.Level); !ok {
			rep.Skipped = append(rep.Skipped, Skipped{id, it.Name, why})
			continue
		}
		if it.Phase > in.Preset.Phase {
			rep.Skipped = append(rep.Skipped, Skipped{id, it.Name, fmt.Sprintf("phase %d item, preset is phase %d", it.Phase, in.Preset.Phase)})
			continue
		}
		slots := gamedata.SlotsFor(it)
		if len(slots) == 0 {
			rep.Skipped = append(rep.Skipped, Skipped{id, it.Name, "not an equippable slot type"})
			continue
		}
		if it.Type == proto.ItemType_ItemTypeWeapon {
			mh := in.DB.Item(base["mainHand"].ItemID)
			wornTwoHand := mh != nil && mh.HandType == proto.HandType_HandTypeTwoHand
			if wornTwoHand && it.HandType != proto.HandType_HandTypeTwoHand {
				rep.Skipped = append(rep.Skipped, Skipped{id, it.Name, "one-handed or off-hand item against a two-handed weapon: needs a paired comparison (multi-item, phase 2)"})
				continue
			}
			if !wornTwoHand && it.HandType == proto.HandType_HandTypeTwoHand {
				rep.Skipped = append(rep.Skipped, Skipped{id, it.Name, "two-handed weapon against a one-hand pair: needs a paired comparison (multi-item, phase 2)"})
				continue
			}
		}
		for _, slot := range slots {
			old, had := base[slot]
			if it.Unique || it.LimitCategory != 0 {
				// A unique item cannot be worn twice; the other paired slot holding it is caught by worn[] above.
			}
			ni := snapshot.Item{ItemID: it.Id, Name: it.Name}
			note := ""
			if len(it.RandomSuffixOptions) > 0 {
				if sid, sname := in.DB.Suffix(it, in.Suffixes[it.Id]); sid != 0 {
					ni.SuffixID = sid
					if sname != "" {
						ni.Name = it.Name + " " + sname
					}
				} else {
					note = "this item drops with a random affix; simulated without one, so its real value is higher"
				}
			}
			affixNote := note
			if had && old.EnchantID != 0 {
				if in.DB.EnchantFits(old.EnchantID, it.Type) {
					ni.EnchantID = old.EnchantID
					note = "carries over " + in.DB.EnchantName(old.EnchantID, it.Type)
				} else {
					note = "the worn enchant does not fit this item; simulated without an enchant"
				}
				if affixNote != "" {
					note = affixNote + "; " + note
				}
			}
			cands = append(cands, candidate{item: it, name: ni.Name, slot: slot, loadout: base.Replace(slot, ni), note: note})
		}
	}

	// Simulate. For paired slots (rings, trinkets) keep the better placement.
	byItem := map[int32]*Recommendation{}
	var order []int32
	for i, c := range cands {
		if in.Progress != nil {
			in.Progress(i+1, len(cands), c.name+" ("+c.slot+")")
		}
		if err := ctx.Err(); err != nil {
			return rep, err
		}
		r := Recommendation{ItemID: c.item.Id, Name: c.name, Ilvl: in.DB.Ilvl(c.item), Slot: c.slot, EnchantNote: c.note}
		if old, ok := base[c.slot]; ok {
			r.Replaces = &ItemRef{old.ItemID, in.DB.Name(old.ItemID)}
		}
		for _, s := range in.DB.Sources(c.item) {
			r.Sources = append(r.Sources, s.String())
		}
		r.Sources = dedupe(r.Sources)
		r.PublishedIn = published[c.item.Id]
		r.Sets = sets.Compare(in.DB, base.ItemIDs(), c.loadout.ItemIDs())
		for _, e := range live {
			r.Engines = append(r.Engines, compare(e, c.loadout))
		}
		for _, m := range rep.EnginesMissing {
			r.Engines = append(r.Engines, m)
		}
		r.Verdict, r.Direction = combine(r.Engines)
		if r.Sets.LosesBonus() && r.Replaces != nil {
			if sb := setBreak(c.slot); sb != nil {
				for _, o := range r.Engines {
					if o.Engine == sb.Engine && o.Status == "ok" {
						cp := *sb
						cp.ItemAlonePct = o.DeltaPct - sb.CostPct
						r.SetBreak = &cp
					}
				}
			}
		}
		r.sortKey = meanPct(r.Engines)
		if len(c.item.ItemEffects) > 0 {
			r.Limitations = append(r.Limitations, "the item has a proc or on-use effect; the result depends on how each engine models it")
		}
		for _, ch := range r.Sets.Changes {
			if !ch.BonusesKnown {
				r.Limitations = append(r.Limitations, fmt.Sprintf("set %q is in the item data but the engine defines no bonuses for it, so none were simulated", ch.Name))
			}
		}
		if prev, ok := byItem[c.item.Id]; !ok {
			rc := r
			byItem[c.item.Id] = &rc
			order = append(order, c.item.Id)
		} else if r.sortKey > prev.sortKey {
			*prev = r
		}
	}

	// Best configuration evaluated: the best clear upgrade per slot, simulated together.
	bestBySlot := map[string]*Recommendation{}
	for _, id := range order {
		r := byItem[id]
		if r.Direction != "upgrade" {
			continue
		}
		slot := r.Slot
		if b := bestBySlot[slot]; b == nil || r.sortKey > b.sortKey {
			bestBySlot[slot] = r
		}
	}
	// A ring or trinket can only fill one slot; if the same item won both, keep its better slot.
	usedItem := map[int32]string{}
	for _, slot := range snapshot.Slots {
		if r := bestBySlot[slot]; r != nil {
			if _, dup := usedItem[r.ItemID]; dup {
				delete(bestBySlot, slot)
				continue
			}
			usedItem[r.ItemID] = slot
		}
	}
	if len(bestBySlot) > 0 {
		combo := base
		bc := &BestConfig{SumOfSinglePct: map[string]float64{},
			Note: "Best configuration evaluated, not a proven optimum: the best clear single-item upgrade in each slot among the candidates simulated, then simulated together as one loadout. Second-best ring and trinket pairings and cross-slot set trade-offs were not searched."}
		for _, slot := range snapshot.Slots {
			r := bestBySlot[slot]
			if r == nil {
				continue
			}
			var ni snapshot.Item
			for _, c := range cands {
				if c.item.Id == r.ItemID && c.slot == slot {
					ni = c.loadout[slot]
				}
			}
			combo = combo.Replace(slot, ni)
			from := ItemRef{}
			if r.Replaces != nil {
				from = *r.Replaces
			}
			bc.Changes = append(bc.Changes, ConfigChange{Slot: slot, From: from, To: ItemRef{r.ItemID, r.Name}})
			for _, o := range r.Engines {
				if o.Status == "ok" {
					bc.SumOfSinglePct[o.Engine] += o.DeltaPct
				}
			}
		}
		bc.Sets = sets.Compare(in.DB, base.ItemIDs(), combo.ItemIDs())
		for _, e := range live {
			b := baselines[baseKey{e.ID(), in.Preset.Iterations.Refine}]
			c, err := e.Simulate(ctx, engine.Request{Snapshot: in.Snapshot, Loadout: combo, Preset: in.Preset, Iterations: in.Preset.Iterations.Refine})
			if err != nil {
				bc.Engines = append(bc.Engines, failure(e.ID(), err))
				continue
			}
			o := EngineOutcome{Engine: e.ID(), Status: "ok", BaselineDPS: b.DPS, CandidateDPS: c.DPS, DeltaDPS: c.DPS - b.DPS,
				Iterations: c.Iterations, EngineVersion: c.EngineVersion, GameDataVersion: c.GameDataVersion, Seed: c.Seed, SimulatedAt: c.SimulatedAt}
			o.DeltaPct = o.DeltaDPS / b.DPS * 100
			o.StdErrDPS = math.Sqrt(b.StdErr*b.StdErr + c.StdErr*c.StdErr)
			o.StdErrPct = o.StdErrDPS / b.DPS * 100
			bc.Engines = append(bc.Engines, o)
		}
		rep.BestEvaluated = bc
	}

	// Classify and explain.
	for _, id := range order {
		r := byItem[id]
		best := bestBySlot[r.Slot]
		switch r.Direction {
		case "upgrade":
			r.Classifications = append(r.Classifications, ClassImmediate)
			switch {
			case best != nil && best.ItemID == r.ItemID:
				r.Classifications = append(r.Classifications, ClassPersonalBis)
			case best != nil:
				r.Classifications = append(r.Classifications, ClassTemporary)
				r.ExpectedReplacement = &ItemRef{best.ItemID, best.Name}
				if best.sortKey-r.sortKey <= th.NearBisPct {
					r.Classifications = append(r.Classifications, ClassNearBis)
				}
			}
		case "downgrade":
			r.Classifications = append(r.Classifications, ClassDowngrade)
		}
		if len(r.PublishedIn) > 0 {
			r.Classifications = append(r.Classifications, ClassPublishedBis)
		}
		if owned[r.ItemID] {
			r.Classifications = append(r.Classifications, ClassOwned)
		}
		if r.Direction != "upgrade" {
			for _, ch := range r.Sets.Changes {
				if ch.PiecesAfter > ch.PiecesBefore && ch.NeededAfter > 0 && ch.BonusesKnown {
					r.Classifications = append(r.Classifications, ClassFutureSet)
					r.Limitations = append(r.Limitations, fmt.Sprintf("adds a piece of %s (%d worn, next bonus at %d); whether the completed bonus makes it an upgrade needs a multi-item simulation, which this report does not run", ch.Name, ch.PiecesAfter, ch.NextAfter))
					break
				}
			}
		}
		if len(r.Classifications) == 0 {
			r.Classifications = []string{ClassNotEvaluated}
		}
		r.Limitations = dedupe(r.Limitations)
		r.Explanation = explain(r, best)
		rep.Recommendations = append(rep.Recommendations, *r)
	}
	sort.SliceStable(rep.Recommendations, func(i, j int) bool { return rep.Recommendations[i].sortKey > rep.Recommendations[j].sortKey })

	rep.Notes = []string{
		"Percentages are relative to each engine's own baseline. Raw DPS from different engines is never averaged.",
		"WoWSims and MythicSim share ancestry (MythicSim's combat rules derive from the WoWSims lineage), so agreement is corroboration, not independent proof.",
		"Baseline and candidates use the same preset, seed and iteration count. A candidate whose difference is not clear after the screening pass is re-run at the refine count.",
		"personal_bis, temporary_upgrade and near_bis are relative to the candidates simulated in this report only, and to the best configuration evaluated (a greedy pick, verified by one combined simulation). They are not a global optimum.",
		"Single-item gains do not add up; see bestConfigurationEvaluated for the simulated combined result.",
	}
	return rep, nil
}

func failure(id string, err error) EngineOutcome {
	var un *engine.UnsupportedError
	switch {
	case errors.Is(err, engine.ErrUnavailable):
		return EngineOutcome{Engine: id, Status: "unavailable", Detail: err.Error()}
	case errors.As(err, &un):
		return EngineOutcome{Engine: id, Status: "unsupported", Detail: un.Reason}
	}
	return EngineOutcome{Engine: id, Status: "error", Detail: err.Error()}
}

func meanPct(os []EngineOutcome) float64 {
	sum, n := 0.0, 0
	for _, o := range os {
		if o.Status == "ok" {
			sum += o.DeltaPct
			n++
		}
	}
	if n == 0 {
		return math.Inf(-1)
	}
	return sum / float64(n)
}

// combine turns per-engine outcomes into one verdict class and a direction.
func combine(os []EngineOutcome) (verdict, direction string) {
	var dirs []string
	unsupported := 0
	for _, o := range os {
		switch o.Status {
		case "ok":
			dirs = append(dirs, o.Direction)
		case "unsupported":
			unsupported++
		}
	}
	switch len(dirs) {
	case 0:
		if unsupported > 0 {
			return UnsupportedMechanic, "unknown"
		}
		return NotSimulated, "unknown"
	case 1:
		return SingleEngine, dirs[0]
	}
	all := func(d string) bool {
		for _, x := range dirs {
			if x != d {
				return false
			}
		}
		return true
	}
	has := func(d string) bool {
		for _, x := range dirs {
			if x == d {
				return true
			}
		}
		return false
	}
	switch {
	case all("upgrade"):
		return ConfirmedUpgrade, "upgrade"
	case all("downgrade"):
		return ConfirmedDowngrade, "downgrade"
	case all("negligible"):
		return Negligible, "negligible"
	case has("upgrade") && has("downgrade"):
		return Conflicting, "unclear"
	default:
		return InsufficientConfidence, "unclear"
	}
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func joinCounts(ns []int32) string {
	var p []string
	for _, n := range ns {
		p = append(p, fmt.Sprint(n))
	}
	if len(p) == 1 {
		return p[0] + "-piece"
	}
	return strings.Join(p[:len(p)-1], "-, ") + "- and " + p[len(p)-1] + "-piece"
}

// explain writes the reason in plain words, using only facts in r.
func explain(r *Recommendation, best *Recommendation) string {
	var b strings.Builder
	var nums []string
	for _, o := range r.Engines {
		if o.Status == "ok" {
			nums = append(nums, fmt.Sprintf("%+.2f%% (%+.1f DPS) in %s", o.DeltaPct, o.DeltaDPS, engineName(o.Engine)))
		}
	}
	against := "an empty slot"
	if r.Replaces != nil {
		against = r.Replaces.Name
	}
	switch r.Direction {
	case "upgrade":
		fmt.Fprintf(&b, "%s in place of %s changes your simulated DPS by %s. It is an upgrade now.", r.Name, against, strings.Join(nums, " and "))
	case "downgrade":
		fmt.Fprintf(&b, "%s in place of %s changes your simulated DPS by %s. It is a downgrade now.", r.Name, against, strings.Join(nums, " and "))
	case "negligible":
		fmt.Fprintf(&b, "%s in place of %s changes your simulated DPS by %s. The difference is too small to matter.", r.Name, against, strings.Join(nums, " and "))
	case "unclear":
		fmt.Fprintf(&b, "%s in place of %s changes your simulated DPS by %s. The result is not clear enough to call.", r.Name, against, strings.Join(nums, " and "))
	default:
		fmt.Fprintf(&b, "%s could not be simulated.", r.Name)
	}
	switch r.Verdict {
	case SingleEngine:
		b.WriteString(" Only one engine was available, so this is not cross-checked.")
	case Conflicting:
		b.WriteString(" The two engines disagree on the direction.")
	case InsufficientConfidence:
		if len(nums) > 1 {
			b.WriteString(" The engines do not both give a clear answer.")
		}
	}
	for _, ch := range r.Sets.Changes {
		switch {
		case len(ch.Lost) > 0 && len(ch.Retained) > 0:
			fmt.Fprintf(&b, " %s goes from %d to %d pieces: you lose the %s bonus and keep the %s bonus.", ch.Name, ch.PiecesBefore, ch.PiecesAfter, joinCounts(ch.Lost), joinCounts(ch.Retained))
		case len(ch.Lost) > 0:
			fmt.Fprintf(&b, " %s goes from %d to %d pieces: you lose the %s bonus.", ch.Name, ch.PiecesBefore, ch.PiecesAfter, joinCounts(ch.Lost))
		case len(ch.Gained) > 0:
			fmt.Fprintf(&b, " %s goes from %d to %d pieces: this turns on the %s bonus.", ch.Name, ch.PiecesBefore, ch.PiecesAfter, joinCounts(ch.Gained))
		case ch.PiecesAfter > ch.PiecesBefore && ch.NeededAfter > 0:
			fmt.Fprintf(&b, " %s goes from %d to %d pieces; %d more for the %d-piece bonus.", ch.Name, ch.PiecesBefore, ch.PiecesAfter, ch.NeededAfter, ch.NextAfter)
		default:
			fmt.Fprintf(&b, " %s goes from %d to %d pieces with no bonus change.", ch.Name, ch.PiecesBefore, ch.PiecesAfter)
		}
	}
	if r.Sets.LosesBonus() || r.Sets.GainsBonus() {
		b.WriteString(" The simulation ran the whole loadout, so the set change is already in the number.")
	}
	if len(r.PublishedIn) > 0 {
		fmt.Fprintf(&b, " It is listed in %s.", r.PublishedIn[0])
		if r.Direction == "downgrade" {
			b.WriteString(" With your current gear it still simulates lower.")
		}
	}
	if r.Direction == "upgrade" && best != nil {
		if best.ItemID == r.ItemID {
			b.WriteString(" It is the best item simulated for this slot.")
		} else {
			fmt.Fprintf(&b, " %s simulated higher for this slot, so treat this as a temporary upgrade.", best.Name)
		}
	}
	if r.EnchantNote != "" {
		fmt.Fprintf(&b, " Enchant: %s.", r.EnchantNote)
	}
	return b.String()
}

func engineName(id string) string {
	switch id {
	case "wowsims":
		return "WoWSims"
	case "mythicsim":
		return "MythicSim"
	}
	return id
}
