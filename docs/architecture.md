# Atlas-Tenant Architecture

## 1. Overview

Atlas-Tenant is a backend service responsible for organization management and multi-tenancy within Atlas.

The service follows Hexagonal Architecture (Ports & Adapters), separating business rules from application orchestration and external technologies.

The main objective of this separation is to keep the domain independent of infrastructure concerns such as HTTP, databases and cryptographic libraries.

## 2. Architectural Style

The project is organized into three main layers:

- **Domain:** contains the business model and its rules.
- **Application:** coordinates use cases and defines the contracts required by the application.
- **Infrastructure:** provides implementations for external dependencies and entry points.

Dependencies should point inward. Domain must not depend on Application or Infrastructure, and Application must not depend on concrete infrastructure implementations.

## 3. Project Structure

### `cmd/api`

Application entry point.

Responsible for initializing the service, constructing its dependencies and starting the HTTP server.

### `internal/tenancy`

Contains the implementation of the tenancy domain.

#### `domain/`

Defines the business model.

- `entities/`: domain entities and their behavior.
- `errors/`: domain-specific errors.
- `valueobjects/`: immutable concepts defined by their values.

The domain must not depend on HTTP, PostgreSQL or other infrastructure technologies.

#### `application/`

Contains the application logic.

- `ports/inbound/`: contracts through which external components invoke application operations.
- `ports/outbound/`: contracts for dependencies required by application operations.
- `usecases/`: coordinates the execution of application operations.

Application depends on Domain and defines the capabilities it needs from external systems.

#### `infrastructure/`

Contains technical implementations.

- `adapters/inbound/http/handlers/`: handles incoming HTTP requests.
- `adapters/inbound/http/middlewares/`: HTTP middleware.
- `adapters/inbound/http/routes/`: registers HTTP routes.
- `adapters/outbound/cryptography/`: implements cryptographic operations.
- `adapters/outbound/persistence/`: implements data persistence.
- `config/`: application and infrastructure configuration.

Infrastructure may depend on Application and Domain to implement the required contracts.

## 4. Ports and Adapters

Ports define the boundaries between Application and the outside world. Adapters implement the communication through those boundaries.

### Inbound Ports

Define the operations that Application exposes to external components.

HTTP handlers act as inbound adapters: they receive requests, validate transport-level input and invoke the corresponding application operation.

### Outbound Ports

Define the dependencies required by application use cases.

Examples include:

- Repository contracts for storing and retrieving domain data.
- Password hashing and verification operations.
- Cryptographic signing and verification operations.
- Data encryption and decryption operations.

### Outbound Adapters

Implement the contracts defined by Application.

Examples include:

- PostgreSQL persistence.
- Argon2id password hashing.
- HMAC-SHA256 signing and verification.
- AES-256-GCM encryption and decryption.

Concrete implementations remain outside the application layer.

## 5. Dependency Rules

The project follows these dependency rules:

1. Domain does not depend on Application or Infrastructure.
2. Application may depend on Domain.
3. Application defines outbound contracts instead of depending on concrete implementations.
4. Infrastructure implements the contracts required by Application.
5. Inbound adapters invoke application operations through their defined interfaces.
6. The composition root in `cmd/api` connects the concrete implementations with the application components.

## 6. Application Lifecycle

The application entry point is responsible for assembling the service.

The expected startup sequence is:

1. Load application configuration.
2. Initialize infrastructure dependencies.
3. Instantiate repositories and external adapters.
4. Construct application use cases.
5. Register HTTP handlers and routes.
6. Start the HTTP server.

During shutdown, the service should stop accepting new requests, allow active requests to finish within a configured timeout and close infrastructure resources.

## 7. Infrastructure and Security

Cryptographic operations are isolated from the domain and implemented through outbound adapters.

The planned mechanisms are:

| Mechanism | Purpose |
|---|---|
| Argon2id | Password hashing and verification. |
| HMAC-SHA256 | Message authentication and integrity verification. |
| AES-256-GCM | Authenticated encryption. |

Cryptographic keys and sensitive configuration must be supplied through secure configuration mechanisms rather than hardcoded in the source code.

## 8. Architecture Decisions

| Decision | Reason |
|---|---|
| Go | Implementation language for the Tenant service. |
| Hexagonal Architecture | Isolates business logic from external technologies. |
| `net/http` | Uses the standard HTTP library without introducing an additional framework. |
| PostgreSQL | Relational persistence. |
| Separate cryptographic adapters | Keeps each cryptographic responsibility independent. |

These decisions may change as the service evolves and new requirements emerge.
