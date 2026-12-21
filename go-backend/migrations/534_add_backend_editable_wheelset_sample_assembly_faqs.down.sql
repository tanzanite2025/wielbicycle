DELETE FROM faqs
WHERE page_id = 'guides-wheelset-buyers-sample-assembly'
  AND updated_at = created_at
  AND deleted_at IS NULL;

DELETE FROM faq_pages
WHERE page_id = 'guides-wheelset-buyers-sample-assembly'
  AND deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1
      FROM faqs
      WHERE faqs.page_id = faq_pages.page_id
        AND faqs.deleted_at IS NULL
  );
