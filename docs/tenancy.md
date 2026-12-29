# Tenancy Model

Atlas uses two role layers plus a per-organization permission model.

## 1. Global roles

Stored in `public.global_roles` and referenced by `users.global_role_id`.
They define the platform-level identity of a user:

- `superadmin` (also accepts `admin` as an alias): platform-wide access.
- `cliente`: regular user.

The global role is embedded in the JWT.

## 2. Organization roles and permissions

Every organization owns its roles and permissions:

- `role.organization_id` scopes each role to one organization.
- `permission.organization_id` scopes each permission to one organization.
- `role_permission` maps permissions to a role.
- `membership` connects `user_id`, `organization_id` and `role_id`.

The same user can have different roles in different organizations. The effective
permissions inside an organization come from the membership's role.

## Authorization Flow

```text
HTTP request
  -> RequireAuth
       verify JWT, store user_id + global role in context
  -> RequireTenant (organization-scoped routes)
       parse {id} as organization UUID
       load organization; reject if missing or inactive
       if global role is superadmin/admin:
           allow without membership/role/permission checks
       else:
           find membership(user_id, organization_id)
           load role of that membership, scoped to the same organization
           load permissions granted to that role in that organization
           store tenant context in request context
  -> Handler
```

## Superadmin Policy

A user with global role `superadmin` (or alias `admin`):

- can list all organizations;
- can access any existing active organization without a membership;
- passes permission checks automatically;
- still cannot access an organization that does not exist or is suspended.

## Compatibility with Atlas-Core

Atlas-Core is the source of truth for administrative CRUD and stores:

- `email_hmac = hex(HMAC-SHA256(email))`
- `email_ciphertext = hex(nonce || AES-256-GCM ciphertext || tag)`
- Argon2id PHC hashes in `password_hash`
- User statuses such as `Active`, `Pending`, `Inactive`

Atlas-Tenant reads the same tables and matches these formats:

- Login computes the email HMAC as lowercase hex.
- Login accepts `Active` (case-insensitive), validates the password policy
  (UTF-8, NFC normalized, 15–128 runes) and verifies it against the Argon2id
  PHC hash.
- `/auth/me` decrypts the hex AES-256-GCM email ciphertext.

## Recommended Database Constraints

The application validates organization scoping, but the schema should enforce
it as well:

```sql
CREATE UNIQUE INDEX IF NOT EXISTS role_organization_name_unique
  ON public.role (organization_id, name);

CREATE UNIQUE INDEX IF NOT EXISTS permission_organization_name_unique
  ON public.permission (organization_id, name);

CREATE UNIQUE INDEX IF NOT EXISTS membership_user_organization_unique
  ON public.membership (user_id, organization_id);
```

For stronger integrity, membership's role should reference a role of the same
organization via a composite foreign key on `(organization_id, role_id)`.
