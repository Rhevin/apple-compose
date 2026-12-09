package cmd

import (
	"strings"
	"testing"
)

func TestExecKeepsCommandFlags(t *testing.T) {
	t.Cleanup(func() { execTTY, execInteractive = false, false })
	if err := execCmd.ParseFlags([]string{"-it", "web", "sh", "-c", "echo hi"}); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(execArgs("proj", execCmd.Flags().Args()), " ")
	if want := "exec --tty --interactive proj-web sh -c echo hi"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
