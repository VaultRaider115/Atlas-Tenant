# Database Model

Atlas-Core (Rust) and Atlas-Tenant (Go) share the same PostgreSQL schema.
Atlas-Core owns all administrative CRUD; Atlas-Tenant only reads the tables
needed for authentication and tenant-context resolution.

## Tables Used by Atlas-Tenant

### `users`

Read by Atlas-Tenant for login and `/auth/me`.

| Column | Usage |
|---|---|
| `id` | User identifier used as JWT subject. |
| `email_hmac` | `hex(HMAC-SHA256(email))`, used as login lookup key. |
| `email_ciphertext` | `hex(12-byte nonce \|\| AES-256-GCM ciphertext)`, decrypted by `/auth/me`. |
| `password_hash` | Argon2id PHC hash verified during login. |
| `first_name`, `last_name` | Returned in profile responses. |
| `status` | Must be `Active` (case-insensitive) to log in. |
| `global_role_id` | FK to `global_roles`; resolved to the global role name. |

### `global_roles`

| Column | Usage |
|---|---|
| `id` | Referenced by `users.global_role_id`. |
| `name` | `superadmin` (alias `admin`) or `cliente`; embedded in the JWT. |

Atlas-Core's current `INSERT INTO users` does not set `global_role_id`. With
the schema where `global_role_id` is `NOT NULL`, Atlas-Core must either set it
(defaulting to the `cliente` global role) or the column must have a default.

### `organization`

| Column | Usage |
|---|---|
| `id` | Tenant identifier. |
| `name` | Organization name. |
| `status` | Boolean. `false` blocks access to the organization. |
| `created_at`, `updated_at` | Returned in organization responses. |

### `membership`

Connects users to organizations and to the user's role inside that
organization.

- Looked up by `(user_id, organization_id)`.
- `role_id` determines the user's organization role and must belong to the same organization (composite FK).
- `status` (boolean, default `true`): `false` suspends the membership. Atlas-Tenant rejects inactive memberships and hides them from the organization listing.
- `updated_at` is maintained by trigger.

### `role`

Organization-scoped roles.

- Verified to belong to the same organization as the membership.
- Its name (`admin`, `cliente`, etc. per organization) is returned in the
  tenant context.

### `permission` and `role_permission`

Organization-scoped permissions granted to roles.

- Permission lookup joins `permission`, `role_permission` and `role`, filtering
  both the role and the permission by the requested `organization_id`.

## Tables Not Used by Atlas-Tenant

`project` and `task` are business-domain tables managed by Atlas-Core and other
Atlas services. Atlas-Tenant never exposes CRUD for them.

## Data Formats Shared with Atlas-Core

| Value | Format |
|---|---|
| `email_hmac` | Lowercase hex of HMAC-SHA256 over email bytes. |
| `email_ciphertext` | Lowercase hex of `nonce (12 bytes) || ciphertext || GCM tag`. |
| `password_hash` | Argon2id PHC string (`$argon2id$v=19$m=...,t=...,p=...$salt$hash`) hashed from the NFC-normalized password (15–128 runes). |
| `status` | `Active`, `Pending`, `Inactive` (Atlas-Tenant also accepts lowercase `active`). |

## Constraints and Indexes

Applied in `db/migrations/20261229000000_tenant_schema_hardening.sql`:

- `role(organization_id, id)` and `project(organization_id, id)` unique keys.
- Composite FKs `membership(organization_id, role_id) -> role(organization_id, id)` and `task(organization_id, project_id) -> project(organization_id, id)`.
- Trigger on `role_permission` requiring role and permission to share an organization.
- `membership.status` / `membership.updated_at` with `membership_set_updated_at` trigger.
- `users.status` check (`Active`, `Pending`, `Inactive`), non-blank `project.status` / `task.status`, `project.status` default `active`.
- Removed incorrect unique constraints on `users.password_hash` and `users.email_ciphertext`; email uniqueness is enforced by `users.email_hmac`.
- Existing indexes cover memberships, roles, permissions, projects, tasks and `role_permission(permission_id)`; added `users(global_role_id)`.

## Row-Level Security

Applied in `db/migrations/20261229070000_rls_tenant_isolation.sql`:

- Role `atlas_app` (non-owner, `NOBYPASSRLS`, `NOLOGIN` until a password is set) owns the application connection. Table owner remains `postgres`.
- `anon` and `authenticated` (Supabase API roles) lost all table privileges; the app uses its own auth.
- `FORCE ROW LEVEL SECURITY` is enabled on all tables. `postgres` and `service_role` still bypass through `BYPASSRLS`.
- `users` and `global_roles` are global identity tables: `atlas_app` has full access (login happens before any tenant context exists).
- Tenant tables are filtered by GUC context. The application must set these transaction-locally (`is_local = true`) on the same connection that runs the queries:

```sql
SELECT set_config('app.current_user_id', '<user uuid>', true),
       set_config('app.current_organization_id', '<organization uuid>', true),
       set_config('app.is_superadmin', 'false', true);
```

- `organization` and `membership` also allow reading the current user's own rows so `/organizations` can list memberships before an organization context exists. Inactive memberships (`membership.status = false`) grant no access to tenant data.
- `role`, `permission`, `project`, `task` and `role_permission` require `app.current_organization_id` plus an active membership (or `app.is_superadmin = true`).
- `atlas_app` has no `LOGIN` by default: enable it with `ALTER ROLE atlas_app LOGIN PASSWORD '...'` and use it in `DATABASE_URL`.
- Atlas-Tenant sets the GUCs per request through `SessionManager.Run` (read-only transaction, `set_config(..., true)`), with repositories using the transaction from context. Atlas-Core still needs the same contract once it gets authentication.

## Schema Ownership

Because Atlas-Tenant no longer creates organizations, roles, permissions or
memberships, all bootstrap and transaction logic for those writes belongs to
Atlas-Core. Atlas-Tenant queries are read-only and scoped by
`organization_id`.
