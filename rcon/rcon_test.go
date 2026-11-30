package rcon

import (
	"bytes"
	"testing"
)

func TestEncodeDecode(t *testing.T) {
	var packet = Encode(7, typeCommand, "/silent-command rcon.print(1)")

	var id, body, err = Decode(bytes.NewReader(packet))
	if err != nil {
		t.Fatal(err)
	}
	if id != 7 || body != "/silent-command rcon.print(1)" {
		t.Errorf("got id %d and body %q", id, body)
	}
}

func TestDecodeRefusesBadSize(t *testing.T) {
	var _, _, err = Decode(bytes.NewReader([]byte{1, 0, 0, 0, 0}))
	if err == nil {
		t.Error("a packet smaller than the minimum was accepted")
	}
}
