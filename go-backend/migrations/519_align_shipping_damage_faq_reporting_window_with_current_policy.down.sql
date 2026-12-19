-- Restore the prior shipping FAQ reporting window.
WITH reporting_window_phrases (locale, current_phrase, old_phrase) AS (
    VALUES
        ('en', 'within 7 days of delivery', 'within 48 hours of delivery'),
        ('zh_cn', '签收后 7 天内', '在送达后 48 小时内'),
        ('fr', 'dans les 7 jours suivant la livraison', 'dans les 48 heures suivant la livraison'),
        ('de', 'innerhalb von 7 Tagen nach der Zustellung', 'innerhalb von 48 Stunden nach der Zustellung'),
        ('es', 'en los 7 días siguientes a la entrega', 'en las 48 horas siguientes a la entrega'),
        ('ja', '配達から7日以内', '配達から48時間以内'),
        ('ko', '배송 완료 후 7일 이내', '배송 완료 후 48시간 이내'),
        ('it', 'entro 7 giorni dalla consegna', 'entro 48 ore dalla consegna'),
        ('pt', 'no prazo de 7 dias após a entrega', 'no prazo de 48 horas após a entrega'),
        ('ru', 'В течение 7 дней после получения', 'В течение 48 часов после получения'),
        ('ar', 'خلال 7 أيام من التسليم', 'خلال 48 ساعة من التسليم'),
        ('nl', 'binnen 7 dagen na levering', 'binnen 48 uur na levering'),
        ('tr', 'Teslimattan sonraki 7 gün içinde', 'Teslimattan sonraki 48 saat içinde'),
        ('id', 'dalam waktu 7 hari setelah barang diterima', 'dalam waktu 48 jam setelah barang diterima'),
        ('th', 'ภายใน 7 วันหลังได้รับพัสดุ', 'ภายใน 48 ชั่วโมงหลังได้รับพัสดุ'),
        ('sv', 'inom 7 dagar efter leveransen', 'inom 48 timmar efter leveransen'),
        ('da', 'inden for 7 dage efter leveringen', 'inden for 48 timer efter leveringen'),
        ('fi', '7 päivän kuluessa toimituksesta', '48 tunnin kuluessa toimituksesta'),
        ('hi', 'डिलीवरी के 7 दिनों के भीतर', 'डिलीवरी के 48 घंटों के भीतर'),
        ('ms', 'dalam masa 7 hari selepas penghantaran', 'dalam masa 48 jam selepas penghantaran')
)
UPDATE faqs AS shipping_faq
SET answer = REPLACE(shipping_faq.answer, reporting_window_phrases.current_phrase, reporting_window_phrases.old_phrase),
    updated_at = NOW()
FROM reporting_window_phrases
WHERE shipping_faq.page_id = 'support-shipping'
  AND shipping_faq.locale = reporting_window_phrases.locale
  AND shipping_faq."order" = 410
  AND shipping_faq.status = 'published'
  AND shipping_faq.deleted_at IS NULL
  AND POSITION(reporting_window_phrases.current_phrase IN shipping_faq.answer) > 0;
