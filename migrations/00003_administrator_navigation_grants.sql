-- Existing Skeleton administrators received navigation through policy:manage.
-- Fresh installs run this history before RBAC exists and use the development seed.
DO $$
DECLARE
  administrator_id uuid;
BEGIN
  IF to_regclass('public.gomnium_rbac_role_permissions') IS NULL THEN
    RETURN;
  END IF;

  SELECT role.id INTO administrator_id
    FROM public.gomnium_rbac_roles role
    JOIN public.gomnium_rbac_role_permissions grant_row ON grant_row.role_id = role.id
    JOIN public.gomnium_rbac_permissions permission ON permission.id = grant_row.permission_id
   WHERE role.key = 'administrator' AND permission.key = 'policy:manage';

  IF administrator_id IS NULL THEN
    RETURN;
  END IF;

  INSERT INTO public.gomnium_rbac_permissions (id, key, description)
  VALUES (gen_random_uuid(), 'navigation:edit-points', 'Edit links, groups, headings and dividers in navigation drawers.'),
         (gen_random_uuid(), 'navigation:manage-drawers', 'Create, configure, delete and restore drawers in the navigation editor.')
  ON CONFLICT (key) DO NOTHING;

  INSERT INTO public.gomnium_rbac_role_permissions (id, role_id, permission_id)
  SELECT gen_random_uuid(), administrator_id, id
    FROM public.gomnium_rbac_permissions
   WHERE key IN ('navigation:edit-points', 'navigation:manage-drawers')
  ON CONFLICT (role_id, permission_id) DO NOTHING;
END;
$$;
