# Atlas-Tenant

Servicio de autenticación y contexto multi-tenant para Atlas, desarrollado en Go.

## Overview

Atlas-Tenant forma parte de la arquitectura distribuida de Atlas junto a
**Atlas-Core** (Rust, Axum, SQLx), que es el servicio encargado del CRUD
administrativo de usuarios, organizaciones, membresías, roles, permisos,
proyectos y tareas.

Atlas-Tenant no expone CRUD. Su responsabilidad es:

- Autenticar usuarios (`POST /auth/login`) y emitir JWT.
- Validar JWT en peticiones protegidas.
- Exponer el perfil del usuario autenticado (`GET /auth/me`).
- Resolver el contexto tenant: organización activa, membresía, rol de la
  organización y permisos del rol.
- Aplicar la política de `superadmin` global.

## Modelo de roles

Atlas usa dos capas:

1. **Rol global** (`global_roles` + `users.global_role_id`):
   - `superadmin` (alias `admin`): acceso total a nivel plataforma; omite
     validación de membresía, rol y permisos por organización.
   - `cliente`: usuario regular; requiere membresía en la organización.
2. **Rol por organización** (`role` + `role_permission` + `permission` +
   `membership.role_id`):
   - Cada organización tiene sus propios roles y permisos.
   - Cada membresía asigna un rol al usuario dentro de esa organización.

El JWT contiene identidad y rol global. El rol y permisos de organización se
resuelven por request contra la base de datos.

## Compatibilidad con Atlas-Core

- `email_hmac` = `hex(HMAC-SHA256(email))`.
- `email_ciphertext` = `hex(nonce || AES-256-GCM ciphertext)`.
- `password_hash` = hash Argon2id PHC sobre la contraseña normalizada en NFC,
  con política de 15–128 caracteres aplicada también en el login.
- Estados de usuario: `Active`, `Pending`, `Inactive` (comparación de activo
  case-insensitive).
- `organization.status = false` bloquea el acceso a la organización.

## Tech Stack

- **Language:** Go
- **HTTP:** `net/http`
- **Database:** PostgreSQL (`pgx`)
- **Password hashing:** Argon2id
- **Cryptography:** HMAC-SHA256, AES-256-GCM, JWT HS256
- **Architecture:** Hexagonal (Ports & Adapters)

## Configuration

| Variable | Description |
|---|---|
| `AES_KEY` | 32-byte key in hex (64 hex characters). |
| `HMAC_KEY` | 32-byte key in hex (64 hex characters). |
| `JWT_KEY` | 32-byte key in hex (64 hex characters). |
| `DATABASE_URL` | PostgreSQL connection string. |

```bash
go mod download
go run ./cmd/api
```

El servidor escucha en `:8080`.

## Endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET` | `/health` | No | Estado del servicio. |
| `POST` | `/auth/login` | No | Login; devuelve JWT + datos del usuario. |
| `GET` | `/auth/me` | JWT | Perfil del usuario autenticado (email descifrado). |
| `GET` | `/organizations` | JWT | Organizaciones accesibles (todas para superadmin, por membresía para el resto). |
| `GET` | `/organizations/{id}` | JWT + tenant | Datos de la organización. |
| `GET` | `/organizations/{id}/context` | JWT + tenant | Organización + rol + permisos resueltos. |

Ver [docs/api.md](docs/api.md) para ejemplos y respuestas.

## Development

```bash
go test ./...
go fmt ./...
go vet ./...
```

## Documentation

- [Architecture](docs/architecture.md)
- [API Reference](docs/api.md)
- [Tenancy Model](docs/tenancy.md)
- [Database Model](docs/database.md)
