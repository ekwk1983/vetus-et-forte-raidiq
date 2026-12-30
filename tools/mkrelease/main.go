// Command mkrelease writes the signed file list of a RaidIQ release.
//
//	mkrelease -genkey update-key.local.txt
//	    makes the release key (once). The file holds the private half and
//	    must never be committed or shared; the public half is printed and
//	    goes into internal/update/pubkey.go.
//
//	mkrelease -dir out/release/0.4.0 -version 0.4.0 -key update-key.local.txt [-wowsims rev] [-mythicsim rev]
//	    lists every file in the folder with its size and SHA-256, writes
//	    raidiq-update.json there and signs it (raidiq-update.json.sig).
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"raidiq/internal/update"
)

func main() {
	genkey := flag.String("genkey", "", "make a release key and write its private half to this file")
	dir := flag.String("dir", "", "folder holding the release files")
	version := flag.String("version", "", "RaidIQ version of the release")
	keyFile := flag.String("key", "", "file holding the private half of the release key")
	ws := flag.String("wowsims", "", "WoWSims revision built in")
	ms := flag.String("mythicsim", "", "MythicSim revision built in")
	notes := flag.String("notes", "", "text file saying what changed, shown by the companion")
	flag.Parse()
	if err := run(*genkey, *dir, *version, *keyFile, *ws, *ms, *notes); err != nil {
		fmt.Fprintln(os.Stderr, "mkrelease:", err)
		os.Exit(1)
	}
}

func run(genkey, dir, version, keyFile, ws, ms, notes string) error {
	if genkey != "" {
		if _, err := os.Stat(genkey); err == nil {
			return fmt.Errorf("%s exists already; a new key would lock every installed companion out of updates", genkey)
		}
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		if err := os.WriteFile(genkey, []byte(base64.StdEncoding.EncodeToString(priv.Seed())+"\n"), 0o600); err != nil {
			return err
		}
		fmt.Println(base64.StdEncoding.EncodeToString(pub))
		return nil
	}
	if dir == "" || version == "" || keyFile == "" {
		return fmt.Errorf("-dir, -version and -key are needed")
	}
	b, err := os.ReadFile(keyFile)
	if err != nil {
		return err
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return fmt.Errorf("%s does not hold a release key", keyFile)
	}
	priv := ed25519.NewKeyFromSeed(seed)
	if built := update.ParsePublicKey(update.PublicKey); built == nil || !built.Equal(priv.Public()) {
		return fmt.Errorf("%s is not the key built into the companion (internal/update/pubkey.go); companions would refuse this release", keyFile)
	}

	m := update.Manifest{Version: version, Tag: "v" + version, Engines: map[string]string{}}
	if ws != "" {
		m.Engines["wowsims"] = ws
	}
	if ms != "" {
		m.Engines["mythicsim"] = ms
	}
	if notes != "" {
		text, err := os.ReadFile(notes)
		if err != nil {
			return err
		}
		if len(text) > 60000 {
			text = append(text[:60000], []byte("\n...")...)
		}
		m.Notes = strings.TrimSpace(strings.ReplaceAll(string(text), "\r\n", "\n"))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || e.Name() == update.ManifestName || e.Name() == update.SigName {
			continue
		}
		body, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}
		sum := sha256.Sum256(body)
		m.Files = append(m.Files, update.File{Name: e.Name(), SHA256: hex.EncodeToString(sum[:]), Size: int64(len(body))})
	}
	sort.Slice(m.Files, func(i, j int) bool { return m.Files[i].Name < m.Files[j].Name })
	if err := m.Check(); err != nil {
		return err
	}
	out, _ := json.MarshalIndent(m, "", "  ")
	out = append(out, '\n')
	if err := os.WriteFile(filepath.Join(dir, update.ManifestName), out, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, update.SigName), []byte(update.Sign(priv, out)), 0o644); err != nil {
		return err
	}
	for _, f := range m.Files {
		fmt.Printf("%-28s %10d  %s\n", f.Name, f.Size, f.SHA256[:16])
	}
	fmt.Println("signed release list written for RaidIQ", version)
	return nil
}
