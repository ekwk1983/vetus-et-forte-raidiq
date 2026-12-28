package published

import (
	"fmt"
	"testing"
)

func TestPagesFor(t *testing.T) {
	all := []string{"affliction-warlock", "arms-warrior", "warrior", "protection-warrior", "fury-protection-warrior", "hunter", "hunter-turret",
		"marksmanship-hunter", "marksmanship-hunter-turret", "survival-hunter", "survival-hunter-melee", "retribution-paladin", "shockadin-paladin",
		"ret-protection-paladin", "holy-paladin", "holy-protection-paladin", "protection-paladin", "holy-priest", "discipline-priest", "smite-priest",
		"shadow-priest", "fire-mage", "frostfire-mage", "frost-mage", "feral-druid", "feral-bear-druid", "elehance-shaman", "demonology-warlock-fire"}
	for _, c := range []struct{ class, spec, want string }{
		{"WARRIOR", "fury", "[fury-protection-warrior warrior]"},
		{"WARRIOR", "arms", "[arms-warrior]"},
		{"WARRIOR", "protection", "[protection-warrior]"},
		{"HUNTER", "beast_mastery", "[hunter hunter-turret]"},
		{"HUNTER", "marksman", "[marksmanship-hunter marksmanship-hunter-turret]"},
		{"HUNTER", "survival", "[survival-hunter survival-hunter-melee]"},
		{"PALADIN", "retribution", "[ret-protection-paladin retribution-paladin shockadin-paladin]"},
		{"PALADIN", "holy", "[holy-paladin holy-protection-paladin]"},
		{"PALADIN", "protection", "[protection-paladin]"},
		{"PRIEST", "holy_disc", "[discipline-priest holy-priest smite-priest]"},
		{"PRIEST", "shadow", "[shadow-priest]"},
		{"MAGE", "fire", "[fire-mage frostfire-mage]"},
		{"MAGE", "frost", "[frost-mage frostfire-mage]"},
		{"DRUID", "feral", "[feral-bear-druid feral-druid]"},
		{"SHAMAN", "enhancement", "[elehance-shaman]"},
		{"WARLOCK", "demonology", "[demonology-warlock-fire]"},
		{"ROGUE", "combat", "[]"},
	} {
		if got := fmt.Sprint(pagesFor(all, c.class, c.spec)); got != c.want {
			t.Errorf("%s %s: %s, want %s", c.class, c.spec, got, c.want)
		}
	}
}

func TestNameHasWord(t *testing.T) {
	for name, want := range map[string]bool{"raidFire.gear.json": true, "preraid.gear.json": false, "preraidFrost.gear.json": false, "fire_p1.gear.siml": true} {
		if got := nameHasWord(name, []string{"fire", "frostfire"}); got != want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
