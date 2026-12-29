-- RLS tenant isolation for Atlas: non-owner application role, GUC-based policies,
-- revoke Supabase API role grants and force RLS on all tables.
--
-- Session contract for application connections (role atlas_app):
--   set_config('app.current_user_id', '<uuid>', true)
--   set_config('app.current_organization_id', '<uuid>', true)
--   set_config('app.is_superadmin', 'true' | 'false', true)
-- inside the transaction, with is_local = true (third argument).

-- 1. Application role (table owner stays postgres; atlas_app has no BYPASSRLS)
CREATE ROLE atlas_app NOLOGIN NOINHERIT NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;

GRANT USAGE ON SCHEMA public TO atlas_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO atlas_app;

-- 2. Remove Supabase API role access (the app uses its own auth, not supabase-js)
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM anon, authenticated;
ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public
    REVOKE ALL ON TABLES FROM anon, authenticated;

-- 3. Tenant context helpers
CREATE OR REPLACE FUNCTION public.app_current_user_id()
RETURNS uuid
LANGUAGE sql
STABLE
SET search_path = ''
AS $$
    SELECT NULLIF(current_setting('app.current_user_id', true), '')::uuid
$$;

CREATE OR REPLACE FUNCTION public.app_current_organization_id()
RETURNS uuid
LANGUAGE sql
STABLE
SET search_path = ''
AS $$
    SELECT NULLIF(current_setting('app.current_organization_id', true), '')::uuid
$$;

CREATE OR REPLACE FUNCTION public.app_is_superadmin()
RETURNS boolean
LANGUAGE sql
STABLE
SET search_path = ''
AS $$
    SELECT COALESCE(NULLIF(current_setting('app.is_superadmin', true), '')::boolean, false)
$$;

-- SECURITY DEFINER avoids recursive RLS evaluation on membership.
CREATE OR REPLACE FUNCTION public.app_is_member(org_id uuid)
RETURNS boolean
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = ''
AS $$
    SELECT EXISTS (
        SELECT 1
        FROM public.membership m
        WHERE m.organization_id = org_id
          AND m.user_id = public.app_current_user_id()
          AND m.status
    )
$$;

REVOKE ALL ON FUNCTION public.app_current_user_id() FROM PUBLIC, anon, authenticated;
REVOKE ALL ON FUNCTION public.app_current_organization_id() FROM PUBLIC, anon, authenticated;
REVOKE ALL ON FUNCTION public.app_is_superadmin() FROM PUBLIC, anon, authenticated;
REVOKE ALL ON FUNCTION public.app_is_member(uuid) FROM PUBLIC, anon, authenticated;

GRANT EXECUTE ON FUNCTION public.app_current_user_id() TO atlas_app;
GRANT EXECUTE ON FUNCTION public.app_current_organization_id() TO atlas_app;
GRANT EXECUTE ON FUNCTION public.app_is_superadmin() TO atlas_app;
GRANT EXECUTE ON FUNCTION public.app_is_member(uuid) TO atlas_app;
GRANT EXECUTE ON FUNCTION public.set_updated_at() TO atlas_app;
GRANT EXECUTE ON FUNCTION public.enforce_role_permission_same_organization() TO atlas_app;

-- 4. Policies: global identity tables are not tenant-scoped
CREATE POLICY users_app_access ON public.users
    FOR ALL TO atlas_app USING (true) WITH CHECK (true);

CREATE POLICY global_roles_app_access ON public.global_roles
    FOR ALL TO atlas_app USING (true) WITH CHECK (true);

-- 5. Policies: organization
CREATE POLICY organization_select ON public.organization
    FOR SELECT TO atlas_app
    USING (public.app_is_superadmin() OR public.app_is_member(id));

CREATE POLICY organization_insert ON public.organization
    FOR INSERT TO atlas_app
    WITH CHECK (public.app_is_superadmin());

CREATE POLICY organization_update ON public.organization
    FOR UPDATE TO atlas_app
    USING (public.app_is_superadmin() OR (id = public.app_current_organization_id() AND public.app_is_member(id)))
    WITH CHECK (public.app_is_superadmin() OR (id = public.app_current_organization_id() AND public.app_is_member(id)));

