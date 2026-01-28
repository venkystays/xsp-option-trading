# Remote Access via Tailscale

The application is deployed on **Rancher Desktop** (local Kubernetes) and exposed securely via **Tailscale**.

## Architecture

- **Kubernetes**: Rancher Desktop (k3s) running on macOS.
- **Networking**: Tailscale Operator provisions HTTPS certificates and creates a secure tunnel.
- **Namespaces**:
  - `development`: Dev environment.
  - `production`: Production environment.

## Accessing the Application

Once deployed, the application is accessible via Tailscale's MagicDNS:

- **Development**: `https://option-info-dev.<tailnet-name>.ts.net`
- **Production**: `https://option-info.<tailnet-name>.ts.net`

Replace `<tailnet-name>` with your actual Tailscale tailnet name.

## Prerequisites

1. **Rancher Desktop** installed and running.
2. **Tailscale Operator** deployed in the cluster.
3. **Tailscale Auth Key** stored as a Kubernetes secret (`tailscale-auth`) in the `default` namespace.

## Deployment

Use the provided scripts to deploy:

```bash
# Deploy to Development
./scripts/deploy-dev.sh

# Deploy to Production
./scripts/deploy.sh
```

The deployment scripts automatically:
- Copy the Tailscale auth secret to the target namespace.
- Apply all Kubernetes manifests.
- Wait for the rollout to complete.
