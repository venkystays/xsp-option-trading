---
description: Deploy to Rancher Desktop after merging to main
---

# Deploy to Rancher Desktop

Trigger this workflow manually or automatically after merging changes to the `main` branch.

1. Ensure you are on the `main` branch.
2. Run the deployment script:

```bash
// turbo
./scripts/deploy.sh
```

3. Verify the deployment:
   - Check `kubectl get pods` to ensure pods are restarting/running.
   - Verify access at `http://100.125.146.123:8080`.
