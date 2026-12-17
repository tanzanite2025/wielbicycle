DELETE FROM outbox_events
WHERE event_type LIKE 'referral.%';

DELETE FROM settings
WHERE key IN (
    'tz_loyalty_referral_referrer_points',
    'tz_loyalty_referral_referee_points'
);

DROP TRIGGER IF EXISTS trg_referral_transitions_append_only ON referral_transitions;
DROP FUNCTION IF EXISTS prevent_referral_transition_mutation();

DROP TABLE IF EXISTS
    referral_transitions,
    referral_reward_logs,
    referral_records,
    user_referral_identities,
    referral_program_configs,
    referrals
CASCADE;

DELETE FROM coupon_usage
WHERE coupon_id IN (
    SELECT id FROM coupons WHERE referral_recipient_user_id IS NOT NULL
);

DELETE FROM coupons
WHERE referral_recipient_user_id IS NOT NULL;

DROP INDEX IF EXISTS idx_coupons_referral_recipient_user;

ALTER TABLE coupons
    DROP COLUMN IF EXISTS referral_recipient_user_id;

ALTER TABLE loyalty_program_configs
    DROP COLUMN IF EXISTS referral_referrer_points,
    DROP COLUMN IF EXISTS referral_referee_points;

UPDATE faqs
SET answer = regexp_replace(answer, '<li><strong>Referrals</strong>[^<]*</li>[[:space:]]*', '', 'gi')
WHERE answer ~* '<li><strong>Referrals</strong>';
