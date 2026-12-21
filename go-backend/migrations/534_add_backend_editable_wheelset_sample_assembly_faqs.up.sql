-- Add an independently editable FAQ page for the virtual wheelset custom-build tab.
WITH localized_page_metadata(locale, title, subtitle) AS (
    VALUES
        ('en', 'Wheel Building & Custom Builds FAQs', 'Custom wheel building from supplied parts, service levels, branded wheelset standards, and final approval before shipping'),
        ('zh_cn', '轮组组装与订制常见问题', '来料订制组轮、服务等级、品牌轮组标准和发货前确认说明'),
        ('fr', 'FAQ sur le montage et les roues personnalisées', 'Montage à partir de vos composants, niveaux de service, norme des roues de la marque et validation avant expédition'),
        ('de', 'FAQ zum Laufradbau und zu individuellen Aufbauten', 'Aufbau aus eingesandten Komponenten, Servicestufen, Standard der Markenlaufräder und Freigabe vor dem Versand'),
        ('es', 'Preguntas frecuentes sobre montaje y ruedas personalizadas', 'Montaje con sus componentes, niveles de servicio, estándar de las ruedas de la marca y aprobación antes del envío'),
        ('ja', 'ホイール組み立てとカスタムビルド FAQ', '持ち込み部品での組み立て、サービスレベル、ブランドホイールの基準、発送前の確認'),
        ('ko', '휠 빌딩 및 커스텀 조립 FAQ', '부품을 보내 진행하는 조립, 서비스 등급, 브랜드 휠셋 기준과 발송 전 승인'),
        ('it', 'FAQ su assemblaggio e ruote personalizzate', 'Assemblaggio con i vostri componenti, livelli di servizio, standard delle ruote del marchio e approvazione prima della spedizione'),
        ('pt', 'Perguntas frequentes sobre montagem e rodas personalizadas', 'Montagem com os seus componentes, níveis de serviço, padrão das rodas da marca e aprovação antes do envio'),
        ('ru', 'FAQ по сборке и индивидуальным колёсам', 'Сборка из ваших компонентов, уровни сервиса, стандарт брендовых колёс и согласование перед отправкой'),
        ('ar', 'الأسئلة الشائعة حول تجميع العجلات والتخصيص', 'تجميع المكونات التي ترسلها، مستويات الخدمة، معيار عجلات العلامة التجارية والموافقة قبل الشحن'),
        ('nl', 'Veelgestelde vragen over wielbouw en maatwerk', 'Wielbouw met uw onderdelen, serviceniveaus, de norm voor merk wielsets en goedkeuring vóór verzending'),
        ('tr', 'Jant seti montajı ve özel kurulum SSS', 'Gönderdiğiniz parçalarla montaj, hizmet seviyeleri, markalı jant seti standardı ve sevkiyat öncesi onay'),
        ('id', 'FAQ perakitan wheelset dan rakitan khusus', 'Perakitan dari komponen kiriman Anda, tingkat layanan, standar wheelset merek, dan persetujuan sebelum dikirim'),
        ('th', 'คำถามที่พบบ่อยเกี่ยวกับการประกอบล้อและงานสั่งทำ', 'การประกอบจากชิ้นส่วนที่ส่งมา ระดับบริการ มาตรฐานล้อแบรนด์ และการอนุมัติก่อนจัดส่ง'),
        ('sv', 'Vanliga frågor om hjulbygge och specialbyggen', 'Hjulbygge med inskickade delar, servicenivåer, standard för märkeshjul och godkännande före leverans'),
        ('da', 'Ofte stillede spørgsmål om hjulbygning og specialbyg', 'Hjulbygning med indsendte dele, serviceniveauer, standard for mærkehjul og godkendelse før afsendelse'),
        ('fi', 'Usein kysytyt kysymykset kiekkojen rakentamisesta ja tilaustöistä', 'Kiekon rakentaminen lähetetyistä osista, palvelutasot, merkkikiekkojen standardi ja hyväksyntä ennen lähetystä'),
        ('hi', 'व्हील बिल्डिंग और कस्टम असेंबली के सामान्य प्रश्न', 'भेजे गए पुर्जों से असेंबली, सेवा स्तर, ब्रांडेड व्हीलसेट मानक और भेजने से पहले अनुमोदन'),
        ('ms', 'Soalan lazim binaan roda dan pemasangan khas', 'Binaan roda daripada komponen yang dihantar, tahap perkhidmatan, standard wheelset jenama dan kelulusan sebelum penghantaran')
)
INSERT INTO faq_pages (
    page_id, route_path, route_key, manifest_version, route_status, last_seen_at,
    domain, locale, title, subtitle, sort_order, status, created_at, updated_at
)
SELECT
    'guides-wheelset-buyers-sample-assembly',
    '/guides/wheelset-buyers/sample-assembly',
    'guides-wheelset-buyers-sample-assembly',
    '2026-12-21',
    'current',
    NOW(),
    'guides',
    metadata.locale,
    metadata.title,
    metadata.subtitle,
    115,
    'active',
    NOW(),
    NOW()
FROM localized_page_metadata AS metadata
WHERE NOT EXISTS (
    SELECT 1
    FROM faq_pages AS existing
    WHERE existing.page_id = 'guides-wheelset-buyers-sample-assembly'
      AND existing.locale = metadata.locale
)
ON CONFLICT DO NOTHING;

