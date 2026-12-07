# App Runner Leaves the Catalog

**Date**: December 7, 2026
**Type**: Removal (four AWS kinds; breaking for the catalog kind enum)
**Components**: `catalog/aws/awsapprunner*` (deleted), `shared/catalogkind/catalog_kind.proto`, `pkg/providerparity/dispositions/aws.yaml`, `catalog/_pricing`, `catalog/aws/aa_e2e/verify`, `e2e/aws`, the customer skill, the site

## Summary

**`AwsAppRunnerService`, `AwsAppRunnerAutoScalingConfiguration`, `AwsAppRunnerVpcConnector` and `AwsAppRunnerObservabilityConfiguration` are gone from the catalog.** AWS App Runner is no longer open to new customers, and AWS recommends Amazon ECS Express Mode in its place ([AWS](https://docs.aws.amazon.com/apprunner/latest/dg/apprunner-availability-change.html)). A catalog that offers a service its readers can't sign up for misleads every person and agent who composes from it. The catalog now holds 848 kinds, 201 of them AWS.

## What changed

- **The four kinds**, their modules, presets, e2e scenarios, cost and controls sidecars and reference pages are deleted.
- **The enum loses 1120, 1168, 1169 and 1170.** They are deleted, never reserved and never reused. `buf breaking` against v0.6.55 reports the four value deletions as blocking, because `catalog_kind.proto` is a shared package. They are the deliberate removal this entry records, and the only blocking findings.
- **Parity:** all nine `aws_apprunner_*` resources are recorded as `excluded-deprecated`, citing AWS's availability notice. `aws_ecs_express_gateway_service` stays `model-planned`.
- **Pricing:** the service's derivation and estimate are deleted, along with the three App Runner price book entries only that derivation used. The EBS volume preset that refuses on a snapshot reference is now the priced-side proof that a refusal fires on a reference's presence.
- **The e2e verifier** and the eight App Runner lane functions are deleted, and with them the App Runner SDK module.
- **The action inventory** drops the `apprunner` service block. No manifest uses it.
- **Docs:** the ECR page no longer lists App Runner as a consumer. The SSM patch baseline stops comparing against it. The customer skill and the container-registries page stop naming it as a deploy target. The site's catalog count is now "800+", by its rounding rule.
- **Kept:** AwsWafWebAcl's `association_config.app_runner_service_request_body_limit`, which mirrors the `aws_wafv2_web_acl` argument. App Runner is still a WAF target for AWS's existing customers.
- **The delete rule** (`_rules/catalog-kind/delete/delete-catalog-kind.mdc`) now names everything a kind leaves outside its folder: pricing, parity, the verifier, hand-written test tables, prose, the site's counts, the regenerations, and the `buf breaking` policy call.

## Compatibility

A stored record of one of these kinds no longer parses against this release. A platform that pins it checks its stored records first and removes those rows.
