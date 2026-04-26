#!/bin/bash
set -e

echo "🚀 Deploying Portfolio to namespace 'portfolio'..."

# Create namespace first
echo "📦 Creating namespace..."
kubectl apply -f deploy/namespace.yaml

# Wait for namespace to be ready
sleep 2

# Apply secrets and config
echo "🔐 Applying secrets..."
kubectl apply -f deploy/secrets.yaml

# Apply database
echo "💾 Applying database StatefulSet..."
kubectl apply -f deploy/db-statefulset.yaml

# Apply backend
echo "⚙️ Applying backend deployment..."
kubectl apply -f deploy/backend-deployment.yaml

# Apply frontend
echo "🎨 Applying frontend deployment..."
kubectl apply -f deploy/frontend-deployment.yaml

# Apply ingress
echo "🌐 Applying ingress..."
kubectl apply -f deploy/ingress.yaml

echo ""
echo "✅ Deployment complete!"
echo ""
echo "📝 Add to /etc/hosts:"
echo '   echo "127.0.0.1 portfolio.local" | sudo tee -a /etc/hosts'
echo ""
echo "🌐 Access: http://portfolio.local"
echo ""
echo "🔍 Check status: kubectl get pods -n portfolio"
echo "📋 View logs:   kubectl logs -n portfolio -f deployment/portfolio-backend"
