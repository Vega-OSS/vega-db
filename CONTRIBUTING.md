# Contributing to Vega

Thank you for your interest in contributing to **Vega**!

## Commit Message Conventions

We adhere to the Conventional Commits specification:

- `feat`: A new feature
- `fix`: A bug fix
- `docs`: Documentation changes
- `test`: Adding or modifying tests
- `bench`: Performance benchmarks
- `chore`: Build process, tooling, or dependency updates
- `refactor`: Code change that neither fixes a bug nor adds a feature

### Micro-Commit Rules

To maintain absolute clarity, maintainability, and reviewability:
1. Every commit must focus on **one single concept** or atomic unit of work.
2. Code and unit tests for a feature should preferably be in atomic sequence.
3. All commits on `main` must pass `make test` and `make build`.

## Development Workflow

1. Ensure Go 1.22+ is installed.
2. Run `make test` before opening pull requests.
3. Format code using standard `gofmt`.
