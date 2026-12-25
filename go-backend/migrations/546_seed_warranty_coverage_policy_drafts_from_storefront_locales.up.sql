-- Preload the existing localized warranty text for editing. The storefront
-- continues to show its own localized version until the first save publishes it.
WITH localized_drafts(locale, body) AS (
    VALUES
        ('ar', $body$
<h2>المنتجات المشمولة</h2>
<ul><li>تنطبق هذه السياسة على جميع مجموعات عجلات وجنوط WIEL المؤهلة.</li><li>يمكنك استخدام فلتر المنتجات على موقعنا لمعرفة السلسلة التي تنتمي إليها مجموعة العجلات.</li></ul>
<h2>خيارات التغطية</h2>
<ol><li>ضمان لمدة 5 سنوات: يسري خمس سنوات من تاريخ الشراء دون رسوم إضافية.</li><li>ضمان مدى الحياة: يمكنك الترقية إلى تغطية مدى الحياة مقابل 100 دولار أمريكي لكل طوق.</li></ol>
<h2>شروط السياسة</h2>
<h3>1. عيوب التصنيع</h3>
<ul><li>خلال 30 يومًا من الاستلام: نستبدل الطوق ونتحمل تكاليف الشحن.</li><li>بعد 31 يومًا وخلال مدة الضمان: نستبدل الطوق، ويتحمل العميل تكاليف الشحن.</li></ul>
<h3>2. ترقية المنتج</h3>
<ul><li>نحتفظ بالحق في استبدال الطوق بطراز أقوى وأكثر متانة.</li><li>إذا توقف إنتاج الطراز، فسنستبدله مجانًا بأحدث طراز مكافئ.</li></ul>
<h3>3. الضمان غير قابل للتحويل</h3>
<p>تسري خطة الضمان على المشتري الأصلي فقط ولا يمكن تحويلها إلى شخص آخر.</p>
<h3>4. المهلة الزمنية للمطالبة</h3>
<ul><li>يجب الإبلاغ عن أي مشكلة في المنتجات البديلة خلال 7 أيام من الاستلام.</li><li>تُحسب التغطية من تاريخ الشراء الأصلي ولا تبدأ من جديد بعد الاستبدال.</li></ul>
<h2>الاستثناءات</h2>
<p>لا يشمل هذا الضمان ما يلي:</p>
<ul><li>التجميع أو الصيانة غير السليمة على يد فنيين غير معتمدين.</li><li>تركيب قطع أو ملحقات أو إطارات غير متوافقة.</li><li>الأضرار الناتجة عن الحوادث أو الاصطدام العرضي أو سوء الاستخدام أو الحرارة أو عدم الالتزام بإرشادات الاستخدام.</li><li>المشكلات المتعلقة بالأسلاك أو صواميلها أو التجميع إذا لم يتولَّ فريقنا تجميع العجلة.</li><li>البلى الطبيعي، بما في ذلك المحامل والملصقات وما شابهها.</li></ul>
$body$),
        ('da', $body$
<h2>Produkter, der er omfattet</h2>
<ul><li>Denne politik gælder for alle berettigede WIEL-hjulsæt og -fælge.</li><li>Brug produktfilteret på vores websted til at se, hvilken serie dit hjulsæt tilhører.</li></ul>
<h2>Garantimuligheder</h2>
<ol><li>5 års garanti: gælder i fem år fra købsdatoen uden ekstra omkostninger.</li><li>Livstidsgaranti: opgrader til livstidsdækning for 100 USD pr. fælg.</li></ol>
<h2>Garantibetingelser</h2>
<h3>1. Fabrikationsfejl</h3>
<ul><li>Inden for 30 dage efter modtagelsen: Vi udskifter fælgen og betaler fragten.</li><li>Efter 31 dage, men inden for garantiperioden: Vi udskifter fælgen, men kunden betaler fragten.</li></ul>
<h3>2. Produktopgradering</h3>
<ul><li>Vi forbeholder os retten til at erstatte din fælg med en stærkere og mere holdbar model.</li><li>Hvis en model udgår, opgraderer vi gratis til den nyeste tilsvarende model.</li></ul>
<h3>3. Kan ikke overdrages</h3>
<p>Denne garanti gælder kun for den oprindelige køber og kan ikke overdrages.</p>
<h3>4. Frist for reklamation</h3>
<ul><li>Problemer med erstatningsprodukter skal anmeldes inden for 7 dage efter modtagelsen.</li><li>Garantien beregnes fra den oprindelige købsdato og starter ikke forfra efter en udskiftning.</li></ul>
<h2>Undtagelser</h2>
<p>Garantien dækker ikke:</p>
<ul><li>Forkert samling eller vedligeholdelse udført af ikke-autoriserede teknikere.</li><li>Montering af inkompatible dele, tilbehør eller dæk.</li><li>Skader fra styrt, utilsigtede slag, forkert brug, varme eller manglende overholdelse af brugsvejledningen.</li><li>Problemer med eger, nipler eller samling, hvis vores team ikke har bygget hjulet.</li><li>Normal slitage, herunder lejer, mærkater og lignende.</li></ul>
$body$),
        ('de', $body$
<h2>Geltende Produkte</h2>
<ul><li>Diese Richtlinie gilt für alle berechtigten WIEL-Laufradsätze und Felgen.</li><li>Mit dem Produktfilter auf unserer Website können Sie feststellen, zu welcher Serie Ihr Laufradsatz gehört.</li></ul>
<h2>Garantieoptionen</h2>
<ol><li>5 Jahre Garantie: gilt ab dem Kaufdatum fünf Jahre lang ohne zusätzliche Kosten.</li><li>Lebenslange Garantie: Für 100 USD pro Felge können Sie die Garantie auf eine lebenslange Laufzeit erweitern.</li></ol>
<h2>Garantiebedingungen</h2>
<h3>1. Herstellungsfehler</h3>
<ul><li>Innerhalb von 30 Tagen nach Erhalt: Wir ersetzen die Felge und übernehmen die Versandkosten.</li><li>Nach 31 Tagen innerhalb der Garantiezeit: Wir ersetzen die Felge, die Versandkosten trägt jedoch der Kunde.</li></ul>
<h3>2. Produktaufwertung</h3>
<ul><li>Wir behalten uns vor, Ihre Felge durch ein stabileres und langlebigeres Modell zu ersetzen.</li><li>Wird das Modell eingestellt, bieten wir kostenlos das neueste gleichwertige Modell an.</li></ul>
<h3>3. Nicht übertragbar</h3>
<p>Diese Garantie gilt nur für den Erstkäufer und kann nicht übertragen werden.</p>
<h3>4. Frist für Garantieanträge</h3>
<ul><li>Probleme mit Ersatzprodukten müssen innerhalb von 7 Tagen nach Erhalt gemeldet werden.</li><li>Die Garantiezeit wird ab dem ursprünglichen Kaufdatum berechnet und beginnt nach einem Austausch nicht erneut.</li></ul>
<h2>Ausschlüsse</h2>
<p>Diese Garantie deckt Folgendes nicht ab:</p>
<ul><li>Unsachgemäße Montage oder Wartung durch nicht autorisierte Techniker.</li><li>Montage inkompatibler Teile, Zubehörteile oder Reifen.</li><li>Schäden durch Stürze, Unfälle, Fehlgebrauch, Hitze oder die Missachtung der Nutzungshinweise.</li><li>Probleme mit Speichen, Speichennippeln oder dem Laufradaufbau, wenn unser Team das Laufrad nicht aufgebaut hat.</li><li>Normalen Verschleiß, etwa an Lagern oder Aufklebern.</li></ul>
$body$),
        ('en', $body$
<h2>Applicable Products</h2>
<ul><li>This policy applies to all eligible WIEL-brand wheelsets and rims.</li><li>You can use the product filter on our website to identify which series your wheelset belongs to.</li></ul>
<h2>Coverage Options</h2>
<ol><li>5-Year Warranty: Valid for five years from the date of purchase, at no additional cost.</li><li>Lifetime Warranty: Upgrade to lifetime coverage for USD $100 per rim.</li></ol>
<h2>Policy Conditions</h2>
<h3>1. Manufacturing Defects</h3>
<ul><li>Within 30 days of receipt: we will replace the rim and cover shipping costs.</li><li>After 31 days (within the warranty period): we will replace the rim, but shipping costs are the customer&#x27;s responsibility.</li></ul>
<h3>2. Product Upgrade</h3>
<ul><li>We reserve the right to replace your rim with a stronger, more durable model.</li><li>If discontinued, we will upgrade you to the latest equivalent model at no cost.</li></ul>
<h3>3. Non-Transferable</h3>
<p>This warranty plan applies only to the original purchaser and cannot be transferred.</p>
<h3>4. Claim Timeframe</h3>
<ul><li>Any issues with replacement products must be reported within 7 days of receipt.</li><li>Warranty coverage is calculated from the original purchase date (does not reset after replacement).</li></ul>
<h2>Exclusions</h2>
<p>This warranty does not cover:</p>
<ul><li>Improper assembly or maintenance by unauthorized technicians.</li><li>Installation of incompatible parts, accessories, or tires.</li><li>Damage caused by crashes, accidental impact, misuse, heat damage, or non-compliance with usage guidelines.</li><li>Issues related to spokes/nipples/assembly if not built by our team.</li><li>Normal wear and tear (bearings, decals, etc.).</li></ul>
$body$),
        ('es', $body$
<h2>Productos incluidos</h2>
<ul><li>Esta política se aplica a todas las ruedas y llantas WIEL que cumplan los requisitos.</li><li>Puedes usar el filtro de productos de nuestro sitio para identificar la serie a la que pertenece tu juego de ruedas.</li></ul>
<h2>Opciones de cobertura</h2>
<ol><li>Garantía de 5 años: válida durante cinco años desde la fecha de compra, sin coste adicional.</li><li>Garantía de por vida: amplía la cobertura de por vida por 100 USD por llanta.</li></ol>
<h2>Condiciones de la política</h2>
<h3>1. Defectos de fabricación</h3>
<ul><li>Durante los 30 días posteriores a la recepción: sustituiremos la llanta y pagaremos los gastos de envío.</li><li>Después de 31 días y durante el periodo de garantía: sustituiremos la llanta, pero los gastos de envío correrán a cargo del cliente.</li></ul>
<h3>2. Mejora del producto</h3>
<ul><li>Nos reservamos el derecho de sustituir la llanta por un modelo más resistente y duradero.</li><li>Si el modelo se descataloga, te ofreceremos gratuitamente el modelo equivalente más reciente.</li></ul>
<h3>3. No transferible</h3>
<p>Este plan de garantía se aplica únicamente al comprador original y no se puede transferir.</p>
<h3>4. Plazo para reclamar</h3>
<ul><li>Cualquier problema con un producto de sustitución debe notificarse en los 7 días siguientes a su recepción.</li><li>La cobertura se calcula desde la fecha de compra original y no vuelve a empezar después de una sustitución.</li></ul>
<h2>Exclusiones</h2>
<p>Esta garantía no cubre:</p>
<ul><li>Montaje o mantenimiento inadecuados por parte de técnicos no autorizados.</li><li>La instalación de piezas, accesorios o neumáticos incompatibles.</li><li>Los daños causados por caídas, impactos accidentales, uso indebido, calor o incumplimiento de las instrucciones de uso.</li><li>Problemas con radios, cabecillas o montaje si nuestro equipo no ha montado la rueda.</li><li>El desgaste normal, incluido el de rodamientos y adhesivos.</li></ul>
$body$),
        ('fi', $body$
<h2>Takuun piiriin kuuluvat tuotteet</h2>
<ul><li>Tämä käytäntö koskee kaikkia ehdot täyttäviä WIEL-kiekkoja ja -vanteita.</li><li>Voit tarkistaa kiekkosarjan sivustomme tuotesuodattimella.</li></ul>
<h2>Takuuvaihtoehdot</h2>
<ol><li>5 vuoden takuu: voimassa viisi vuotta ostopäivästä ilman lisämaksua.</li><li>Elinikäinen takuu: laajenna takuu elinikäiseksi hintaan 100 USD vannetta kohden.</li></ol>
<h2>Takuuehdot</h2>
<h3>1. Valmistusvirheet</h3>
<ul><li>30 päivän kuluessa tuotteen vastaanottamisesta: vaihdamme vanteen ja maksamme toimituskulut.</li><li>Yli 31 päivän jälkeen takuuaikana: vaihdamme vanteen, mutta asiakas maksaa toimituskulut.</li></ul>
<h3>2. Tuotteen päivittäminen</h3>
<ul><li>Pidätämme oikeuden vaihtaa vanteen vahvempaan ja kestävämpään malliin.</li><li>Jos mallin valmistus lopetetaan, toimitamme uusimman vastaavan mallin veloituksetta.</li></ul>
<h3>3. Takuuta ei voi siirtää</h3>
<p>Takuu koskee vain alkuperäistä ostajaa, eikä sitä voi siirtää.</p>
<h3>4. Hakemuksen määräaika</h3>
<ul><li>Vaihtotuotteen ongelmista on ilmoitettava 7 päivän kuluessa vastaanottamisesta.</li><li>Takuuaika lasketaan alkuperäisestä ostopäivästä eikä ala vaihdon jälkeen uudelleen.</li></ul>
<h2>Takuun rajoitukset</h2>
<p>Takuu ei kata:</p>
<ul><li>Valtuuttamattoman teknikon virheellistä kokoamista tai huoltoa.</li><li>Yhteensopimattomien osien, tarvikkeiden tai renkaiden asennusta.</li><li>Kaatumisen, vahingossa tapahtuneen iskun, väärinkäytön, lämpövaurion tai käyttöohjeiden noudattamatta jättämisen aiheuttamia vaurioita.</li><li>Pinnoihin, pinnojen nippoihin tai kokoamiseen liittyviä ongelmia, jos tiimimme ei ole koonnut kiekkoa.</li><li>Normaalia kulumista, kuten laakereiden tai tarrojen kulumista.</li></ul>
$body$),
        ('fr', $body$
<h2>Produits concernés</h2>
<ul><li>Cette politique s’applique à toutes les roues et jantes WIEL éligibles.</li><li>Utilisez le filtre de produits sur notre site pour identifier la série à laquelle appartient votre paire de roues.</li></ul>
<h2>Options de garantie</h2>
<ol><li>Garantie de 5 ans : valable cinq ans à compter de la date d’achat, sans frais supplémentaires.</li><li>Garantie à vie : passez à une couverture à vie pour 100 USD par jante.</li></ol>
<h2>Conditions de garantie</h2>
<h3>1. Défauts de fabrication</h3>
<ul><li>Dans les 30 jours suivant la réception : nous remplaçons la jante et prenons en charge les frais d’expédition.</li><li>Après 31 jours (pendant la période de garantie) : nous remplaçons la jante, mais les frais d’expédition sont à la charge du client.</li></ul>
<h3>2. Évolution du produit</h3>
<ul><li>Nous nous réservons le droit de remplacer votre jante par un modèle plus solide et plus durable.</li><li>Si le modèle n’est plus fabriqué, nous le remplacerons gratuitement par le modèle équivalent le plus récent.</li></ul>
<h3>3. Garantie non transférable</h3>
<p>Cette garantie s’applique uniquement à l’acheteur initial et ne peut pas être transférée.</p>
<h3>4. Délais de réclamation</h3>
<ul><li>Tout problème concernant un produit de remplacement doit être signalé dans les 7 jours suivant sa réception.</li><li>La garantie est calculée à partir de la date d’achat initiale et ne recommence pas après un remplacement.</li></ul>
<h2>Exclusions</h2>
<p>Cette garantie ne couvre pas :</p>
<ul><li>Un montage ou un entretien incorrect par des techniciens non autorisés.</li><li>L’installation de pièces, d’accessoires ou de pneus incompatibles.</li><li>Les dommages dus à une chute, un choc accidentel, une mauvaise utilisation, la chaleur ou le non-respect des consignes d’utilisation.</li><li>Les problèmes liés aux rayons, aux écrous de rayon ou au montage si notre équipe n’a pas assemblé la roue.</li><li>L’usure normale, notamment des roulements et des autocollants.</li></ul>
$body$),
        ('hi', $body$
<h2>लागू उत्पाद</h2>
<ul><li>यह नीति सभी पात्र WIEL पहियों और रिम पर लागू होती है।</li><li>आपकी व्हीलसेट किस सीरीज़ की है, यह जानने के लिए वेबसाइट का उत्पाद फ़िल्टर इस्तेमाल करें।</li></ul>
<h2>कवरेज के विकल्प</h2>
<ol><li>5 साल की वारंटी: खरीद की तारीख से पांच साल तक मान्य, कोई अतिरिक्त शुल्क नहीं।</li><li>आजीवन वारंटी: प्रति रिम 100 USD में आजीवन कवरेज लें।</li></ol>
<h2>नीति की शर्तें</h2>
<h3>1. निर्माण दोष</h3>
<ul><li>सामान मिलने के 30 दिनों के भीतर: हम रिम बदलेंगे और शिपिंग का खर्च उठाएंगे।</li><li>31 दिनों के बाद, वारंटी अवधि के भीतर: हम रिम बदलेंगे, लेकिन शिपिंग का खर्च ग्राहक को उठाना होगा।</li></ul>
<h3>2. उत्पाद अपग्रेड</h3>
<ul><li>हम आपका रिम किसी अधिक मजबूत और टिकाऊ मॉडल से बदलने का अधिकार रखते हैं।</li><li>मॉडल बंद होने पर हम बिना शुल्क नवीनतम समकक्ष मॉडल देंगे।</li></ul>
<h3>3. हस्तांतरित नहीं की जा सकती</h3>
<p>यह वारंटी केवल मूल खरीदार पर लागू होती है और इसे किसी अन्य को हस्तांतरित नहीं किया जा सकता।</p>
<h3>4. दावा करने की समय-सीमा</h3>
<ul><li>प्रतिस्थापन उत्पाद में कोई समस्या हो तो मिलने के 7 दिनों के भीतर बताएं।</li><li>वारंटी की गणना मूल खरीद की तारीख से होती है और प्रतिस्थापन के बाद दोबारा शुरू नहीं होती।</li></ul>
<h2>अपवाद</h2>
<p>इस वारंटी में शामिल नहीं हैं:</p>
<ul><li>अनधिकृत तकनीशियन द्वारा गलत असेंबली या रखरखाव।</li><li>असंगत पुर्जों, एक्सेसरी या टायर की इंस्टॉलेशन।</li><li>दुर्घटना, अचानक टक्कर, गलत इस्तेमाल, गर्मी से नुकसान या उपयोग दिशानिर्देशों का पालन न करने से हुई क्षति।</li><li>स्पोक, निपल या असेंबली की समस्या, अगर पहिया हमारी टीम ने तैयार नहीं किया था।</li><li>बियरिंग, डीकल आदि का सामान्य घिसाव।</li></ul>
$body$),
        ('id', $body$
<h2>Produk yang tercakup</h2>
<ul><li>Kebijakan ini berlaku untuk semua roda dan pelek WIEL yang memenuhi syarat.</li><li>Gunakan filter produk di situs kami untuk mengetahui seri wheelset Anda.</li></ul>
<h2>Pilihan cakupan</h2>
<ol><li>Garansi 5 tahun: berlaku selama lima tahun sejak tanggal pembelian tanpa biaya tambahan.</li><li>Garansi seumur hidup: tingkatkan menjadi perlindungan seumur hidup dengan biaya 100 USD per pelek.</li></ol>
<h2>Ketentuan kebijakan</h2>
<h3>1. Cacat produksi</h3>
<ul><li>Dalam 30 hari sejak barang diterima: kami akan mengganti pelek dan menanggung biaya pengiriman.</li><li>Setelah 31 hari dan selama masa garansi: kami akan mengganti pelek, tetapi biaya pengiriman ditanggung pelanggan.</li></ul>
<h3>2. Peningkatan produk</h3>
<ul><li>Kami berhak mengganti pelek Anda dengan model yang lebih kuat dan tahan lama.</li><li>Jika model tidak lagi diproduksi, kami akan menggantinya dengan model setara terbaru tanpa biaya.</li></ul>
<h3>3. Tidak dapat dialihkan</h3>
<p>Garansi ini hanya berlaku bagi pembeli pertama dan tidak dapat dialihkan.</p>
<h3>4. Batas waktu klaim</h3>
<ul><li>Masalah pada produk pengganti harus dilaporkan dalam 7 hari sejak diterima.</li><li>Masa garansi dihitung dari tanggal pembelian awal dan tidak dimulai ulang setelah penggantian.</li></ul>
<h2>Pengecualian</h2>
<p>Garansi ini tidak mencakup:</p>
<ul><li>Perakitan atau perawatan yang tidak tepat oleh teknisi yang tidak berwenang.</li><li>Pemasangan komponen, aksesori, atau ban yang tidak kompatibel.</li><li>Kerusakan akibat kecelakaan, benturan, penyalahgunaan, panas, atau ketidakpatuhan terhadap panduan penggunaan.</li><li>Masalah jari-jari, nipel, atau perakitan jika roda tidak dirakit oleh tim kami.</li><li>Keausan normal, termasuk bantalan, stiker, dan sejenisnya.</li></ul>
$body$),
        ('it', $body$
<h2>Prodotti coperti</h2>
<ul><li>Questa politica si applica a tutte le ruote e i cerchi WIEL idonei.</li><li>Puoi usare il filtro prodotti sul nostro sito per individuare la serie a cui appartiene la tua coppia di ruote.</li></ul>
<h2>Opzioni di copertura</h2>
<ol><li>Garanzia di 5 anni: valida per cinque anni dalla data d’acquisto, senza costi aggiuntivi.</li><li>Garanzia a vita: puoi passare alla copertura a vita per 100 USD per cerchio.</li></ol>
<h2>Condizioni di garanzia</h2>
<h3>1. Difetti di fabbricazione</h3>
<ul><li>Entro 30 giorni dalla ricezione: sostituiremo il cerchio e copriremo le spese di spedizione.</li><li>Dopo 31 giorni, ma entro il periodo di garanzia: sostituiremo il cerchio, ma le spese di spedizione sono a carico del cliente.</li></ul>
<h3>2. Aggiornamento del prodotto</h3>
<ul><li>Ci riserviamo il diritto di sostituire il cerchio con un modello più resistente e durevole.</li><li>Se il modello è fuori produzione, ti offriremo gratuitamente il modello equivalente più recente.</li></ul>
<h3>3. Non trasferibile</h3>
<p>La garanzia si applica solo all’acquirente originale e non è trasferibile.</p>
<h3>4. Termini per i reclami</h3>
<ul><li>Eventuali problemi con i prodotti sostitutivi devono essere segnalati entro 7 giorni dalla ricezione.</li><li>La copertura decorre dalla data d’acquisto originale e non riparte dopo una sostituzione.</li></ul>
<h2>Esclusioni</h2>
<p>La garanzia non copre:</p>
<ul><li>Montaggio o manutenzione impropri da parte di tecnici non autorizzati.</li><li>Installazione di componenti, accessori o pneumatici incompatibili.</li><li>Danni dovuti a cadute, urti accidentali, uso improprio, calore o mancato rispetto delle linee guida.</li><li>Problemi relativi a raggi, nippli o assemblaggio se la ruota non è stata assemblata dal nostro team.</li><li>Normale usura, inclusi cuscinetti, adesivi e simili.</li></ul>
$body$),
        ('ja', $body$
<h2>対象商品</h2>
<ul><li>このポリシーは、保証対象となるすべてのWIELブランドのホイールセットとリムに適用されます。</li><li>ウェブサイトの商品フィルターで、お使いのホイールセットのシリーズを確認できます。</li></ul>
<h2>保証オプション</h2>
<ol><li>5年間保証：購入日から5年間有効で、追加料金はかかりません。</li><li>生涯保証：リム1本につき100米ドルで生涯保証にアップグレードできます。</li></ol>
<h2>保証条件</h2>
<h3>1. 製造上の欠陥</h3>
<ul><li>受領後30日以内：リムを交換し、送料を当店が負担します。</li><li>31日目以降で保証期間内：リムを交換しますが、送料はお客様負担となります。</li></ul>
<h3>2. 製品のアップグレード</h3>
<ul><li>より強度と耐久性に優れたモデルにリムを交換する場合があります。</li><li>対象モデルが廃番の場合、同等の最新モデルへ無償で交換します。</li></ul>
<h3>3. 保証の譲渡不可</h3>
<p>この保証は最初の購入者にのみ適用され、譲渡できません。</p>
<h3>4. 申請期限</h3>
<ul><li>交換品に問題がある場合は、受領後7日以内にご報告ください。</li><li>保証期間は最初の購入日を基準とします。交換後も保証期間はリセットされません。</li></ul>
<h2>保証対象外</h2>
<p>次の場合は保証の対象外となります。</p>
<ul><li>認定を受けていない技術者による不適切な組み立てやメンテナンス。</li><li>互換性のない部品、付属品またはタイヤの取り付け。</li><li>転倒、偶発的な衝撃、誤使用、熱による損傷、または使用ガイドラインに従わないことによる損傷。</li><li>当店のチームが組み立てていないホイールのスポーク、ニップルまたは組み立てに関する問題。</li><li>ベアリングやデカールなどの通常の摩耗。</li></ul>
$body$),
        ('ko', $body$
<h2>적용 제품</h2>
<ul><li>이 정책은 보증 대상인 모든 WIEL 브랜드 휠셋과 림에 적용됩니다.</li><li>웹사이트의 제품 필터를 사용해 휠셋이 속한 시리즈를 확인할 수 있습니다.</li></ul>
<h2>보증 옵션</h2>
<ol><li>5년 보증: 구매일로부터 5년간 추가 비용 없이 적용됩니다.</li><li>평생 보증: 림당 100 USD로 평생 보증을 추가할 수 있습니다.</li></ol>
<h2>정책 조건</h2>
<h3>1. 제조 결함</h3>
<ul><li>수령 후 30일 이내: 림을 교체하고 배송비를 부담합니다.</li><li>31일 이후 보증 기간 이내: 림을 교체하지만 배송비는 고객 부담입니다.</li></ul>
<h3>2. 제품 업그레이드</h3>
<ul><li>더 강하고 내구성이 좋은 모델로 림을 교체할 권리가 있습니다.</li><li>모델이 단종되면 최신 동급 모델로 무료 업그레이드해 드립니다.</li></ul>
<h3>3. 양도 불가</h3>
<p>이 보증은 최초 구매자에게만 적용되며 양도할 수 없습니다.</p>
<h3>4. 청구 기한</h3>
<ul><li>교체 제품에 문제가 있으면 수령 후 7일 이내에 신고해야 합니다.</li><li>보증 기간은 최초 구매일부터 계산되며 교체 후 다시 시작되지 않습니다.</li></ul>
<h2>보증 제외 항목</h2>
<p>다음 항목은 보증 대상이 아닙니다.</p>
<ul><li>승인되지 않은 기술자가 부적절하게 조립하거나 정비한 경우.</li><li>호환되지 않는 부품, 액세서리 또는 타이어를 설치한 경우.</li><li>사고, 우발적 충격, 오용, 열 손상 또는 사용 지침 미준수로 인한 손상.</li><li>휠을 저희 팀이 조립하지 않은 경우의 스포크, 니플 또는 조립 문제.</li><li>베어링, 데칼 등의 일반적인 마모.</li></ul>
$body$),
        ('ms', $body$
<h2>Produk yang dilindungi</h2>
<ul><li>Polisi ini terpakai kepada semua roda dan rim WIEL yang memenuhi syarat.</li><li>Gunakan penapis produk pada laman web kami untuk mengenal pasti siri set roda anda.</li></ul>
<h2>Pilihan perlindungan</h2>
<ol><li>Waranti 5 tahun: sah selama lima tahun dari tarikh pembelian tanpa caj tambahan.</li><li>Waranti seumur hidup: tingkatkan kepada perlindungan seumur hidup dengan harga 100 USD bagi setiap rim.</li></ol>
<h2>Syarat polisi</h2>
<h3>1. Kecacatan pembuatan</h3>
<ul><li>Dalam masa 30 hari selepas penerimaan: kami akan menggantikan rim dan menanggung kos penghantaran.</li><li>Selepas 31 hari tetapi masih dalam tempoh waranti: kami akan menggantikan rim, tetapi pelanggan menanggung kos penghantaran.</li></ul>
<h3>2. Naik taraf produk</h3>
<ul><li>Kami berhak menggantikan rim anda dengan model yang lebih kuat dan tahan lama.</li><li>Jika model dihentikan, kami akan menaik taraf kepada model setara terkini tanpa kos.</li></ul>
<h3>3. Tidak boleh dipindah milik</h3>
<p>Pelan waranti ini hanya terpakai kepada pembeli asal dan tidak boleh dipindah milik.</p>
<h3>4. Tempoh tuntutan</h3>
<ul><li>Sebarang masalah dengan produk gantian mesti dilaporkan dalam masa 7 hari selepas penerimaan.</li><li>Tempoh waranti dikira dari tarikh pembelian asal dan tidak bermula semula selepas penggantian.</li></ul>
<h2>Pengecualian</h2>
<p>Waranti ini tidak meliputi:</p>
<ul><li>Pemasangan atau penyelenggaraan yang tidak betul oleh juruteknik yang tidak dibenarkan.</li><li>Pemasangan komponen, aksesori atau tayar yang tidak serasi.</li><li>Kerosakan akibat kemalangan, hentaman tidak sengaja, penyalahgunaan, haba atau kegagalan mematuhi panduan penggunaan.</li><li>Masalah jejari, puting jejari atau pemasangan jika roda tidak dipasang oleh pasukan kami.</li><li>Haus dan lusuh biasa, termasuk galas, pelekat dan sebagainya.</li></ul>
$body$),
        ('nl', $body$
<h2>In aanmerking komende producten</h2>
<ul><li>Dit beleid geldt voor alle in aanmerking komende WIEL-wielsets en velgen.</li><li>Met het productfilter op onze website kun je zien tot welke serie je wielset behoort.</li></ul>
<h2>Garantieopties</h2>
<ol><li>Garantie van 5 jaar: geldig vanaf de aankoopdatum, zonder extra kosten.</li><li>Levenslange garantie: upgrade naar levenslange dekking voor 100 USD per velg.</li></ol>
<h2>Garantievoorwaarden</h2>
<h3>1. Fabricagefouten</h3>
<ul><li>Binnen 30 dagen na ontvangst: we vervangen de velg en betalen de verzendkosten.</li><li>Na 31 dagen, binnen de garantieperiode: we vervangen de velg, maar de klant betaalt de verzendkosten.</li></ul>
<h3>2. Productupgrade</h3>
<ul><li>We behouden ons het recht voor je velg te vervangen door een sterker en duurzamer model.</li><li>Is het model uit productie genomen, dan bieden we kosteloos het nieuwste gelijkwaardige model aan.</li></ul>
<h3>3. Niet overdraagbaar</h3>
<p>Deze garantie geldt alleen voor de oorspronkelijke koper en kan niet worden overgedragen.</p>
<h3>4. Termijn voor claims</h3>
<ul><li>Problemen met vervangende producten moeten binnen 7 dagen na ontvangst worden gemeld.</li><li>De garantieperiode wordt berekend vanaf de oorspronkelijke aankoopdatum en begint na vervanging niet opnieuw.</li></ul>
<h2>Uitsluitingen</h2>
<p>Deze garantie dekt geen:</p>
<ul><li>Onjuiste montage of onderhoud door niet-erkende monteurs.</li><li>Montage van incompatibele onderdelen, accessoires of banden.</li><li>Schade door een val of botsing, verkeerd gebruik, hitte of het niet volgen van de gebruiksinstructies.</li><li>Problemen met spaken, nippels of het wiel als ons team het wiel niet heeft opgebouwd.</li><li>Normale slijtage, zoals aan lagers en stickers.</li></ul>
$body$),
        ('pt', $body$
<h2>Produtos abrangidos</h2>
<ul><li>Esta política aplica-se a todas as rodas e aos aros WIEL elegíveis.</li><li>Pode utilizar o filtro de produtos do nosso site para identificar a série a que pertence o seu conjunto de rodas.</li></ul>
<h2>Opções de cobertura</h2>
<ol><li>Garantia de 5 anos: válida durante cinco anos a contar da data de compra, sem custos adicionais.</li><li>Garantia vitalícia: atualize para uma cobertura vitalícia por 100 USD por aro.</li></ol>
<h2>Condições da política</h2>
<h3>1. Defeitos de fabrico</h3>
<ul><li>Nos 30 dias após a receção: substituímos o aro e suportamos os portes de envio.</li><li>Após 31 dias e durante o período da garantia: substituímos o aro, mas os portes ficam a cargo do cliente.</li></ul>
<h3>2. Atualização do produto</h3>
<ul><li>Reservamo-nos o direito de substituir o seu aro por um modelo mais resistente e duradouro.</li><li>Se o modelo for descontinuado, atualizaremos gratuitamente para o modelo equivalente mais recente.</li></ul>
<h3>3. Intransmissível</h3>
<p>Este plano de garantia aplica-se apenas ao comprador original e não pode ser transferido.</p>
<h3>4. Prazo para reclamações</h3>
<ul><li>Os problemas com produtos de substituição devem ser comunicados nos 7 dias seguintes à receção.</li><li>A garantia conta-se desde a data de compra original e não recomeça após uma substituição.</li></ul>
<h2>Exclusões</h2>
<p>Esta garantia não cobre:</p>
<ul><li>Montagem ou manutenção incorretas por técnicos não autorizados.</li><li>Instalação de peças, acessórios ou pneus incompatíveis.</li><li>Danos causados por quedas, impactos acidentais, utilização indevida, calor ou incumprimento das orientações de utilização.</li><li>Problemas com raios, nipples ou montagem se a roda não tiver sido montada pela nossa equipa.</li><li>Desgaste normal, incluindo rolamentos, autocolantes e afins.</li></ul>
$body$),
        ('ru', $body$
<h2>Товары, на которые распространяется гарантия</h2>
<ul><li>Политика распространяется на все колёсные комплекты и ободья WIEL, отвечающие условиям.</li><li>Используйте фильтр товаров на нашем сайте, чтобы определить серию вашей пары колёс.</li></ul>
<h2>Варианты гарантии</h2>
<ol><li>Гарантия 5 лет: действует пять лет с даты покупки без дополнительной платы.</li><li>Пожизненная гарантия: расширьте гарантию до пожизненной за 100 USD за обод.</li></ol>
<h2>Условия гарантии</h2>
<h3>1. Производственные дефекты</h3>
<ul><li>В течение 30 дней с момента получения: мы заменим обод и оплатим доставку.</li><li>После 31 дня, если гарантия ещё действует: мы заменим обод, но доставку оплачивает покупатель.</li></ul>
<h3>2. Замена на улучшенную модель</h3>
<ul><li>Мы оставляем за собой право заменить ваш обод более прочной и долговечной моделью.</li><li>Если модель снята с производства, мы бесплатно заменим её на новейшую аналогичную модель.</li></ul>
<h3>3. Гарантия не передаётся</h3>
<p>Гарантия распространяется только на первоначального покупателя и не может быть передана другому лицу.</p>
<h3>4. Срок подачи претензии</h3>
<ul><li>О проблемах с заменённым товаром необходимо сообщить в течение 7 дней после получения.</li><li>Срок гарантии рассчитывается с даты первоначальной покупки и не начинается заново после замены.</li></ul>
<h2>Исключения</h2>
<p>Гарантия не распространяется на:</p>
<ul><li>Неправильную сборку или обслуживание неуполномоченным специалистом.</li><li>Установку несовместимых деталей, принадлежностей или шин.</li><li>Повреждения в результате аварии, случайного удара, неправильного использования, нагрева или несоблюдения правил эксплуатации.</li><li>Проблемы со спицами, ниппелями или сборкой, если колесо собрано не нашей командой.</li><li>Естественный износ, включая подшипники, наклейки и другие расходные элементы.</li></ul>
$body$),
        ('sv', $body$
<h2>Produkter som omfattas</h2>
<ul><li>Villkoren gäller alla WIEL-hjul och fälgar som uppfyller kraven.</li><li>Använd produktfiltret på vår webbplats för att se vilken serie ditt hjulset tillhör.</li></ul>
<h2>Garantialternativ</h2>
<ol><li>5 års garanti: gäller i fem år från inköpsdatumet utan extra kostnad.</li><li>Livstidsgaranti: uppgradera till livstidsskydd för 100 USD per fälg.</li></ol>
<h2>Garantivillkor</h2>
<h3>1. Tillverkningsfel</h3>
<ul><li>Inom 30 dagar efter mottagandet: vi byter ut fälgen och betalar frakten.</li><li>Efter 31 dagar men inom garantitiden: vi byter ut fälgen, men kunden betalar frakten.</li></ul>
<h3>2. Produktuppgradering</h3>
<ul><li>Vi förbehåller oss rätten att ersätta fälgen med en starkare och tåligare modell.</li><li>Om modellen har utgått uppgraderar vi kostnadsfritt till den senaste motsvarande modellen.</li></ul>
<h3>3. Kan inte överlåtas</h3>
<p>Garantin gäller endast den ursprungliga köparen och kan inte överlåtas.</p>
<h3>4. Tidsfrist för reklamation</h3>
<ul><li>Problem med ersättningsprodukter måste anmälas inom 7 dagar efter mottagandet.</li><li>Garantin beräknas från det ursprungliga inköpsdatumet och börjar inte om efter ett byte.</li></ul>
<h2>Undantag</h2>
<p>Garantin täcker inte:</p>
<ul><li>Felaktig montering eller service utförd av en obehörig tekniker.</li><li>Montering av inkompatibla delar, tillbehör eller däck.</li><li>Skador från olyckor, oavsiktliga stötar, felanvändning, värme eller avsteg från användningsriktlinjerna.</li><li>Problem med ekrar, ekernipplar eller montering om vårt team inte har byggt hjulet.</li><li>Normalt slitage, till exempel på lager och dekaler.</li></ul>
$body$),
        ('th', $body$
<h2>สินค้าที่อยู่ในขอบเขต</h2>
<ul><li>นโยบายนี้ใช้กับชุดล้อและขอบล้อแบรนด์ WIEL ที่เข้าเงื่อนไขทั้งหมด</li><li>ใช้ตัวกรองสินค้าบนเว็บไซต์เพื่อดูว่าชุดล้อของคุณอยู่ในซีรีส์ใด</li></ul>
<h2>ตัวเลือกความคุ้มครอง</h2>
<ol><li>รับประกัน 5 ปี: มีผลห้าปีนับจากวันที่ซื้อโดยไม่มีค่าใช้จ่ายเพิ่มเติม</li><li>รับประกันตลอดอายุการใช้งาน: อัปเกรดความคุ้มครองตลอดอายุการใช้งานในราคา 100 USD ต่อขอบล้อ</li></ol>
<h2>เงื่อนไขนโยบาย</h2>
<h3>1. ข้อบกพร่องจากการผลิต</h3>
<ul><li>ภายใน 30 วันหลังได้รับสินค้า: เราจะเปลี่ยนขอบล้อและรับผิดชอบค่าจัดส่ง</li><li>หลังจาก 31 วันแต่ยังอยู่ในระยะรับประกัน: เราจะเปลี่ยนขอบล้อ แต่ลูกค้ารับผิดชอบค่าจัดส่ง</li></ul>
<h3>2. การอัปเกรดสินค้า</h3>
<ul><li>เราขอสงวนสิทธิ์ในการเปลี่ยนขอบล้อของคุณเป็นรุ่นที่แข็งแรงและทนทานกว่า</li><li>หากเลิกผลิตรุ่นนั้นแล้ว เราจะอัปเกรดเป็นรุ่นเทียบเท่าล่าสุดโดยไม่มีค่าใช้จ่าย</li></ul>
<h3>3. โอนสิทธิ์ไม่ได้</h3>
<p>แผนรับประกันนี้ใช้กับผู้ซื้อเดิมเท่านั้นและโอนให้ผู้อื่นไม่ได้</p>
<h3>4. ระยะเวลาการเคลม</h3>
<ul><li>ต้องแจ้งปัญหาของสินค้าทดแทนภายใน 7 วันหลังได้รับสินค้า</li><li>คำนวณระยะรับประกันจากวันที่ซื้อครั้งแรก และไม่นับเริ่มใหม่หลังเปลี่ยนสินค้า</li></ul>
<h2>ข้อยกเว้น</h2>
<p>การรับประกันนี้ไม่ครอบคลุม:</p>
<ul><li>การประกอบหรือบำรุงรักษาอย่างไม่ถูกต้องโดยช่างที่ไม่ได้รับอนุญาต</li><li>การติดตั้งชิ้นส่วน อุปกรณ์เสริม หรือยางที่ไม่เข้ากัน</li><li>ความเสียหายจากอุบัติเหตุ การกระแทกโดยไม่ตั้งใจ การใช้งานผิดวิธี ความร้อน หรือการไม่ปฏิบัติตามคำแนะนำการใช้งาน</li><li>ปัญหาเกี่ยวกับซี่ลวด หัวซี่ลวด หรือการประกอบ หากทีมของเราไม่ได้ประกอบล้อ</li><li>การสึกหรอตามปกติ เช่น ลูกปืนและสติกเกอร์</li></ul>
$body$),
        ('tr', $body$
<h2>Kapsamdaki ürünler</h2>
<ul><li>Bu politika, koşulları karşılayan tüm WIEL marka jant setleri ve jantlar için geçerlidir.</li><li>Tekerlek setinizin hangi seriye ait olduğunu belirlemek için web sitemizdeki ürün filtresini kullanabilirsiniz.</li></ul>
<h2>Garanti seçenekleri</h2>
<ol><li>5 yıl garanti: Satın alma tarihinden itibaren beş yıl boyunca ek ücret olmadan geçerlidir.</li><li>Ömür boyu garanti: Jant başına 100 USD karşılığında kapsamı ömür boyu uzatın.</li></ol>
<h2>Politika koşulları</h2>
<h3>1. Üretim kusurları</h3>
<ul><li>Teslim alındıktan sonraki 30 gün içinde: Jantı değiştirir ve gönderim ücretini karşılarız.</li><li>31. günden sonra, garanti süresi içindeyse: Jantı değiştiririz ancak gönderim ücretini müşteri karşılar.</li></ul>
<h3>2. Ürün yükseltmesi</h3>
<ul><li>Jantınızı daha güçlü ve dayanıklı bir modelle değiştirme hakkımız saklıdır.</li><li>Model üretimden kalkmışsa en yeni eşdeğer modelle ücretsiz yükseltme yaparız.</li></ul>
<h3>3. Devredilemez</h3>
<p>Garanti planı yalnızca ilk alıcı için geçerlidir ve devredilemez.</p>
<h3>4. Talep süresi</h3>
<ul><li>Yedek ürünlerdeki sorunlar teslim aldıktan sonraki 7 gün içinde bildirilmelidir.</li><li>Garanti ilk satın alma tarihinden itibaren hesaplanır ve değişimden sonra yeniden başlamaz.</li></ul>
<h2>Garanti kapsamı dışındakiler</h2>
<p>Garanti şunları kapsamaz:</p>
<ul><li>Yetkisiz teknisyenlerin hatalı montajı veya bakımı.</li><li>Uyumsuz parçaların, aksesuarların veya lastiklerin takılması.</li><li>Kaza, darbe, yanlış kullanım, ısı hasarı veya kullanım talimatlarına uyulmamasından kaynaklanan hasarlar.</li><li>Tekerlek ekibimiz tarafından örülmediyse tel, tel başı veya örüm sorunları.</li><li>Rulmanlar ve çıkartmalar dahil normal aşınma ve yıpranma.</li></ul>
$body$),
        ('zh_cn', $body$
<h2>适用产品</h2>
<ul><li>本政策适用于所有符合条件的 WIEL 品牌轮组和轮圈。</li><li>您可以使用网站上的产品筛选器，确认您的轮组所属系列。</li></ul>
<h2>质保选项</h2>
<ol><li>5 年质保：自购买日起有效 5 年，无需额外付费。</li><li>终身质保：如产品提供该选项，可按每个轮圈 100 美元升级为终身质保。</li></ol>
<h2>政策条件</h2>
<h3>1. 制造缺陷</h3>
<ul><li>签收后 30 天内：我们将更换轮圈并承担运输费用。</li><li>超过 31 天（仍在质保期内）：我们将更换轮圈，但运输费用由客户承担。</li></ul>
<h3>2. 产品升级</h3>
<ul><li>我们保留将您的轮圈更换为强度更高、耐用性更好的型号的权利。</li><li>如果原型号停产，我们会免费升级到最新的同等型号。</li></ul>
<h3>3. 不可转让</h3>
<p>本质保计划仅适用于原始购买者，不得转让。</p>
<h3>4. 申请时限</h3>
<ul><li>替换产品出现任何问题，必须在签收后 7 天内报告。</li><li>质保期限从原始购买日期起计算（更换产品后不会重新开始计算）。</li></ul>
<h2>不保范围</h2>
<p>本质保不涵盖以下情况：</p>
<ul><li>由未经授权的技师进行不当组装或维护。</li><li>安装不兼容的零件、配件或轮胎。</li><li>因撞车、意外冲击、误用、高温损坏或未遵守使用指南造成的损坏。</li><li>辐条、辐条帽或组装相关问题，且组装并非由我们团队完成。</li><li>正常磨损（轴承、贴花等）。</li></ul>
$body$)
)
INSERT INTO settings (key, value, type, locale, "group", is_public, description, created_at, updated_at)
SELECT 'warranty_coverage_policy',
       json_build_object('sections', json_build_array(json_build_object(
           'id', 'policy-body', 'title', '', 'body', trim(BOTH E'\n' FROM body)
       )))::text,
       'json', locale, 'warranty_coverage', FALSE, 'Editable warranty coverage policy content', NOW(), NOW()
FROM localized_drafts
ON CONFLICT (key, locale) DO NOTHING;
