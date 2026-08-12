package main

import "testing"

func TestGuildMarkID(t *testing.T) {
	tests := []struct {
		name string
		want uint16
		ok   bool
	}{
		{name: "1.bmp", want: 1, ok: true},
		{name: "c01000001.bmp", want: 1, ok: true},
		{name: "c12030042.bmp", want: 42, ok: true},
		{name: "c01000000.bmp", ok: false},
		{name: "not-a-mark.bmp", ok: false},
	}
	for _, tt := range tests {
		got, ok := guildMarkID(tt.name)
		if got != tt.want || ok != tt.ok {
			t.Errorf("guildMarkID(%q) = (%d, %v), want (%d, %v)", tt.name, got, ok, tt.want, tt.ok)
		}
	}
}
