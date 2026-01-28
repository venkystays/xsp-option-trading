#!/bin/bash
set -e

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${BLUE}🚀 Starting Production Deployment...${NC}"

# Ensure we are in the project root
cd "$(dirname "$0")/.."

# Get current version (macOS compatible)
VERSION_FILE="internal/version/version.go"
VERSION=$(grep 'Version = ' "$VERSION_FILE" | sed 's/.*Version = "\(.*\)".*/\1/')
echo -e "${YELLOW}Version: v$VERSION${NC}"
echo ""

# Ensure namespace exists
echo -e "${BLUE}📦 Ensuring production namespace exists...${NC}"
kubectl apply -f k8s/namespace-prod.yaml

# Copy Tailscale secret if it doesn't exist
if ! kubectl get secret tailscale-auth -n production > /dev/null 2>&1; then
    echo -e "${BLUE}🔑 Copying Tailscale secret from default namespace...${NC}"
    kubectl get secret tailscale-auth -n default -o yaml | sed 's/namespace: default/namespace: production/' | kubectl apply -f -
fi

echo -e "${BLUE}🔄 Applying Kubernetes manifests to 'production' namespace...${NC}"
kubectl apply -f k8s/prod/rbac.yaml
kubectl apply -f k8s/prod/pvc.yaml
kubectl apply -f k8s/prod/service.yaml
kubectl apply -f k8s/prod/ingress.yaml
kubectl apply -f k8s/prod/deployment.yaml

echo -e "${BLUE}🔨 Building Go binary for Linux...${NC}"
rm -f server-linux
GOOS=linux GOARCH=arm64 go build -o server-linux cmd/server/main.go

echo -e "${BLUE}🐳 Building Docker image...${NC}"
nerdctl -n k8s.io build --no-cache -t option-info:local .

echo -e "${BLUE}🔄 Restarting Kubernetes Deployment...${NC}"
kubectl rollout restart deployment/option-info -n production

echo -e "${BLUE}⏳ Waiting for rollout to complete...${NC}"
kubectl rollout status deployment/option-info -n production

echo -e "${GREEN}✅ Production Deployment Complete!${NC}"
echo ""
echo -e "${BLUE}Application URL: https://option-info.snapper-delta.ts.net:8443${NC}"
echo -e "${YELLOW}Version deployed: v$VERSION${NC}"
echo ""
echo -e "${BLUE}Next steps:${NC}"
echo "1. Verify the application is working at the URL above"
echo "2. Create a GitHub release (if not already created):"
echo "   gh release create v$VERSION --title \"v$VERSION\" --notes-file <(sed -n '/## \[v$VERSION\]/,/## \[v/p' CHANGELOG.md | head -n -1)"
echo ""
