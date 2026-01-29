#!/bin/sh
# Post-installation script for kdo .deb package
# This script runs after the package files are installed

set -e

# Display welcome message and setup instructions
cat << 'EOF'

╔══════════════════════════════════════════════════════════════════╗
║                    KodeOps Installation Complete                  ║
╚══════════════════════════════════════════════════════════════════╝

Prerequisites:
  OpenCode must be installed separately.
  Install from: https://github.com/sst/opencode

To get started:
  export OPENROUTER_API_KEY="your-api-key"
  kdo start

Man page available: man kdo

For more information: https://github.com/actualyze-ai/kdo

EOF

exit 0
