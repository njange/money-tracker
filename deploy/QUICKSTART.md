# Google Cloud Deployment - Quick Start

## TL;DR - Fastest Way to Deploy

### On Your Local Machine:

1. **Create the VM**:
```bash
# Replace YOUR_PROJECT_ID with your actual Google Cloud project ID
gcloud config set project YOUR_PROJECT_ID

# Create VM and firewall rule
gcloud compute instances create money-tracker-vm \
    --zone=us-central1-a \
    --machine-type=e2-small \
    --image-family=ubuntu-2204-lts \
    --image-project=ubuntu-os-cloud \
    --boot-disk-size=20GB \
    --tags=http-server

gcloud compute firewall-rules create allow-money-tracker \
    --allow=tcp:8080 \
    --source-ranges=0.0.0.0/0 \
    --target-tags=http-server

# Get your external IP
gcloud compute instances describe money-tracker-vm \
    --zone=us-central1-a \
    --format='get(networkInterfaces[0].accessConfigs[0].natIP)'
```

**Save the external IP address!**

### On the VM (after SSH):

2. **SSH into VM**:
```bash
gcloud compute ssh money-tracker-vm --zone=us-central1-a
```

3. **Run setup script**:
```bash
curl -sSL https://raw.githubusercontent.com/njange/money-tracker/main/deploy/setup-vm.sh | bash
exit  # Logout and login again
```

4. **SSH back and deploy**:
```bash
gcloud compute ssh money-tracker-vm --zone=us-central1-a

# Deploy app (replace YOUR_EXTERNAL_IP with the IP from step 1)
curl -sSL https://raw.githubusercontent.com/njange/money-tracker/main/deploy/quick-deploy.sh | bash -s YOUR_EXTERNAL_IP

# Start the app
cd /opt/money-tracker
./money-tracker
```

5. **Access your API**:
- **Swagger Docs**: `http://YOUR_EXTERNAL_IP:8080/swagger/index.html`
- **Health Check**: `http://YOUR_EXTERNAL_IP:8080/health`

## Make it Run as a Service (Optional but Recommended)

```bash
# Edit service file with your username
sudo nano /opt/money-tracker/deploy/money-tracker.service
# Change YOUR_USERNAME to your actual username (run 'whoami' to check)

# Install and start service
sudo cp /opt/money-tracker/deploy/money-tracker.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable money-tracker
sudo systemctl start money-tracker

# Check status
sudo systemctl status money-tracker
```

## Manual Deployment Alternative

If you prefer to do it manually without scripts:

```bash
# 1. Install prerequisites
sudo apt-get update && sudo apt-get install -y postgresql git

# 2. Install Go
wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# 3. Setup PostgreSQL
sudo -u postgres psql -c "ALTER USER postgres PASSWORD 'postgres';"
sudo -u postgres psql -c "CREATE DATABASE money_tracker;"

# 4. Clone and setup app
sudo mkdir -p /opt/money-tracker
sudo chown $USER:$USER /opt/money-tracker
cd /opt/money-tracker
git clone https://github.com/njange/money-tracker .

# 5. Build and run
go mod download
go install github.com/swaggo/swag/cmd/swag@latest
~/go/bin/swag init --parseDependency --parseInternal
go build -o money-tracker main.go

# 6. Run migrations
export PGPASSWORD='postgres'
psql -U postgres -d money_tracker -f migrations/001_create_users_table.up.sql
psql -U postgres -d money_tracker -f migrations/002_create_wallets_table.up.sql
psql -U postgres -d money_tracker -f migrations/003_create_transactions_table.up.sql

# 7. Start app
./money-tracker
```

## Estimated Costs

- **e2-small VM**: ~$13-15/month (always-on)
- **preemptible e2-small**: ~$3-5/month (can be terminated)
- **Network egress**: Usually minimal for documentation sharing

## Troubleshooting

**Can't access the app?**
```bash
# Check if firewall rule exists
gcloud compute firewall-rules list | grep money-tracker

# Check if app is running
curl http://localhost:8080/health

# Check logs if using systemd
sudo journalctl -u money-tracker -f
```

**Database connection issues?**
```bash
# Test PostgreSQL
psql -U postgres -d money_tracker -h localhost

# Check PostgreSQL status
sudo systemctl status postgresql
```

## Next Steps

- See [DEPLOYMENT.md](./DEPLOYMENT.md) for detailed instructions
- Configure HTTPS with Let's Encrypt
- Set up Google Cloud monitoring
- Enable automatic backups

## Cleanup (Delete Everything)

```bash
# Delete VM
gcloud compute instances delete money-tracker-vm --zone=us-central1-a

# Delete firewall rule
gcloud compute firewall-rules delete allow-money-tracker
```
