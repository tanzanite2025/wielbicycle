-- Restore the previous backend-managed FAQ heading.
WITH localized_titles(locale, old_title, restored_title) AS (
    VALUES
        (
            'en',
            'Finished Wheelset Building & Inspection FAQs',
            'Wheel Building & Quality Checks FAQs'
        ),
        (
            'zh_cn',
            '成品轮组编制与检验常见问题',
            '轮组编制与质检常见问题'
        )
)
UPDATE faq_pages AS page
SET title = localized_titles.restored_title,
    updated_at = NOW()
FROM localized_titles
WHERE page.route_path = '/technology/wheel-building-quality-checks'
  AND page.locale = localized_titles.locale
  AND page.title = localized_titles.old_title
  AND page.deleted_at IS NULL;
