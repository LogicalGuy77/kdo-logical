#!/bin/bash
# Pre-removal script for kdo .deb package
# Cleans up containers, images, and data before package removal

set -e

if [ -x "/usr/bin/kdo" ]; then
    echo "Cleaning up KDO containers and data..."

    /usr/bin/kdo uninstall --force 2>/dev/null || {
        echo "Warning: Could not clean up all KDO resources"
        echo "You may need to manually remove Docker containers and images"
    }
else
    echo "kdo binary not found, skipping cleanup"
fi

exit 0
