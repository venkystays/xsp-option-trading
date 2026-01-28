#!/bin/bash
set -e

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🚀 Starting DEVELOPMENT Deployment...${NC}"

# Ensure we are in the project root
cd "$(dirname "$0")/.."

# Ensure namespace exists
echo -e "${BLUE}📦 Ensuring development namespace exists...${NC}"
kubectl apply -f k8s/namespace-dev.yaml

# Copy Tailscale secret if it doesn't exist
if ! kubectl get secret tailscale-auth -n development > /dev/null 2>&1; then
    echo -e "${BLUE}🔑 Copying Tailscale secret from default namespace...${NC}"
    kubectl get secret tailscale-auth -n default -o yaml | sed 's/namespace: default/namespace: development/' | kubectl apply -f -
fi

echo -e "${BLUE}🔄 Applying Kubernetes manifests to 'development' namespace...${NC}"
kubectl apply -f k8s/dev/rbac.yaml
kubectl apply -f k8s/dev/pvc.yaml
kubectl apply -f k8s/dev/service.yaml
kubectl apply -f k8s/dev/ingress.yaml
kubectl apply -f k8s/dev/deployment.yaml

echo -e "${BLUE}🔨 Building Go binary for Linux...${NC}"
rm -f server-linux
GOOS=linux GOARCH=arm64 go build -o server-linux cmd/server/main.go

echo -e "${BLUE}🐳 Building Docker image...${NC}"
nerdctl -n k8s.io build --no-cache -t option-info:dev .

echo -e "${BLUE}🔄 Restarting Kubernetes Deployment...${NC}"
kubectl rollout restart deployment/option-info-dev -n development

echo -e "${BLUE}⏳ Waiting for rollout to complete...${NC}"
kubectl rollout status deployment/option-info-dev -n development

echo -e "${GREEN}✅ Development Deployment Complete!${NC}"
echo -e "${BLUE}Access via Tailscale: http://option-info-dev:8080${NC}"
