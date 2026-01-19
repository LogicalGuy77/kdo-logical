#!/bin/bash
# Post-installation script for kdo .deb package
# Displays setup instructions similar to Homebrew caveats

set -e

cat << 'EOF'

kdo has been installed successfully!

kdo requires Docker to be running.

To get started:
  export OPENROUTER_API_KEY="your-api-key"
  kdo install
  kdo start

Man page installed. View with: man kdo

For more information: https://github.com/actualyze-ai/kdo

EOF

exit 0
