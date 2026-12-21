-- Keep the branded wheelset standard in quality-check FAQs and send custom
-- rider-weight references to the wheelset assembly service guide.
WITH revised_tension_faqs(locale, old_question, new_question, old_answer_marker, new_answer) AS (
    VALUES
        (
            'en',
            'How is the spoke tension target chosen, and why can it differ between sides?',
            'What tension standard do branded wheelsets follow, and can I request an adjustment?',
            'The table above gives drive-side reference values by rider weight and use.',
            '<p>Every complete wheelset in our brand range is built and inspected to the same race-level dispatch standard shown above. If you need a special tension or component setup for a branded wheelset, contact us before ordering.</p><p>For a custom build from supplied parts, the <a href="/guides/wheelset-buyers/sample-assembly#wheelset-custom-tension-guidance">wheelset assembly and custom-build service guide</a> explains how rider weight, use, and rim material inform the tension reference.</p>'
        ),
        (
            'zh_cn',
            '辐条张力目标怎么定？为什么同一个轮组的左右张力会不同？',
            '品牌轮组采用什么张力标准？可以单独调整吗？',
            '上方表格按体重和使用场景给出了驱动侧参考值。',
            '<p>品牌系列成品轮组统一按上方所列竞赛级出货标准组装和质检。如需单独调整品牌轮组的张力或配置，请在下单前联系客服确认。</p><p>来料定制组轮可参考<a href="/zh_cn/guides/wheelset-buyers/sample-assembly#wheelset-custom-tension-guidance">轮组组装与定制服务中的张力参考</a>，其中会结合骑行者体重、使用场景和轮圈材料说明张力设定。</p>'
        )
)
UPDATE faqs AS faq
SET question = revised.new_question,
    answer = revised.new_answer,
    updated_at = NOW()
FROM faq_pages AS page,
     revised_tension_faqs AS revised
WHERE page.route_path = '/technology/wheel-building-quality-checks'
  AND page.locale = revised.locale
  AND page.deleted_at IS NULL
  AND faq.page_id = page.page_id
  AND faq.locale = revised.locale
  AND faq.question = revised.old_question
  AND POSITION(revised.old_answer_marker IN faq.answer) > 0
  AND faq.status = 'published'
  AND faq.deleted_at IS NULL
  AND faq.updated_at = faq.created_at;

WITH revised_dish_faqs(locale, old_question, old_phrase, new_phrase) AS (
    VALUES
        (
            'en',
            'What is the difference between lateral runout, radial runout and wheel dish?',
            'The assembly guide lists up to 0.2 mm for lateral and radial runout and up to 0.5 mm for dish offset.',
            'For branded wheelsets, the dispatch standard is up to 0.2 mm for lateral and radial runout and up to 0.2 mm for dish offset.'
        ),
        (
            'zh_cn',
            '侧向跳动、径向跳动和轮圈居中量分别检查什么？',
            '上方组装指南列出的公差为侧向和径向跳动各不超过 0.2 mm，居中偏移不超过 0.5 mm。',
            '品牌轮组的出货标准为侧向和径向跳动各不超过 0.2 mm，车圈中心偏移不超过 0.2 mm。'
        )
)
UPDATE faqs AS faq
SET answer = REPLACE(faq.answer, revised.old_phrase, revised.new_phrase),
    updated_at = NOW()
FROM faq_pages AS page,
     revised_dish_faqs AS revised
WHERE page.route_path = '/technology/wheel-building-quality-checks'
  AND page.locale = revised.locale
  AND page.deleted_at IS NULL
  AND faq.page_id = page.page_id
  AND faq.locale = revised.locale
  AND faq.question = revised.old_question
  AND POSITION(revised.old_phrase IN faq.answer) > 0
  AND faq.status = 'published'
  AND faq.deleted_at IS NULL
  AND faq.updated_at = faq.created_at;

UPDATE faq_pages
SET subtitle = CASE locale
        WHEN 'en' THEN 'Branded wheelset dispatch standards, wheel building process, and final quality checks'
        WHEN 'zh_cn' THEN '品牌轮组统一出货标准、编装流程和终检说明'
    END,
    updated_at = NOW()
WHERE route_path = '/technology/wheel-building-quality-checks'
  AND deleted_at IS NULL
  AND (
      (locale = 'en' AND subtitle = 'Wheel building, spoke tension standards, and final quality checks')
      OR (locale = 'zh_cn' AND subtitle = '关于辐条编法、张力测量、轮组校正和出厂检查的常见问题')
  );
