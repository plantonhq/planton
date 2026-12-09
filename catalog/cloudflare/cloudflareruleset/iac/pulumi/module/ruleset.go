package module

import (
	"strings"

	"github.com/pkg/errors"
	cloudflarerulesetv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflareruleset/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	cfruleset "github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/ruleset"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func ruleset(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) (*cfruleset.Ruleset, error) {
	spec := locals.CloudflareRuleset.Spec

	rulesetArgs := &cfruleset.RulesetArgs{
		Kind:        pulumi.String(rulesetKindString(spec.GetRulesetKind())),
		Name:        pulumi.String(spec.Name),
		Phase:       pulumi.String(phaseString(spec.Phase)),
		Description: pulumi.String(spec.Description),
		Rules:       buildRules(spec.Rules),
	}

	if spec.ZoneId != nil {
		rulesetArgs.ZoneId = pulumi.String(spec.ZoneId.GetValue())
	}
	if spec.AccountId != "" {
		rulesetArgs.AccountId = pulumi.String(spec.AccountId)
	}

	created, err := cfruleset.NewRuleset(
		ctx,
		strings.ToLower(locals.CloudflareRuleset.Metadata.Name),
		rulesetArgs,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create cloudflare ruleset")
	}

	ctx.Export(OpRulesetId, created.ID())
	ctx.Export(OpVersion, created.Version)

	zoneId := ""
	if spec.ZoneId != nil {
		zoneId = spec.ZoneId.GetValue()
	}
	ctx.Export(OpZoneId, pulumi.String(zoneId))
	ctx.Export(OpPhase, pulumi.String(phaseString(spec.Phase)))
	ctx.Export(OpLastUpdated, created.LastUpdated)

	return created, nil
}

func buildRules(protoRules []*cloudflarerulesetv1alpha1.CloudflareRulesetRule) cfruleset.RulesetRuleArray {
	rules := make(cfruleset.RulesetRuleArray, 0, len(protoRules))
	for _, pr := range protoRules {
		rule := &cfruleset.RulesetRuleArgs{
			Expression:  pulumi.String(pr.Expression),
			Action:      pulumi.String(actionString(pr.Action)),
			Description: pulumi.String(pr.Description),
			Enabled:     pulumi.Bool(pr.GetEnabled()),
		}
		if pr.Ref != "" {
			rule.Ref = pulumi.String(pr.Ref)
		}
		if pr.ActionParameters != nil {
			rule.ActionParameters = buildActionParameters(pr.ActionParameters)
		}
		if pr.Ratelimit != nil {
			rule.Ratelimit = buildRatelimit(pr.Ratelimit)
		}
		if pr.Logging != nil {
			rule.Logging = &cfruleset.RulesetRuleLoggingArgs{
				Enabled: pulumi.Bool(pr.Logging.GetEnabled()),
			}
		}
		if pr.ExposedCredentialCheck != nil {
			rule.ExposedCredentialCheck = &cfruleset.RulesetRuleExposedCredentialCheckArgs{
				UsernameExpression: pulumi.String(pr.ExposedCredentialCheck.UsernameExpression),
				PasswordExpression: pulumi.String(pr.ExposedCredentialCheck.PasswordExpression),
			}
		}
		rules = append(rules, rule)
	}
	return rules
}

func buildRatelimit(rl *cloudflarerulesetv1alpha1.CloudflareRulesetRatelimit) *cfruleset.RulesetRuleRatelimitArgs {
	args := &cfruleset.RulesetRuleRatelimitArgs{
		Characteristics:  pulumi.ToStringArray(rl.Characteristics),
		Period:           pulumi.Int(int(rl.Period)),
		RequestsToOrigin: pulumi.Bool(rl.RequestsToOrigin),
	}
	if rl.CountingExpression != "" {
		args.CountingExpression = pulumi.String(rl.CountingExpression)
	}
	if rl.MitigationTimeout > 0 {
		args.MitigationTimeout = pulumi.Int(int(rl.MitigationTimeout))
	}
	if rl.RequestsPerPeriod > 0 {
		args.RequestsPerPeriod = pulumi.Int(int(rl.RequestsPerPeriod))
	}
	if rl.ScorePerPeriod > 0 {
		args.ScorePerPeriod = pulumi.Int(int(rl.ScorePerPeriod))
	}
	if rl.ScoreResponseHeaderName != "" {
		args.ScoreResponseHeaderName = pulumi.String(rl.ScoreResponseHeaderName)
	}
	return args
}

func buildActionParameters(ap *cloudflarerulesetv1alpha1.CloudflareRulesetActionParameters) *cfruleset.RulesetRuleActionParametersArgs {
	args := &cfruleset.RulesetRuleActionParametersArgs{}

	// Origin Rules (route)
	if ap.HostHeader != "" {
		args.HostHeader = pulumi.String(ap.HostHeader)
	}
	if ap.Origin != nil {
		args.Origin = &cfruleset.RulesetRuleActionParametersOriginArgs{
			Host: pulumi.String(ap.Origin.Host),
			Port: pulumi.Int(int(ap.Origin.Port)),
		}
	}
	if ap.Sni != nil {
		args.Sni = &cfruleset.RulesetRuleActionParametersSniArgs{
			Value: pulumi.String(ap.Sni.Value),
		}
	}

	// Block / serve_error inline response
	if ap.Response != nil {
		args.Response = &cfruleset.RulesetRuleActionParametersResponseArgs{
			StatusCode:  pulumi.Int(int(ap.Response.StatusCode)),
			Content:     pulumi.String(ap.Response.Content),
			ContentType: pulumi.String(ap.Response.ContentType),
		}
	}

	// Rewrite
	if ap.Uri != nil {
		uriArgs := &cfruleset.RulesetRuleActionParametersUriArgs{}
		if ap.Uri.Path != nil {
			uriArgs.Path = &cfruleset.RulesetRuleActionParametersUriPathArgs{
				Value:      pulumi.String(ap.Uri.Path.Value),
				Expression: pulumi.String(ap.Uri.Path.Expression),
			}
		}
		if ap.Uri.Query != nil {
			uriArgs.Query = &cfruleset.RulesetRuleActionParametersUriQueryArgs{
				Value:      pulumi.String(ap.Uri.Query.Value),
				Expression: pulumi.String(ap.Uri.Query.Expression),
			}
		}
		args.Uri = uriArgs
	}
	if len(ap.Headers) > 0 {
		headerMap := cfruleset.RulesetRuleActionParametersHeadersMap{}
		for name, header := range ap.Headers {
			headerMap[name] = &cfruleset.RulesetRuleActionParametersHeadersArgs{
				Operation:  pulumi.String(header.Operation),
				Value:      pulumi.String(header.Value),
				Expression: pulumi.String(header.Expression),
			}
		}
		args.Headers = headerMap
	}

	// Redirect
	if ap.FromValue != nil {
		fv := &cfruleset.RulesetRuleActionParametersFromValueArgs{
			StatusCode:          pulumi.Int(int(ap.FromValue.StatusCode)),
			PreserveQueryString: pulumi.Bool(ap.FromValue.PreserveQueryString),
		}
		if ap.FromValue.TargetUrl != nil {
			// The provider requires exactly one of value/expression; sending the
			// unused one as an empty string fails validation, so set only the
			// populated field.
			targetUrl := &cfruleset.RulesetRuleActionParametersFromValueTargetUrlArgs{}
			if ap.FromValue.TargetUrl.Value != "" {
				targetUrl.Value = pulumi.String(ap.FromValue.TargetUrl.Value)
			}
			if ap.FromValue.TargetUrl.Expression != "" {
				targetUrl.Expression = pulumi.String(ap.FromValue.TargetUrl.Expression)
			}
			fv.TargetUrl = targetUrl
		}
		args.FromValue = fv
	}
	if ap.FromList != nil {
		fromListName := ""
		if ap.FromList.Name != nil {
			fromListName = ap.FromList.Name.GetValue()
		}
		args.FromList = &cfruleset.RulesetRuleActionParametersFromListArgs{
			Name: pulumi.String(fromListName),
			Key:  pulumi.String(ap.FromList.Key),
		}
	}

	// Skip
	if len(ap.Phases) > 0 {
		args.Phases = pulumi.ToStringArray(ap.Phases)
	}
	if len(ap.Products) > 0 {
		args.Products = pulumi.ToStringArray(ap.Products)
	}
	if ap.Ruleset != "" {
		args.Ruleset = pulumi.String(ap.Ruleset)
	}
	if len(ap.Rulesets) > 0 {
		args.Rulesets = pulumi.ToStringArray(ap.Rulesets)
	}
	if len(ap.Rules) > 0 {
		// Skip specific rules inside other rulesets: map of ruleset ID -> rule IDs.
		m := pulumi.StringArrayMap{}
		for targetRulesetId, ruleIds := range ap.Rules {
			m[targetRulesetId] = pulumi.ToStringArray(ruleIds.Values)
		}
		args.Rules = m
	}

	// Execute
	if ap.Id != "" {
		args.Id = pulumi.String(ap.Id)
	}
	if ap.Overrides != nil {
		args.Overrides = buildOverrides(ap.Overrides)
	}
	if ap.MatchedData != nil {
		args.MatchedData = &cfruleset.RulesetRuleActionParametersMatchedDataArgs{
			PublicKey: pulumi.String(ap.MatchedData.PublicKey),
		}
	}

	// Compress response
	if len(ap.Algorithms) > 0 {
		algos := cfruleset.RulesetRuleActionParametersAlgorithmArray{}
		for _, a := range ap.Algorithms {
			algos = append(algos, &cfruleset.RulesetRuleActionParametersAlgorithmArgs{
				Name: pulumi.String(a.Name),
			})
		}
		args.Algorithms = algos
	}

	// Score
	if ap.Increment > 0 {
		args.Increment = pulumi.Int(int(ap.Increment))
	}

	// Serve error (inline)
	if ap.AssetName != "" {
		args.AssetName = pulumi.String(ap.AssetName)
	}
	if ap.Content != "" {
		args.Content = pulumi.String(ap.Content)
	}
	if ap.ContentType != "" {
		args.ContentType = pulumi.String(ap.ContentType)
	}
	if ap.StatusCode > 0 {
		args.StatusCode = pulumi.Int(int(ap.StatusCode))
	}

	// Configuration settings (set_config)
	args.AutomaticHttpsRewrites = optBool(ap.AutomaticHttpsRewrites)
	if ap.Autominify != nil {
		args.Autominify = &cfruleset.RulesetRuleActionParametersAutominifyArgs{
			Css:  optBool(ap.Autominify.Css),
			Html: optBool(ap.Autominify.Html),
			Js:   optBool(ap.Autominify.Js),
		}
	}
	args.Bic = optBool(ap.Bic)
	args.ContentConverter = optBool(ap.ContentConverter)
	args.DisableApps = optBool(ap.DisableApps)
	args.DisableRum = optBool(ap.DisableRum)
	args.DisableZaraz = optBool(ap.DisableZaraz)
	args.EmailObfuscation = optBool(ap.EmailObfuscation)
	args.Fonts = optBool(ap.Fonts)
	args.HotlinkProtection = optBool(ap.HotlinkProtection)
	args.Mirage = optBool(ap.Mirage)
	args.OpportunisticEncryption = optBool(ap.OpportunisticEncryption)
	if ap.Polish != "" {
		args.Polish = pulumi.String(ap.Polish)
	}
	args.RedirectsForAiTraining = optBool(ap.RedirectsForAiTraining)
	if ap.RequestBodyBuffering != "" {
		args.RequestBodyBuffering = pulumi.String(ap.RequestBodyBuffering)
	}
	if ap.ResponseBodyBuffering != "" {
		args.ResponseBodyBuffering = pulumi.String(ap.ResponseBodyBuffering)
	}
	args.RocketLoader = optBool(ap.RocketLoader)
	if ap.SecurityLevel != "" {
		args.SecurityLevel = pulumi.String(ap.SecurityLevel)
	}
	args.ServerSideExcludes = optBool(ap.ServerSideExcludes)
	if ap.Ssl != "" {
		args.Ssl = pulumi.String(ap.Ssl)
	}
	args.Sxg = optBool(ap.Sxg)
	args.WebmcpEnabled = optBool(ap.WebmcpEnabled)
	// A present wrapper is always sent, even empty: an empty list disables
	// every pack, while an absent wrapper keeps the live selection.
	if ap.WebmcpPacks != nil {
		packs := pulumi.StringArray{}
		for _, pack := range ap.WebmcpPacks.Values {
			packs = append(packs, pulumi.String(pack))
		}
		args.WebmcpPacks = packs
	}

	// Cache (set_cache_settings)
	if ap.Cache {
		args.Cache = pulumi.Bool(ap.Cache)
	}
	if len(ap.AdditionalCacheablePorts) > 0 {
		ports := make(pulumi.IntArray, 0, len(ap.AdditionalCacheablePorts))
		for _, p := range ap.AdditionalCacheablePorts {
			ports = append(ports, pulumi.Int(int(p)))
		}
		args.AdditionalCacheablePorts = ports
	}
	if ap.EdgeTtl != nil {
		edgeTtl := &cfruleset.RulesetRuleActionParametersEdgeTtlArgs{
			Mode:    pulumi.String(ap.EdgeTtl.Mode),
			Default: pulumi.Int(int(ap.EdgeTtl.DefaultTtl)),
		}
		if len(ap.EdgeTtl.StatusCodeTtls) > 0 {
			scTtls := cfruleset.RulesetRuleActionParametersEdgeTtlStatusCodeTtlArray{}
			for _, sct := range ap.EdgeTtl.StatusCodeTtls {
				entry := &cfruleset.RulesetRuleActionParametersEdgeTtlStatusCodeTtlArgs{
					Value: pulumi.Int(int(sct.Value)),
				}
				if sct.StatusCode > 0 {
					entry.StatusCode = pulumi.Int(int(sct.StatusCode))
				}
				if sct.StatusCodeRange != nil {
					entry.StatusCodeRange = &cfruleset.RulesetRuleActionParametersEdgeTtlStatusCodeTtlStatusCodeRangeArgs{
						From: pulumi.Int(int(sct.StatusCodeRange.From)),
						To:   pulumi.Int(int(sct.StatusCodeRange.To)),
					}
				}
				scTtls = append(scTtls, entry)
			}
			edgeTtl.StatusCodeTtls = scTtls
		}
		args.EdgeTtl = edgeTtl
	}
	if ap.BrowserTtl != nil {
		args.BrowserTtl = &cfruleset.RulesetRuleActionParametersBrowserTtlArgs{
			Mode:    pulumi.String(ap.BrowserTtl.Mode),
			Default: pulumi.Int(int(ap.BrowserTtl.DefaultTtl)),
		}
	}
	if ap.ServeStale != nil {
		args.ServeStale = &cfruleset.RulesetRuleActionParametersServeStaleArgs{
			DisableStaleWhileUpdating: pulumi.Bool(ap.ServeStale.DisableStaleWhileUpdating),
		}
	}
	if ap.CacheKey != nil {
		args.CacheKey = buildCacheKey(ap.CacheKey)
	}
	if ap.CacheReserve != nil {
		cr := &cfruleset.RulesetRuleActionParametersCacheReserveArgs{
			Eligible: pulumi.Bool(ap.CacheReserve.Eligible),
		}
		if ap.CacheReserve.MinimumFileSize > 0 {
			cr.MinimumFileSize = pulumi.Int(int(ap.CacheReserve.MinimumFileSize))
		}
		args.CacheReserve = cr
	}
	// Unset leaves the argument out, so the rule carries no override and the
	// zone keeps Cloudflare's platform default for origin range requests.
	if orr := ap.OriginRangeRequests; orr != nil {
		args.OriginRangeRequests = &cfruleset.RulesetRuleActionParametersOriginRangeRequestsArgs{
			Mode: pulumi.String(orr.Mode),
		}
	}
	args.OriginCacheControl = optBool(ap.OriginCacheControl)
	args.OriginErrorPagePassthru = optBool(ap.OriginErrorPagePassthru)
	if ap.ReadTimeout > 0 {
		args.ReadTimeout = pulumi.Int(int(ap.ReadTimeout))
	}
	args.RespectStrongEtags = optBool(ap.RespectStrongEtags)
	args.StripEtags = optBool(ap.StripEtags)
	args.StripLastModified = optBool(ap.StripLastModified)
	args.StripSetCookie = optBool(ap.StripSetCookie)
	if v := ap.Vary; v != nil {
		vary := &cfruleset.RulesetRuleActionParametersVaryArgs{}
		if v.Default != nil {
			vary.Default = &cfruleset.RulesetRuleActionParametersVaryDefaultArgs{Action: pulumi.String(v.Default.Action)}
		}
		if len(v.Headers) > 0 {
			headers := cfruleset.RulesetRuleActionParametersVaryHeadersMap{}
			for name, h := range v.Headers {
				header := cfruleset.RulesetRuleActionParametersVaryHeadersArgs{Action: pulumi.String(h.Action)}
				if len(h.MediaTypes) > 0 {
					header.MediaTypes = pulumi.ToStringArray(h.MediaTypes)
				}
				if len(h.Languages) > 0 {
					header.Languages = pulumi.ToStringArray(h.Languages)
				}
				headers[name] = header
			}
			vary.Headers = headers
		}
		args.Vary = vary
	}

	// Log custom fields
	if len(ap.CookieFields) > 0 {
		args.CookieFields = logFieldArray(ap.CookieFields)
	}
	if len(ap.RequestFields) > 0 {
		fields := cfruleset.RulesetRuleActionParametersRequestFieldArray{}
		for _, f := range ap.RequestFields {
			fields = append(fields, &cfruleset.RulesetRuleActionParametersRequestFieldArgs{Name: pulumi.String(f.Name)})
		}
		args.RequestFields = fields
	}
	if len(ap.TransformedRequestFields) > 0 {
		fields := cfruleset.RulesetRuleActionParametersTransformedRequestFieldArray{}
		for _, f := range ap.TransformedRequestFields {
			fields = append(fields, &cfruleset.RulesetRuleActionParametersTransformedRequestFieldArgs{Name: pulumi.String(f.Name)})
		}
		args.TransformedRequestFields = fields
	}
	if len(ap.ResponseFields) > 0 {
		fields := cfruleset.RulesetRuleActionParametersResponseFieldArray{}
		for _, f := range ap.ResponseFields {
			fields = append(fields, &cfruleset.RulesetRuleActionParametersResponseFieldArgs{
				Name:               pulumi.String(f.Name),
				PreserveDuplicates: pulumi.Bool(f.PreserveDuplicates),
			})
		}
		args.ResponseFields = fields
	}
	if len(ap.RawResponseFields) > 0 {
		fields := cfruleset.RulesetRuleActionParametersRawResponseFieldArray{}
		for _, f := range ap.RawResponseFields {
			fields = append(fields, &cfruleset.RulesetRuleActionParametersRawResponseFieldArgs{
				Name:               pulumi.String(f.Name),
				PreserveDuplicates: pulumi.Bool(f.PreserveDuplicates),
			})
		}
		args.RawResponseFields = fields
	}

	// Set Cache-Control directives
	if ap.MaxAge != nil {
		args.MaxAge = &cfruleset.RulesetRuleActionParametersMaxAgeArgs{
			Operation: pulumi.String(ap.MaxAge.Operation), Value: optInt(ap.MaxAge.Value), CloudflareOnly: pulumi.Bool(ap.MaxAge.CloudflareOnly),
		}
	}
	if ap.SMaxage != nil {
		args.SMaxage = &cfruleset.RulesetRuleActionParametersSMaxageArgs{
			Operation: pulumi.String(ap.SMaxage.Operation), Value: optInt(ap.SMaxage.Value), CloudflareOnly: pulumi.Bool(ap.SMaxage.CloudflareOnly),
		}
	}
	if ap.StaleWhileRevalidate != nil {
		args.StaleWhileRevalidate = &cfruleset.RulesetRuleActionParametersStaleWhileRevalidateArgs{
			Operation: pulumi.String(ap.StaleWhileRevalidate.Operation), Value: optInt(ap.StaleWhileRevalidate.Value), CloudflareOnly: pulumi.Bool(ap.StaleWhileRevalidate.CloudflareOnly),
		}
	}
	if ap.StaleIfError != nil {
		args.StaleIfError = &cfruleset.RulesetRuleActionParametersStaleIfErrorArgs{
			Operation: pulumi.String(ap.StaleIfError.Operation), Value: optInt(ap.StaleIfError.Value), CloudflareOnly: pulumi.Bool(ap.StaleIfError.CloudflareOnly),
		}
	}
	if ap.Private != nil {
		args.Private = &cfruleset.RulesetRuleActionParametersPrivateArgs{
			Operation: pulumi.String(ap.Private.Operation), Qualifiers: pulumi.ToStringArray(ap.Private.Qualifiers), CloudflareOnly: pulumi.Bool(ap.Private.CloudflareOnly),
		}
	}
	if ap.NoCache != nil {
		args.NoCache = &cfruleset.RulesetRuleActionParametersNoCacheArgs{
			Operation: pulumi.String(ap.NoCache.Operation), Qualifiers: pulumi.ToStringArray(ap.NoCache.Qualifiers), CloudflareOnly: pulumi.Bool(ap.NoCache.CloudflareOnly),
		}
	}
	if ap.MustRevalidate != nil {
		args.MustRevalidate = &cfruleset.RulesetRuleActionParametersMustRevalidateArgs{Operation: pulumi.String(ap.MustRevalidate.Operation), CloudflareOnly: pulumi.Bool(ap.MustRevalidate.CloudflareOnly)}
	}
	if ap.ProxyRevalidate != nil {
		args.ProxyRevalidate = &cfruleset.RulesetRuleActionParametersProxyRevalidateArgs{Operation: pulumi.String(ap.ProxyRevalidate.Operation), CloudflareOnly: pulumi.Bool(ap.ProxyRevalidate.CloudflareOnly)}
	}
	if ap.MustUnderstand != nil {
		args.MustUnderstand = &cfruleset.RulesetRuleActionParametersMustUnderstandArgs{Operation: pulumi.String(ap.MustUnderstand.Operation), CloudflareOnly: pulumi.Bool(ap.MustUnderstand.CloudflareOnly)}
	}
	if ap.NoTransform != nil {
		args.NoTransform = &cfruleset.RulesetRuleActionParametersNoTransformArgs{Operation: pulumi.String(ap.NoTransform.Operation), CloudflareOnly: pulumi.Bool(ap.NoTransform.CloudflareOnly)}
	}
	if ap.Immutable != nil {
		args.Immutable = &cfruleset.RulesetRuleActionParametersImmutableArgs{Operation: pulumi.String(ap.Immutable.Operation), CloudflareOnly: pulumi.Bool(ap.Immutable.CloudflareOnly)}
	}
	if ap.NoStore != nil {
		args.NoStore = &cfruleset.RulesetRuleActionParametersNoStoreArgs{Operation: pulumi.String(ap.NoStore.Operation), CloudflareOnly: pulumi.Bool(ap.NoStore.CloudflareOnly)}
	}
	if ap.Public != nil {
		args.Public = &cfruleset.RulesetRuleActionParametersPublicArgs{Operation: pulumi.String(ap.Public.Operation), CloudflareOnly: pulumi.Bool(ap.Public.CloudflareOnly)}
	}

	// Set cache tags
	if ap.Operation != "" {
		args.Operation = pulumi.String(ap.Operation)
	}
	if len(ap.Values) > 0 {
		args.Values = pulumi.ToStringArray(ap.Values)
	}
	if ap.Expression != "" {
		args.Expression = pulumi.String(ap.Expression)
	}

	return args
}

func buildCacheKey(ck *cloudflarerulesetv1alpha1.CloudflareRulesetCacheKey) *cfruleset.RulesetRuleActionParametersCacheKeyArgs {
	args := &cfruleset.RulesetRuleActionParametersCacheKeyArgs{
		CacheByDeviceType:       optBool(ck.CacheByDeviceType),
		CacheDeceptionArmor:     optBool(ck.CacheDeceptionArmor),
		IgnoreQueryStringsOrder: optBool(ck.IgnoreQueryStringsOrder),
	}
	if ck.CustomKey != nil {
		custom := &cfruleset.RulesetRuleActionParametersCacheKeyCustomKeyArgs{}
		if ck.CustomKey.Cookie != nil {
			custom.Cookie = &cfruleset.RulesetRuleActionParametersCacheKeyCustomKeyCookieArgs{
				CheckPresences: pulumi.ToStringArray(ck.CustomKey.Cookie.CheckPresence),
				Includes:       pulumi.ToStringArray(ck.CustomKey.Cookie.Include),
			}
		}
		if ck.CustomKey.Header != nil {
			header := &cfruleset.RulesetRuleActionParametersCacheKeyCustomKeyHeaderArgs{
				CheckPresences: pulumi.ToStringArray(ck.CustomKey.Header.CheckPresence),
				ExcludeOrigin:  optBool(ck.CustomKey.Header.ExcludeOrigin),
				Includes:       pulumi.ToStringArray(ck.CustomKey.Header.Include),
			}
			if len(ck.CustomKey.Header.Contains) > 0 {
				m := pulumi.StringArrayMap{}
				for k, v := range ck.CustomKey.Header.Contains {
					m[k] = pulumi.ToStringArray(v.Values)
				}
				header.Contains = m
			}
			custom.Header = header
		}
		if ck.CustomKey.Host != nil {
			custom.Host = &cfruleset.RulesetRuleActionParametersCacheKeyCustomKeyHostArgs{
				Resolved: optBool(ck.CustomKey.Host.Resolved),
			}
		}
		if ck.CustomKey.QueryString != nil {
			qs := &cfruleset.RulesetRuleActionParametersCacheKeyCustomKeyQueryStringArgs{}
			if ck.CustomKey.QueryString.Include != nil {
				qs.Include = &cfruleset.RulesetRuleActionParametersCacheKeyCustomKeyQueryStringIncludeArgs{
					Lists: pulumi.ToStringArray(ck.CustomKey.QueryString.Include.List),
					All:   optBool(ck.CustomKey.QueryString.Include.All),
				}
			}
			if ck.CustomKey.QueryString.Exclude != nil {
				qs.Exclude = &cfruleset.RulesetRuleActionParametersCacheKeyCustomKeyQueryStringExcludeArgs{
					Lists: pulumi.ToStringArray(ck.CustomKey.QueryString.Exclude.List),
					All:   optBool(ck.CustomKey.QueryString.Exclude.All),
				}
			}
			custom.QueryString = qs
		}
		if ck.CustomKey.User != nil {
			custom.User = &cfruleset.RulesetRuleActionParametersCacheKeyCustomKeyUserArgs{
				DeviceType: optBool(ck.CustomKey.User.DeviceType),
				Geo:        optBool(ck.CustomKey.User.Geo),
				Lang:       optBool(ck.CustomKey.User.Lang),
			}
		}
		args.CustomKey = custom
	}
	return args
}

func logFieldArray(fields []*cloudflarerulesetv1alpha1.CloudflareRulesetLogField) cfruleset.RulesetRuleActionParametersCookieFieldArray {
	out := cfruleset.RulesetRuleActionParametersCookieFieldArray{}
	for _, f := range fields {
		out = append(out, &cfruleset.RulesetRuleActionParametersCookieFieldArgs{Name: pulumi.String(f.Name)})
	}
	return out
}

func buildOverrides(o *cloudflarerulesetv1alpha1.CloudflareRulesetOverrides) *cfruleset.RulesetRuleActionParametersOverridesArgs {
	ov := &cfruleset.RulesetRuleActionParametersOverridesArgs{}
	if o.Action != "" {
		ov.Action = pulumi.String(o.Action)
	}
	if o.Enabled {
		ov.Enabled = pulumi.Bool(o.Enabled)
	}
	if o.SensitivityLevel != "" {
		ov.SensitivityLevel = pulumi.String(o.SensitivityLevel)
	}
	if len(o.Categories) > 0 {
		cats := cfruleset.RulesetRuleActionParametersOverridesCategoryArray{}
		for _, c := range o.Categories {
			cats = append(cats, &cfruleset.RulesetRuleActionParametersOverridesCategoryArgs{
				Category:         pulumi.String(c.Category),
				Action:           pulumi.String(c.Action),
				Enabled:          pulumi.Bool(c.Enabled),
				SensitivityLevel: pulumi.String(c.SensitivityLevel),
			})
		}
		ov.Categories = cats
	}
	if len(o.Rules) > 0 {
		rules := cfruleset.RulesetRuleActionParametersOverridesRuleArray{}
		for _, r := range o.Rules {
			rules = append(rules, &cfruleset.RulesetRuleActionParametersOverridesRuleArgs{
				Id:               pulumi.String(r.Id),
				Action:           pulumi.String(r.Action),
				Enabled:          pulumi.Bool(r.Enabled),
				ScoreThreshold:   pulumi.Int(int(r.ScoreThreshold)),
				SensitivityLevel: pulumi.String(r.SensitivityLevel),
			})
		}
		ov.Rules = rules
	}
	return ov
}

// optBool returns a pulumi bool input for a proto3 optional bool, or nil when unset
// so the provider's computed default applies.
func optBool(b *bool) pulumi.BoolPtrInput {
	if b == nil {
		return nil
	}
	return pulumi.Bool(*b)
}

// optInt returns a pulumi int input for a value, or nil when it is zero (unset).
func optInt(v int64) pulumi.IntPtrInput {
	if v == 0 {
		return nil
	}
	return pulumi.Int(int(v))
}

func rulesetKindString(k cloudflarerulesetv1alpha1.CloudflareRulesetSpec_RulesetKind) string {
	switch k {
	case cloudflarerulesetv1alpha1.CloudflareRulesetSpec_zone:
		return "zone"
	case cloudflarerulesetv1alpha1.CloudflareRulesetSpec_custom:
		return "custom"
	case cloudflarerulesetv1alpha1.CloudflareRulesetSpec_managed:
		return "managed"
	case cloudflarerulesetv1alpha1.CloudflareRulesetSpec_root:
		return "root"
	default:
		return "zone"
	}
}

func phaseString(p cloudflarerulesetv1alpha1.CloudflareRulesetSpec_Phase) string {
	return p.String()
}

func actionString(a cloudflarerulesetv1alpha1.CloudflareRulesetRule_Action) string {
	return a.String()
}
