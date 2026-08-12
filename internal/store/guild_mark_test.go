package store

import "testing"

func TestValidGuildMarkBMP(t *testing.T) {
	mark := make([]byte, guildMarkBMPMin)
	mark[0], mark[1] = 'B', 'M'
	mark[18], mark[22] = guildMarkWidth, guildMarkHeight
	mark[28] = 24
	if !validGuildMarkBMP(mark) {
		t.Fatal("validGuildMarkBMP() = false")
	}
	mark[18] = 15
	if validGuildMarkBMP(mark) {
		t.Fatal("validGuildMarkBMP() = true for invalid width")
	}
}
