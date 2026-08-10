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

func TestParsePrimeNPCGenerators(t *testing.T) {
	path := filepath.Join(t.TempDir(), "NPCGener.txt")
	data := "# [0]\nLeader:\tPorco\nFollower:\t0\nMinuteGenerate:\t2\nMinGroup:\t1\nMaxGroup:\t3\nMaxNumMob:\t8\nRouteType:\t1\nFormation:\t4\nStartX:\t100\nStartY:\t200\nDestX:\t110\nDestY:\t210\nFightAction:\tAtaque\nDieAction2:\tMorreu\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := parsePrimeNPCGenerators(path)
	if err != nil {
		t.Fatalf("parsePrimeNPCGenerators: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("generators = %d, want 1", len(got))
	}
	g := got[0]
	if g.Leader != "Porco" || g.Follower != "" || g.MinuteGenerate != 2 || g.MaxGroup != 3 || g.SegX[0] != 100 || g.SegY[4] != 210 || g.FightAction[0] != "Ataque" || g.DieAction[1] != "Morreu" {
		t.Fatalf("generator = %+v", g)
	}
}

func TestParseItemCatalog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ItemList.csv")
	row := "10,Espada,mesh,7.8.9.10.11,12,13,14,15,16,0,EF_DAMAGE,42,EF_AC,3\n"
	if err := os.WriteFile(path, []byte(row), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := parseItemCatalog(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Index != 10 || got[0].Req != [5]int{7, 8, 9, 10, 11} || len(got[0].Effects) != 2 || got[0].Effects[0].Code != "EF_DAMAGE" {
		t.Fatalf("catalog = %+v", got)
	}
}
