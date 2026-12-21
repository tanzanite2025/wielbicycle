-- Restore the previous seeded FAQ wording when it has not been edited since.
WITH previous_tension_faqs(locale, old_question, restored_question, new_answer, restored_answer) AS (
    VALUES
        (
            'en',
            'What tension standard do branded wheelsets follow, and can I request an adjustment?',
            'How is the spoke tension target chosen, and why can it differ between sides?',
            '<p>Every complete wheelset in our brand range is built and inspected to the same race-level dispatch standard shown above. If you need a special tension or component setup for a branded wheelset, contact us before ordering.</p><p>For a custom build from supplied parts, the <a href="/guides/wheelset-buyers/sample-assembly#wheelset-custom-tension-guidance">wheelset assembly and custom-build service guide</a> explains how rider weight, use, and rim material inform the tension reference.</p>',
            '<p>Use the tension range for the specific wheel configuration. The table above gives drive-side reference values by rider weight and use. Check the limits for the actual rim, hub and spoke system before choosing a target, and stay within the lowest applicable limit for that build.</p><p>A rear hub often places the drive-side flange closer to the wheel centerline to make room for the cassette. Its spokes then meet the rim at a shallower angle and normally need higher tension to keep the rim centered. Front disc wheels can have a different side-to-side relationship. Compare spokes within the same side and verify the wheel dish before judging whether a difference is expected.</p>'
        ),
        (
            'zh_cn',
            '品牌轮组采用什么张力标准？可以单独调整吗？',
            '辐条张力目标怎么定？为什么同一个轮组的左右张力会不同？',
            '<p>品牌系列成品轮组统一按上方所列竞赛级出货标准组装和质检。如需单独调整品牌轮组的张力或配置，请在下单前联系客服确认。</p><p>来料定制组轮可参考<a href="/zh_cn/guides/wheelset-buyers/sample-assembly#wheelset-custom-tension-guidance">轮组组装与定制服务中的张力参考</a>，其中会结合骑行者体重、使用场景和轮圈材料说明张力设定。</p>',
            '<p>张力目标应按具体轮组配置确定。上方表格按体重和使用场景给出了驱动侧参考值。确定目标前，还需核对实际轮圈、花鼓和辐条系统的限制，并以这套配置中适用的最低上限为准。</p><p>后花鼓为了给飞轮留出空间，驱动侧法兰通常更靠近轮组中心面，辐条与中心面的夹角更小，往往需要较高的张力才能维持轮圈居中。碟刹前轮两侧的张力关系可能不同。判断张力差是否正常时，先比较同一侧辐条，再核对轮圈是否正确居中。</p>'
        )
)
UPDATE faqs AS faq
SET question = previous.restored_question,
    answer = previous.restored_answer,
    updated_at = NOW()
FROM faq_pages AS page,
     previous_tension_faqs AS previous
WHERE page.route_path = '/technology/wheel-building-quality-checks'
  AND page.locale = previous.locale
  AND page.deleted_at IS NULL
  AND faq.page_id = page.page_id
  AND faq.locale = previous.locale
  AND faq.question = previous.old_question
  AND faq.answer = previous.new_answer
  AND faq.status = 'published'
  AND faq.deleted_at IS NULL;

WITH previous_dish_faqs(locale, question, new_phrase, old_phrase) AS (
    VALUES
        (
            'en',
            'What is the difference between lateral runout, radial runout and wheel dish?',
            'For branded wheelsets, the dispatch standard is up to 0.2 mm for lateral and radial runout and up to 0.2 mm for dish offset.',
            'The assembly guide lists up to 0.2 mm for lateral and radial runout and up to 0.5 mm for dish offset.'
        ),
        (
            'zh_cn',
            '侧向跳动、径向跳动和轮圈居中量分别检查什么？',
            '品牌轮组的出货标准为侧向和径向跳动各不超过 0.2 mm，车圈中心偏移不超过 0.2 mm。',
            '上方组装指南列出的公差为侧向和径向跳动各不超过 0.2 mm，居中偏移不超过 0.5 mm。'
        )
)
UPDATE faqs AS faq
SET answer = REPLACE(faq.answer, previous.new_phrase, previous.old_phrase),
    updated_at = NOW()
FROM faq_pages AS page,
     previous_dish_faqs AS previous
WHERE page.route_path = '/technology/wheel-building-quality-checks'
  AND page.locale = previous.locale
  AND page.deleted_at IS NULL
  AND faq.page_id = page.page_id
  AND faq.locale = previous.locale
  AND faq.question = previous.question
  AND POSITION(previous.new_phrase IN faq.answer) > 0
  AND faq.status = 'published'
  AND faq.deleted_at IS NULL;

UPDATE faq_pages
SET subtitle = CASE locale
        WHEN 'en' THEN 'Wheel building, spoke tension standards, and final quality checks'
        WHEN 'zh_cn' THEN '关于辐条编法、张力测量、轮组校正和出厂检查的常见问题'
    END,
    updated_at = NOW()
WHERE route_path = '/technology/wheel-building-quality-checks'
  AND deleted_at IS NULL
  AND (
      (locale = 'en' AND subtitle = 'Branded wheelset dispatch standards, wheel building process, and final quality checks')
      OR (locale = 'zh_cn' AND subtitle = '品牌轮组统一出货标准、编装流程和终检说明')
  );
