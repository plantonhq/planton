# Auth0Connection

## Overview

`Auth0Connection` is a catalog kind that enables declarative management of Auth0 identity connections. Connections in Auth0 are the bridge between your applications and identity providers, allowing users to authenticate using various methods including databases, social providers, and enterprise identity systems.

This kind abstracts the complexity of Auth0 connection configuration into a simple, declarative YAML manifest that follows the Kubernetes Resource Model (KRM) structure.

## Purpose

Auth0Connection addresses the need to:

- **Unify Authentication Sources**: Configure multiple identity providers (Google, GitHub, SAML, OIDC, Azure AD) through a single interface
- **Enforce Security Policies**: Apply consistent password policies, MFA requirements, and brute force protection
- **Enable Enterprise SSO**: Integrate with corporate identity providers using SAML, OIDC, or Azure AD
- **Simplify Configuration**: Replace manual Auth0 dashboard configuration with version-controlled manifests
- **Maintain Consistency**: Ensure identical authentication configuration across environments

## Key Features

- **Multiple Strategy Support**: Configure database, social, SAML, OIDC, and Azure AD connections
- **Password Policies**: Enforce password complexity, history, and dictionary checks
- **Security Controls**: Built-in brute force protection and MFA support
- **Enterprise Integration**: Full support for SAML, OIDC, and Azure AD federation
- **Client Scoping**: Control which Auth0 applications can use each connection
- **Foreign Key References**: Link to Auth0Client components by name instead of hardcoding IDs
- **Domain Discovery**: Enable identifier-first authentication flows

## Example Usage

### Database Connection (Auth0 Hosted)

```yaml
apiVersion: auth0.planton.dev/v1alpha1
kind: Auth0Connection
metadata:
  name: user-database
  org: my-organization
  env: production
spec:
  strategy: auth0
  display_name: Email Sign Up
  enabled_clients:
    # Reference managed Auth0Client by name
    - value_from:
        kind: Auth0Client
        name: my-web-app
  database_options:
    password_policy: good
    brute_force_protection: true
    # The three options below are Auth0 "advanced password options" and require a
    # paid "password-advanced-options" entitlement; omit them on free/lower-tier tenants.
    password_history_size: 5
    password_no_personal_info: true
    password_dictionary: true
```

### Self-Serve Sign-up That Confirms the Email With a Code

Auth0 mails a code right after a new person enters their email and creates the account only once the code is entered. Logging in afterwards asks only for the password. The tenant needs Identifier First (an `Auth0Prompt` with `identifier_first: true`).

```yaml
apiVersion: auth0.planton.dev/v1alpha1
kind: Auth0Connection
metadata:
  name: self-serve-users
  org: my-organization
  env: production
spec:
  strategy: auth0
  display_name: Sign up with email
  enabled_clients:
    - value_from:
        kind: Auth0Client
        name: my-web-app
  database_options:
    password_policy: good
    brute_force_protection: true
    disable_signup: false
    requires_username: false # Auth0 refuses the email attribute together with a username
    attributes:
      email:
        signup:
          verification:
            active: true # confirm the email before the account exists
        verification_method: otp # a one-time code; "link" mails a link instead
```

### Google OAuth Connection

```yaml
apiVersion: auth0.planton.dev/v1alpha1
kind: Auth0Connection
metadata:
  name: google-login
  org: my-organization
  env: production
spec:
  strategy: google-oauth2
  display_name: Continue with Google
  enabled_clients:
    # Direct client ID
    - value: "my-web-app-client-id"
  social_options:
    client_id: "your-google-client-id.apps.googleusercontent.com"
    client_secret: "your-google-client-secret"
    scopes:
      - openid
      - profile
      - email
```

### Sign in with Apple

Apple needs four values, all from the Apple Developer account's Certificates, Identifiers & Profiles: the Services ID (the `client_id`), the Sign in with Apple private key (the `.p8` file's PEM text, the `client_secret`, kept as a secret), the Team ID and the key's Key ID. Auth0 signs every request it sends to Apple with that key.

```yaml
apiVersion: auth0.planton.dev/v1alpha1
kind: Auth0Connection
metadata:
  name: apple-login
  org: my-organization
  env: production
spec:
  strategy: apple
  display_name: Continue with Apple
  enabled_clients:
    - value: "my-web-app-client-id"
  social_options:
    client_id: "com.example.signin"
    client_secret: "$secret/apple-signin-key"
    team_id: "A1B2C3D4E5"
    key_id: "K9J8H7G6F5"
    scopes:
      - name
      - email
```

### Deploy

```bash
planton apply --manifest auth0-connection.yaml \
  --auth0-provider-config auth0-creds.yaml
```

## Best Practices

1. **Use Strong Password Policies**: For database connections, use "good" or "excellent" password policies
2. **Enable Brute Force Protection**: Always enable brute force protection for database connections
3. **Limit Enabled Clients**: Only enable connections for applications that need them
4. **Use Domain Connections**: For enterprise SSO, enable domain-based discovery for seamless user experience
5. **Store Secrets Securely**: Keep OAuth client secrets in secure credential management systems
6. **Version Control**: Store connection manifests in version control for audit trails

## Connection Strategies

| Strategy | Use Case | Required Options |
|----------|----------|------------------|
| `auth0` | Email/password authentication | `database_options` |
| `google-oauth2` | Google login | `social_options` |
| `facebook` | Facebook login | `social_options` |
| `github` | GitHub login | `social_options` |
| `linkedin` | LinkedIn login | `social_options` |
| `twitter` | Twitter / X login | `social_options` |
| `windowslive` | Microsoft Account (personal) login | `social_options` |
| `apple` | Sign in with Apple | `social_options` with `team_id` and `key_id` |
| `samlp` | SAML enterprise SSO | `saml_options` |
| `oidc` | OpenID Connect SSO | `oidc_options` |
| `waad` | Azure AD / Entra ID | `azure_ad_options` |

## Related Documentation



---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
