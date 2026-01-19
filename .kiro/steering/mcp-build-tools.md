---
inclusion: always
---
# MCP Build Tools

## Prefer MCP Tools Over Bash Commands

When performing build, test, lint, or release operations, **always use the kdo-mage MCP server tools** instead of running bash commands directly.

## Available MCP Tools

### Build Operations
| MCP Tool | Description | Instead of |
|----------|-------------|------------|
| `mcp_kdo_mage_build_binary` | Build kdo binary for current OS/arch | `mage build:binary` |
| `mcp_kdo_mage_build_all` | Build for all platforms | `mage build:all` |
| `mcp_kdo_mage_build_clean` | Remove build artifacts | `mage build:clean` |

### Test Operations
| MCP Tool | Description | Instead of |
|----------|-------------|------------|
| `mcp_kdo_mage_test_unit` | Run unit tests with race detection | `mage test:unit` |
| `mcp_kdo_mage_test_integration` | Run integration tests | `mage test:integration` |
| `mcp_kdo_mage_test_property` | Run property-based tests | `mage test:property` |
| `mcp_kdo_mage_test_coverage` | Generate coverage report | `mage test:coverage` |
| `mcp_kdo_mage_test_all` | Run all test types | `mage test:all` |
| `mcp_kdo_mage_test_container` | Run container command tests | `mage test:container` |

### Lint Operations
| MCP Tool | Description | Instead of |
|----------|-------------|------------|
| `mcp_kdo_mage_lint_check` | Run golangci-lint | `mage lint:check` |
| `mcp_kdo_mage_lint_fmt` | Format Go source files | `mage lint:fmt` |
| `mcp_kdo_mage_lint_sanity` | Quick validation (fmt + lint + unit) | `mage lint:sanity` |

### Docker Operations
| MCP Tool | Description | Instead of |
|----------|-------------|------------|
| `mcp_kdo_mage_docker_buildprod` | Build production image | `mage docker:buildProd` |
| `mcp_kdo_mage_docker_builddev` | Build development image | `mage docker:buildDev` |
| `mcp_kdo_mage_docker_build` | Build both images | `mage docker:build` |
| `mcp_kdo_mage_docker_push` | Push to GHCR | `mage docker:push` |
| `mcp_kdo_mage_docker_multiarch` | Multi-arch build and push | `mage docker:multiarch` |

### Dev Operations
| MCP Tool | Description | Instead of |
|----------|-------------|------------|
| `mcp_kdo_mage_dev_start` | Start dev container | `mage dev:start` |
| `mcp_kdo_mage_dev_rebuild` | Rebuild dev image | `mage dev:rebuild` |

### Release Operations
| MCP Tool | Description | Instead of |
|----------|-------------|------------|
| `mcp_kdo_mage_release_check` | Validate goreleaser config | `mage release:check` |
| `mcp_kdo_mage_release_dry` | Dry-run release | `mage release:dry` |
| `mcp_kdo_mage_release_local` | Build artifacts locally | `mage release:local` |
| `mcp_kdo_mage_release_full` | Full local release | `mage release:full` |
| `mcp_kdo_mage_release_publish` | Tag and push (requires version param) | `mage release:publish VERSION` |
| `mcp_kdo_mage_release_e2e` | End-to-end validation | `mage release:e2e` |

### CI/Setup
| MCP Tool | Description | Instead of |
|----------|-------------|------------|
| `mcp_kdo_mage_ci` | Full CI pipeline | `mage ci` |
| `mcp_kdo_mage_setup` | Install dev dependencies | `mage setup` |

## Why Use MCP Tools?

1. **Structured Output**: MCP tools return structured results that are easier to parse
2. **Error Handling**: Better error reporting and status codes
3. **Isolation**: Build system remains functional even when main codebase has issues
4. **Consistency**: Same interface regardless of shell environment

## Example Usage

Instead of:
```bash
mage lint:check
mage test:unit
mage build:binary
```

Use the MCP tools directly - they will be invoked automatically when you ask to lint, test, or build.
