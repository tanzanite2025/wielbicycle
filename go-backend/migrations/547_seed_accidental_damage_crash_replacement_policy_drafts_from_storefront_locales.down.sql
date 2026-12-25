DELETE FROM settings
WHERE key = 'accidental_damage_crash_replacement_policy' AND NOT is_public;
