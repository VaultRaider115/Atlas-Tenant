-- Tenant schema hardening: critical integrity fixes + important lifecycle/status constraints.

-- 1. Cross-organization integrity
ALTER TABLE public.role
    ADD CONSTRAINT role_organization_id_id_key UNIQUE (organization_id, id);

ALTER TABLE public.project
    ADD CONSTRAINT project_organization_id_id_key UNIQUE (organization_id, id);

ALTER TABLE public.membership
    ADD CONSTRAINT membership_organization_role_fkey
    FOREIGN KEY (organization_id, role_id)
    REFERENCES public.role (organization_id, id);

ALTER TABLE public.membership
    DROP CONSTRAINT membership_role_id_fkey;

ALTER TABLE public.task
    ADD CONSTRAINT task_organization_project_fkey
    FOREIGN KEY (organization_id, project_id)
    REFERENCES public.project (organization_id, id);

ALTER TABLE public.task
    DROP CONSTRAINT task_project_id_fkey;

CREATE OR REPLACE FUNCTION public.enforce_role_permission_same_organization()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = ''
AS $$
DECLARE
    role_organization_id uuid;
    permission_organization_id uuid;
BEGIN
    SELECT organization_id INTO role_organization_id
      FROM public.role WHERE id = NEW.role_id;

    SELECT organization_id INTO permission_organization_id
      FROM public.permission WHERE id = NEW.permission_id;

    IF role_organization_id IS NULL
        OR permission_organization_id IS NULL
        OR role_organization_id <> permission_organization_id
    THEN
        RAISE EXCEPTION 'role and permission must belong to the same organization'
            USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS role_permission_same_organization ON public.role_permission;

CREATE TRIGGER role_permission_same_organization
BEFORE INSERT OR UPDATE OF role_id, permission_id ON public.role_permission
FOR EACH ROW EXECUTE FUNCTION public.enforce_role_permission_same_organization();

-- 2. Remove incorrect unique constraints on users
ALTER TABLE public.users DROP CONSTRAINT users_password_hash_key;
ALTER TABLE public.users DROP CONSTRAINT users_email_ciphertext_key;

-- 3. Membership lifecycle
ALTER TABLE public.membership
    ADD COLUMN status boolean NOT NULL DEFAULT true;

ALTER TABLE public.membership
    ADD COLUMN updated_at timestamp with time zone;

DROP TRIGGER IF EXISTS membership_set_updated_at ON public.membership;

CREATE TRIGGER membership_set_updated_at
BEFORE UPDATE ON public.membership
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

-- 4. Status invariants
ALTER TABLE public.users
    ADD CONSTRAINT users_status_check
    CHECK (status IN ('Active', 'Pending', 'Inactive'));

ALTER TABLE public.project
    ALTER COLUMN status SET DEFAULT 'active';

ALTER TABLE public.project
    ADD CONSTRAINT project_status_not_blank CHECK (btrim(status) <> '');

ALTER TABLE public.task
    ADD CONSTRAINT task_status_not_blank CHECK (btrim(status) <> '');

-- 5. Indexes
CREATE INDEX users_global_role_id_idx ON public.users (global_role_id);
