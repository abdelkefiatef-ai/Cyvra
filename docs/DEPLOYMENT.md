# Cyvra Platform Deployment Guide

## Prerequisites

- Kubernetes 1.25+ or Docker Compose
- Neo4j 5.12+ (Enterprise recommended for HA)
- Ollama with llama3 model
- SSL certificates for production

## Quick Start (Development)

```bash
# Clone repository
git clone https://github.com/cyvra/platform.git
cd platform

# Run setup script
./scripts/init.sh

# Access dashboard
open http://localhost:3000
```

## Production Deployment

### 1. Infrastructure Requirements

| Component | Minimum | Recommended |
|-----------|---------|-------------|
| CPU | 4 cores | 8 cores |
| Memory | 8 GB | 16 GB |
| Storage | 100 GB SSD | 500 GB SSD |
| Network | 1 Gbps | 10 Gbps |

### 2. Kubernetes Deployment

```bash
# Create namespace
kubectl apply -f deployments/kubernetes/cyvra-deployment.yaml

# Verify deployment
kubectl get pods -n cyvra
kubectl get svc -n cyvra

# Check logs
kubectl logs -f deployment/cyvra-umpire -n cyvra
```

### 3. Configure Secrets

```bash
# Generate JWT secret
JWT_SECRET=$(openssl rand -hex 32)

# Create Kubernetes secret
kubectl create secret generic cyvra-secrets \
  --from-literal=jwt-secret=$JWT_SECRET \
  --from-literal=neo4j-uri=neo4j://neo4j-password \
  -n cyvra
```

### 4. Backup Strategy

```bash
# Neo4j backup
neo4j-admin backup --to=/backup/neo4j --database=neo4j

# Schedule daily backups via cron
0 2 * * * /usr/bin/neo4j-admin backup --to=/backup/neo4j/$(date +\%Y-\%m-\%d)
```

### 5. Monitoring

- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000 (admin/admin)
- Key metrics: API latency, conflict count, ingestion rate

## Security Hardening

1. Enable mTLS for all API communications
2. Rotate JWT secrets quarterly
3. Enable audit logging to SIEM
4. Restrict network access to Umpire appliance
5. Enable MFA for all admin accounts

## Troubleshooting

### Common Issues

**Issue:** Umpire cannot connect to Neo4j
```bash
kubectl logs deployment/cyvra-umpire -n cyvra | grep neo4j
```

**Issue:** Ollama model not found
```bash
docker exec cyvra-ollama ollama pull llama3
```

**Issue:** High API latency
```bash
# Check Neo4j query performance
# Check network connectivity
# Review resource limits
```

## Support

- Documentation: https://docs.cyvra.io
- Status Page: https://status.cyvra.io
- Support Email: support@cyvra.io
