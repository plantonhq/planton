# Docker Container

This preset deploys a containerized web application running a custom Docker image from Azure Container Registry. It pulls from Azure Container Registry with a user-assigned managed identity (no registry password), always-on mode for zero cold starts, and secure defaults. This is the standard pattern for custom runtimes, polyglot services, or pre-built container images.

## When to Use

- Custom runtimes not natively supported by Azure App Service (Rust, Go 1.22+, Elixir, etc.)
- Pre-built container images from your CI/CD pipeline
- Applications with complex system dependencies packaged in a container
- Teams standardizing on container-based deployments across all compute platforms
- Multi-language services (e.g., a Go backend serving a compiled frontend)

## Key Configuration Choices

- **Docker application stack** (`docker`) -- Runs a custom container image instead of a managed runtime
- **ACR managed identity** (`container_registry_use_managed_identity: true` with the identity's client id) -- Credential-free image pulls from Azure Container Registry; no registry username/password needed. The identity is user-assigned because it exists before the app, so it can hold AcrPull before the first pull; a system-assigned identity exists only once the app does, and the first pull fails
- **System-assigned identity** (`type: SystemAssigned`) -- Enables managed identity for ACR and other Azure service access; the identity's `principal_id` must have `AcrPull` role on the registry
- **Always on** (`always_on: true`) -- Prevents the app from being unloaded during idle periods; critical for container-based web apps on Dedicated/Premium plans
- **WEBSITES_PORT** (an app setting, `8080`) -- Tells App Service which port the container listens on; without it App Service sends requests to port 80
- **Health check** (`health_check_path: /health`) -- Azure monitors this endpoint and removes unhealthy instances from the load balancer
- **FTPS disabled** (`ftps_state: Disabled`) -- No FTP deployment; container images are pulled from the registry
- **Premium or Dedicated plan recommended** -- Ensures always-on support and sufficient resources for container workloads

## Placeholders to Replace

| Placeholder | Description | Where to Find |
| --- | --- | --- |
| `<your-resource-group-name>` | Name of the Azure resource group | Azure portal or `AzureResourceGroup` status outputs |
| `<your-premium-plan-id>` | ARM ID of a Premium (P*v3) or Standard (S*) App Service Plan | Azure portal or `AzureServicePlan` status outputs (`service_plan_id`) |
| `<your-registry>.azurecr.io` | Azure Container Registry login server | Azure portal -> Container Registry -> Login server |
| `<your-org>/<your-web-app>:1.0.0` | Image repository and tag (or `@sha256:` digest, which pins exactly what runs); a deployment pipeline fills the whole reference on every deploy | Your container registry or CI/CD pipeline |
| `<your-user-assigned-identity-id>` | ARM ID of the identity the app pulls with (it needs AcrPull on the registry) | Azure portal or `AzureUserAssignedIdentity` status outputs (`identity_id`) |
| `<your-user-assigned-identity-client-id>` | The same identity's client id | `AzureUserAssignedIdentity` status outputs (`client_id`) |

## Related Presets

- **01-node-web-api** -- Use instead for a Node.js-native web API without container packaging
- **03-enterprise-private-web-app** -- Use instead for production workloads needing VNet integration, IP restrictions, and full security hardening
