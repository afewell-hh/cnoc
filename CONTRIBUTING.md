# Contributing to CNOC

Welcome to the Cloud NetOps Command (CNOC) project! We're glad you're interested in contributing.

## Development Process

### Prerequisites
- Go 1.24 or later
- PostgreSQL 15
- Redis 7
- Node.js (for E2E testing)

### Setup
```bash
# Clone repository
git clone <repository-url>
cd cnoc

# Install dependencies
go mod download

# Setup E2E testing
cd test/e2e/playwright
npm install
npx playwright install --with-deps
```

### Development Workflow

#### FORGE TDD Methodology
All development follows FORGE (Formal Operations with Rigorous Guaranteed Engineering):

1. **RED Phase**: Write failing tests first
2. **GREEN Phase**: Implement minimum code to pass tests  
3. **REFACTOR Phase**: Clean up code while maintaining tests

#### Testing Requirements
- Unit tests: `go test ./...`
- E2E tests: `cd test/e2e/playwright && npm run test:e2e`
- All tests must pass before commit

### Code Standards

#### Go Code
- Follow standard Go formatting (`gofmt`)
- Use meaningful variable names
- Add comments for public functions
- Maintain test coverage >90%

#### Web Templates
- Use Bootstrap 5 classes consistently
- Add data-testid attributes for E2E testing
- Follow progressive disclosure UI patterns

#### Documentation
- Update documentation with all changes
- Follow the canonical 5-section structure
- Include evidence for all claims (FORGE methodology)

### Pull Request Process

1. Create feature branch from main
2. Implement changes following TDD
3. Run full test suite
4. Update documentation
5. Create pull request with clear description

### Git Commit Messages

Use conventional commit format:
```
type(scope): brief description

Longer description if needed

🤖 Generated with [Claude Code](https://claude.ai/code)

Co-Authored-By: Claude <noreply@anthropic.com>
```

### Getting Help

- Check [documentation](docs/README.md)
- Review [testing guide](docs/04-testing/README.md)
- See [architecture decisions](docs/02-architecture/README.md)

## Code of Conduct

- Be respectful and inclusive
- Focus on constructive feedback
- Prioritize system quality and reliability
- Follow FORGE evidence-based development

---

**🤖 Generated with Claude Code - Development Standards**
