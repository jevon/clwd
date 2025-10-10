packer {
  required_plugins {
    hcloud = {
      version = ">= 1.0.0"
      source  = "github.com/hetznercloud/hcloud"
    }
  }
}

variable "hcloud_token" {
  type      = string
  sensitive = true
  default   = env("HCLOUD_TOKEN")
}

variable "snapshot_name" {
  type    = string
  default = "clwd-ubuntu-24.04"
}

variable "server_location" {
  type    = string
  default = "nbg1"
}

variable "server_type" {
  type    = string
  default = "cx22"
}

source "hcloud" "ubuntu" {
  token         = var.hcloud_token
  image         = "ubuntu-24.04"
  location      = var.server_location
  server_type   = var.server_type
  server_name   = "clwd-packer-${formatdate("YYYY-MM-DD-hhmm", timestamp())}"
  snapshot_name = var.snapshot_name
  ssh_username  = "root"
}

build {
  sources = ["source.hcloud.ubuntu"]

  # Update package lists and upgrade
  provisioner "shell" {
    inline = [
      "apt-get update",
      "DEBIAN_FRONTEND=noninteractive apt-get upgrade -y"
    ]
  }

  # Install required packages
  provisioner "shell" {
    script = "${path.root}/scripts/install-packages.sh"
  }

  # Create app user and directory
  provisioner "shell" {
    script = "${path.root}/scripts/setup-app-user.sh"
  }

  # Install Caddy configuration
  provisioner "file" {
    source      = "${path.root}/files/Caddyfile"
    destination = "/etc/caddy/Caddyfile"
  }

  # Install systemd units
  provisioner "file" {
    source      = "${path.root}/files/claude-code.service"
    destination = "/etc/systemd/system/claude-code.service"
  }

  provisioner "file" {
    source      = "${path.root}/files/clwdagent.service"
    destination = "/etc/systemd/system/clwdagent.service"
  }

  # Configure services
  provisioner "shell" {
    script = "${path.root}/scripts/configure-services.sh"
  }

  # Configure security (firewall, SSH)
  provisioner "shell" {
    script = "${path.root}/scripts/configure-security.sh"
  }

  # Cleanup
  provisioner "shell" {
    inline = [
      "apt-get clean",
      "rm -rf /var/lib/apt/lists/*",
      "rm -rf /tmp/*",
      "rm -rf /var/tmp/*"
    ]
  }
}