CREATE POLICY organization_delete ON public.organization
    FOR DELETE TO atlas_app
    USING (public.app_is_superadmin());

-- 6. Policies: membership
CREATE POLICY membership_select ON public.membership
    FOR SELECT TO atlas_app
    USING (
        public.app_is_superadmin()
        OR user_id = public.app_current_user_id()
        OR (organization_id = public.app_current_organization_id() AND public.app_is_member(organization_id))
    );

CREATE POLICY membership_insert ON public.membership
    FOR INSERT TO atlas_app
    WITH CHECK (public.app_is_superadmin() OR (organization_id = public.app_current_organization_id() AND public.app_is_member(organization_id)));

CREATE POLICY membership_update ON public.membership
    FOR UPDATE TO atlas_app
    USING (public.app_is_superadmin() OR (organization_id = public.app_current_organization_id() AND public.app_is_member(organization_id)))
    WITH CHECK (public.app_is_superadmin() OR (organization_id = public.app_current_organization_id() AND public.app_is_member(organization_id)));

CREATE POLICY membership_delete ON public.membership
    FOR DELETE TO atlas_app
    USING (public.app_is_superadmin() OR (organization_id = public.app_current_organization_id() AND public.app_is_member(organization_id)));

-- 7. Policies: organization-scoped resources
CREATE POLICY role_tenant_isolation ON public.role
    FOR ALL TO atlas_app
    USING (public.app_is_superadmin() OR (organization_id = public.app_current_organization_id() AND public.app_is_member(organization_id)))
    WITH CHECK (public.app_is_superadmin() OR (organization_id = public.app_current_organization_id() AND public.app_is_member(organization_id)));

CREATE POLICY permission_tenant_isolation ON public.permission
    FOR ALL TO atlas_app
    USING (public.app_is_superadmin() OR (organization_id = public.app_current_organization_id() AND public.app_is_member(organization_id)))
    WITH CHECK (public.app_is_superadmin() OR (organization_id = public.app_current_organization_id() AND public.app_is_member(organization_id)));

CREATE POLICY project_tenant_isolation ON public.project
    FOR ALL TO atlas_app
    USING (public.app_is_superadmin() OR (organization_id = public.app_current_organization_id() AND public.app_is_member(organization_id)))
    WITH CHECK (public.app_is_superadmin() OR (organization_id = public.app_current_organization_id() AND public.app_is_member(organization_id)));

CREATE POLICY task_tenant_isolation ON public.task
    FOR ALL TO atlas_app
    USING (public.app_is_superadmin() OR (organization_id = public.app_current_organization_id() AND public.app_is_member(organization_id)))
    WITH CHECK (public.app_is_superadmin() OR (organization_id = public.app_current_organization_id() AND public.app_is_member(organization_id)));

CREATE POLICY role_permission_tenant_isolation ON public.role_permission
    FOR ALL TO atlas_app
    USING (
        public.app_is_superadmin()
        OR EXISTS (
            SELECT 1 FROM public.role r
            WHERE r.id = role_id
              AND r.organization_id = public.app_current_organization_id()
              AND public.app_is_member(r.organization_id)
        )
    )
    WITH CHECK (
        public.app_is_superadmin()
        OR EXISTS (
            SELECT 1 FROM public.role r
            WHERE r.id = role_id
              AND r.organization_id = public.app_current_organization_id()
              AND public.app_is_member(r.organization_id)
        )
    );

-- 8. Force RLS for table owners too (postgres/service_role still bypass via BYPASSRLS)
ALTER TABLE public.users FORCE ROW LEVEL SECURITY;
ALTER TABLE public.global_roles FORCE ROW LEVEL SECURITY;
ALTER TABLE public.organization FORCE ROW LEVEL SECURITY;
ALTER TABLE public.membership FORCE ROW LEVEL SECURITY;
ALTER TABLE public.role FORCE ROW LEVEL SECURITY;
ALTER TABLE public.permission FORCE ROW LEVEL SECURITY;
ALTER TABLE public.role_permission FORCE ROW LEVEL SECURITY;
ALTER TABLE public.project FORCE ROW LEVEL SECURITY;
ALTER TABLE public.task FORCE ROW LEVEL SECURITY;