WITH localized_page_metadata(locale, title, subtitle) AS (
    VALUES
        ('en', 'Wheel Building & Custom Builds FAQs', 'Custom wheel building from supplied parts, service levels, branded wheelset standards, and final approval before shipping'),
        ('zh_cn', '轮组组装与订制常见问题', '来料订制组轮、服务等级、品牌轮组标准和发货前确认说明'),
        ('fr', 'FAQ sur le montage et les roues personnalisées', 'Montage à partir de vos composants, niveaux de service, norme des roues de la marque et validation avant expédition'),
        ('de', 'FAQ zum Laufradbau und zu individuellen Aufbauten', 'Aufbau aus eingesandten Komponenten, Servicestufen, Standard der Markenlaufräder und Freigabe vor dem Versand'),
        ('es', 'Preguntas frecuentes sobre montaje y ruedas personalizadas', 'Montaje con sus componentes, niveles de servicio, estándar de las ruedas de la marca y aprobación antes del envío'),
        ('ja', 'ホイール組み立てとカスタムビルド FAQ', '持ち込み部品での組み立て、サービスレベル、ブランドホイールの基準、発送前の確認'),
        ('ko', '휠 빌딩 및 커스텀 조립 FAQ', '부품을 보내 진행하는 조립, 서비스 등급, 브랜드 휠셋 기준과 발송 전 승인'),
        ('it', 'FAQ su assemblaggio e ruote personalizzate', 'Assemblaggio con i vostri componenti, livelli di servizio, standard delle ruote del marchio e approvazione prima della spedizione'),
        ('pt', 'Perguntas frequentes sobre montagem e rodas personalizadas', 'Montagem com os seus componentes, níveis de serviço, padrão das rodas da marca e aprovação antes do envio'),
        ('ru', 'FAQ по сборке и индивидуальным колёсам', 'Сборка из ваших компонентов, уровни сервиса, стандарт брендовых колёс и согласование перед отправкой'),
        ('ar', 'الأسئلة الشائعة حول تجميع العجلات والتخصيص', 'تجميع المكونات التي ترسلها، مستويات الخدمة، معيار عجلات العلامة التجارية والموافقة قبل الشحن'),
        ('nl', 'Veelgestelde vragen over wielbouw en maatwerk', 'Wielbouw met uw onderdelen, serviceniveaus, de norm voor merk wielsets en goedkeuring vóór verzending'),
        ('tr', 'Jant seti montajı ve özel kurulum SSS', 'Gönderdiğiniz parçalarla montaj, hizmet seviyeleri, markalı jant seti standardı ve sevkiyat öncesi onay'),
        ('id', 'FAQ perakitan wheelset dan rakitan khusus', 'Perakitan dari komponen kiriman Anda, tingkat layanan, standar wheelset merek, dan persetujuan sebelum dikirim'),
        ('th', 'คำถามที่พบบ่อยเกี่ยวกับการประกอบล้อและงานสั่งทำ', 'การประกอบจากชิ้นส่วนที่ส่งมา ระดับบริการ มาตรฐานล้อแบรนด์ และการอนุมัติก่อนจัดส่ง'),
        ('sv', 'Vanliga frågor om hjulbygge och specialbyggen', 'Hjulbygge med inskickade delar, servicenivåer, standard för märkeshjul och godkännande före leverans'),
        ('da', 'Ofte stillede spørgsmål om hjulbygning og specialbyg', 'Hjulbygning med indsendte dele, serviceniveauer, standard for mærkehjul og godkendelse før afsendelse'),
        ('fi', 'Usein kysytyt kysymykset kiekkojen rakentamisesta ja tilaustöistä', 'Kiekon rakentaminen lähetetyistä osista, palvelutasot, merkkikiekkojen standardi ja hyväksyntä ennen lähetystä'),
        ('hi', 'व्हील बिल्डिंग और कस्टम असेंबली के सामान्य प्रश्न', 'भेजे गए पुर्जों से असेंबली, सेवा स्तर, ब्रांडेड व्हीलसेट मानक और भेजने से पहले अनुमोदन'),
        ('ms', 'Soalan lazim binaan roda dan pemasangan khas', 'Binaan roda daripada komponen yang dihantar, tahap perkhidmatan, standard wheelset jenama dan kelulusan sebelum penghantaran')
)
UPDATE faq_pages AS page
SET title = metadata.title,
    subtitle = metadata.subtitle,
    updated_at = NOW()
FROM localized_page_metadata AS metadata
WHERE page.page_id = 'guides-wheelset-buyers-sample-assembly'
  AND page.locale = metadata.locale
  AND page.deleted_at IS NULL
  AND (page.title IN ('', 'Wheel Building & Custom Builds', 'Wheel Building & Custom Builds FAQs')
       OR COALESCE(page.subtitle, '') IN ('', 'Custom wheel building from supplied parts, component matching, service levels, and final approval before shipping'));

