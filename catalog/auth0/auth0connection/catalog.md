# Auth0 Connection (Identity Provider)

Deploys an Auth0 Connection that bridges Auth0 with an identity source — a hosted user database, a social provider (Google, Facebook, GitHub), or an enterprise identity provider (SAML, OIDC, Azure AD/Entra ID). Each connection carries exactly one strategy and its provider-specific options block, and the strategy is fixed for the connection's lifetime. A connection only becomes a login option for the applications listed in `enabledClients` — left empty, no application can authenticate through it.

## What Gets Created

When you deploy this Infra Component, the IaC module provisions:

- **Auth0 Connection** — a connection resource configured with the specified strategy, display name, and provider-specific options (database, social, SAML, OIDC, or Azure AD)
- **Connection Clients** — created only when `enabledClients` is configured, a resource linking this connection to the specified Auth0 applications so they can offer it as a login option

## Before You Deploy

### Planton Setup

- **Auth0 Provider Connection** — an active connection in the Connect module with Auth0 domain, client ID, and client secret. Map it as the default for your environment, or specify it explicitly when creating the Infra Component.
- **Planton Runner** — required when using Runner-based credential delivery. Not needed for inline credential authentication.

### Auth0 Account

- **OAuth credentials from the social provider** (only for social strategies) — a client ID and secret from the provider's developer console, set in `socialOptions`.
- **An Apple Developer account** (only for `apple`) — a Services ID with Sign in with Apple enabled and Auth0's callback URL among its return URLs, a Sign in with Apple key (its `.p8` file and Key ID), and the account's Team ID.
- **Identity Provider metadata** (only for enterprise strategies) — SAML sign-in endpoint and X.509 signing certificate for `samlOptions`, the issuer URL for `oidcOptions`, or the app registration credentials and tenant domain for `azureAdOptions`.
- **Auth0 Client application IDs** (only for `enabledClients`) — provide client IDs directly or reference Auth0 Application (Client) Infra Components.
- **Identifier First on the tenant** (only for an email code, `verificationMethod: otp`) — Universal Login must ask for the email on its own first screen: declare an Auth0 Prompt Infra Component with `identifierFirst: true`. Without it Auth0 refuses the connection with "Email verification using otp is only compatible with Identifier First". The Free plan includes both.
- **The password-advanced-options entitlement** (only for `passwordHistorySize`, `passwordNoPersonalInfo`, or `passwordDictionary`) — these database options call a paid Auth0 API and the deployment fails with a 403 on free and lower-tier tenants. Leave them unset unless the tenant carries the entitlement.

## Deploy

### Console

Open the deployment store, find **Auth0 Connection (Identity Provider)**, and click **Deploy**. The creation wizard walks you through environment and connection configuration, the strategy, and the options block that strategy requires.

### CLI

Create a manifest and apply it:

```yaml
apiVersion: auth0.planton.dev/v1alpha1
kind: Auth0Connection
metadata:
  name: user-db
  org: acme-corp
  env: prod
spec:
  strategy: auth0
  databaseOptions:
    passwordPolicy: good
    bruteForceProtection: true
```

```shell
planton apply -f auth0-connection.yaml
```

This creates an Auth0-hosted database connection with a `good` password policy and brute-force protection enabled. Until `enabledClients` lists at least one application, no application offers this connection as a login option. An Infra Job tracks the provisioning in real time.

### InfraChart

When deploying as part of a multi-resource environment, use references to wire the connection to applications deployed in the same InfraPipeline:

```yaml
spec:
  enabledClients:
    - valueFrom:
        kind: Auth0Client
        name: my-spa
        fieldPath: status.outputs.client_id
```

The InfraPipeline resolves the dependency graph, deploys the client first, then provisions the connection with the resolved client ID.

## Key Configuration

