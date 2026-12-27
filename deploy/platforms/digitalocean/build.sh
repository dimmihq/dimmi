#!/usr/bin/env bash
# Runs once, on the Droplet the image is made from. DIMMI_VERSION names the
# release. Nothing secret is made here: every Droplet makes its own secrets.
set -euo pipefail

release="https://github.com/dimmihq/dimmi/releases/download/$DIMMI_VERSION"

mkdir -p /opt/dimmi
chmod 700 /opt/dimmi
curl -fsSL "$release/dimmi-selfhost.tar.gz" | tar -xz -C /opt/dimmi
rm -f /opt/dimmi/.env
chmod +x /opt/dimmi/install.sh /opt/dimmi/postgres-init.sh /usr/local/bin/dimmi-setup /etc/update-motd.d/99-dimmi
ln -sf /opt/dimmi/install.sh /usr/local/bin/dimmictl

dimmictl prepare

# The images are most of the download, so the first start need not wait for
# them. The stack's file names them all once it has an .env to read, and no
# .env may stay: each Droplet writes its own.
cp /opt/dimmi/.env.example /opt/dimmi/.env
IMAGE="ghcr.io/dimmihq/dimmi:$(cat /opt/dimmi/VERSION)" docker compose -f /opt/dimmi/compose.yaml config --images |
  sort -u | xargs -n1 docker pull --quiet
rm -f /opt/dimmi/.env

# Each Droplet makes swap of its own size when it is set up.
swapoff /swapfile 2>/dev/null || true
rm -f /swapfile
sed -i '\#^/swapfile #d' /etc/fstab

echo '[ -f /opt/dimmi/.setup-done ] || [ ! -t 0 ] || dimmi-setup' >>/root/.bashrc
