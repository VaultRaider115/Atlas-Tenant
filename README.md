# Atlas-Tenant

Servicio de gestión de organizaciones y multi-tenancy para Atlas, desarrollado en Go.

## Overview

Atlas-Tenant es el servicio responsable de gestionar el contexto de organizaciones dentro del ecosistema Atlas. Su propósito es proporcionar una separación lógica entre organizaciones y administrar los recursos relacionados con su pertenencia y acceso.

El servicio forma parte de una arquitectura distribuida y mantiene sus responsabilidades separadas de la lógica principal de gestión de proyectos de Atlas.

## Tech Stack

- **Language:** Go
- **HTTP:** `net/http`
- **Database:** PostgreSQL
- **Password hashing:** Argon2id
- **Cryptography:** HMAC-SHA256 y AES-256-GCM
- **Architecture:** Hexagonal (Ports & Adapters)

## Project Structure

```text
.
├── cmd/
│   └── api/
├── docs/
│   └── architecture.md
├── internal/
│   └── tenancy/
│       ├── application/
│       │   ├── ports/
│       │   │   ├── inbound/
│       │   │   └── outbound/
│       │   └── usecases/
│       ├── domain/
│       │   ├── entities/
│       │   ├── errors/
│       │   └── valueobjects/
│       └── infrastructure/
│           ├── adapters/
│           │   ├── inbound/
│           │   │   └── http/
│           │   └── outbound/
│           │       ├── cryptography/
│           │       └── persistence/
│           └── config/
└── go.mod
```

## Requirements

- Go 1.27.5
- PostgreSQL (when persistence is integrated)

## Getting Started

Clone the repository:

```bash
git clone https://github.com/VaultRaider115/Atlas-Tenant.git
cd Atlas-Tenant
```

Download dependencies:

```bash
go mod download
```

Run the service:

```bash
go run ./cmd/api
```

The HTTP server currently exposes a health endpoint:

```http
GET /health
```

Expected response:

```json
{
  "status": "ok"
}
```

## Development

Run tests:

```bash
go test ./...
```

Format source files:

```bash
go fmt ./...
```

Check packages:

```bash
go vet ./...
```

## Documentation

- [Architecture](docs/architecture.md) — project structure, architectural layers, ports and adapters, and dependency rules.

## License

Not specified yet.
