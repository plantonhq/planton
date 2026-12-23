package module

const (
	// OpCreatedAt is the exported output containing the creation timestamp.
	// No status output: fallback-origin deployment is asynchronous
	// (pending_deployment -> active), and a point-in-time phase is never a
	// stable output -- it flips on the first refresh after the
	// transition and re-plans forever.
	OpCreatedAt = "created_at"
	// No updated_at output: Cloudflare moves it about a second after the
	// create, as the deployment status moves (measured live 2026-12-22), so a
	// preview run in that moment would show a change nobody made.
	// No errors output: the server populates and clears the deployment-errors
	// list asynchronously after apply (the sibling custom hostname's
	// verification_errors measured live 2026-08-29) -- a transient diagnostic
	// is never a stable output.
	// OpZoneId is the exported output containing the Cloudflare zone ID
	// this singleton belongs to (the fallback origin has no resource id; its
	// API identity IS the zone).
	OpZoneId = "zone_id"
)
