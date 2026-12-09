package backend

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var versionCheckOnce sync.Once

// WarnContainerCLIVersion checks the installed container CLI once per process and
// prints a warning for versions older than 1.0.0.
func WarnContainerCLIVersion() {
	versionCheckOnce.Do(func() {
		warnContainerVersion()
	})
}

func warnContainerVersion() {
	out, err := exec.Command(bin, "--version").CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "WARNING: could not run %q --version: %v\n", bin, err)
		return
	}
	text := strings.TrimSpace(string(out))
	major, _, _, ok := parseContainerVersion(text)
	if !ok {
		fmt.Fprintf(os.Stderr,
			"WARNING: could not parse %q version from %q — expected container CLI 1.0.0+\n",
			bin, text,
		)
		return
	}
	if major < 1 {
		fmt.Fprintf(os.Stderr,
			"WARNING: %q reports %q — apple-compose expects container CLI 1.0.0+\n",
			bin, text,
		)
	}
}

var containerVersionRE = regexp.MustCompile(`(\d+)\.(\d+)\.(\d+)`)

func parseContainerVersion(text string) (major, minor, patch int, ok bool) {
	m := containerVersionRE.FindStringSubmatch(text)
	if len(m) != 4 {
		return 0, 0, 0, false
	}
	major, _ = strconv.Atoi(m[1])
	minor, _ = strconv.Atoi(m[2])
	patch, _ = strconv.Atoi(m[3])
	return major, minor, patch, true
}
