package module

import "regexp"

var (
	accessStringShape = regexp.MustCompile(`^(on|off)((?: ~\S+)+)((?: resetchannels)?)((?: &\S+)*)((?: [+-]\S+)+)$`)
	opensWithAll      = regexp.MustCompile(`^ [+-]@all( |$)`)
)

// storedAccessString writes an access string the way ElastiCache stores it, with
// the Redis defaults written out. The provider compares the two as plain text,
// so the short form would show a change on every plan. Measured against the
// live API (2026-12-24):
//
//   - "resetchannels" comes before channel patterns, when any are named and
//     they are not "&*". With no channel pattern, nothing is added.
//   - "-@all" opens the command rules, unless they already open with "@all".
//
// Only the measured shape is completed: a state, key patterns, channel
// patterns, then command rules. Anything else is returned as written.
// Twin of stored_access_string in the Terraform module.
func storedAccessString(accessString string) string {
	parts := accessStringShape.FindStringSubmatch(accessString)
	if parts == nil {
		return accessString
	}
	state, keys, reset, channels, commands := parts[1], parts[2], parts[3], parts[4], parts[5]

	if channels != "" && channels != " &*" {
		reset = " resetchannels"
	}
	if !opensWithAll.MatchString(commands) {
		commands = " -@all" + commands
	}
	return state + keys + reset + channels + commands
}
