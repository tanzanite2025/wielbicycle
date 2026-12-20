-- Run with the previous admin writer stopped. The old panel could store either
-- code system (including checkout codes while postal data was unavailable).
LOCK TABLE tax_rates IN SHARE ROW EXCLUSIVE MODE;

CREATE TEMP TABLE destination_tax_region_mapping (
    country text, postal_region text, checkout_region text, ambiguous boolean,
    PRIMARY KEY (country, postal_region)
) ON COMMIT DROP;
-- From web/admin/src/data/checkoutRegionCodesByGeoNamesPostalRegion.json.
INSERT INTO destination_tax_region_mapping VALUES
    ('FR', '11', 'IDF', false), ('FR', '24', 'CVL', false), ('FR', '27', 'BFC', false), ('FR', '28', 'NOR', false),
    ('FR', '32', 'HDF', false), ('FR', '44', 'GES', false), ('FR', '52', 'PDL', false), ('FR', '53', 'BRE', false),
    ('FR', '75', 'NAQ', false), ('FR', '76', 'OCC', false), ('FR', '84', 'ARA', false), ('FR', '93', 'PAC', false),
    ('FR', '94', 'COR', false), ('JP', '01', '23', true), ('JP', '02', '05', true), ('JP', '03', '02', true),
    ('JP', '04', '12', true), ('JP', '05', '38', true), ('JP', '06', '18', true), ('JP', '07', '40', true),
    ('JP', '08', '07', true), ('JP', '09', '21', true), ('JP', '11', '34', true), ('JP', '12', '01', true),
    ('JP', '13', '28', true), ('JP', '14', '08', true), ('JP', '15', '17', true), ('JP', '16', '03', true),
    ('JP', '17', '37', true), ('JP', '18', '46', true), ('JP', '19', '14', true), ('JP', '20', '39', true),
    ('JP', '21', '43', true), ('JP', '22', '26', true), ('JP', '23', '24', true), ('JP', '24', '04', true),
    ('JP', '25', '45', true), ('JP', '26', '20', true), ('JP', '27', '42', true), ('JP', '28', '29', true),
    ('JP', '29', '15', true), ('JP', '30', '44', true), ('JP', '31', '33', true), ('JP', '32', '27', true),
    ('JP', '33', '41', true), ('JP', '34', '11', true), ('JP', '35', '25', true), ('JP', '36', '32', true),
    ('JP', '37', '22', true), ('JP', '38', '09', true), ('JP', '39', '36', true), ('JP', '40', '13', true),
    ('JP', '41', '31', true), ('JP', '42', '16', true), ('JP', '43', '30', true), ('JP', '44', '06', true),
    ('JP', '45', '35', true), ('JP', '46', '19', true), ('KR', '01', '49', false), ('KR', '03', '45', false),
    ('KR', '05', '43', false), ('KR', '06', '42', false), ('KR', '10', '26', false), ('KR', '12', '28', false),
    ('KR', '13', '41', false), ('KR', '14', '47', false), ('KR', '15', '27', false), ('KR', '16', '46', false),
    ('KR', '17', '44', false), ('KR', '18', '29', false), ('KR', '19', '30', false), ('KR', '20', '48', false),
    ('KR', '21', '31', false), ('KR', '22', '50', false), ('MY', 'JHR', '01', false), ('MY', 'KDH', '02', false),
    ('MY', 'KTN', '03', false), ('MY', 'KUL', '14', false), ('MY', 'LBN', '15', false), ('MY', 'MLK', '04', false),
    ('MY', 'NSN', '05', false), ('MY', 'PHG', '06', false), ('MY', 'PJY', '16', false), ('MY', 'PLS', '09', false),
    ('MY', 'PNG', '07', false), ('MY', 'PRK', '08', false), ('MY', 'SBH', '12', false), ('MY', 'SGR', '10', false),
    ('MY', 'SRW', '13', false), ('MY', 'TRG', '11', false), ('NL', '01', 'DR', false), ('NL', '02', 'FR', false),
    ('NL', '03', 'GE', false), ('NL', '04', 'GR', false), ('NL', '05', 'LI', false), ('NL', '06', 'NB', false),
    ('NL', '07', 'NH', false), ('NL', '09', 'UT', false), ('NL', '10', 'ZE', false), ('NL', '11', 'ZH', false),
    ('NL', '15', 'OV', false), ('NL', '16', 'FL', false), ('RU', '01', 'AD', false), ('RU', '03', 'AL', false),
    ('RU', '04', 'ALT', false), ('RU', '05', 'AMU', false), ('RU', '06', 'ARK', false), ('RU', '07', 'AST', false),
    ('RU', '09', 'BEL', false), ('RU', '10', 'BRY', false), ('RU', '11', 'BU', false), ('RU', '12', 'CE', false),
    ('RU', '13', 'CHE', false), ('RU', '16', 'CU', false), ('RU', '17', 'DA', false), ('RU', '19', 'IN', false),
    ('RU', '20', 'IRK', false), ('RU', '21', 'IVA', false), ('RU', '22', 'KB', false), ('RU', '23', 'KLN', false),
    ('RU', '24', 'KL', false), ('RU', '25', 'KLU', false), ('RU', '27', 'KC', false), ('RU', '28', 'KR', false),
    ('RU', '29', 'KEM', false), ('RU', '30', 'KHA', false), ('RU', '31', 'KK', false), ('RU', '33', 'KIR', false),
    ('RU', '34', 'KO', false), ('RU', '37', 'KOS', false), ('RU', '38', 'KDA', false), ('RU', '40', 'KGN', false),
    ('RU', '41', 'KRS', false), ('RU', '42', 'LEN', false), ('RU', '43', 'LIP', false), ('RU', '44', 'MAG', false),
    ('RU', '45', 'ME', false), ('RU', '46', 'MO', false), ('RU', '47', 'MOS', false), ('RU', '48', 'MOW', false),
    ('RU', '49', 'MU', false), ('RU', '51', 'NIZ', false), ('RU', '52', 'NGR', false), ('RU', '53', 'NVS', false),
    ('RU', '54', 'OMS', false), ('RU', '55', 'ORE', false), ('RU', '56', 'ORL', false), ('RU', '57', 'PNZ', false),
    ('RU', '59', 'PRI', false), ('RU', '60', 'PSK', false), ('RU', '61', 'ROS', false), ('RU', '62', 'RYA', false),
    ('RU', '63', 'SA', false), ('RU', '64', 'SAK', false), ('RU', '65', 'SAM', false), ('RU', '66', 'SPE', false),
    ('RU', '67', 'SAR', false), ('RU', '68', 'NOA', false), ('RU', '69', 'SMO', false), ('RU', '70', 'STA', false),
    ('RU', '71', 'SVE', false), ('RU', '72', 'TAM', false), ('RU', '73', 'TA', false), ('RU', '75', 'TOM', false),
    ('RU', '76', 'TUL', false), ('RU', '77', 'TVE', false), ('RU', '78', 'TYU', false), ('RU', '79', 'TU', false),
    ('RU', '80', 'UD', false), ('RU', '81', 'ULY', false), ('RU', '83', 'VLA', false), ('RU', '84', 'VGG', false),
    ('RU', '85', 'VLG', false), ('RU', '86', 'VOR', false), ('RU', '88', 'YAR', false), ('RU', '90', 'PER', false),
    ('RU', '91', 'KYA', false), ('RU', '92', 'KAM', false), ('SE', '05', 'I', false), ('SE', '21', 'C', false),
    ('SE', '25', 'U', false), ('SE', '26', 'AB', false), ('SE', '27', 'M', false), ('SE', '28', 'O', false);

