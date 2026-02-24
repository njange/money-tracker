# Deployment Guide: Google Cloud VM

This guide will help you deploy the Money Tracker API to a Google Cloud VM.

## Prerequisites

- Google Cloud account with billing enabled
- `gcloud` CLI installed locally ([Install Guide](https://cloud.google.com/sdk/docs/install))
- Local SSH client

## Step 1: Create a VM Instance

```bash
# Set your project ID
gcloud config set project YOUR_PROJECT_ID

# Create a VM instance (Ubuntu 22.04 LTS)
gcloud compute instances create money-tracker-vm \
    --zone=us-central1-a \
    --machine-type=e2-small \
    --image-family=ubuntu-2204-lts \
    --image-project=ubuntu-os-cloud \
    --boot-disk-size=20GB \
    --boot-disk-type=pd-standard \
    --tags=http-server,https-server

# Create firewall rule to allow port 8080
gcloud compute firewall-rules create allow-money-tracker \
    --allow=tcp:8080 \
    --source-ranges=0.0.0.0/0 \
    --target-tags=http-server \
    --description="Allow access to Money Tracker API on port 8080"

# Get the external IP address
gcloud compute instances describe money-tracker-vm \
    --zone=us-central1-a \
    --format='get(networkInterfaces[0].accessConfigs[0].natIP)'
```

Save the external IP address - you'll need it to access the API.

## Step 2: SSH into the VM

```bash
gcloud compute ssh money-tracker-vm --zone=us-central1-a
```

## Step 3: Run Setup Script

Once SSH'd into the VM:

```bash
# Download or paste the setup script
curl -O https://raw.githubusercontent.com/YOUR_REPO/money-tracker/main/deploy/setup-vm.sh

# Make it executable
chmod +x setup-vm.sh

# Run the setup script
./setup-vm.sh

# Logout and login again to apply environment changes
exit
```

## Step 4: Clone Repository and Build

SSH back into the VM and run:

```bash
# SSH back in
gcloud compute ssh money-tracker-vm --zone=us-central1-a

# Clone the repository
cd /opt/money-tracker
git clone https://github.com/njange/money-tracker .

# Install Go dependencies
go mod download

# Generate Swagger documentation
go install github.com/swaggo/swag/cmd/swag@latest
~/go/bin/swag init --parseDependency --parseInternal

# Build the application
go build -o money-tracker main.go
```

## Step 5: Run Database Migrations

```bash
# Set password environment variable
export PGPASSWORD='postgres'

# Run migrations
psql -U postgres -d money_tracker -f migrations/001_create_users_table.up.sql
psql -U postgres -d money_tracker -f migrations/002_create_wallets_table.up.sql
psql -U postgres -d money_tracker -f migrations/003_create_transactions_table.up.sql
```

## Step 6: Update Swagger Host Configuration

Before starting the service, update the Swagger host to use your VM's external IP:

```bash
# Edit main.go
nano main.go
```

Change line 35 from:
```go
// @host localhost:8080
```
to:
```go
// @host YOUR_EXTERNAL_IP:8080
```

Then regenerate Swagger docs:
```bash
~/go/bin/swag init --parseDependency --parseInternal
```

## Step 7: Setup Systemd Service

```bash
# Edit the service file with your username and IP
nano deploy/money-tracker.service

# Replace YOUR_USERNAME with your actual username
# Replace YOUR_VM_IP_OR_DOMAIN with your external IP

# Copy service file
sudo cp deploy/money-tracker.service /etc/systemd/system/

# Reload systemd
sudo systemctl daemon-reload

# Enable and start the service
sudo systemctl enable money-tracker
sudo systemctl start money-tracker

# Check status
sudo systemctl status money-tracker
```

## Step 8: Verify Deployment

Check if the service is running:

```bash
# Check service status
sudo systemctl status money-tracker

# Check logs
sudo journalctl -u money-tracker -f
```

Access the API:
- Health Check: `http://YOUR_EXTERNAL_IP:8080/health`
- Swagger Documentation: `http://YOUR_EXTERNAL_IP:8080/swagger/index.html`

## Managing the Service

```bash
# Start service
sudo systemctl start money-tracker

# Stop service
sudo systemctl stop money-tracker

# Restart service
sudo systemctl restart money-tracker

# View logs
sudo journalctl -u money-tracker -f

# View last 100 lines of logs
sudo journalctl -u money-tracker -n 100
```

## Alternative: Run Directly (For Testing)

If you want to test without systemd first:

```bash
cd /opt/money-tracker
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=money_tracker
export DB_SSLMODE=disable
export SERVER_PORT=8080

# Run the application
./money-tracker
# or
go run main.go
```

## Updating the Application

```bash
# SSH into VM
gcloud compute ssh money-tracker-vm --zone=us-central1-a

# Navigate to app directory
cd /opt/money-tracker

# Pull latest changes
git pull

# Rebuild
go build -o money-tracker main.go

# Regenerate Swagger docs if needed
~/go/bin/swag init --parseDependency --parseInternal

# Restart service
sudo systemctl restart money-tracker
```

## Security Recommendations

1. **Change the default PostgreSQL password** in production
2. **Set up HTTPS** using Let's Encrypt/Certbot
3. **Restrict firewall rules** to only necessary IPs if possible
4. **Enable Cloud Logging** for better monitoring
5. **Set up automatic backups** for the PostgreSQL database
6. **Use Cloud Secret Manager** for sensitive credentials

## Cost Optimization

- **e2-small** instance costs approximately $13-15/month
- Use **preemptible VMs** for testing (much cheaper but can be terminated)
- Set up **billing alerts** in Google Cloud Console

## Troubleshooting

### Service won't start
```bash
# Check logs
sudo journalctl -u money-tracker -n 50

# Check if port is in use
sudo netstat -tulpn | grep 8080

# Check if PostgreSQL is running
sudo systemctl status postgresql
```

### Can't connect to database
```bash
# Test PostgreSQL connection
psql -U postgres -d money_tracker -h localhost

# Check PostgreSQL logs
sudo tail -f /var/log/postgresql/postgresql-*.log
```

### Firewall issues
```bash
# List firewall rules
gcloud compute firewall-rules list

# Check if port is open
curl http://YOUR_EXTERNAL_IP:8080/health
```

## Support

For issues or questions, refer to the main README.md or open an issue on GitHub.
