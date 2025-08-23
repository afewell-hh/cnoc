# CNOC - Cloud NetOps Command

**Mission**: Enterprise-grade cloud networking operations infrastructure with bootable ISO deployment

**Status**: Production Development - Go-based CLI with Kubernetes architecture

## Overview

CNOC (Cloud NetOps Command) is a production-ready cloud networking operations system that provides:

- Domain-driven Go backend architecture
- Bootstrap 5 web interface with server-side rendering
- Kubernetes (K3s) native deployment
- GitOps integration with ArgoCD
- HOSS bootable ISO deployment option
- Comprehensive monitoring with Prometheus/Grafana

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

## Getting Started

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

**📚 Full E2E Testing Guide**: [test/e2e/playwright/README.md](test/e2e/playwright/README.md)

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

## Contributing

Please read our [Contributing Guide](CONTRIBUTING.md) for details on our code of conduct and the process for submitting pull requests.

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.

## Support

For support and questions:
- Create an issue in the GitHub repository
- Contact the development team at cnoc-dev@hedgehog.com

---

Built with ❤️ by the Hedgehog Cloud NetOps team