#!/bin/bash
set -e

echo "🚀 Cyvra Platform - Local Development Setup"
echo "============================================"

# Check prerequisites
command -v docker >/dev/null 2>&1 || { echo "❌ Docker is required"; exit 1; }
command -v docker-compose >/dev/null 2>&1 || { echo "❌ Docker Compose is required"; exit 1; }

# Create directories
mkdir -p config logs monitoring/grafana/dashboards

# Generate JWT secret
if [ ! -f config/.env ]; then
    echo "🔐 Generating JWT secret..."
    JWT_SECRET=$(openssl rand -hex 32)
    cat > config/.env << EOF
JWT_SECRET=$JWT_SECRET
NEO4J_PASSWORD=password
EOF
fi

# Pull and start services
echo "📦 Starting services..."
docker-compose up -d

# Wait for Neo4j
echo "⏳ Waiting for Neo4j..."
sleep 30

# Pull Ollama model
echo "🤖 Pulling LLM model..."
docker exec cyvra-ollama ollama pull llama3

# Show status
echo ""
echo "✅ Cyvra Platform is running!"
echo ""
echo "📊 Access Points:"
echo "   - API:        http://localhost:8080"
echo "   - Neo4j:      http://localhost:7474"
echo "   - Grafana:    http://localhost:3000 (admin/admin)"
echo "   - Prometheus: http://localhost:9090"
echo ""
echo "📝 Logs: docker-compose logs -f"
echo "🛑 Stop:  docker-compose down"
