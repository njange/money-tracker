#!/bin/bash
# Quick deployment script - run this on the VM after setup-vm.sh
# Usage: ./quick-deploy.sh [external-ip]

set -e

EXTERNAL_IP=${1:-"localhost"}

echo "==================================="
echo "Quick Deploy Script"
echo "External IP/Domain: $EXTERNAL_IP"
echo "==================================="

# Navigate to app directory
cd /opt/money-tracker

# Pull latest code if it's already cloned, otherwise clone it
if [ -d ".git" ]; then
    echo "Pulling latest changes..."
    git pull
else
    echo "Cloning repository..."
    git clone https://github.com/njange/money-tracker .
fi

# Install Go dependencies
echo "Installing dependencies..."
go mod download

# Update Swagger host in main.go
echo "Updating Swagger host configuration..."
sed -i "s|@host.*|@host $EXTERNAL_IP:8080|g" main.go

# Generate Swagger documentation
echo "Generating Swagger documentation..."
if ! command -v swag &> /dev/null; then
    go install github.com/swaggo/swag/cmd/swag@latest
fi
~/go/bin/swag init --parseDependency --parseInternal

# Build the application
echo "Building application..."
go build -o money-tracker main.go

# Run migrations if database exists
echo "Running database migrations..."
export PGPASSWORD='postgres'
psql -U postgres -d money_tracker -f migrations/001_create_users_table.up.sql 2>/dev/null || echo "Migration 001 already applied or failed"
psql -U postgres -d money_tracker -f migrations/002_create_wallets_table.up.sql 2>/dev/null || echo "Migration 002 already applied or failed"
psql -U postgres -d money_tracker -f migrations/003_create_transactions_table.up.sql 2>/dev/null || echo "Migration 003 already applied or failed"

echo "==================================="
echo "Deployment complete!"
echo "Swagger docs: http://$EXTERNAL_IP:8080/swagger/index.html"
echo ""
echo "To run the application:"
echo "  ./money-tracker"
echo ""
echo "Or to set up as a service:"
echo "  sudo cp deploy/money-tracker.service /etc/systemd/system/"
echo "  sudo systemctl daemon-reload"
echo "  sudo systemctl enable money-tracker"
echo "  sudo systemctl start money-tracker"
echo "==================================="
