package main

// The state file remembers per note when it was first seen and when it was
// last edited substantially, so notes without frontmatter dates get stable
// dates and the stream can show edits. It lives in the garden itself
// (GARDEN_DIR/.garden/state.json, never published) and is written only by
// the export with -state.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"
	"unicode/utf8"
)

const (
	stateVersion = 1
	dayLayout    = "2006-01-02"
	// tendThreshold is the minimum change in body length (characters) since
	// the last edit that counts as an edit. Typo fixes stay invisible.
	tendThreshold = 40
)

type State struct {
	Version int                  `json:"version"`
	Notes   map[string]NoteState `json:"notes"`
}

type NoteState struct {
	FirstSeen string `json:"first_seen"`
	Hash      string `json:"hash"`
	// Chars is the body length when the note was first seen or last
	// edited: small changes do not move it, so they add up.
	Chars   int      `json:"chars"`
	Updated string   `json:"updated,omitempty"`
	Tended  []string `json:"tended,omitempty"`
}

func bodyHash(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

// updateState returns the state after seeing notes today. old is not
// modified. Notes missing from notes (deleted, drafted) keep their entry,
// so a note that comes back keeps its date.
func updateState(old State, notes []*Article, today time.Time) State {
	st := State{Version: stateVersion, Notes: make(map[string]NoteState, len(old.Notes)+len(notes))}
	for slug, ns := range old.Notes {
		ns.Tended = slices.Clone(ns.Tended)
		st.Notes[slug] = ns
	}
	todayStr := today.Format(dayLayout)
	for _, a := range notes {
		hash, chars := bodyHash(a.Body), utf8.RuneCountInString(a.Body)
		ns, known := st.Notes[a.Slug]
		switch {
		case !known:
			first := a.fmDate
			if first.IsZero() {
				first = a.modTime.In(siteZone)
			}
			ns = NoteState{FirstSeen: first.Format(dayLayout), Hash: hash, Chars: chars}
		case ns.Hash == hash:
			continue
		case abs(chars-ns.Chars) >= tendThreshold:
			ns.Hash, ns.Chars, ns.Updated = hash, chars, todayStr
			if n := len(ns.Tended); n == 0 || ns.Tended[n-1] != todayStr {
				ns.Tended = append(ns.Tended, todayStr)
			}
		default: // small change: new hash, same baseline
			ns.Hash = hash
		}
		st.Notes[a.Slug] = ns
	}
	return st
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// loadState reads the state file. A missing file is an empty state; a
// broken one is an error (better no deploy than every note re-dated).
func loadState(path string) (State, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return State{Version: stateVersion, Notes: map[string]NoteState{}}, nil
	}
	if err != nil {
		return State{}, err
	}
	var st State
	if err := json.Unmarshal(data, &st); err != nil {
		return State{}, fmt.Errorf("state file %s: %w", path, err)
	}
	if st.Version != stateVersion {
		return State{}, fmt.Errorf("state file %s: version %d, want %d", path, st.Version, stateVersion)
	}
	if st.Notes == nil {
		st.Notes = map[string]NoteState{}
	}
	return st, nil
}

// saveState writes the state atomically (temp file + rename) and leaves an
// unchanged file alone, so Syncthing does not sync it on every deploy.
func saveState(path string, st State) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".state-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after the rename
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// siteZone is Ruben's time zone: "today" and file dates are his days, not
// heimdall's UTC days.
var siteZone = func() *time.Location {
	if loc, err := time.LoadLocation("Europe/Berlin"); err == nil {
		return loc
	}
	return time.UTC
}()
