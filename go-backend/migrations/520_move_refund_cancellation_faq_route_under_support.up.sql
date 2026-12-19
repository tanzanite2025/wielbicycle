-- Keep the current FAQ route metadata aligned with the canonical support path.
UPDATE faq_pages
SET route_path = '/support/refund-cancellation',
    route_key = 'support-refund-cancellation',
    route_status = 'current',
    manifest_version = '2026-12-19',
    last_seen_at = NOW(),
    updated_at = NOW()
WHERE page_id = 'policies-refund-cancellation'
  AND route_path = '/policies/refund-cancellation'
  AND deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1
      FROM faq_pages AS current_route
      WHERE current_route.route_path = '/support/refund-cancellation'
        AND current_route.locale = faq_pages.locale
        AND current_route.deleted_at IS NULL
        AND current_route.id <> faq_pages.id
  );
