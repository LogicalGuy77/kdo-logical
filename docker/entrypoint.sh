#!/bin/bash
set -e

# KodeOps Container Entrypoint
# This script validates environment variables before starting OpenCode.

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}KodeOps Container Starting...${NC}"

# Validate required environment variables
if [ -z "$OPENROUTER_API_KEY" ]; then
    echo -e "${RED}ERROR: OPENROUTER_API_KEY environment variable is required${NC}"
    echo ""
    echo "Please set your OpenRouter API key:"
    echo "  export OPENROUTER_API_KEY='sk-or-v1-xxxxx'"
    echo ""
    echo "Get your API key at: https://openrouter.ai/keys"
    exit 1
fi

echo -e "${GREEN}✓ OPENROUTER_API_KEY is set${NC}"

# Check optional environment variables
if [ -n "$GITHUB_TOKEN" ]; then
    echo -e "${GREEN}✓ GITHUB_TOKEN is set${NC}"
else
    echo -e "${YELLOW}⚠ GITHUB_TOKEN not set - GitHub integration will be limited${NC}"
fi

if [ -n "$TAVILY_API_KEY" ]; then
    echo -e "${GREEN}✓ TAVILY_API_KEY is set${NC}"
else
    echo -e "${YELLOW}⚠ TAVILY_API_KEY not set - Web search will be disabled${NC}"
fi

echo -e "${GREEN}✓ KodeOps defaults configured at /root/.opencode${NC}"
echo ""

# Execute the provided command
exec "$@"
