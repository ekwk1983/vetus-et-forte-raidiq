package guildsync

import "testing"

func TestInviteRoundTrip(t *testing.T) {
	in := Invite{URL: "https://script.google.com/macros/s/AKfy_cb-x/exec", Code: "abc123", Officer: true}
	line := MakeInvite(in)
	got, err := ParseInvite("here you go:  " + line + "\r\n thanks")
	if err != nil || got != in {
		t.Fatalf("got %+v, %v", got, err)
	}
	for _, bad := range []string{"", "hello", "RIQ1-!!!", "RIQ1-" + "e30", MakeInvite(Invite{URL: "http://example.com/x", Code: "c"})} {
		if _, err := ParseInvite(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}
