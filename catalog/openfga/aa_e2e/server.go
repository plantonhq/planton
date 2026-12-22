package aa_e2e

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"

	"github.com/pkg/errors"
)

// serverImage is the OpenFGA release every lane runs against. It moves by hand, after a release's
// tag is pulled once.
const serverImage = "openfga/openfga:v1.23.1"

// containerLabel marks every harness container, so one a killed process left can be found.
const containerLabel = "dev.planton.e2e=openfga"

// leftoverAge is how old a harness container must be before Setup removes it: a prove run's whole
// go test timeout is 10 hours, so a younger one may belong to a live run in another process.
const leftoverAge = 12 * time.Hour

// containerName is the test process's container: the run id keeps two processes apart.
func containerName(runID string) string {
	return "planton-e2e-openfga-" + runID
}

// runArgs starts the server detached, removed when it stops, authenticating every call with the
// one pre-shared key. Docker picks a free loopback port for the API.
func runArgs(name, key string) []string {
	return []string{
		"run", "-d", "--rm",
		"--name", name,
		"--label", containerLabel,
		"-p", "127.0.0.1::8080",
		serverImage,
		"run",
		"--authn-method=preshared",
		"--authn-preshared-keys=" + key,
	}
}

// newKey is a random pre-shared key, new for every test process.
func newKey() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", errors.Wrap(err, "generating the pre-shared key")
	}
	return hex.EncodeToString(raw), nil
}

// apiURLFromPort reads `docker port <name> 8080/tcp` ("127.0.0.1:55001", one line per binding).
func apiURLFromPort(out string) (string, error) {
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		host, port, err := net.SplitHostPort(strings.TrimSpace(line))
		if err == nil && host == "127.0.0.1" && port != "" {
			return "http://127.0.0.1:" + port, nil
		}
	}
	return "", errors.Errorf("docker published no loopback port for the OpenFGA API (got %q)", out)
}

// removeLeftovers removes the harness containers killed processes left: those older than
// leftoverAge. A younger one may serve a lane another test process is running now.
func removeLeftovers(ctx context.Context) error {
	ids, err := docker(ctx, "ps", "-a", "-q", "--filter", "label="+containerLabel)
	if err != nil {
		return errors.Wrap(err, "listing OpenFGA harness containers")
	}
	if strings.TrimSpace(ids) == "" {
		return nil
	}
	created, err := docker(ctx, append([]string{"inspect", "--format", "{{.Name}} {{.Created}}"}, strings.Fields(ids)...)...)
	if err != nil {
		return errors.Wrap(err, "reading OpenFGA harness containers' ages")
	}
	for _, name := range leftovers(created, time.Now()) {
		fmt.Printf("  [openfga] removing container %s, left by an earlier run more than %s ago\n", name, leftoverAge)
		if _, err := docker(ctx, "rm", "-f", name); err != nil {
			return errors.Wrapf(err, "removing the leftover container %s", name)
		}
	}
	return nil
}

// leftovers reads `docker inspect --format '{{.Name}} {{.Created}}'` output, one container per
// line, and returns the names created more than leftoverAge before now. An unreadable time is
// never a leftover.
func leftovers(inspect string, now time.Time) []string {
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(inspect), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		created, err := time.Parse(time.RFC3339Nano, fields[1])
		if err == nil && now.Sub(created) > leftoverAge {
			names = append(names, strings.TrimPrefix(fields[0], "/"))
		}
	}
	return names
}

// docker runs the docker CLI and returns its stdout, or an error carrying its stderr.
func docker(ctx context.Context, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", errors.Errorf("docker %s: %v: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}
