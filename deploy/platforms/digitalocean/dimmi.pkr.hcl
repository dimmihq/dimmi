# Builds the DigitalOcean Marketplace image: Ubuntu with Docker, the stack's
# files and its container images, and no secrets. The person who creates the
# Droplet finishes the setup when they first sign in (setup.sh).
#
#   git clone https://github.com/digitalocean/marketplace-partners
#   export DIGITALOCEAN_TOKEN=...
#   packer init . && packer build -var version=v0.4.0 -var marketplace=../marketplace-partners .
#
# It ends with DigitalOcean's own cleanup and image check, and fails when the
# check does. Submit the snapshot it makes in the Vendor Portal.

packer {
  required_plugins {
    digitalocean = {
      version = ">= 1.0.4"
      source  = "github.com/digitalocean/digitalocean"
    }
  }
}

variable "version" {
  type        = string
  description = "The dimmi release to install, such as v0.4.0."
}

variable "marketplace" {
  type        = string
  description = "A checkout of github.com/digitalocean/marketplace-partners."
}

variable "token" {
  type      = string
  default   = env("DIGITALOCEAN_TOKEN")
  sensitive = true
}

# The smallest Droplet, so the snapshot fits every size.
source "digitalocean" "dimmi" {
  api_token     = var.token
  image         = "ubuntu-24-04-x64"
  region        = "nyc3"
  size          = "s-1vcpu-1gb"
  ssh_username  = "root"
  snapshot_name = "dimmi-${var.version}-ubuntu-24-04-${formatdate("YYYYMMDDhhmm", timestamp())}"
}

build {
  sources = ["source.digitalocean.dimmi"]

  provisioner "shell" {
    inline = ["cloud-init status --wait"]
  }

  provisioner "file" {
    source      = "${path.root}/setup.sh"
    destination = "/usr/local/bin/dimmi-setup"
  }

  provisioner "file" {
    source      = "${path.root}/motd.sh"
    destination = "/etc/update-motd.d/99-dimmi"
  }

  provisioner "shell" {
    environment_vars = ["DIMMI_VERSION=${var.version}"]
    script           = "${path.root}/build.sh"
  }

  provisioner "shell" {
    scripts = [
      "${var.marketplace}/scripts/90-cleanup.sh",
      "${var.marketplace}/scripts/99-img-check.sh",
    ]
  }
}
