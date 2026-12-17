BEGIN;

UPDATE ops_network_rules AS rule
SET name = 'Hostinger production ingress',
    updated_at = NOW()
FROM ops_vps_bindings AS vps
WHERE rule.vps_binding_id = vps.id
  AND vps.name = 'wielbicycle-production-vps'
  AND rule.name = 'wielbicycle-production-ingress'
  AND rule.deleted_at IS NULL;

UPDATE ops_network_rules AS rule
SET name = 'shared-edge to theme-web',
    target = 'theme-web:8080',
    updated_at = NOW()
FROM ops_project_bindings AS project
WHERE rule.project_binding_id = project.id
  AND project.name = 'wielbicycle-commerce'
  AND project.compose_project_name = 'wielbicycle-commerce'
  AND project.environment = 'production'
  AND rule.name = 'wielbicycle-edge-to-web'
  AND rule.deleted_at IS NULL;

UPDATE ops_vps_bindings AS vps
SET name = 'Hostinger Production VPS',
    updated_at = NOW()
WHERE vps.name = 'wielbicycle-production-vps'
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

UPDATE ops_project_bindings
SET name = 'commerce-platform',
    gateway_network = 'shared-edge',
    networks = REPLACE(networks, 'wielbicycle-commerce-edge', 'shared-edge'),
    updated_at = NOW()
WHERE name = 'wielbicycle-commerce'
  AND compose_project_name = 'wielbicycle-commerce'
  AND environment = 'production'
  AND deleted_at IS NULL;

COMMIT;
