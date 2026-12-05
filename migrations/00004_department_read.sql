-- Consolidate the resource and ordinary field grants only when no role
-- would gain access. Do not silently promote a data-only or route-only role.
DO $$
DECLARE
  partial_role text;
BEGIN
  IF to_regclass('public.gomnium_rbac_role_permissions') IS NULL THEN
    RETURN;
  END IF;

  WITH RECURSIVE grants AS (
    SELECT rp.role_id, p.key
      FROM public.gomnium_rbac_role_permissions rp
      JOIN public.gomnium_rbac_permissions p ON rp.permission_id = p.id
     WHERE p.key IN ('departments:read', 'departments.data:read')
  ), lineage(role_id, ancestor_id) AS (
    SELECT role_id, role_id FROM grants WHERE key = 'departments:read'
    UNION
    SELECT l.role_id, r.parent_id FROM lineage l
      JOIN public.gomnium_rbac_roles r ON l.ancestor_id = r.id
     WHERE r.parent_id IS NOT NULL
  )
  SELECT r.key INTO partial_role
    FROM grants g JOIN public.gomnium_rbac_roles r ON r.id = g.role_id
   WHERE g.key = 'departments:read'
     AND NOT EXISTS (
       SELECT 1 FROM lineage l JOIN grants f ON f.role_id = l.ancestor_id
        WHERE l.role_id = g.role_id AND f.key = 'departments.data:read'
     )
   ORDER BY r.key LIMIT 1;
  IF partial_role IS NOT NULL THEN
    RAISE EXCEPTION 'Review role % before consolidating department access. Remove departments:read or explicitly approve field access with departments.data:read in the previous version.', partial_role;
  END IF;

  -- Keep old assignments for audit and rollback. The new policy ignores them.
  UPDATE public.gomnium_rbac_permissions
     SET description = 'Retired in Skeleton. Department fields now use departments:read.'
   WHERE key = 'departments.data:read';
END;
$$;
