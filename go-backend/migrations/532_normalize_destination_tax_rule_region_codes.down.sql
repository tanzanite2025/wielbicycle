LOCK TABLE tax_rates IN SHARE ROW EXCLUSIVE MODE;
UPDATE tax_rates r SET state = h.old_state
FROM destination_tax_rule_region_migration_history h
WHERE r.id = h.rule_id AND r.country = h.country AND r.state = h.new_state;
DROP TABLE destination_tax_rule_region_migration_history;
