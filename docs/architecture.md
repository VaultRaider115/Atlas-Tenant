# Atlas-Tenant Architecture

## 1. Overview

Atlas-Tenant is the Go service responsible for authentication and
tenant-context resolution within Atlas.

The service follows Hexagonal Architecture (Ports & Adapters), separating
business rules from application orchestration and external technologies.

## 2. Service Boundaries

Atlas is split by responsibility:

- **Atlas-Tenant (this service, Go):** login, JWT issuance/validation, global
  role resolution, organization membership/role/permission resolution and
  tenant authorization helpers.
- **Atlas-Core (Rust + Axum + SQLx):** administrative CRUD for users,
  organizations, memberships, roles, permissions, projects and tasks.

Atlas-Tenant does not expose CRUD endpoints. It reads the shared PostgreSQL
schema and matches Atlas-Core's data formats.

## 3. Two Role Layers

1. **Global roles** (`global_roles` + `users.global_role_id`):
   - `superadmin` (alias `admin`): platform-wide access, bypasses membership,
     organization role and permission checks.
   - `cliente`: regular user, must have a membership in the requested
     organization.
2. **Organization roles** (`role`, `permission`, `role_permission`,
   `membership.role_id`):
   - Each organization has its own roles and permissions.
   - Every membership gives the user a role inside that organization.
   - Permissions define the concrete limits inside that organization.

The JWT embeds user identity and global role. Organization roles and
permissions are always resolved per request from the database.

## 4. Project Structure

```text
.
├── cmd/api/
│   └── main.go                       # composition root + graceful shutdown
├── docs/
│   ├── architecture.md
│   ├── api.md
│   ├── database.md
│   └── tenancy.md
└── internal/tenancy/
    ├── domain/
    │   ├── entities/                 # Organization, Role, Permission, Membership, User
    │   ├── errors/                   # domain errors
    │   └── valueobjects/             # ID, Email, Password, UserStatus, GlobalRole
    ├── application/
    │   ├── ports/
    │   │   ├── inbound/              # LoginUseCase, MeUseCase, OrganizationUseCase
    │   │   └── outbound/             # repositories, crypto, token contracts
    │   └── usecases/                 # login, me, list organizations
    └── infrastructure/
        ├── adapters/
        │   ├── inbound/http/
        │   │   ├── dto/
        │   │   ├── handlers/
        │   │   ├── middlewares/      # JWT auth + tenant resolution
        │   │   └── routes/
        │   └── outbound/
        │       ├── cryptography/     # AES-256-GCM (hex), HMAC-SHA256, Argon2id, JWT HS256
        │       └── persistence/postgres/ # read-only pgx repositories
        └── config/
```

## 5. Layers

### Domain

- `entities/`: organization, role, permission, membership and user model.
- `errors/`: domain errors mapped to HTTP statuses in handlers.
- `valueobjects/`:
  - `ID`: UUID validation.
  - `Email`: email validation.
  - `Password`: creation policy plus raw login password wrapper.
  - `UserStatus`: Atlas-Core statuses (`Active`, `Pending`, `Inactive`) with
    case-insensitive active check.
  - `GlobalRole`: superadmin detection (`superadmin`, alias `admin`).

### Application

- Inbound ports: `LoginUseCase`, `MeUseCase`, `OrganizationUseCase`.
- Outbound ports: `UserRepository`, `OrganizationRepository`,
  `MembershipRepository`, `RoleRepository`, `TokenService`, `HMAC`, `AES`,
  `PasswordHasher`.
- Use cases:
  - Login: email HMAC lookup (hex), status check, Argon2id verification, JWT.
  - Me: load user by ID and decrypt email.
  - Organization list: all organizations for superadmin, membership-scoped list
    otherwise.

### Infrastructure

- **Auth middleware:** verifies HS256 JWT and stores `user_id` and `global_role`
  in context.
- **Tenant middleware:** parses `{id}`, loads organization, rejects inactive
  organizations, then:
  - superadmin → allows access without membership/role/permission lookup;
  - other roles → requires membership, loads its organization-scoped role and
    the role's permissions.
- **Handlers:** health, login, me, list organizations, get organization, get
  tenant context.
- **Outbound cryptography:**
  - AES-256-GCM compatible with Atlas-Core: lowercase hex of
    `nonce (12 bytes) || ciphertext || tag`.
  - HMAC-SHA256; the login use case hex-encodes the digest to match
    `users.email_hmac`.
  - Argon2id validation parsing PHC parameters.
  - JWT HS256 with `sub`, `role`, `iat`, `exp` (default TTL 24 hours).
- **PostgreSQL repositories:** read-only queries scoped by organization, with
  driver errors mapped to domain errors.

## 6. Compatibility with Atlas-Core

| Aspect | Atlas-Core | Atlas-Tenant |
|---|---|---|
| CRUD ownership | All administrative CRUD | None |
| Email lookup | `hex(HMAC-SHA256(email))` | Same, hex encoded |
| Email encryption | `hex(nonce \|\| AES-256-GCM)` | Same hex format in AES adapter |
| Password hashing | Argon2id PHC | Verifies any Argon2id PHC hash |
| Login password | Must comply with policy | UTF-8, NFC normalized, 15–128 runes |
| User status | `Active`, `Pending`, `Inactive` | Case-insensitive active check |
| Organization suspension | `organization.status = false` | Rejected by tenant middleware |

## 7. Application Lifecycle

Startup:

1. Load and validate configuration (`AES_KEY`, `HMAC_KEY`, `JWT_KEY`,
   `DATABASE_URL`).
2. Initialize AES adapter and PostgreSQL pool.
3. Instantiate HMAC, Argon2id and JWT adapters.
4. Instantiate repositories and use cases.
5. Build handlers and routes.
6. Start HTTP server with timeouts.

Shutdown: on `SIGINT`/`SIGTERM`, stop accepting requests, wait up to 10 seconds
for active requests and close the pool.

## 8. Architecture Decisions

| Decision | Reason |
|---|---|
| Go + `net/http` | Native HTTP support without extra framework. |
| Hexagonal Architecture | Isolate auth/tenant logic from HTTP and persistence. |
| Separate service from Atlas-Core | Core owns CRUD; Tenant owns authentication and authorization context. |
| Global role in JWT | Identifies platform-level user type without embedding organization permissions. |
| Organization role/permissions resolved per request | Roles differ per organization and permissions may change. |
| Superadmin bypass | Platform administrator can operate across organizations without memberships. |
| Read-only repositories | Avoid duplicating Atlas-Core's administrative CRUD. |
