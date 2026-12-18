-- Update the historical seed content in place, retaining FAQ IDs and admin-edited answers.
WITH corrected_membership_faqs(
    old_question, old_answer, english_question, english_answer, chinese_question, chinese_answer
) AS (
    VALUES
    (
        'What membership tiers are available?',
        'We offer several membership tiers based on your purchase history: <ul> <li><strong>Bronze</strong> - New members (0-499 points)</li> <li><strong>Silver</strong> - 500-1,999 points</li> <li><strong>Gold</strong> - 2,000-4,999 points</li> <li><strong>Platinum</strong> - 5,000+ points</li> </ul> Higher tiers unlock better discounts and exclusive benefits.',
        'What membership tiers are available?',
        'Open Membership Levels and Point Rules to see the current tiers, points thresholds, and discounts.',
        '有哪些会员等级？',
        '打开「等级权益」即可查看当前会员等级、积分门槛和各档折扣。'
    ),
    (
        'How do I upgrade my membership tier?',
        'Your membership tier is automatically upgraded based on your accumulated points. Points are earned through purchases, reviews, and other activities. Once you reach the required points threshold, your tier will be upgraded immediately.',
        'How do I upgrade my membership tier?',
        'Your accumulated points determine your membership tier. See the current thresholds under Membership Levels and Point Rules, and sign in to see your own tier under My Info.',
        '如何提升会员等级？',
        '会员等级按累计积分确定。你可以在「等级权益」查看当前门槛，登录后在「我的信息」查看个人等级。'
    ),
    (
        'How do I earn points?',
        'You can earn points through various activities: <ul> <li><strong>Purchases</strong> - 1 point per $1 spent</li> <li><strong>Product reviews</strong> - 50 points per review</li> <li><strong>Daily login</strong> - 1 point per day (30-day validity)</li> <li><strong>Birthday bonus</strong> - Double points during your birthday month</li> </ul>',
        'How do I earn points?',
        'Eligible completed orders and daily check-ins can earn points. Open Membership Levels and Point Rules for the current order earning rate and check-in rewards.',
        '如何获得积分？',
        '完成符合条件的订单和每日签到可以获得积分。「等级权益」会显示当前订单返积分比例和签到奖励。'
    ),
    (
        'How do I redeem my points?',
        'Points can be redeemed at checkout for discounts on your order. The redemption rate is typically 100 points = $1 discount. You can choose how many points to redeem, up to a maximum of 20% of your order total.',
        'How do points affect my checkout discount?',
        'Accumulated points determine your membership tier. Sign in at checkout for the discount configured for your tier.',
        '积分如何影响结账折扣？',
        '累计积分决定会员等级。登录后结账时，系统会应用当前等级对应的折扣。'
    ),
    (
        'Can I transfer points to another account?',
        'Points are non-transferable and can only be used by the account holder. Each account must earn and redeem their own points.',
        'Can I transfer points to another account?',
        'Points are tracked separately for each member account. You can see your balance under My Info after signing in.',
        '可以把积分转到另一个账号吗？',
        '积分归属各自的会员账号。登录后可在「我的信息」查看自己的积分余额。'
    ),
    (
        'What benefits do members receive?',
        'Member benefits vary by tier and include: <ul> <li>Exclusive member-only discounts</li> <li>Early access to new products and sales</li> <li>Free shipping on orders over a certain amount</li> <li>Birthday rewards and special promotions</li> <li>Priority customer support (Gold and above)</li> </ul>',
        'What benefits do members receive?',
        'Each tier has its own configured discount. Open Membership Levels and Point Rules to compare the current discounts.',
        '会员可以享受哪些权益？',
        '各会员等级有各自的折扣。打开「等级权益」即可比较当前各档折扣。'
    ),
    (
        'How do I access member-only deals?',
        'Member-only deals are automatically displayed when you''re logged into your account. You''ll also receive email notifications about exclusive offers. Make sure your email preferences are set to receive promotional emails.',
        'How do I get my membership discount?',
        'Sign in before checkout. The store uses your accumulated points to find the applicable membership discount.',
        '如何使用会员折扣？',
        '请在结账前登录。系统会根据累计积分找到适用的会员折扣。'
    )
)
UPDATE faqs AS membership_faq
SET question = CASE WHEN membership_faq.locale IN ('zh', 'zh_cn', 'zh-CN') THEN corrected.chinese_question ELSE corrected.english_question END,
    answer = CASE WHEN membership_faq.locale IN ('zh', 'zh_cn', 'zh-CN') THEN corrected.chinese_answer ELSE corrected.english_answer END,
    updated_at = NOW()
FROM corrected_membership_faqs AS corrected
WHERE membership_faq.page_id = 'company-membership'
  AND membership_faq.deleted_at IS NULL
  AND membership_faq.question = corrected.old_question
  AND regexp_replace(
      trim(regexp_replace(
          membership_faq.answer,
          '<li><strong>Referrals</strong> - 200 points when a friend makes their first purchase</li>[[:space:]]*',
          ''
      )),
      '[[:space:]]+', ' ', 'g'
  ) = corrected.old_answer;

-- Retire the seeded expiration claims until there is a configured expiration policy.
UPDATE faqs
SET status = 'draft', updated_at = NOW()
WHERE page_id = 'company-membership'
  AND deleted_at IS NULL
  AND status = 'published'
  AND (
      (question = 'Do membership tiers expire?' AND answer = 'Membership tiers are evaluated annually. To maintain your current tier, you need to earn at least 50% of the tier''s point threshold within each 12-month period. If you don''t meet this requirement, you may be moved to a lower tier.')
      OR (question = 'Do points expire?' AND answer = 'Points earned from purchases are valid for 24 months from the date earned. Daily login points expire after 30 days. Bonus points from promotions may have different expiration periods - check the promotion details for specifics.')
  );
