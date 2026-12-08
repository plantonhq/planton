package module

import (
	"github.com/pkg/errors"
	cloudflarelistitemv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflarelistitem/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/listitem"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/shared"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// listItem writes a single entry into the target Cloudflare List. Exactly one of
// the item shapes (ip / asn / hostname / redirect) is set, matching the list kind.
func listItem(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) (*listitem.ListItem, error) {
	spec := locals.CloudflareListItem.Spec

	listId := ""
	if spec.ListId != nil {
		listId = spec.ListId.GetValue()
	}
	// list_id is spec-required; an empty value here means the valueFrom
	// reference never resolved. Fail loudly like the Terraform module's null
	// required attribute would -- deploying with "" would create the item
	// against a malformed API path and export an empty list_id output that
	// poisons every downstream consumer (import derivation, the E2E verifier's
	// probe path).
	if listId == "" {
		return nil, errors.New("spec.list_id resolved to an empty value -- the CloudflareList reference did not resolve")
	}

	args := &listitem.ListItemArgs{
		AccountId: pulumi.String(spec.AccountId),
		ListId:    pulumi.String(listId),
	}
	if spec.Comment != "" {
		args.Comment = pulumi.StringPtr(spec.Comment)
	}

	switch v := spec.Item.(type) {
	case *cloudflarelistitemv1alpha1.CloudflareListItemSpec_Ip:
		args.Ip = pulumi.StringPtr(v.Ip)
	case *cloudflarelistitemv1alpha1.CloudflareListItemSpec_Asn:
		args.Asn = pulumi.IntPtr(int(v.Asn))
	case *cloudflarelistitemv1alpha1.CloudflareListItemSpec_Hostname:
		h := v.Hostname
		hostnameArgs := &shared.ListItemHostnameArgs{
			UrlHostname: pulumi.String(h.UrlHostname),
		}
		if h.ExcludeExactHostname != nil {
			hostnameArgs.ExcludeExactHostname = pulumi.BoolPtr(h.GetExcludeExactHostname())
		}
		args.Hostname = hostnameArgs
	case *cloudflarelistitemv1alpha1.CloudflareListItemSpec_Redirect:
		r := v.Redirect
		redirectArgs := &shared.ListItemRedirectArgs{
			SourceUrl: pulumi.String(r.SourceUrl),
			TargetUrl: pulumi.String(r.TargetUrl),
		}
		if r.StatusCode != 0 {
			redirectArgs.StatusCode = pulumi.IntPtr(int(r.StatusCode))
		}
		// Omit false booleans for byte-for-byte parity with the Terraform module,
		// which sends null (provider default false) when unset.
		if r.IncludeSubdomains {
			redirectArgs.IncludeSubdomains = pulumi.BoolPtr(true)
		}
		if r.PreservePathSuffix {
			redirectArgs.PreservePathSuffix = pulumi.BoolPtr(true)
		}
		if r.PreserveQueryString {
			redirectArgs.PreserveQueryString = pulumi.BoolPtr(true)
		}
		if r.SubpathMatching {
			redirectArgs.SubpathMatching = pulumi.BoolPtr(true)
		}
		args.Redirect = redirectArgs
	}

	created, err := listitem.NewListItem(
		ctx,
		"list-item",
		args,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create cloudflare list item")
	}

	ctx.Export(OpItemId, created.ID())
	ctx.Export(OpListId, pulumi.String(listId))

	return created, nil
}
