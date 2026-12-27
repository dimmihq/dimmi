#!/usr/bin/env bash
# Sets dimmi up on a new Droplet: asks for the domain and the first account,
# then starts everything. It runs at each sign-in until it finishes once, and
# again whenever someone runs dimmi-setup.
set -euo pipefail

ask() { # ask <variable> <question>
  local answer=""
  while [ -z "$answer" ]; do read -rp "$2: " answer; done
  printf -v "$1" '%s' "$answer"
}

domain="" email="" name="" workspace=""
ip="$(curl -fsS --max-time 5 http://169.254.169.254/metadata/v1/interfaces/public/0/ipv4/address || hostname -I | awk '{print $1}')"

cat <<TEXT

Let's set up dimmi. You need a domain for it, such as support.example.com.
At your DNS provider, add this record first:

  Type: A   Name: your domain   Value: $ip

Press Ctrl+C to stop. This starts again when you next sign in.

TEXT

ask domain "Domain"
ask email "Your email"
ask name "Your name"
ask workspace "Your company or workspace name"

dimmictl install --domain "$domain" --email "$email"
dimmictl admin --email "$email" --name "$name" --workspace "$workspace"

touch /opt/dimmi/.setup-done
