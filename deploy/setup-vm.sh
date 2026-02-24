#!/bin/bash
# Setup script for Money Tracker API on Google Cloud VM
# Run this script after SSH-ing into your VM

set -e

echo "==================================="
echo "Money Tracker VM Setup Script"
echo "==================================="

# Update system
echo "Updating system packages..."
sudo apt-get update
sudo apt-get upgrade -y

# Install PostgreSQL
echo "Installing PostgreSQL..."
sudo apt-get install -y postgresql postgresql-contrib

# Install Go
echo "Installing Go 1.21..."
cd /tmp
wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
export PATH=$PATH:/usr/local/go/bin

# Install Git
echo "Installing Git..."
sudo apt-get install -y git

# Setup PostgreSQL database
echo "Setting up PostgreSQL database..."
sudo -u postgres psql -c "ALTER USER postgres PASSWORD 'postgres';"
sudo -u postgres psql -c "CREATE DATABASE money_tracker;"

# Configure PostgreSQL to accept password connections
echo "Configuring PostgreSQL..."
sudo sed -i 's/peer/md5/g' /etc/postgresql/*/main/pg_hba.conf
sudo sed -i "s/#listen_addresses = 'localhost'/listen_addresses = '*'/g" /etc/postgresql/*/main/postgresql.conf
sudo systemctl restart postgresql

# Create app directory
echo "Creating application directory..."
sudo mkdir -p /opt/money-tracker
sudo chown $USER:$USER /opt/money-tracker

echo "==================================="
echo "VM Setup Complete!"
echo "Next steps:"
echo "1. Clone your repository to /opt/money-tracker"
echo "2. Set up environment variables"
echo "3. Run migrations"
echo "4. Install and start the systemd service"
echo "==================================="
