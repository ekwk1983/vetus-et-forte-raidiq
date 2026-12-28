package recommend

import (
	"fmt"
	"strings"
)

// Markdown renders a report for people. Every figure is copied from the report.
func Markdown(r *Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# RaidIQ upgrade report: %s (%s)\n\n", r.Character, r.Spec)
	fmt.Fprintf(&b, "Generated %s. Preset: %s. Snapshot source: %s. Loadout %s.\n\n", r.GeneratedAt, r.Preset.Name, orDash(r.SnapshotSource), r.LoadoutHash)
	b.WriteString("## Baseline\n\n| Engine | DPS | Std. error | Iterations | Seed | Engine version |\n|---|---:|---:|---:|---:|---|\n")
	for _, x := range r.Baselines {
		fmt.Fprintf(&b, "| %s | %.2f | %.2f | %d | %d | %s |\n", engineName(x.Engine), x.DPS, x.StdErr, x.Iterations, x.Seed, x.EngineVersion)
	}
	for _, m := range r.EnginesMissing {
		fmt.Fprintf(&b, "| %s | not run | | | | %s: %s |\n", engineName(m.Engine), m.Status, m.Detail)
	}
	b.WriteString("\nWorn sets: ")
	if len(r.WornSets) == 0 {
		b.WriteString("none")
	}
	for i, s := range r.WornSets {
		if i > 0 {
			b.WriteString("; ")
		}
		fmt.Fprintf(&b, "%s %d pieces (bonuses at %v active", s.Name, s.Pieces, s.Active)
		if s.Next > 0 {
			fmt.Fprintf(&b, ", next at %d", s.Next)
		}
		b.WriteString(")")
	}
	b.WriteString("\n\n## Candidates\n\n| Item | Slot | Replaces | WoWSims | MythicSim | Verdict | Classification | Set change |\n|---|---|---|---:|---:|---|---|---|\n")
	nameCount := map[string]int{}
	for _, x := range r.Recommendations {
		nameCount[x.Name]++
	}
	for _, x := range r.Recommendations {
		rep := "-"
		if x.Replaces != nil {
			rep = x.Replaces.Name
		}
		v := x.Verdict
		if x.Verdict == SingleEngine {
			v = "single engine: " + x.Direction
		}
		name := x.Name
		if nameCount[x.Name] > 1 {
			name = fmt.Sprintf("%s (item %d)", x.Name, x.ItemID)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s | %s |\n", name, x.Slot, rep, cell(x.Engines, "wowsims"), cell(x.Engines, "mythicsim"),
			strings.ReplaceAll(v, "_", " "), strings.ReplaceAll(strings.Join(x.Classifications, ", "), "_", " "), setCell(x))
	}
	if bc := r.BestEvaluated; bc != nil {
		b.WriteString("\n## Best configuration evaluated\n\n" + bc.Note + "\n\n")
		for _, c := range bc.Changes {
			fmt.Fprintf(&b, "- %s: %s -> %s\n", c.Slot, c.From.Name, c.To.Name)
		}
		b.WriteString("\n")
		for _, o := range bc.Engines {
			if o.Status == "ok" {
				fmt.Fprintf(&b, "%s: %.2f -> %.2f DPS, %+.2f%% simulated together (± %.2f). The single-item gains add up to %+.2f%%, which is not the same thing.\n\n",
					engineName(o.Engine), o.BaselineDPS, o.CandidateDPS, o.DeltaPct, o.StdErrPct, bc.SumOfSinglePct[o.Engine])
			}
		}
		for _, ch := range bc.Sets.Changes {
			fmt.Fprintf(&b, "Set change: %s %d -> %d pieces, lost %v, gained %v, kept %v.\n\n", ch.Name, ch.PiecesBefore, ch.PiecesAfter, ch.Lost, ch.Gained, ch.Retained)
		}
	}
	b.WriteString("\n## Why\n\n")
	for _, x := range r.Recommendations {
		fmt.Fprintf(&b, "**%s.** %s", x.Name, x.Explanation)
		for _, l := range x.Limitations {
			fmt.Fprintf(&b, " Limitation: %s.", l)
		}
		b.WriteString("\n\n")
	}
	if len(r.Skipped) > 0 {
		b.WriteString("## Not simulated\n\n")
		for _, s := range r.Skipped {
			fmt.Fprintf(&b, "- %s: %s\n", s.Name, s.Reason)
		}
		b.WriteString("\n")
	}
	b.WriteString("## Notes\n\n")
	for _, n := range r.Notes {
		fmt.Fprintf(&b, "- %s\n", n)
	}
	fmt.Fprintf(&b, "- Thresholds: a difference is clear at %.0f standard errors; below %.2f%% it is negligible; near-BiS is within %.2f percentage points of the slot's best.\n",
		r.Thresholds.Z, r.Thresholds.NegligiblePct, r.Thresholds.NearBisPct)
	return b.String()
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func cell(os []EngineOutcome, id string) string {
	for _, o := range os {
		if o.Engine != id {
			continue
		}
		if o.Status != "ok" {
			return "not run"
		}
		return fmt.Sprintf("%+.2f%% ± %.2f", o.DeltaPct, o.StdErrPct)
	}
	return "not run"
}

func setCell(x Recommendation) string {
	var p []string
	for _, ch := range x.Sets.Changes {
		s := fmt.Sprintf("%s %d→%d", ch.Name, ch.PiecesBefore, ch.PiecesAfter)
		if len(ch.Lost) > 0 {
			s += fmt.Sprintf(", loses %s", joinCounts(ch.Lost))
		}
		if len(ch.Gained) > 0 {
			s += fmt.Sprintf(", gains %s", joinCounts(ch.Gained))
		}
		p = append(p, s)
	}
	if len(p) == 0 {
		return "-"
	}
	return strings.Join(p, "; ")
}

// SetText describes a recommendation's set changes in words, or "" for none.
func SetText(x Recommendation) string {
	if s := setCell(x); s != "-" {
		return strings.ReplaceAll(s, "→", " to ")
	}
	return ""
}
