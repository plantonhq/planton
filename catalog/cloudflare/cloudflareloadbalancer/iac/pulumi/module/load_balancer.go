package module

import (
	"github.com/pkg/errors"
	cloudflareloadbalancerv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflareloadbalancer/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/loadbalancer"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// load_balancer provisions the zone-scoped Cloudflare Load Balancer, wiring it to
// account-scoped pools referenced by ID/reference. Pools and their monitors are
// separate resources (CloudflareLoadBalancerPool / CloudflareLoadBalancerMonitor).
func load_balancer(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) (*loadbalancer.LoadBalancer, error) {
	spec := locals.CloudflareLoadBalancer.Spec

	var defaultPools pulumi.StringArray
	for _, p := range spec.DefaultPools {
		defaultPools = append(defaultPools, pulumi.String(p.GetValue()))
	}

	args := &loadbalancer.LoadBalancerArgs{
		ZoneId:       pulumi.String(spec.ZoneId.GetValue()),
		Name:         pulumi.String(spec.Hostname),
		DefaultPools: defaultPools,
		FallbackPool: pulumi.String(spec.FallbackPool.GetValue()),
	}

	if spec.Description != "" {
		args.Description = pulumi.StringPtr(spec.Description)
	}
	if spec.Proxied != nil {
		args.Proxied = pulumi.BoolPtr(*spec.Proxied)
	}
	if spec.Enabled != nil {
		args.Enabled = pulumi.BoolPtr(*spec.Enabled)
	}
	if spec.Ttl > 0 {
		args.Ttl = pulumi.Float64Ptr(spec.Ttl)
	}
	// session_affinity may be omitted when "none": the provider's schema
	// default IS "none" and the API echoes it, so the omission stays
	// convergent (measured live). steering_policy is DIFFERENT: the provider
	// defaults it to "" while the API canonicalizes and stores "off"/"geo",
	// so an omitted value re-plans after a blind import (measured live
	// 2026-08-28). ALWAYS send the canonical value, mirroring the API's
	// documented "" mapping: geo when any geo-pool map is set, otherwise off.
	if spec.SessionAffinity != cloudflareloadbalancerv1alpha1.CloudflareLoadBalancerSessionAffinity_none {
		args.SessionAffinity = pulumi.StringPtr(spec.SessionAffinity.String())
	}
	steeringPolicy := spec.SteeringPolicy.String()
	if spec.SteeringPolicy == cloudflareloadbalancerv1alpha1.CloudflareLoadBalancerSteeringPolicy_off {
		if len(spec.RegionPools) > 0 || len(spec.CountryPools) > 0 || len(spec.PopPools) > 0 {
			steeringPolicy = "geo"
		} else {
			steeringPolicy = "off"
		}
	}
	args.SteeringPolicy = pulumi.StringPtr(steeringPolicy)
	if spec.SessionAffinityTtl > 0 {
		args.SessionAffinityTtl = pulumi.Float64Ptr(spec.SessionAffinityTtl)
	}

	if saa := spec.SessionAffinityAttributes; saa != nil {
		// require_all_headers is sent ONLY when true: the API never echoes a
		// false back (GET returns null), so an always-sent false re-plans on
		// every refresh-inclusive plan forever (measured live 2026-08-28).
		saaArgs := &loadbalancer.LoadBalancerSessionAffinityAttributesArgs{}
		if saa.RequireAllHeaders {
			saaArgs.RequireAllHeaders = pulumi.BoolPtr(true)
		}
		if saa.DrainDuration > 0 {
			saaArgs.DrainDuration = pulumi.Float64Ptr(saa.DrainDuration)
		}
		if len(saa.Headers) > 0 {
			saaArgs.Headers = pulumi.ToStringArray(saa.Headers)
		}
		if saa.Samesite != "" {
			saaArgs.Samesite = pulumi.StringPtr(saa.Samesite)
		}
		if saa.Secure != "" {
			saaArgs.Secure = pulumi.StringPtr(saa.Secure)
		}
		if saa.ZeroDowntimeFailover != "" {
			saaArgs.ZeroDowntimeFailover = pulumi.StringPtr(saa.ZeroDowntimeFailover)
		}
		args.SessionAffinityAttributes = saaArgs
	}

	if m := geoPoolMap(spec.RegionPools); len(m) > 0 {
		args.RegionPools = m
	}
	if m := geoPoolMap(spec.CountryPools); len(m) > 0 {
		args.CountryPools = m
	}
	if m := geoPoolMap(spec.PopPools); len(m) > 0 {
		args.PopPools = m
	}

	if ar := spec.AdaptiveRouting; ar != nil {
		args.AdaptiveRouting = &loadbalancer.LoadBalancerAdaptiveRoutingArgs{
			FailoverAcrossPools: pulumi.BoolPtr(ar.FailoverAcrossPools),
		}
	}
	if ls := spec.LocationStrategy; ls != nil && (ls.Mode != "" || ls.PreferEcs != "") {
		lsArgs := &loadbalancer.LoadBalancerLocationStrategyArgs{}
		if ls.Mode != "" {
			lsArgs.Mode = pulumi.StringPtr(ls.Mode)
		}
		if ls.PreferEcs != "" {
			lsArgs.PreferEcs = pulumi.StringPtr(ls.PreferEcs)
		}
		args.LocationStrategy = lsArgs
	}
	if rs := spec.RandomSteering; rs != nil {
		rsArgs := &loadbalancer.LoadBalancerRandomSteeringArgs{}
		if rs.DefaultWeight > 0 {
			rsArgs.DefaultWeight = pulumi.Float64Ptr(rs.DefaultWeight)
		}
		if len(rs.PoolWeights) > 0 {
			weights := pulumi.Float64Map{}
			for k, v := range rs.PoolWeights {
				weights[k] = pulumi.Float64(v)
			}
			rsArgs.PoolWeights = weights
		}
		args.RandomSteering = rsArgs
	}

	if len(spec.Rules) > 0 {
		args.Rules = ruleArray(spec.Rules)
	}
	if len(spec.Networks) > 0 {
		args.Networks = pulumi.ToStringArray(spec.Networks)
	}
	// Sent only when the spec has pool sets: Cloudflare reads an empty list
	// back as null, so a sent empty list would re-plan forever. The provider
	// keeps live pool sets when the attribute is omitted, so a spec without
	// pool sets leaves an adopted load balancer's sets alone; a non-empty
	// list is sent whole, so removing one set of several removes it.
	if len(spec.PoolSets) > 0 {
		args.PoolSets = poolSetArray(spec.PoolSets)
	}

	created, err := loadbalancer.NewLoadBalancer(
		ctx,
		"load_balancer",
		args,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create cloudflare load balancer")
	}

	ctx.Export(OpLoadBalancerId, created.ID())
	ctx.Export(OpLoadBalancerDnsRecordName, created.Name)
	// The CNAME target for a Cloudflare load balancer is its hostname (clients
	// point their DNS at it); it is not the opaque load-balancer ID.
	ctx.Export(OpLoadBalancerCnameTarget, created.Name)
	ctx.Export(OpZoneId, created.ZoneId)

	return created, nil
}

// ruleArray converts the spec's typed rules list into the provider's rules[]
// shape. Override semantics need real presence: an unset override inherits the
// load balancer's setting, while an explicit value -- INCLUDING "none"/"off"/0
// -- overrides it. The spec carries presence on priority, session_affinity,
// and steering_policy (proto optional), so those are sent exactly when set.
// disabled is sent only when true (false is the provider default). terminates
// is sent as TRUE whenever the rule carries a fixed_response: Cloudflare
// auto-marks fixed-response rules terminating and echoes terminates=true on
// every read, so a null send re-plans the rules list after a blind import
// (measured live 2026-08-28); an explicit false is never sent -- it would
// fight the same echo. overrides is always sent, empty when the rule
// overrides nothing: Cloudflare stores a rule without overrides as
// "overrides": {}, so a null overrides differs from what a refresh reads,
// and any other change to the load balancer then plans every override
// member unknown; an empty object matches the read-back (measured live
// 2026-12-10 at provider 5.30).
func ruleArray(rules []*cloudflareloadbalancerv1alpha1.CloudflareLoadBalancerRule) loadbalancer.LoadBalancerRuleArray {
	out := loadbalancer.LoadBalancerRuleArray{}
	for _, r := range rules {
		ruleArgs := &loadbalancer.LoadBalancerRuleArgs{}
		if r.Name != "" {
			ruleArgs.Name = pulumi.StringPtr(r.Name)
		}
		if r.Condition != "" {
			ruleArgs.Condition = pulumi.StringPtr(r.Condition)
		}
		if r.Priority != nil {
			ruleArgs.Priority = pulumi.IntPtr(int(*r.Priority))
		}
		if r.Disabled {
			ruleArgs.Disabled = pulumi.BoolPtr(true)
		}
		if r.Terminates || r.FixedResponse != nil {
			ruleArgs.Terminates = pulumi.BoolPtr(true)
		}
		if fr := r.FixedResponse; fr != nil {
			frArgs := &loadbalancer.LoadBalancerRuleFixedResponseArgs{}
			if fr.ContentType != "" {
				frArgs.ContentType = pulumi.StringPtr(fr.ContentType)
			}
			if fr.Location != "" {
				frArgs.Location = pulumi.StringPtr(fr.Location)
			}
			if fr.MessageBody != "" {
				frArgs.MessageBody = pulumi.StringPtr(fr.MessageBody)
			}
			if fr.StatusCode != 0 {
				frArgs.StatusCode = pulumi.IntPtr(int(fr.StatusCode))
			}
			ruleArgs.FixedResponse = frArgs
		}
		ruleArgs.Overrides = ruleOverridesArgs(r.Overrides)
		out = append(out, ruleArgs)
	}
	return out
}

// ruleOverridesArgs converts one rule's steering overrides, mirroring the
// top-level send conventions field by field. A rule without overrides gets
// the empty object Cloudflare stores for it.
func ruleOverridesArgs(o *cloudflareloadbalancerv1alpha1.CloudflareLoadBalancerRuleOverrides) *loadbalancer.LoadBalancerRuleOverridesArgs {
	args := &loadbalancer.LoadBalancerRuleOverridesArgs{}
	if o == nil {
		return args
	}
	if ar := o.AdaptiveRouting; ar != nil {
		args.AdaptiveRouting = &loadbalancer.LoadBalancerRuleOverridesAdaptiveRoutingArgs{
			FailoverAcrossPools: pulumi.BoolPtr(ar.FailoverAcrossPools),
		}
	}
	if m := geoPoolMap(o.CountryPools); len(m) > 0 {
		args.CountryPools = m
	}
	if len(o.DefaultPools) > 0 {
		var pools pulumi.StringArray
		for _, p := range o.DefaultPools {
			pools = append(pools, pulumi.String(p.GetValue()))
		}
		args.DefaultPools = pools
	}
	if o.FallbackPool.GetValue() != "" {
		args.FallbackPool = pulumi.StringPtr(o.FallbackPool.GetValue())
	}
	if ls := o.LocationStrategy; ls != nil && (ls.Mode != "" || ls.PreferEcs != "") {
		lsArgs := &loadbalancer.LoadBalancerRuleOverridesLocationStrategyArgs{}
		if ls.Mode != "" {
			lsArgs.Mode = pulumi.StringPtr(ls.Mode)
		}
		if ls.PreferEcs != "" {
			lsArgs.PreferEcs = pulumi.StringPtr(ls.PreferEcs)
		}
		args.LocationStrategy = lsArgs
	}
	if m := geoPoolMap(o.PopPools); len(m) > 0 {
		args.PopPools = m
	}
	if rs := o.RandomSteering; rs != nil {
		rsArgs := &loadbalancer.LoadBalancerRuleOverridesRandomSteeringArgs{}
		if rs.DefaultWeight > 0 {
			rsArgs.DefaultWeight = pulumi.Float64Ptr(rs.DefaultWeight)
		}
		if len(rs.PoolWeights) > 0 {
			weights := pulumi.Float64Map{}
			for k, v := range rs.PoolWeights {
				weights[k] = pulumi.Float64(v)
			}
			rsArgs.PoolWeights = weights
		}
		args.RandomSteering = rsArgs
	}
	if m := geoPoolMap(o.RegionPools); len(m) > 0 {
		args.RegionPools = m
	}
	if o.SessionAffinity != nil {
		args.SessionAffinity = pulumi.StringPtr(o.SessionAffinity.String())
	}
	if saa := o.SessionAffinityAttributes; saa != nil {
		// Same only-when-true send as the top-level attributes: the API never
		// echoes a false require_all_headers back (measured live).
		saaArgs := &loadbalancer.LoadBalancerRuleOverridesSessionAffinityAttributesArgs{}
		if saa.RequireAllHeaders {
			saaArgs.RequireAllHeaders = pulumi.BoolPtr(true)
		}
		if saa.DrainDuration > 0 {
			saaArgs.DrainDuration = pulumi.Float64Ptr(saa.DrainDuration)
		}
		if len(saa.Headers) > 0 {
			saaArgs.Headers = pulumi.ToStringArray(saa.Headers)
		}
		if saa.Samesite != "" {
			saaArgs.Samesite = pulumi.StringPtr(saa.Samesite)
		}
		if saa.Secure != "" {
			saaArgs.Secure = pulumi.StringPtr(saa.Secure)
		}
		if saa.ZeroDowntimeFailover != "" {
			saaArgs.ZeroDowntimeFailover = pulumi.StringPtr(saa.ZeroDowntimeFailover)
		}
		args.SessionAffinityAttributes = saaArgs
	}
	if o.SessionAffinityTtl > 0 {
		args.SessionAffinityTtl = pulumi.Float64Ptr(o.SessionAffinityTtl)
	}
	if o.SteeringPolicy != nil {
		args.SteeringPolicy = pulumi.StringPtr(o.SteeringPolicy.String())
	}
	if o.Ttl > 0 {
		args.Ttl = pulumi.Float64Ptr(o.Ttl)
	}
	return args
}

// poolSetArray converts the spec's pool sets into the provider's pool_sets
// list, in order. match_all is the provider's match.default. Each set is
// sent the way Cloudflare stores it: disabled only when true (a false is
// never echoed), match only when it says something (match_all or a
// topology; an empty match is the same as none, which matches every
// request), default only when true, and overrides always, empty when the
// set overrides nothing, because Cloudflare stores a set without overrides
// as "overrides": {} (measured live 2026-12-10 at provider 5.30). The
// provider itself still re-plans pool sets after a refresh: it defaults
// disabled to false and overrides.steering_policy to "", neither of which
// Cloudflare stores (e2e/profile.yaml has the measurement).
func poolSetArray(poolSets []*cloudflareloadbalancerv1alpha1.CloudflareLoadBalancerPoolSet) loadbalancer.LoadBalancerPoolSetArray {
	out := loadbalancer.LoadBalancerPoolSetArray{}
	for _, ps := range poolSets {
		psArgs := &loadbalancer.LoadBalancerPoolSetArgs{}
		if ps.Disabled {
			psArgs.Disabled = pulumi.BoolPtr(true)
		}
		if ps.Name != "" {
			psArgs.Name = pulumi.StringPtr(ps.Name)
		}
		if m := ps.Match; m != nil && (m.MatchAll || m.Topology != nil) {
			matchArgs := &loadbalancer.LoadBalancerPoolSetMatchArgs{}
			if m.MatchAll {
				matchArgs.Default = pulumi.BoolPtr(true)
			}
			if t := m.Topology; t != nil {
				topologyArgs := &loadbalancer.LoadBalancerPoolSetMatchTopologyArgs{}
				if len(t.Countries) > 0 {
					topologyArgs.Countries = pulumi.ToStringArray(t.Countries)
				}
				if len(t.Pops) > 0 {
					topologyArgs.Pops = pulumi.ToStringArray(t.Pops)
				}
				if len(t.Regions) > 0 {
					topologyArgs.Regions = pulumi.ToStringArray(t.Regions)
				}
				matchArgs.Topology = topologyArgs
			}
			psArgs.Match = matchArgs
		}
		if fr := ps.FixedResponse; fr != nil {
			frArgs := &loadbalancer.LoadBalancerPoolSetFixedResponseArgs{}
			if fr.ContentType != "" {
				frArgs.ContentType = pulumi.StringPtr(fr.ContentType)
			}
			if fr.Location != "" {
				frArgs.Location = pulumi.StringPtr(fr.Location)
			}
			if fr.MessageBody != "" {
				frArgs.MessageBody = pulumi.StringPtr(fr.MessageBody)
			}
			if fr.StatusCode != 0 {
				frArgs.StatusCode = pulumi.IntPtr(int(fr.StatusCode))
			}
			psArgs.FixedResponse = frArgs
		}
		overridesArgs := &loadbalancer.LoadBalancerPoolSetOverridesArgs{}
		if o := ps.Overrides; o != nil {
			if len(o.Pools) > 0 {
				var pools pulumi.StringArray
				for _, p := range o.Pools {
					pools = append(pools, pulumi.String(p.GetValue()))
				}
				overridesArgs.Pools = pools
			}
			if o.FallbackPool.GetValue() != "" {
				overridesArgs.FallbackPool = pulumi.StringPtr(o.FallbackPool.GetValue())
			}
			if o.SteeringPolicy != nil {
				overridesArgs.SteeringPolicy = pulumi.StringPtr(o.SteeringPolicy.String())
			}
			if len(o.PoolWeights) > 0 {
				weights := pulumi.Float64Map{}
				for k, v := range o.PoolWeights {
					weights[k] = pulumi.Float64(v)
				}
				overridesArgs.PoolWeights = weights
			}
			if o.PoolDefaultWeight != nil {
				overridesArgs.PoolDefaultWeight = pulumi.Float64Ptr(*o.PoolDefaultWeight)
			}
		}
		psArgs.Overrides = overridesArgs
		out = append(out, psArgs)
	}
	return out
}

// geoPoolMap converts a list of geo-pool mappings into the provider's
// map[code] -> ordered pool IDs shape.
func geoPoolMap(entries []*cloudflareloadbalancerv1alpha1.CloudflareLoadBalancerGeoPools) pulumi.StringArrayMap {
	m := pulumi.StringArrayMap{}
	for _, gp := range entries {
		var ids pulumi.StringArray
		for _, p := range gp.PoolIds {
			ids = append(ids, pulumi.String(p.GetValue()))
		}
		m[gp.Code] = ids
	}
	return m
}
