BEGIN;

-- Reconcile existing Wielbicycle records through their established Compose identity.
-- Keep their IDs so domain bindings and observed state retain their owners.
UPDATE ops_project_bindings
SET name = 'wielbicycle-commerce',
    updated_at = NOW()
WHERE name = 'commerce-platform'
  AND compose_project_name = 'wielbicycle-commerce'
  AND environment = 'production'
  AND deleted_at IS NULL;

UPDATE ops_project_bindings
SET gateway_network = 'wielbicycle-commerce-edge',
    networks = REPLACE(networks, 'shared-edge', 'wielbicycle-commerce-edge'),
    updated_at = NOW()
WHERE name = 'wielbicycle-commerce'
  AND compose_project_name = 'wielbicycle-commerce'
  AND environment = 'production'
  AND deleted_at IS NULL;

UPDATE ops_vps_bindings AS vps
SET name = 'wielbicycle-production-vps',
    updated_at = NOW()
WHERE vps.name = 'Hostinger Production VPS'
  AND vps.deleted_at IS NULL
  AND EXISTS (
      SELECT 1
      FROM ops_project_bindings AS project
      WHERE project.vps_binding_id = vps.id
        AND project.name = 'wielbicycle-commerce'
        AND project.compose_project_name = 'wielbicycle-commerce'
        AND project.environment = 'production'
        AND project.deleted_at IS NULL
  );

UPDATE ops_network_rules AS rule
SET name = 'wielbicycle-edge-to-web',
    target = 'wielbicycle-web:8080',
    updated_at = NOW()
FROM ops_project_bindings AS project
WHERE rule.project_binding_id = project.id
  AND project.name = 'wielbicycle-commerce'
  AND project.compose_project_name = 'wielbicycle-commerce'
  AND project.environment = 'production'
  AND project.deleted_at IS NULL
  AND rule.name = 'shared-edge to theme-web'
  AND rule.deleted_at IS NULL;

UPDATE ops_network_rules AS rule
SET name = 'wielbicycle-production-ingress',
    updated_at = NOW()
FROM ops_vps_bindings AS vps
WHERE rule.vps_binding_id = vps.id
  AND vps.name = 'wielbicycle-production-vps'
  AND vps.deleted_at IS NULL
  AND rule.name = 'Hostinger production ingress'
  AND rule.deleted_at IS NULL;

COMMIT;