These are the most important decisions when configuring an Auth0 Connection. Explore the full field reference in the [API Explorer](#api-explorer) tab.

**Strategy** — The `strategy` field is a one-way door: it determines the identity source type, which options block applies, and it cannot be changed after creation — switching a connection from `auth0` to `samlp` means a new connection and a user migration. Use `auth0` for a hosted database, social strategy names like `google-oauth2` or `github` for social login, and `samlp`, `oidc`, or `waad` for corporate SSO.

**Enabled clients** — The `enabledClients` field is the connection's blast door. If left empty, no application can authenticate through this connection — users see nothing and login attempts fail, with no error at deploy time. List every application that should offer this connection, directly by client ID or by referencing Auth0 Application (Client) Infra Components.

**Password policy** — The `databaseOptions.passwordPolicy` field sets complexity requirements for database connections, from `none` to `excellent` (10+ characters with mixed case, numeric, and special). Use `good` or higher for production with `bruteForceProtection: true`. The advanced controls (`passwordHistorySize`, `passwordNoPersonalInfo`, `passwordDictionary`) require the paid entitlement noted in Before You Deploy.

**Confirming a new person's email** — By default a database connection creates the account at sign-up and then mails a verification link nobody has to click, so an account can run on an address its owner never confirmed. The `databaseOptions.attributes.email` block changes that. With `signup.verification.active: true` and `verificationMethod: otp`, Universal Login mails a six-digit code right after the person enters their email and creates the account only once the right code is typed. Logging in afterwards asks only for the password, and a forgotten-password reset confirms the address the same way. `verificationMethod: link` mails a link instead. The email attribute cannot be combined with `requiresUsername: true`. `unique` (one account per address, Auth0's default) is fixed once the attribute is first added. Removing the block returns the connection to the classic link mail. The code's mail is the tenant's `verify_email_by_code` template (Auth0 Email Template).

```yaml
databaseOptions:
  requiresUsername: false
  attributes:
    email:
      signup:
        verification:
          active: true
      verificationMethod: otp
```

**Enterprise provider configuration** — Each enterprise strategy requires its own options block: `samlOptions` with the IdP's sign-in endpoint and signing certificate, `oidcOptions` with the issuer (Auth0 discovers the rest from `/.well-known/openid-configuration`), and `azureAdOptions` with the app registration credentials and tenant domain. A strategy deployed without its matching options block produces a connection that cannot authenticate anyone.

## Outputs and Dependencies

### What This Kind Consumes

| Dependency | Field | Reference Path |
|------------|-------|-------------------|
| **Auth0 Application (Client)** (optional) | `enabledClients` | `status.outputs.client_id` |

### What This Kind Provides

After provisioning, `status.outputs` contains values that downstream Infra Components can reference:

| Output | Description | Common Downstream Use |
|--------|-------------|----------------------|
| `id` | Unique Auth0 connection identifier (e.g., `con_...`) | Management API operations, tenant log queries |
| `name` | Unique connection name within the tenant | Auth0 Application (Client) `enabledConnections` references |

## Common Patterns

**Hosted user database** — `strategy: auth0` with a `good`-or-better password policy and brute-force protection. The default when you own the user store: Auth0 stores credentials as bcrypt hashes and you get signup, password reset, and MFA hooks without running a database.

**Self-serve sign-up with a confirmed email** — `strategy: auth0`, `disableSignup: false`, and the email attribute with a code at sign-up, beside an Auth0 Prompt with `identifierFirst: true`. Every account that exists has an address its owner proved they read.

**Social login** — one connection per provider (`google-oauth2`, `github`, `facebook`, `linkedin`, `twitter`, `windowslive`, `apple`) with that provider's OAuth credentials in `socialOptions`. The `scopes` list decides what profile data Auth0 receives; request only what the application reads. `setUserRootAttributes` decides whether Auth0 refreshes the person's name and picture at every sign-in (its default) or only the first, and `nonPersistentAttrs` lists the attributes Auth0 must never store.

**Sign in with Apple** — `strategy: apple`, with the Services ID as `clientId`, the Sign in with Apple key's `.p8` text as `clientSecret`, and the Apple Developer account's `teamId` and the key's `keyId`. Apple requires Sign in with Apple in an iPhone app that offers another social sign-in, such as Google. Rotating the key means a new `clientSecret` and `keyId` together, applied in place.

**Enterprise SSO** — `samlp`, `oidc`, or `waad`, typically one connection per corporate IdP. In B2B setups, provision a new connection per customer rather than reworking an existing one — the strategy is immutable and each customer's IdP metadata is independent.

## Works With

- [**Auth0 Application (Client)**](/infra-catalog/auth0-client) — applications that use this connection for authentication, linked via `enabledClients`
- [**Auth0 Prompt**](/infra-catalog/auth0-prompt) — `identifierFirst: true` on the tenant, which an email code at sign-up needs
- [**Auth0 Email Template**](/infra-catalog/auth0-email-template) — the `verify_email_by_code` mail that carries the sign-up code
