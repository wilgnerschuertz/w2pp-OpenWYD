package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPrimeSaveBuff(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Mortal.json"), []byte(`{"BUFF":{"BOXEXP":11,"PVM":22,"SAUDE":33,"SEPHIRA":44}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("ignored"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := loadPrimeSaveBuff(dir)
	if err != nil {
		t.Fatalf("loadPrimeSaveBuff: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("entries = %d, want 1", len(got))
	}
	if entry := got[0]; entry.CharacterName != "Mortal" || entry.BoxExp != 11 || entry.PVM != 22 || entry.Health != 33 || entry.Sephira != 44 {
		t.Fatalf("entry = %+v", entry)
	}
}
