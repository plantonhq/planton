// Out-of-band change -- an optional Harness extension the runner discovers by
// type assertion, used by the REFRESH-CLEAN phase. A refresh right after an
// apply proves nothing is reported that nobody changed; this proves the other
// half: a setting someone changes in the provider's own console still reads
// as drift, so the rule that leaves out values only the provider computes
// never hides a real change.

package provider

import "context"

// OutOfBandChanger changes one setting the scenario declares on the object a
// lane deployed, through the provider's own API rather than the engine, and
// returns the setting's name as the engine's drift names it (an attribute
// name such as "logpush"). It returns "" with no error when it has no change
// to make for this kind; the phase then checks only that a refresh is clean.
// It runs after VERIFY-RES, so outputs are on tc.
type OutOfBandChanger interface {
	ChangeOutOfBand(ctx context.Context, tc *KindTestContext) (setting string, err error)
}
