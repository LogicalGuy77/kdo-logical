# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 0.1.x   | :white_check_mark: |

We recommend always using the latest release.

## Reporting a Vulnerability

**Please do NOT create public GitHub issues for security vulnerabilities.**

### Preferred Method: GitHub Security Advisories

1. Go to the [Security Advisories](https://github.com/actualyze-ai/kdo/security/advisories) page
2. Click "Report a vulnerability"
3. Fill out the form with details about the vulnerability

This allows us to discuss and fix the issue privately before public disclosure.

### Alternative: Email

If you cannot use GitHub Security Advisories, email us at:

**davidlapsleyio@gmail.com**

Include the following information:
- Type of vulnerability (e.g., RCE, injection, authentication bypass)
- Affected component (e.g., CLI, container, MCP server)
- Steps to reproduce
- Potential impact
- Any suggested fixes (optional)

## What to Expect

| Timeline | Action |
|----------|--------|
| 24-48 hours | Initial acknowledgment of your report |
| 7 days | Preliminary assessment and severity rating |
| 30-90 days | Fix developed, tested, and released |
| After fix | Public disclosure with credit (unless you prefer anonymity) |

We follow [coordinated vulnerability disclosure](https://en.wikipedia.org/wiki/Coordinated_vulnerability_disclosure) practices.

## Scope

### In Scope

- KodeOps CLI (`kdo` binary)
- Docker container images (`ghcr.io/actualyze-ai/kdo`)
- MCP server implementation
- Authentication and credential handling
- Container escape or privilege escalation
- Dependency vulnerabilities with exploitable impact

### Out of Scope

- Vulnerabilities in third-party MCP servers (report to their maintainers)
- Issues requiring physical access to the machine
- Social engineering attacks
- Denial of service without significant impact
- Issues in unsupported versions

## Security Best Practices for Users

### Credential Management

```bash
# ✅ Use environment variables (recommended)
export OPENROUTER_API_KEY="sk-or-v1-xxxxx"

# ✅ Use a secrets manager
kdo start  # Reads from environment

# ❌ Don't pass credentials via command line flags
kdo start --api-key "sk-or-v1-xxxxx"  # Visible in shell history
```

### Container Security

- Run containers with minimal privileges
- Don't mount sensitive host directories unnecessarily
- Keep Docker and kdo updated to latest versions
- Review mounted volumes before starting containers

### Network Security

- KodeOps communicates with external APIs (OpenRouter, GitHub, etc.) over HTTPS
- No inbound network ports are required
- Consider network policies if running in restricted environments

## Security Features

### Built-in Protections

- **No credential storage**: API keys are never written to disk or baked into images
- **Runtime injection**: Credentials passed via environment variables at container start
- **Read-only mounts**: SSH keys mounted read-only (`~/.ssh:ro`)
- **Signed releases**: Binary checksums signed with Cosign (Sigstore)
- **SBOM generation**: Software Bill of Materials for supply chain transparency

### Verification

Verify release signatures:

```bash
# Download checksums and signature
curl -LO https://github.com/actualyze-ai/kdo/releases/download/vX.Y.Z/checksums.txt
curl -LO https://github.com/actualyze-ai/kdo/releases/download/vX.Y.Z/checksums.txt.sig
curl -LO https://github.com/actualyze-ai/kdo/releases/download/vX.Y.Z/checksums.txt.pem

# Verify with Cosign
cosign verify-blob \
  --certificate checksums.txt.pem \
  --signature checksums.txt.sig \
  checksums.txt

# Verify binary checksum
sha256sum -c checksums.txt --ignore-missing
```

## Acknowledgments

We appreciate security researchers who help keep KodeOps safe. Contributors who report valid vulnerabilities will be:

- Credited in release notes (unless they prefer anonymity)
- Added to our security acknowledgments
- Eligible for our bug bounty program (coming soon)

## Contact

- **Security issues**: [GitHub Security Advisories](https://github.com/actualyze-ai/kdo/security/advisories) or davidlapsleyio@gmail.com
- **General questions**: [GitHub Discussions](https://github.com/actualyze-ai/kdo/discussions)
- **Bug reports**: [GitHub Issues](https://github.com/actualyze-ai/kdo/issues)