-- The transaction stops before changing any rules if their original scope is
-- ambiguous. Supply the verified checkout code per rule ID in the migration
-- session, e.g. SET wielbicycle.tax_region_overrides = '{"123":"13"}'.
CREATE TEMP TABLE destination_tax_region_decisions ON COMMIT DROP AS
SELECT r.id, r.country, r.state AS old_state, m.checkout_region, m.ambiguous,
       (NULLIF(current_setting('wielbicycle.tax_region_overrides', true), '')::jsonb ->> r.id::text) AS confirmed_state
FROM tax_rates r JOIN destination_tax_region_mapping m
ON m.country = r.country AND m.postal_region = r.state;

DO $$
DECLARE unresolved text;
BEGIN
    SELECT string_agg(format('%s (%s: %s or %s)', id, country, old_state, checkout_region), ', ' ORDER BY id)
    INTO unresolved FROM destination_tax_region_decisions
    WHERE ambiguous AND (confirmed_state IS NULL OR confirmed_state NOT IN (old_state, checkout_region));
    IF unresolved IS NOT NULL THEN
        RAISE EXCEPTION 'Confirm the checkout region for tax rule IDs: %', unresolved
            USING HINT = 'Set wielbicycle.tax_region_overrides to a JSON object mapping each listed rule ID to its verified checkout code, then retry.';
    END IF;
END $$;

CREATE TABLE destination_tax_rule_region_migration_history (
    rule_id bigint PRIMARY KEY, country text NOT NULL, old_state text NOT NULL, new_state text NOT NULL
);
INSERT INTO destination_tax_rule_region_migration_history
SELECT id, country, old_state, CASE WHEN ambiguous THEN confirmed_state ELSE checkout_region END
FROM destination_tax_region_decisions
WHERE NOT ambiguous OR confirmed_state <> old_state;

UPDATE tax_rates r SET state = h.new_state
FROM destination_tax_rule_region_migration_history h WHERE r.id = h.rule_id;