WITH seed_faqs(locale, sort_order, question, answer) AS (
    VALUES
        ('en', 10, 'What can I send for a custom wheel build?', '<p>You may send your own rims, hubs and spokes. The workshop confirms compatibility before assembly. If parts are needed, you can choose SAPIM, DT Swiss or PILLAR spokes, compatible DT Swiss, Chris King or Carbon Ti hubs, and our own-brand rims.</p>'),
        ('en', 20, 'What is included in the two custom-build service levels?', '<p>Both prices are for one front and rear wheelset, with shipping paid separately. Professional level is RMB 200 and includes same-side tension within 15 kgf, three stress-relief cycles, threadlocker, dish offset within 0.5 mm, and lateral and radial runout within 0.2 mm. Race level is RMB 300 and includes same-side tension within 10 kgf, repeated stress relief until stable, threadlocker, dish offset within 0.2 mm, and lateral and radial runout within 0.2 mm.</p>'),
        ('en', 30, 'What standard do branded wheelsets use, and what happens before shipping?', '<p>Every complete wheelset in our brand range is built and inspected to the race-level dispatch standard. Custom adjustments to a branded wheelset must be confirmed with customer service before ordering. For a custom build, we confirm spoke length and lacing, measure same-side tension, check runout and dish, verify stress relief, record photos or video, and ship after you review and approve the result.</p>'),

        ('zh_cn', 10, '来料订制组轮可以寄送哪些部件？', '<p>您可以寄送自己的车圈、花鼓、辐条等部件，由工作室确认兼容后组装。需要搭配部件时，可选 SAPIM、DT Swiss、PILLAR 全系列辐条、DT SWISS、Chris King、Carbon Ti 等花鼓及自有品牌车圈。</p>'),
        ('zh_cn', 20, '专业级和竞赛级组轮服务分别包含什么？', '<p>两种价格均按一对前后轮收费，运费自理。专业级为 200 元，包含同侧张力范围 15 KGF 以内、三次应力释放、螺纹胶、中心偏移 0.5 mm 内，轴向与径向跳动均为 0.2 mm 内。竞赛级为 300 元，包含同侧张力范围 10 KGF 以内，应力释放多次直至无任何变化、螺纹胶、中心偏移 0.2 mm 内，轴向与径向跳动均为 0.2 mm 内。</p>'),
        ('zh_cn', 30, '品牌系列成品轮组采用什么标准，发货前会做什么？', '<p>品牌系列成品轮组统一采用竞赛级出货标准组装和质检。如需对品牌轮组进行特殊调整，请在下单前联系客服确认。来料订制组轮会确认辐条长度和编法，测量同侧张力，检查轴向与径向跳动及中心偏移，确认应力释放到位，并拍摄照片或视频告知您，得到批准后再发货。</p>'),

        ('fr', 10, 'Quels composants puis-je envoyer pour un montage personnalisé ?', '<p>Vous pouvez envoyer vos propres jantes, moyeux et rayons. L’atelier vérifie la compatibilité avant le montage. Si vous avez besoin de composants, vous pouvez choisir des rayons SAPIM, DT Swiss ou PILLAR, des moyeux compatibles DT Swiss, Chris King ou Carbon Ti, ainsi que nos jantes de marque.</p>'),
        ('fr', 20, 'Que comprennent les deux niveaux de service de montage personnalisé ?', '<p>Les deux tarifs concernent une paire de roues avant et arrière, hors frais de transport. Le niveau Professionnel coûte 200 RMB et comprend une différence de tension du même côté de 15 kgf maximum, trois cycles de détensionnement, du frein-filet, un décalage du centrage de 0,5 mm maximum, ainsi qu’un faux-rond latéral et radial de 0,2 mm maximum. Le niveau Course coûte 300 RMB et comprend 10 kgf maximum du même côté, un détensionnement répété jusqu’à stabilisation, du frein-filet, un décalage de 0,2 mm maximum et des faux-ronds latéral et radial de 0,2 mm maximum.</p>'),
        ('fr', 30, 'Quelle norme suivent les roues de la marque et que vérifions-nous avant l’expédition ?', '<p>Toutes les roues complètes de notre gamme sont montées et contrôlées selon la norme d’expédition Course. Toute modification spéciale d’une roue de la marque doit être confirmée avec le service client avant la commande. Pour un montage personnalisé, nous confirmons la longueur et le croisement des rayons, mesurons la tension du même côté, contrôlons les faux-ronds et le centrage, vérifions le détensionnement, enregistrons des photos ou une vidéo, puis expédions après votre validation.</p>'),

        ('de', 10, 'Welche Teile kann ich für einen individuellen Laufradaufbau einsenden?', '<p>Sie können eigene Felgen, Naben und Speichen einsenden. Die Werkstatt prüft vor dem Aufbau die Kompatibilität. Wenn Teile benötigt werden, können Sie Speichen von SAPIM, DT Swiss oder PILLAR, kompatible Naben von DT Swiss, Chris King oder Carbon Ti sowie Felgen unserer eigenen Marke wählen.</p>'),
        ('de', 20, 'Was enthalten die beiden Servicestufen für den individuellen Aufbau?', '<p>Beide Preise gelten für ein vorderes und hinteres Laufrad und verstehen sich zuzüglich Versand. Die Professional-Stufe kostet 200 RMB und umfasst eine Abweichung der Speichenspannung auf derselben Seite von höchstens 15 kgf, drei Entlastungszyklen, Schraubensicherung, einen Zentrierversatz von höchstens 0,5 mm sowie seitlichen und radialen Höhenschlag von höchstens 0,2 mm. Die Race-Stufe kostet 300 RMB und umfasst höchstens 10 kgf auf derselben Seite, wiederholte Entlastung bis zur Stabilität, Schraubensicherung, einen Zentrierversatz von höchstens 0,2 mm sowie seitlichen und radialen Höhenschlag von höchstens 0,2 mm.</p>'),
        ('de', 30, 'Nach welchem Standard werden Markenlaufräder gebaut und was wird vor dem Versand geprüft?', '<p>Alle kompletten Laufräder unserer Marke werden nach dem Race-Versandstandard aufgebaut und geprüft. Sonderanpassungen an einem Markenlaufrad müssen vor der Bestellung mit dem Kundenservice bestätigt werden. Bei einem individuellen Aufbau bestätigen wir Speichenlänge und Einspeichmuster, messen die Spannung auf derselben Seite, prüfen Rundlauf und Zentrierung, kontrollieren die Entlastung, nehmen Fotos oder ein Video auf und versenden erst nach Ihrer Freigabe.</p>'),

        ('es', 10, '¿Qué componentes puedo enviar para un montaje personalizado?', '<p>Puede enviar sus propias llantas, bujes y radios. El taller confirma la compatibilidad antes del montaje. Si necesita componentes, puede elegir radios SAPIM, DT Swiss o PILLAR, bujes compatibles DT Swiss, Chris King o Carbon Ti y llantas de nuestra propia marca.</p>'),
        ('es', 20, '¿Qué incluyen los dos niveles de servicio de montaje personalizado?', '<p>Ambos precios corresponden a un juego de rueda delantera y trasera, con el transporte aparte. El nivel Profesional cuesta 200 RMB e incluye una diferencia de tensión en el mismo lado de 15 kgf como máximo, tres ciclos de liberación de tensiones, fijador de roscas, un desplazamiento de centrado de 0,5 mm como máximo y un salto lateral y radial de 0,2 mm como máximo. El nivel Competición cuesta 300 RMB e incluye 10 kgf como máximo en el mismo lado, liberación de tensiones repetida hasta estabilizarse, fijador de roscas, un desplazamiento de 0,2 mm como máximo y saltos lateral y radial de 0,2 mm como máximo.</p>'),
        ('es', 30, '¿Qué estándar siguen las ruedas de la marca y qué se revisa antes del envío?', '<p>Todos los juegos de ruedas completos de nuestra marca se montan y revisan según el estándar de envío de nivel Competición. Cualquier ajuste especial de una rueda de la marca debe confirmarse con atención al cliente antes de pedirla. En un montaje personalizado confirmamos la longitud y el patrón de los radios, medimos la tensión del mismo lado, comprobamos los saltos y el centrado, verificamos la liberación de tensiones, grabamos fotos o vídeo y enviamos después de su aprobación.</p>'),

        ('ja', 10, 'カスタムホイール組み立てでは、どの部品を送れますか。', '<p>お手持ちのリム、ハブ、スポークなどをお送りいただけます。組み立て前に工房で互換性を確認します。部品を組み合わせる場合は、SAPIM、DT Swiss、PILLAR のスポーク、互換性のある DT Swiss、Chris King、Carbon Ti のハブ、自社ブランドのリムを選べます。</p>'),
        ('ja', 20, 'カスタム組み立ての2つのサービスレベルには何が含まれますか。', '<p>どちらも前後1組の料金で、送料は別途です。プロフェッショナルは200元で、同じ側の張力差15 kgf以内、3回の応力除去、ねじロック剤、センターずれ0.5 mm以内、横振れと縦振れ0.2 mm以内を含みます。レースは300元で、同じ側の張力差10 kgf以内、変化がなくなるまでの応力除去、ねじロック剤、センターずれ0.2 mm以内、横振れと縦振れ0.2 mm以内を含みます。</p>'),
        ('ja', 30, 'ブランドホイールはどの基準で作られ、発送前に何を確認しますか。', '<p>ブランドシリーズの完成ホイールはすべてレースレベルの出荷基準で組み立てと検査を行います。ブランドホイールの特別調整は注文前にカスタマーサービスへご相談ください。カスタム組み立てではスポーク長と組み方を確認し、同じ側の張力、振れ、センターずれ、応力除去の状態を確認します。写真または動画でお知らせし、承認をいただいてから発送します。</p>'),

        ('ko', 10, '커스텀 휠 조립을 위해 어떤 부품을 보낼 수 있나요?', '<p>사용자의 림, 허브, 스포크 등을 보내실 수 있습니다. 작업실에서 호환성을 확인한 뒤 조립합니다. 부품이 필요하면 SAPIM, DT Swiss, PILLAR 스포크, 호환되는 DT Swiss, Chris King, Carbon Ti 허브, 자체 브랜드 림을 선택할 수 있습니다.</p>'),
        ('ko', 20, '커스텀 조립의 두 서비스 등급에는 무엇이 포함되나요?', '<p>두 가격 모두 앞뒤 한 쌍 기준이며 배송비는 별도입니다. 프로페셔널 등급은 200위안으로 같은 쪽 장력 편차 15 kgf 이내, 3회 응력 해소, 나사 고정제, 센터 오프셋 0.5 mm 이내, 좌우 및 상하 흔들림 0.2 mm 이내를 포함합니다. 레이스 등급은 300위안으로 같은 쪽 장력 편차 10 kgf 이내, 변화가 없어질 때까지 반복하는 응력 해소, 나사 고정제, 센터 오프셋 0.2 mm 이내, 좌우 및 상하 흔들림 0.2 mm 이내를 포함합니다.</p>'),
        ('ko', 30, '브랜드 휠셋은 어떤 기준으로 제작되며 발송 전에 무엇을 확인하나요?', '<p>브랜드 완성 휠셋은 모두 레이스 등급 출고 기준으로 조립하고 검사합니다. 브랜드 휠셋의 특별 조정은 주문 전에 고객 서비스와 확인해야 합니다. 커스텀 조립에서는 스포크 길이와 레이싱을 확인하고 같은 쪽 장력, 흔들림, 센터 오프셋, 응력 해소 상태를 점검합니다. 사진이나 영상으로 안내한 뒤 승인을 받아 발송합니다.</p>'),

        ('it', 10, 'Quali componenti posso inviare per un assemblaggio personalizzato?', '<p>Potete inviare i vostri cerchi, mozzi e raggi. L officina verifica la compatibilità prima dell assemblaggio. Se servono componenti, potete scegliere raggi SAPIM, DT Swiss o PILLAR, mozzi compatibili DT Swiss, Chris King o Carbon Ti e cerchi del nostro marchio.</p>'),
        ('it', 20, 'Cosa comprendono i due livelli del servizio di assemblaggio personalizzato?', '<p>Entrambi i prezzi si riferiscono a una coppia di ruote anteriore e posteriore, con spedizione esclusa. Il livello Professionale costa 200 RMB e comprende una differenza di tensione sullo stesso lato entro 15 kgf, tre cicli di scarico delle tensioni, frenafiletti, scostamento dal centro entro 0,5 mm e oscillazione laterale e radiale entro 0,2 mm. Il livello Race costa 300 RMB e comprende una differenza sullo stesso lato entro 10 kgf, scarico delle tensioni ripetuto fino alla stabilità, frenafiletti, scostamento entro 0,2 mm e oscillazione laterale e radiale entro 0,2 mm.</p>'),
        ('it', 30, 'Quale standard seguono le ruote del marchio e cosa controlliamo prima della spedizione?', '<p>Tutte le ruote complete della nostra gamma sono assemblate e controllate secondo lo standard di spedizione Race. Eventuali regolazioni speciali su una ruota del marchio devono essere concordate con il servizio clienti prima dell ordine. Per un assemblaggio personalizzato confermiamo lunghezza e schema dei raggi, misuriamo la tensione dello stesso lato, controlliamo oscillazione e centraggio, verifichiamo lo scarico delle tensioni, registriamo foto o video e spediamo dopo la vostra approvazione.</p>'),

        ('pt', 10, 'Que componentes posso enviar para uma montagem personalizada?', '<p>Pode enviar os seus próprios aros, cubos e raios. A oficina confirma a compatibilidade antes da montagem. Se precisar de componentes, pode escolher raios SAPIM, DT Swiss ou PILLAR, cubos compatíveis DT Swiss, Chris King ou Carbon Ti e aros da nossa própria marca.</p>'),
        ('pt', 20, 'O que está incluído nos dois níveis do serviço de montagem personalizada?', '<p>Os dois preços referem-se a um par de rodas dianteira e traseira, com o transporte cobrado à parte. O nível Profissional custa 200 RMB e inclui diferença de tensão no mesmo lado até 15 kgf, três ciclos de alívio de tensão, trava-roscas, desvio do centro até 0,5 mm e empeno lateral e radial até 0,2 mm. O nível Competição custa 300 RMB e inclui diferença no mesmo lado até 10 kgf, alívio de tensão repetido até estabilizar, trava-roscas, desvio do centro até 0,2 mm e empenos lateral e radial até 0,2 mm.</p>'),
        ('pt', 30, 'Que padrão seguem as rodas da marca e o que é verificado antes do envio?', '<p>Todas as rodas completas da nossa marca são montadas e inspecionadas segundo o padrão de expedição Competição. Qualquer ajuste especial numa roda da marca deve ser confirmado com o atendimento antes da encomenda. Numa montagem personalizada confirmamos o comprimento e o padrão dos raios, medimos a tensão do mesmo lado, verificamos empeno e centragem, confirmamos o alívio de tensão, registamos fotografias ou vídeo e enviamos depois da sua aprovação.</p>'),

        ('ru', 10, 'Какие компоненты можно отправить для индивидуальной сборки колёс?', '<p>Вы можете отправить собственные обода, втулки и спицы. Перед сборкой мастерская проверит совместимость. При необходимости можно выбрать спицы SAPIM, DT Swiss или PILLAR, совместимые втулки DT Swiss, Chris King или Carbon Ti и обода нашего бренда.</p>'),
        ('ru', 20, 'Что входит в два уровня индивидуальной сборки?', '<p>Обе цены указаны за пару переднего и заднего колеса, доставка оплачивается отдельно. Профессиональный уровень стоит 200 юаней и включает разброс натяжения на одной стороне не более 15 kgf, три цикла снятия напряжений, фиксатор резьбы, смещение по центровке не более 0,5 мм, а также боковое и радиальное биение не более 0,2 мм. Гоночный уровень стоит 300 юаней и включает разброс не более 10 kgf, повторное снятие напряжений до полной стабилизации, фиксатор резьбы, смещение не более 0,2 мм и боковое и радиальное биение не более 0,2 мм.</p>'),
        ('ru', 30, 'По какому стандарту собираются брендовые колёса и что проверяется перед отправкой?', '<p>Все готовые колёса нашей линейки собираются и проверяются по гоночному стандарту перед отправкой. Особые настройки брендового колеса нужно согласовать с поддержкой до оформления заказа. При индивидуальной сборке мы подтверждаем длину и схему спицовки, измеряем натяжение на одной стороне, проверяем биение и центровку, контролируем снятие напряжений, делаем фото или видео и отправляем колёса после вашего подтверждения.</p>'),

        ('ar', 10, 'ما المكونات التي يمكنني إرسالها لتجميع عجلة مخصصة؟', '<p>يمكنك إرسال الجنوط والمحاور والأسلاك الخاصة بك. تتحقق الورشة من التوافق قبل التجميع. وإذا احتجت إلى مكونات، يمكنك اختيار أسلاك SAPIM أو DT Swiss أو PILLAR، ومحاور متوافقة من DT Swiss أو Chris King أو Carbon Ti، وجنوط علامتنا الخاصة.</p>'),
        ('ar', 20, 'ماذا يشمل مستويا خدمة التجميع المخصص؟', '<p>السعران مخصصان لزوج من العجلة الأمامية والخلفية، مع دفع الشحن بشكل منفصل. المستوى الاحترافي 200 يوان ويشمل فرق شد في الجانب نفسه ضمن 15 kgf، وثلاث دورات لتخفيف الإجهاد، ومثبت لولبي، وانحراف تمركز ضمن 0.5 mm، وانحراف جانبي وشعاعي ضمن 0.2 mm. مستوى السباق 300 يوان ويشمل فرق شد ضمن 10 kgf، وتخفيف إجهاد متكرر حتى استقرار القياسات، ومثبت لولبي، وانحراف تمركز ضمن 0.2 mm، وانحراف جانبي وشعاعي ضمن 0.2 mm.</p>'),
        ('ar', 30, 'ما معيار عجلات العلامة التجارية وما الذي يتم فحصه قبل الشحن؟', '<p>تُجمع جميع العجلات الكاملة ضمن مجموعتنا وتُفحص وفق معيار السباق للشحن. يجب تأكيد أي تعديل خاص على عجلة العلامة التجارية مع خدمة العملاء قبل الطلب. في التجميع المخصص نؤكد طول الأسلاك وطريقة النسج، ونقيس الشد في الجانب نفسه، ونفحص الانحراف والتمركز، ونتحقق من اكتمال تخفيف الإجهاد، ونسجل صوراً أو فيديو، ثم نشحن بعد موافقتك.</p>'),

        ('nl', 10, 'Welke onderdelen kan ik opsturen voor een maatwerk wielbouw?', '<p>U kunt uw eigen velgen, naven en spaken opsturen. De werkplaats controleert de compatibiliteit voordat de bouw begint. Als u onderdelen nodig hebt, kunt u kiezen uit SAPIM-, DT Swiss- of PILLAR-spaken, compatibele naven van DT Swiss, Chris King of Carbon Ti en velgen van ons eigen merk.</p>'),
        ('nl', 20, 'Wat valt onder de twee serviceniveaus voor maatwerk?', '<p>Beide prijzen gelden voor een voor- en achterwiel als paar, exclusief verzending. Professional kost 200 RMB en omvat een spanningsverschil aan dezelfde zijde van maximaal 15 kgf, drie spanningsontlastingscycli, schroefdraadborging, een dish-afwijking van maximaal 0,5 mm en laterale en radiale slag van maximaal 0,2 mm. Race kost 300 RMB en omvat maximaal 10 kgf aan dezelfde zijde, herhaalde spanningsontlasting tot de meting stabiel blijft, schroefdraadborging, een dish-afwijking van maximaal 0,2 mm en laterale en radiale slag van maximaal 0,2 mm.</p>'),
        ('nl', 30, 'Welke norm gebruiken merk wielsets en wat controleren we vóór verzending?', '<p>Alle complete wielsets uit ons merkassortiment worden volgens de Race-verzendnorm gebouwd en gecontroleerd. Een speciale aanpassing aan een merk wielset moet vóór bestelling met de klantenservice worden afgesproken. Bij maatwerk bevestigen we spaaklengte en spaakpatroon, meten we de spanning aan dezelfde zijde, controleren we slag en centrering, verifiëren we de spanningsontlasting, maken we foto’s of video en verzenden we na uw goedkeuring.</p>'),

        ('tr', 10, 'Özel bir jant seti kurulumu için hangi parçaları gönderebilirim?', '<p>Kendi jant çemberlerinizi, göbeklerinizi ve tellerinizi gönderebilirsiniz. Atölye kurulumdan önce uyumluluğu kontrol eder. Parça gerektiğinde SAPIM, DT Swiss veya PILLAR telleri, uyumlu DT Swiss, Chris King veya Carbon Ti göbekleri ve kendi markamızın jant çemberlerini seçebilirsiniz.</p>'),
        ('tr', 20, 'Özel kurulum hizmetinin iki seviyesinde neler bulunur?', '<p>İki fiyat da bir ön ve arka tekerlek seti içindir, kargo ayrıca ödenir. Profesyonel seviye 200 RMB olup aynı tarafta 15 kgf içinde gerilim farkı, üç stres giderme döngüsü, vida sabitleyici, 0,5 mm içinde merkez kaçıklığı ve 0,2 mm içinde yanal ve radyal salınım içerir. Yarış seviyesi 300 RMB olup aynı tarafta 10 kgf içinde fark, ölçüm sabitlenene kadar tekrarlanan stres giderme, vida sabitleyici, 0,2 mm içinde merkez kaçıklığı ve 0,2 mm içinde yanal ve radyal salınım içerir.</p>'),
        ('tr', 30, 'Markalı jant setleri hangi standardı kullanır ve gönderimden önce ne kontrol edilir?', '<p>Marka serimizdeki tüm komple jant setleri yarış seviyesi gönderim standardına göre monte edilir ve kontrol edilir. Markalı bir jant seti için özel ayar gerekiyorsa siparişten önce müşteri hizmetleriyle onaylanmalıdır. Özel kurulumda tel uzunluğunu ve örme düzenini doğrular, aynı taraftaki gerilimi ölçer, salınımı ve merkezlemeyi kontrol eder, stres gidermeyi doğrular, fotoğraf veya video kaydeder ve onayınızdan sonra göndeririz.</p>'),

        ('id', 10, 'Komponen apa yang dapat saya kirim untuk perakitan wheelset khusus?', '<p>Anda dapat mengirim rim, hub, dan jari-jari milik sendiri. Bengkel akan memeriksa kompatibilitas sebelum perakitan. Jika membutuhkan komponen, Anda dapat memilih jari-jari SAPIM, DT Swiss, atau PILLAR, hub DT Swiss, Chris King, atau Carbon Ti yang kompatibel, serta rim merek kami.</p>'),
        ('id', 20, 'Apa saja yang termasuk dalam dua tingkat layanan rakitan khusus?', '<p>Kedua harga berlaku untuk sepasang roda depan dan belakang, sedangkan ongkos kirim dibayar terpisah. Tingkat Profesional seharga RMB 200 mencakup perbedaan tegangan pada sisi yang sama maksimal 15 kgf, tiga siklus pelepasan tegangan, pengunci ulir, offset dish maksimal 0,5 mm, serta runout lateral dan radial maksimal 0,2 mm. Tingkat Race seharga RMB 300 mencakup perbedaan maksimal 10 kgf pada sisi yang sama, pelepasan tegangan berulang sampai stabil, pengunci ulir, offset dish maksimal 0,2 mm, serta runout lateral dan radial maksimal 0,2 mm.</p>'),
        ('id', 30, 'Standar apa yang digunakan wheelset merek dan apa yang diperiksa sebelum dikirim?', '<p>Semua wheelset lengkap dari lini merek kami dirakit dan diperiksa dengan standar pengiriman tingkat Race. Penyesuaian khusus untuk wheelset merek harus dikonfirmasi kepada layanan pelanggan sebelum memesan. Untuk rakitan khusus, kami mengonfirmasi panjang dan pola jari-jari, mengukur tegangan pada sisi yang sama, memeriksa runout dan dish, memastikan pelepasan tegangan selesai, mengambil foto atau video, lalu mengirim setelah Anda menyetujui hasilnya.</p>'),

        ('th', 10, 'ฉันสามารถส่งชิ้นส่วนใดมาให้ประกอบล้อแบบสั่งทำได้บ้าง', '<p>คุณสามารถส่งขอบล้อ ดุม และซี่ล้อของคุณมาได้ ทางเวิร์กช็อปจะตรวจสอบความเข้ากันได้ก่อนประกอบ หากต้องการชิ้นส่วนเพิ่มเติม คุณสามารถเลือกซี่ล้อ SAPIM, DT Swiss หรือ PILLAR ดุม DT Swiss, Chris King หรือ Carbon Ti ที่เข้ากันได้ และขอบล้อแบรนด์ของเรา</p>'),
        ('th', 20, 'บริการประกอบแบบสั่งทำสองระดับมีอะไรบ้าง', '<p>ทั้งสองราคาเป็นค่าประกอบล้อหน้าและล้อหลังหนึ่งคู่ ไม่รวมค่าขนส่ง ระดับ Professional ราคา 200 หยวน รวมความต่างแรงตึงด้านเดียวกันไม่เกิน 15 kgf การคลายความเค้น 3 รอบ น้ำยาล็อกเกลียว ศูนย์ล้อคลาดไม่เกิน 0.5 mm และการแกว่งด้านข้างและแนวรัศมีไม่เกิน 0.2 mm ระดับ Race ราคา 300 หยวน รวมความต่างไม่เกิน 10 kgf การคลายความเค้นซ้ำจนค่าคงที่ น้ำยาล็อกเกลียว ศูนย์ล้อคลาดไม่เกิน 0.2 mm และการแกว่งทั้งสองแบบไม่เกิน 0.2 mm</p>'),
        ('th', 30, 'ล้อแบรนด์ใช้มาตรฐานใด และตรวจอะไรบ้างก่อนจัดส่ง', '<p>ล้อสำเร็จรูปทุกชุดในแบรนด์ของเราประกอบและตรวจตามมาตรฐานการจัดส่งระดับ Race หากต้องการปรับล้อแบรนด์เป็นพิเศษ กรุณายืนยันกับฝ่ายบริการลูกค้าก่อนสั่งซื้อ สำหรับงานสั่งทำ เราจะยืนยันความยาวและรูปแบบการขึ้นซี่ วัดแรงตึงด้านเดียวกัน ตรวจการแกว่งและการอยู่กึ่งกลาง ยืนยันว่าคลายความเค้นเรียบร้อย บันทึกภาพหรือวิดีโอ และจัดส่งหลังจากคุณอนุมัติ</p>'),

        ('sv', 10, 'Vilka delar kan jag skicka in för ett specialbyggt hjul?', '<p>Du kan skicka in egna fälgar, nav och ekrar. Verkstaden kontrollerar kompatibiliteten före bygget. Om delar behövs kan du välja ekrar från SAPIM, DT Swiss eller PILLAR, kompatibla nav från DT Swiss, Chris King eller Carbon Ti och fälgar från vårt eget varumärke.</p>'),
        ('sv', 20, 'Vad ingår i de två servicenivåerna för specialbyggen?', '<p>Båda priserna gäller ett fram- och bakhjul som par, med frakt separat. Professional kostar 200 RMB och omfattar högst 15 kgf skillnad i ekerspänning på samma sida, tre avlastningscykler, gänglåsning, högst 0,5 mm dish-förskjutning samt högst 0,2 mm lateral och radiell kast. Race kostar 300 RMB och omfattar högst 10 kgf på samma sida, upprepad avlastning tills värdena är stabila, gänglåsning, högst 0,2 mm dish-förskjutning samt högst 0,2 mm lateral och radiell kast.</p>'),
        ('sv', 30, 'Vilken standard använder märkeshjul och vad kontrolleras före leverans?', '<p>Alla kompletta hjulset i vårt sortiment byggs och kontrolleras enligt Race-standarden för leverans. En särskild justering av ett märkeshjul måste bekräftas med kundservice före beställning. Vid specialbyggen bekräftar vi ekrarnas längd och snörning, mäter spänningen på samma sida, kontrollerar kast och centrering, verifierar avlastningen, tar foton eller video och skickar efter ditt godkännande.</p>'),

        ('da', 10, 'Hvilke dele kan jeg sende til et specialbygget hjul?', '<p>Du kan sende dine egne fælge, nav og eger. Værkstedet kontrollerer kompatibiliteten før samlingen. Hvis der mangler dele, kan du vælge SAPIM-, DT Swiss- eller PILLAR-eger, kompatible nav fra DT Swiss, Chris King eller Carbon Ti og fælge fra vores eget mærke.</p>'),
        ('da', 20, 'Hvad omfatter de to serviceniveauer for specialbyg?', '<p>Begge priser gælder et for- og baghjul som et sæt, mens forsendelse betales separat. Professional koster 200 RMB og omfatter højst 15 kgf forskel i spænding på samme side, tre aflastningscyklusser, gevindlåsemiddel, højst 0,5 mm forskydning fra centrum samt højst 0,2 mm side- og radialt kast. Race koster 300 RMB og omfatter højst 10 kgf på samme side, gentagen aflastning indtil målingerne er stabile, gevindlåsemiddel, højst 0,2 mm forskydning samt højst 0,2 mm side- og radialt kast.</p>'),
        ('da', 30, 'Hvilken standard bruger mærkehjul, og hvad kontrolleres før afsendelse?', '<p>Alle komplette hjulsæt fra vores mærke bygges og kontrolleres efter Race-standarden for afsendelse. En særlig justering af et mærkehjul skal aftales med kundeservice før bestilling. Ved specialbyg kontrollerer vi egerlængde og snøremønster, måler spændingen på samme side, kontrollerer kast og centrering, bekræfter aflastningen, tager billeder eller video og sender efter din godkendelse.</p>'),

        ('fi', 10, 'Mitä osia voin lähettää tilaustyönä rakennettavaa kiekkoa varten?', '<p>Voit lähettää omat vanteesi, napasi ja pinnasi. Työpaja tarkistaa yhteensopivuuden ennen rakentamista. Jos osia tarvitaan, voit valita SAPIM-, DT Swiss- tai PILLAR-pinnat, yhteensopivat DT Swiss-, Chris King- tai Carbon Ti -navat sekä oman merkkimme vanteet.</p>'),
        ('fi', 20, 'Mitä kaksi tilaustyön palvelutasoa sisältävät?', '<p>Molemmat hinnat koskevat etu- ja takakiekon paria, ja toimitus veloitetaan erikseen. Professional maksaa 200 RMB ja sisältää saman puolen pinnajännityksen enintään 15 kgf erolla, kolme jännityksenpoistokierrosta, kierrelukitteen, enintään 0,5 mm:n keskityspoikkeaman sekä enintään 0,2 mm:n sivu- ja pystyheiton. Race maksaa 300 RMB ja sisältää enintään 10 kgf:n eron samalla puolella, toistetun jännityksenpoiston kunnes mittaus pysyy vakaana, kierrelukitteen, enintään 0,2 mm:n keskityspoikkeaman sekä enintään 0,2 mm:n sivu- ja pystyheiton.</p>'),
        ('fi', 30, 'Mitä standardia merkkikiekot käyttävät ja mitä tarkistetaan ennen lähetystä?', '<p>Kaikki merkkimme täydelliset kiekot rakennetaan ja tarkastetaan Race-tason lähetysstandardin mukaan. Merkkikiekon erityisestä säädöstä on sovittava asiakaspalvelun kanssa ennen tilaamista. Tilaustyössä varmistamme pinnan pituuden ja pinnauksen, mittaamme saman puolen jännityksen, tarkistamme heiton ja keskityksen, varmistamme jännityksenpoiston, otamme kuvia tai videon ja lähetämme kiekot hyväksyntäsi jälkeen.</p>'),

        ('hi', 10, 'कस्टम व्हील बिल्ड के लिए मैं कौन से पुर्जे भेज सकता हूँ?', '<p>आप अपने रिम, हब और स्पोक भेज सकते हैं। असेंबली से पहले कार्यशाला संगतता की पुष्टि करती है। जरूरत होने पर आप SAPIM, DT Swiss या PILLAR स्पोक, संगत DT Swiss, Chris King या Carbon Ti हब और हमारे ब्रांड के रिम चुन सकते हैं।</p>'),
        ('hi', 20, 'कस्टम बिल्ड सेवा के दो स्तरों में क्या शामिल है?', '<p>दोनों कीमतें आगे और पीछे के एक जोड़े के लिए हैं और शिपिंग अलग है। Professional स्तर 200 RMB का है और इसमें एक ही तरफ तनाव का अंतर 15 kgf के भीतर, तीन तनाव-मुक्ति चक्र, थ्रेडलॉकर, 0.5 mm के भीतर डिश ऑफसेट और 0.2 mm के भीतर पार्श्व तथा रेडियल रनआउट शामिल हैं। Race स्तर 300 RMB का है और इसमें एक ही तरफ 10 kgf के भीतर अंतर, स्थिर होने तक दोहराई गई तनाव-मुक्ति, थ्रेडलॉकर, 0.2 mm के भीतर डिश ऑफसेट और 0.2 mm के भीतर दोनों रनआउट शामिल हैं।</p>'),
        ('hi', 30, 'ब्रांडेड व्हीलसेट किस मानक पर बनते हैं और भेजने से पहले क्या जाँचा जाता है?', '<p>हमारे ब्रांड के सभी पूर्ण व्हीलसेट Race स्तर के डिस्पैच मानक के अनुसार बनाए और जाँचे जाते हैं। ब्रांडेड व्हीलसेट में विशेष बदलाव के लिए ऑर्डर से पहले ग्राहक सेवा से पुष्टि करें। कस्टम बिल्ड में हम स्पोक की लंबाई और लेसिंग की पुष्टि करते हैं, एक ही तरफ का तनाव मापते हैं, रनआउट और सेंटरिंग जाँचते हैं, तनाव-मुक्ति की पुष्टि करते हैं, फोटो या वीडियो बनाते हैं और आपकी स्वीकृति के बाद भेजते हैं।</p>'),

        ('ms', 10, 'Komponen apakah yang boleh saya hantar untuk binaan roda khas?', '<p>Anda boleh menghantar rim, hab dan jejari sendiri. Bengkel akan mengesahkan keserasian sebelum pemasangan. Jika memerlukan komponen, anda boleh memilih jejari SAPIM, DT Swiss atau PILLAR, hab DT Swiss, Chris King atau Carbon Ti yang serasi, serta rim jenama kami.</p>'),
        ('ms', 20, 'Apakah yang termasuk dalam dua tahap perkhidmatan binaan khas?', '<p>Kedua-dua harga adalah untuk sepasang roda hadapan dan belakang, manakala kos penghantaran dibayar berasingan. Tahap Profesional berharga RMB 200 dan merangkumi perbezaan ketegangan pada sisi yang sama dalam 15 kgf, tiga kitaran pelepasan tegasan, pengunci ulir, ofset dish dalam 0.5 mm, serta larian sisi dan jejari dalam 0.2 mm. Tahap Perlumbaan berharga RMB 300 dan merangkumi perbezaan dalam 10 kgf, pelepasan tegasan berulang sehingga stabil, pengunci ulir, ofset dish dalam 0.2 mm, serta kedua-dua larian dalam 0.2 mm.</p>'),
        ('ms', 30, 'Apakah standard wheelset jenama dan apakah yang diperiksa sebelum penghantaran?', '<p>Semua wheelset lengkap daripada rangkaian jenama kami dibina dan diperiksa mengikut standard penghantaran tahap Perlumbaan. Pelarasan khas pada wheelset jenama perlu disahkan dengan khidmat pelanggan sebelum membuat pesanan. Untuk binaan khas, kami mengesahkan panjang dan corak jejari, mengukur ketegangan pada sisi yang sama, memeriksa larian dan pemusatan, memastikan pelepasan tegasan selesai, merakam foto atau video dan menghantar selepas anda meluluskan hasilnya.</p>')
)
INSERT INTO faqs (
    page_id, locale, question, answer,
    answer_image_url, answer_image_alt, answer_image_width, answer_image_height,
    status, "order", created_at, updated_at
)
SELECT
    page.page_id,
    seed.locale,
    seed.question,
    seed.answer,
    '', '', 0, 0,
    'published',
    seed.sort_order,
    NOW(),
    NOW()
FROM seed_faqs AS seed
JOIN faq_pages AS page
  ON page.page_id = 'guides-wheelset-buyers-sample-assembly'
 AND page.locale = seed.locale
 AND page.deleted_at IS NULL
WHERE NOT EXISTS (
    SELECT 1
    FROM faqs AS existing
    WHERE existing.page_id = page.page_id
      AND existing.locale = seed.locale
      AND existing."order" = seed.sort_order
      AND existing.deleted_at IS NULL
);
