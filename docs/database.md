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
- `role_id` determines the user's organization role.
- Recommended unique constraint: `(user_id, organization_id)`.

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

## Recommended Constraints and Indexes

```sql
CREATE UNIQUE INDEX role_organization_name_unique
  ON public.role (organization_id, name);

CREATE UNIQUE INDEX permission_organization_name_unique
  ON public.permission (organization_id, name);

CREATE UNIQUE INDEX membership_user_organization_unique
  ON public.membership (user_id, organization_id);

CREATE INDEX membership_organization_idx ON public.membership (organization_id);
CREATE INDEX role_organization_idx ON public.role (organization_id);
CREATE INDEX permission_organization_idx ON public.permission (organization_id);
CREATE INDEX role_permission_permission_idx ON public.role_permission (permission_id);
```

Consider adding a composite foreign key so a membership can only reference a
role of the same organization.

## Schema Ownership

Because Atlas-Tenant no longer creates organizations, roles, permissions or
memberships, all bootstrap and transaction logic for those writes belongs to
Atlas-Core. Atlas-Tenant queries are read-only and scoped by
`organization_id`.
