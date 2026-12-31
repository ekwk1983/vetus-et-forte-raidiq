package companion

import "testing"

func TestSplitNotes(t *testing.T) {
	got := SplitNotes("0.4.4", "RaidIQ 0.4.4\r\n- new box\r\n\r\nWoWSims: no change (abc)\r\n\r\nRaidIQ 0.4.3\n- faster check\n\nRaidIQ 0.4.2\n")
	if len(got) != 2 || got[0].Version != "0.4.4" || got[0].Text != "- new box\n\nWoWSims: no change (abc)" ||
		got[1].Version != "0.4.3" || got[1].Text != "- faster check" {
		t.Errorf("sections: %+v", got)
	}
	// Notes without a version line belong to the release itself.
	got = SplitNotes("0.4.0", "\n- first\n- second\n")
	if len(got) != 1 || got[0].Version != "0.4.0" || got[0].Text != "- first\n- second" {
		t.Errorf("plain notes: %+v", got)
	}
	if got := SplitNotes("0.4.0", ""); len(got) != 0 {
		t.Errorf("empty notes: %+v", got)
	}
}
