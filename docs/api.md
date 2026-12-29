# Atlas-Tenant API Reference

Atlas-Tenant provides authentication and tenant-context resolution for Atlas.
Administrative CRUD for users, organizations, memberships, roles, permissions,
projects and tasks lives in **Atlas-Core** (Rust).

All endpoints consume and produce JSON unless noted otherwise.

## Base URL

```text
http://localhost:8080
```

## Authentication

`POST /auth/login` returns a signed JWT (HS256). Protected endpoints require:

```http
Authorization: Bearer <token>
```

The JWT contains the user ID and the user's **global role** (from
`users.global_role_id` → `global_roles.name`). Organization roles and
permissions are resolved per request from the database and are never embedded
in the token.

## Global Roles

| Global role | Behavior |
|---|---|
| `superadmin` (alias `admin`) | Platform-wide access. Bypasses membership, organization role and permission checks. |
| `cliente` | Must have a membership in the requested organization. |

## Error Format

```json
{
  "error": "human readable message"
}
```

| Status | Meaning |
|---|---|
| `400` | Invalid input, invalid UUID or failed validation. |
| `401` | Missing/invalid credentials or token. |
| `403` | Inactive user, missing membership, inactive organization or disallowed access. |
| `404` | Resource does not exist. |
| `500` | Unexpected server error. |

## Endpoints

### Health

`GET /health` — no authentication.

Response `200`:

```json
{"status":"ok"}
```

### Login

`POST /auth/login` — no authentication.

Request:

```json
{
  "email": "user@example.com",
  "password": "secret"
}
```

Compatible with users created by Atlas-Core:

- Email lookup uses `hex(HMAC-SHA256(email))` against `users.email_hmac`.
- Password is validated against the password policy (UTF-8, NFC normalized,
  15–128 runes) and verified against the Argon2id PHC hash in
  `users.password_hash`.
- User status is checked case-insensitively (`Active` is accepted).

Passwords stored by Atlas-Core must therefore comply with the same policy
(NFC, 15–128 runes) to log in through Atlas-Tenant.

Response `200`:

```json
{
  "token": "<jwt>",
  "user": {
    "id": "<uuid>",
    "first_name": "Ada",
    "last_name": "Lovelace",
    "status": "Active",
    "global_role": "cliente"
  }
}
```

### Current user

`GET /auth/me` — authenticated.

Decrypts `email_ciphertext` (AES-256-GCM hex format compatible with
Atlas-Core) and returns the profile:

```json
{
  "id": "<uuid>",
  "email": "user@example.com",
  "first_name": "Ada",
  "last_name": "Lovelace",
  "status": "Active",
  "global_role": "cliente"
}
```

### List organizations

`GET /organizations` — authenticated.

- `superadmin`: returns all organizations.
- Any other global role: returns only organizations where the user has a
  membership.

### Get organization

`GET /organizations/{id}` — authenticated + tenant access.

- `superadmin`: access to any existing active organization.
- Other users: must have a membership in that organization.
- The organization must have `status = true`.

Response `200` with the organization object.

### Get tenant context

`GET /organizations/{id}/context` — authenticated + tenant access.

Returns the resolved tenant context used for authorization:

```json
{
  "organization": {
    "id": "<organization-uuid>",
    "name": "Acme",
    "status": true,
    "created_at": "2026-01-01T00:00:00Z",
    "updated_at": "2026-01-01T00:00:00Z"
  },
  "superadmin": false,
  "role": {
    "id": "<role-uuid>",
    "organization_id": "<organization-uuid>",
    "name": "admin",
    "created_at": "2026-01-01T00:00:00Z",
    "updated_at": "2026-01-01T00:00:00Z"
  },
  "permissions": ["project.read", "task.read"]
}
```

For a superadmin without membership, `superadmin` is `true`, `role` is omitted
and `permissions` is an empty array. Superadmin checks are treated as allowed
by the authorization helpers regardless of individual permissions.

## Example Flow

```bash
# 1. Login
TOKEN=$(curl -s -X POST http://localhost:8080/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"secret"}' \
  | jq -r .token)

# 2. Current user
curl -s http://localhost:8080/auth/me \
  -H "Authorization: Bearer $TOKEN"

# 3. Organizations accessible to the user
curl -s http://localhost:8080/organizations \
  -H "Authorization: Bearer $TOKEN"

# 4. Tenant context for a specific organization
ORG_ID="<organization-uuid>"
curl -s http://localhost:8080/organizations/$ORG_ID/context \
  -H "Authorization: Bearer $TOKEN"
```

## Out of Scope

Atlas-Tenant does not expose CRUD endpoints. Users, organizations,
memberships, roles, permissions, projects and tasks are administered through
Atlas-Core. See [architecture.md](architecture.md), [tenancy.md](tenancy.md)
and [database.md](database.md).
