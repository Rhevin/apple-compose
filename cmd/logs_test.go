package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrefixLines_LongLine(t *testing.T) {
	long := strings.Repeat("x", 200_000)
	var out bytes.Buffer
	prefixLines(strings.NewReader(long+"\nnext"), &out, "web")
	want := "[web] " + long + "\n[web] next\n"
	if out.String() != want {
		t.Fatalf("got %d bytes, want %d", out.Len(), len(want))
	}
}
