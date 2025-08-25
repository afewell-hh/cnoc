# CNOC - Cloud NetOps Command

**Mission**: Enterprise-grade cloud networking operations infrastructure with bootable ISO deployment  
**Status**: Production Development - Go-based CLI with Kubernetes architecture  
**Methodology**: FORGE (Formal Operations with Rigorous Guaranteed Engineering)  

## Overview

CNOC (Cloud NetOps Command) is a production-ready cloud networking operations system that provides:

- Domain-driven Go backend architecture
- Bootstrap 5 web interface with server-side rendering
- Kubernetes (K3s) native deployment
- GitOps integration with ArgoCD
- HOSS bootable ISO deployment option
- Comprehensive monitoring with Prometheus/Grafana

## Quick Start

### Prerequisites

- Go 1.24 or later
- PostgreSQL 15
- Redis 7
- Kubernetes cluster (or K3s for development)

### Development Setup

```bash
# Clone the repository
git clone https://github.com/yourusername/cnoc.git
cd cnoc

# Install dependencies
go mod download

# Run tests
go test ./...

# Build the application
go build -o cnoc cmd/cnoc/main.go

# Run locally
./cnoc serve
```

### Configuration

Create a `config.yaml` file:

```yaml
server:
  port: 8080
  host: 0.0.0.0

database:
  host: localhost
  port: 5432
  name: cnoc
  user: cnoc
  password: your-password

redis:
  host: localhost
  port: 6379

kubernetes:
  kubeconfig: ~/.kube/config
```

## Technology Stack

- **Backend**: Go 1.24 with Gorilla Mux router
- **Frontend**: Bootstrap 5.3, vanilla JavaScript, Go HTML templates
- **Database**: PostgreSQL 15
- **Cache**: Redis 7
- **Container**: K3s Kubernetes
- **E2E Testing**: Playwright browser automation
- **Performance**: <200ms API response, <1s dashboard load

## Architecture

CNOC follows Domain-Driven Design (DDD) principles with clear separation of concerns:

```
cnoc/
├── cmd/cnoc/          # Main application entry point
├── internal/
│   ├── domain/        # Business logic and domain models
│   ├── application/   # Use cases and application services
│   ├── infrastructure/# Database, external services
│   ├── api/rest/      # REST API controllers
│   └── web/           # Web UI handlers and templates
├── web/
│   ├── templates/     # Go HTML templates
│   └── static/        # CSS, JavaScript assets
└── deployments/       # Kubernetes manifests
```

## Testing

CNOC uses comprehensive testing strategies including unit tests, integration tests, and E2E browser testing.

### E2E Testing with Playwright

```bash
# Navigate to E2E test directory
cd test/e2e/playwright

# Install dependencies (first time)
npm install
npx playwright install --with-deps

# Run all E2E tests
npm run test:e2e

# Run specific test suite
npm run test:e2e:badges      # Navigation badges
npm run test:e2e:dashboard   # Dashboard metrics
npm run test:e2e:repository  # Repository management

# Debug mode with browser
npm run test:e2e:headed
```

**📚 Full E2E Testing Guide**: [test/e2e/playwright/README.md](../../test/e2e/playwright/README.md)

### Unit Tests

```bash
# Run all Go tests
go test ./...

# Run with coverage
go test -cover ./...
```

## Development Methodology

CNOC development follows the FORGE (Formal Operations with Rigorous Guaranteed Engineering) methodology:

1. **Test-First Development**: All features start with comprehensive tests
2. **Evidence-Based Validation**: Quantitative metrics for all claims
3. **Domain-Driven Design**: Clear boundaries and ubiquitous language
4. **Performance Requirements**: Strict latency and throughput targets

## Key Features

### For Network Operations Teams
- **Unified Interface**: Single pane of glass for network infrastructure management
- **GitOps Workflow**: Infrastructure as code with version control and automation
- **Professional UX**: Industry terminology and operational context throughout
- **Scalable Architecture**: Kubernetes-native for enterprise environments

### For Development Teams  
- **Domain-Driven Design**: Clear separation of concerns and maintainable architecture
- **FORGE Methodology**: Evidence-based development with quality guarantees
- **Comprehensive Testing**: Automated validation at every level
- **Developer Experience**: Clear documentation and consistent patterns

### For Operations Teams
- **Production Ready**: Battle-tested infrastructure components
- **Monitoring/Observability**: Complete visibility into system health and performance
- **Automated Deployment**: GitOps-based deployment with rollback capabilities
- **Security**: Enterprise-grade security controls and compliance

## Documentation Structure

This repository follows a comprehensive documentation strategy:

- **[00-overview/](./00-overview/)** - Project overview and getting started guides
- **[01-user-guides/](../01-user-guides/)** - End user documentation and tutorials
- **[02-architecture/](../02-architecture/)** - Architecture decisions and technical documentation
- **[03-operations/](../03-operations/)** - Deployment, configuration, and operational guides
- **[04-testing/](../04-testing/)** - Testing strategies, frameworks, and validation suites
- **[05-evidence/](../05-evidence/)** - FORGE evidence, audit reports, and validation results
- **[06-integration/](../06-integration/)** - Integration guides and API documentation

## Support and Contributing

### Contributing

Please read our [Contributing Guide](CONTRIBUTING.md) for details on our code of conduct and the process for submitting pull requests.

### Support

For support and questions:
- Create an issue in the GitHub repository
- Contact the development team at cnoc-dev@hedgehog.com
- View the comprehensive documentation in [docs-new/](../README.md)

### Development Resources

- **Live System Status**: [Dashboard](http://localhost:8080) (when running locally)
- **API Documentation**: [Integration Guide](../06-integration/api/)
- **Testing Guide**: [Testing Framework](../04-testing/)
- **Deployment Guide**: [Operations](../03-operations/)

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.

---

Built with ❤️ by the Hedgehog Cloud NetOps team using FORGE methodology and ruv-swarm coordination