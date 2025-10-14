# GitHub Actions Workflows

This directory contains GitHub Actions workflows for the BSmart Backend Challenge project.

## Workflows Overview

### 🚀 Release Workflow (`release.yml`)

**Trigger**: Automatically when a tag starting with `v` is pushed to the `main` branch

**What it does**:
- Builds and pushes Docker images to GitHub Container Registry
- Creates multi-platform binaries (Linux, macOS, Windows)
- Creates a GitHub release with all assets
- Generates checksums for verification

**Usage**:
```bash
# Create and push a tag
git checkout main
git tag v1.0.0
git push origin v1.0.0
```

### 🔄 CI Workflow (`ci.yml`)

**Trigger**: On push/PR to `main` or `develop` branches

**What it does**:
- Runs tests with PostgreSQL database
- Performs code quality checks (vet, staticcheck)
- Builds all binaries to ensure they compile
- Tests Docker image build
- Runs security scans
- Uploads test coverage

### 🔒 Security Workflow (`security.yml`)

**Trigger**: 
- Weekly schedule (Mondays at 9 AM UTC)
- Push to `main` branch
- Pull requests to `main`

**What it does**:
- Scans Go dependencies for vulnerabilities
- Scans Docker images with Trivy
- Runs CodeQL analysis for code security

### 🛠️ Manual Release Workflow (`manual-release.yml`)

**Trigger**: Manual dispatch from GitHub Actions UI

**What it does**:
- Allows creating releases manually with custom version
- Validates version format
- Creates and pushes tags
- Builds Docker images and binaries
- Creates GitHub release

**Usage**:
1. Go to Actions tab in GitHub
2. Select "Manual Release" workflow
3. Click "Run workflow"
4. Enter version (e.g., `v1.0.0`)
5. Choose options (prerelease, draft)

## Dependabot Configuration

The `.github/dependabot.yml` file configures automatic dependency updates for:
- Go modules (weekly)
- GitHub Actions (weekly)
- Docker base images (weekly)

## Secrets Required

The workflows use the following secrets (automatically provided by GitHub):
- `GITHUB_TOKEN`: For pushing to GitHub Container Registry and creating releases

## Docker Images

Docker images are published to:
- `ghcr.io/develpudu/bsmart-backend-challenge:latest`
- `ghcr.io/develpudu/bsmart-backend-challenge:v1.0.0` (version tags)

## Binary Releases

Binaries are built for:
- **Linux**: AMD64, ARM64
- **macOS**: AMD64, ARM64  
- **Windows**: AMD64

Each release includes:
- `bsmart-server-*`: Main application server
- `bsmart-seeder-*`: Database seeding tool
- `bsmart-migrate-*`: Database migration tool
- `checksums.txt`: SHA256 checksums for verification

## Release Process

### Automatic Release (Recommended)

1. Ensure all changes are merged to `main`
2. Create and push a version tag:
   ```bash
   git checkout main
   git pull origin main
   git tag v1.0.0
   git push origin v1.0.0
   ```
3. The release workflow will automatically:
   - Build Docker images
   - Create binaries
   - Create GitHub release

### Manual Release

1. Go to GitHub Actions
2. Select "Manual Release"
3. Click "Run workflow"
4. Enter version and options
5. The workflow will handle the rest

## Version Format

All versions must follow semantic versioning:
- `v1.0.0` - Major release
- `v1.0.1` - Patch release
- `v1.1.0` - Minor release
- `v1.0.0-beta.1` - Pre-release

## Monitoring

- Check the Actions tab for workflow status
- Security alerts appear in the Security tab
- Dependabot PRs appear automatically
- Release assets are available in the Releases section

## Troubleshooting

### Failed Builds
- Check the Actions tab for detailed logs
- Ensure all tests pass locally before pushing tags
- Verify Go version compatibility

### Docker Issues
- Ensure Dockerfile builds locally
- Check for dependency conflicts
- Verify multi-platform compatibility

### Release Issues
- Ensure tag follows semantic versioning
- Check that main branch is up to date
- Verify no duplicate tags exist