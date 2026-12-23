-- Align the backend-managed FAQ heading with the finished wheelset page title.
WITH localized_titles(locale, old_title, new_title) AS (
    VALUES
        (
            'en',
            'Wheel Building & Quality Checks FAQs',
            'Finished Wheelset Building & Inspection FAQs'
        ),
        (
            'zh_cn',
            '轮组编制与质检常见问题',
            '成品轮组编制与检验常见问题'
        )
)
UPDATE faq_pages AS page
SET title = localized_titles.new_title,
    updated_at = NOW()
FROM localized_titles
WHERE page.route_path = '/technology/wheel-building-quality-checks'
  AND page.locale = localized_titles.locale
  AND page.title = localized_titles.old_title
  AND page.deleted_at IS NULL;
