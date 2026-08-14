package handler

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/protocol"
)

func TestAccountLoginCredentials769(t *testing.T) {
	var body protocol.MsgAccountLoginBody
	body.ClientVersion = clientVersion769
	copy(body.AccountName[:], "Tester")
	copy(body.AccountPassword[:], "secret")

	keys := [...]byte{
		0x7d, 0xda, 0x37, 0xd7, 0xea, 0x79, 0x91, 0x7d,
		0x4b, 0x4b, 0x85, 0x7d, 0x87, 0x81, 0x91, 0x7c,
		0x0f, 0x73, 0x91, 0x91, 0x87, 0x7d,
	}
	for i := range body.AccountPassword {
		body.AccountPassword[i] += keys[11-i]
	}
	for i := range body.AccountName {
		body.AccountName[i] += keys[15-i]
	}

	name, password := accountLoginCredentials(body)
	if name != "Tester" || password != "secret" {
		t.Fatalf("decoded credentials = %q/%q, want Tester/secret", name, password)
	}
}
