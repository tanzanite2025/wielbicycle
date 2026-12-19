-- Permanently removes settings and FAQs owned only by the retired page.
DELETE FROM faqs
WHERE page_id = 'website-me-this-website';

DELETE FROM faq_pages
WHERE page_id = 'website-me-this-website'
   OR route_path = '/website/me-this-website';

DELETE FROM settings
WHERE "group" = 'website_profile';
