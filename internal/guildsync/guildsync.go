// Package guildsync sends a raider's results to the guild's store and reads
// everyone's results back. The store is a small Google Apps Script in front
// of a private Google Sheet (docs/google-sheets/Code.gs); the protocol is one
// JSON POST per action.
package guildsync

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Member is one raider's uploaded results.
type Member struct {
	Name       string           `json:"name"`
	Realm      string           `json:"realm"`
	Class      string           `json:"class,omitempty"`
	Spec       string           `json:"spec,omitempty"`
	ComputedAt string           `json:"computedAt,omitempty"`
	UploadedAt string           `json:"uploadedAt,omitempty"`
	Status     string           `json:"status,omitempty"`
	Preset     string           `json:"preset,omitempty"`
	Engines    []map[string]any `json:"engines,omitempty"`
	Items      []map[string]any `json:"items"`
}

const (
	maxBody    = 32 << 20
	MaxMembers = 300
	MaxItems   = 3000
)

var client = &http.Client{Timeout: 90 * time.Second}

// CheckURL accepts https addresses, and plain http only for this computer
// (used by tests). The guild code travels in the request, so it must not go
// over an unencrypted connection.
func CheckURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return fmt.Errorf("the guild address %q is not a web address", raw)
	}
	if u.Scheme == "https" {
		return nil
	}
	if u.Scheme == "http" {
		if ip := net.ParseIP(u.Hostname()); (ip != nil && ip.IsLoopback()) || u.Hostname() == "localhost" {
			return nil
		}
	}
	return errors.New("the guild address must start with https://")
}

func post(ctx context.Context, addr string, req map[string]any, out any) error {
	if err := CheckURL(addr); err != nil {
		return err
	}
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}
	// text/plain: Apps Script reads the raw body either way.
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, addr, bytes.NewReader(body))
	if err != nil {
		return err
	}
	r.Header.Set("Content-Type", "text/plain;charset=utf-8")
	r.Header.Set("User-Agent", "RaidIQ-companion")
	resp, err := client.Do(r)
	if err != nil {
		return fmt.Errorf("the guild store could not be reached: %w", err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return err
	}
	if len(b) > maxBody {
		return errors.New("the guild store's answer is too large")
	}
	var head struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(b, &head); err != nil {
		// A sign-in page or an error page: the deployment is not open to "Anyone", or the address is wrong.
		return fmt.Errorf("the guild store did not answer as expected (HTTP %d). Check the address and that the web app is deployed with access \"Anyone\"", resp.StatusCode)
	}
	if !head.OK {
		return fmt.Errorf("the guild store refused: %s", strings.TrimSpace(head.Error))
	}
	if out != nil {
		return json.Unmarshal(b, out)
	}
	return nil
}

// Upload stores one raider's results, replacing that raider's earlier ones.
func Upload(ctx context.Context, addr, code string, m Member) error {
	if len(m.Items) > MaxItems {
		return fmt.Errorf("%d items is more than the guild store takes (%d)", len(m.Items), MaxItems)
	}
	return post(ctx, addr, map[string]any{"v": 1, "action": "upload", "code": code, "member": m}, nil)
}

// Download returns every raider's results. It needs the officer code.
func Download(ctx context.Context, addr, code string) ([]Member, string, error) {
	var out struct {
		FetchedAt string   `json:"fetchedAt"`
		Members   []Member `json:"members"`
	}
	if err := post(ctx, addr, map[string]any{"v": 1, "action": "download", "code": code}, &out); err != nil {
		return nil, "", err
	}
	if len(out.Members) > MaxMembers {
		out.Members = out.Members[:MaxMembers]
	}
	for i := range out.Members {
		if len(out.Members[i].Items) > MaxItems {
			out.Members[i].Items = out.Members[i].Items[:MaxItems]
		}
	}
	return out.Members, out.FetchedAt, nil
}

// Invite is what a guild hands to a member as one line of text: where the
// store is and the code to use. An officer invite carries the officer code.
type Invite struct {
	URL     string `json:"u"`
	Code    string `json:"c"`
	Officer bool   `json:"o,omitempty"`
}

const invitePrefix = "RIQ1-"

// MakeInvite encodes an invite as one line.
func MakeInvite(in Invite) string {
	b, _ := json.Marshal(in)
	return invitePrefix + base64.RawURLEncoding.EncodeToString(b)
}

// ParseInvite finds an invite in pasted text (it may be surrounded by other
// words) and checks it.
func ParseInvite(text string) (Invite, error) {
	var in Invite
	i := strings.Index(text, invitePrefix)
	if i < 0 {
		return in, errors.New("no RaidIQ invite found (it starts with RIQ1-)")
	}
	tok := text[i+len(invitePrefix):]
	if j := strings.IndexFunc(tok, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	}); j >= 0 {
		tok = tok[:j]
	}
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(tok, "="))
	if err != nil || json.Unmarshal(b, &in) != nil {
		return in, errors.New("the invite is damaged; copy the whole line again")
	}
	if in.Code == "" {
		return in, errors.New("the invite holds no code")
	}
	if err := CheckURL(in.URL); err != nil {
		return in, err
	}
	return in, nil
}

// Ping checks an address and code with the store, and reports whether the
// code is the officer code.
func Ping(ctx context.Context, addr, code string) (officer bool, err error) {
	officer, _, err = PingInfo(ctx, addr, code)
	return officer, err
}

// PingInfo is Ping, and also returns the newest RaidIQ version the sheet's
// owner announced ("" when none, or when the sheet's script is older).
func PingInfo(ctx context.Context, addr, code string) (officer bool, latest string, err error) {
	var out struct {
		Officer bool   `json:"officer"`
		Latest  string `json:"latest"`
	}
	err = post(ctx, addr, map[string]any{"v": 1, "action": "ping", "code": code}, &out)
	if len(out.Latest) > 20 {
		out.Latest = ""
	}
	return out.Officer, out.Latest, err
}
