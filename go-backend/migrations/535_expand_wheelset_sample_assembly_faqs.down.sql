DELETE FROM faqs
WHERE page_id = 'guides-wheelset-buyers-sample-assembly'
  AND "order" IN (40, 50, 60, 70, 80)
  AND updated_at = created_at
  AND deleted_at IS NULL;
