package catalogbundle

import "regexp"

// machinePath matches a path on the machine that ran a proof: its temp
// folders and its users' homes. A reason a proof records is shown to every
// reader of the catalog, so it never names where the run kept its files. A
// bare /tmp is left alone: a reason may quote a path inside a container.
var machinePath = regexp.MustCompile(`(?:/var/folders/|/private/|/Users/|/home/)\S*`)

// MachinePath returns the first path on the proving machine a reason names,
// or "" when it names none. The prover refuses to record such a reason and
// the bundle's conformance refuses to ship one.
func MachinePath(reason string) string {
	return machinePath.FindString(reason)
}
