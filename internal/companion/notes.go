package companion

import (
	"regexp"
	"strings"
)

// NoteSection is what one version changed.
type NoteSection struct {
	Version string
	Text    string
}

var noteHead = regexp.MustCompile(`^RaidIQ (\d+\.\d+\.\d+)\s*$`)

// SplitNotes cuts a release's notes into one section per version. A release
// lists its own changes first and the earlier versions after, each under a
// line "RaidIQ 1.2.3". Text before the first such line belongs to latest.
func SplitNotes(latest, text string) []NoteSection {
	var out []NoteSection
	var cur *NoteSection
	var body []string
	flush := func() {
		if cur != nil {
			cur.Text = strings.TrimSpace(strings.Join(body, "\n"))
			if cur.Text != "" {
				out = append(out, *cur)
			}
		}
		body = nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if m := noteHead.FindStringSubmatch(line); m != nil {
			flush()
			cur = &NoteSection{Version: m[1]}
			continue
		}
		if cur == nil {
			if strings.TrimSpace(line) == "" {
				continue
			}
			cur = &NoteSection{Version: latest}
		}
		body = append(body, line)
	}
	flush()
	return out
}

// ReleaseNoteSections is the newest published release's notes, one section per version, newest first.
func (s *Service) ReleaseNoteSections() []NoteSection {
	version, text := s.ReleaseNotes()
	if version == "" {
		return nil
	}
	return SplitNotes(version, text)
}
