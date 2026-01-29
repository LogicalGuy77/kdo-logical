#!/bin/bash
# Pre-removal script for kdo .deb package
# Note: kdo no longer manages Docker containers or OpenCode installation

set -e

echo "Removing kdo..."
echo "Note: OpenCode installation at ~/.opencode/ is not affected."
echo "Note: kdo configuration at ~/.kdo/ is preserved."

exit 0
