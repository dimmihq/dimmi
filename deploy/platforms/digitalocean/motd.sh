#!/bin/sh
cat <<'TEXT'
********************************************************************************
dimmi, the open-source customer support platform

  Set it up:      dimmi-setup
  Manage it:      dimmictl help
  Update it:      dimmictl update
  Docs:           https://trydimmi.com/docs/self-hosting/

The firewall lets in SSH, HTTP and HTTPS only. Settings and secrets are in
/opt/dimmi/.env. Back that file up.
********************************************************************************
TEXT
