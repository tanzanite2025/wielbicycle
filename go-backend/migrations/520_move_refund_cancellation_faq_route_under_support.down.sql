-- Restore the FAQ route metadata to the former policy route.
UPDATE faq_pages
SET route_path = '/policies/refund-cancellation',
    route_key = 'policies-refund-cancellation',
    route_status = 'current',
    manifest_version = '2026-10-24',
    updated_at = NOW()
WHERE page_id = 'policies-refund-cancellation'
  AND route_path = '/support/refund-cancellation'
  AND deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1
      FROM faq_pages AS former_route
      WHERE former_route.route_path = '/policies/refund-cancellation'
        AND former_route.locale = faq_pages.locale
        AND former_route.deleted_at IS NULL
        AND former_route.id <> faq_pages.id
  );
