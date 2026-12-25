DELETE FROM settings
WHERE key = 'warranty_coverage_policy' AND NOT is_public;
