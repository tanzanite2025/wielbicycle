-- The storefront keeps its localized defaults until each draft is published.
WITH localized_drafts(locale, body) AS (
    VALUES
        ('ar', $body$
<h2>النطاق</h2>
<p>تشمل هذه السياسة الحوادث أو الأضرار الناتجة عن سوء الاستخدام، مثل القفز أو السقوط أو الاصطدام أو ضربات الصخور.</p>
<h2>مجموعة المنتجات</h2>
<div id="crash-replacement-eligible-products">تنطبق على جميع العجلات والأطواق المؤهلة. استخدم فلتر المنتجات على موقعنا لمعرفة السلسلة التي تنتمي إليها مجموعة العجلات.</div>
<h2>التغطية</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">يتوفر الاستبدال بعد الحوادث خلال ثلاث سنوات من تاريخ الشراء.</div></li>
<li><div id="crash-replacement-replacement-discount">تُعرض المنتجات البديلة بخصم 10%.</div></li>
</ul>
<h2>الشروط</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">سياسة الاستبدال القياسية بعد الحوادث غير قابلة للتحويل وتسري على المشتري الأصلي فقط.</div></li>
<li><div id="crash-replacement-report-replacement-issue">يجب الإبلاغ عن أي مشكلة في المنتج البديل خلال 7 أيام من الاستلام، وإلا فستُعتبر الحالة منتهية.</div><blockquote><div id="crash-replacement-replacement-warranty">تُحسب مدة الضمان من تاريخ الشراء الأصلي. ولا تبدأ من جديد عند استبدال الطوق.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">يتحمل العميل جميع رسوم الشحن والرسوم الجمركية والضرائب والتكاليف المرتبطة بها.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>إجراءات المطالبة</h2>
<ul>
<li>بعد تقديم المطالبة، سيتواصل معك فريق ما بعد البيع خلال 24 ساعة للتحقق من التفاصيل.</li>
<li><div id="crash-replacement-return-damaged-product">في معظم الحالات، لن تحتاج إلى إعادة المعدات التالفة للحصول على بديل.</div></li>
</ul></div>
$body$),
        ('da', $body$
<h2>Omfang</h2>
<p>Denne politik dækker ulykker eller skader fra forkert brug, for eksempel hop eller fald, sammenstød eller stenslag.</p>
<h2>Produktgruppe</h2>
<div id="crash-replacement-eligible-products">Gælder alle berettigede hjul og fælge. Brug produktfilteret på vores websted til at se, hvilken serie dit hjulsæt tilhører.</div>
<h2>Dækning</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">Erstatning efter styrt er mulig inden for tre år fra købsdatoen.</div></li>
<li><div id="crash-replacement-replacement-discount">Erstatningsprodukter tilbydes med 10 % rabat.</div></li>
</ul>
<h2>Betingelser</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">Standardordningen for erstatning efter styrt kan ikke overdrages og gælder kun for den oprindelige køber.</div></li>
<li><div id="crash-replacement-report-replacement-issue">Problemer med erstatningsproduktet skal anmeldes inden for 7 dage efter modtagelsen. Ellers betragtes sagen som afsluttet.</div><blockquote><div id="crash-replacement-replacement-warranty">Garantien beregnes fra den oprindelige købsdato. Udskiftning af en fælg starter ikke garantiperioden forfra.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Kunden betaler fragt, told, skatter og relaterede omkostninger.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Sådan foregår en reklamation</h2>
<ul>
<li>Når du indsender en reklamation, kontakter vores kundeservice dig inden for 24 timer for at kontrollere oplysningerne.</li>
<li><div id="crash-replacement-return-damaged-product">I de fleste tilfælde behøver du ikke at returnere det beskadigede udstyr for at få en erstatning.</div></li>
</ul></div>
$body$),
        ('de', $body$
<h2>Geltungsbereich</h2>
<p>Diese Bestimmungen gelten für Unfälle und Schäden durch Fehlgebrauch, etwa bei Sprüngen oder Stürzen, Zusammenstößen oder Steinschlägen.</p>
<h2>Produktgruppe</h2>
<div id="crash-replacement-eligible-products">Gilt für alle berechtigten Laufräder und Felgen. Mit dem Produktfilter auf unserer Website können Sie feststellen, zu welcher Serie Ihr Laufradsatz gehört.</div>
<h2>Leistungsumfang</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">Ein Unfallersatz ist innerhalb von drei Jahren ab Kaufdatum möglich.</div></li>
<li><div id="crash-replacement-replacement-discount">Ersatzprodukte werden mit 10 % Rabatt angeboten.</div></li>
</ul>
<h2>Bedingungen</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">Die Standardregelung für Unfallersatz ist nicht übertragbar und gilt nur für den Erstkäufer.</div></li>
<li><div id="crash-replacement-report-replacement-issue">Probleme mit dem Ersatzprodukt müssen innerhalb von 7 Tagen nach Erhalt gemeldet werden. Danach gilt der Fall als abgeschlossen.</div><blockquote><div id="crash-replacement-replacement-warranty">Die Garantiezeit wird ab dem ursprünglichen Kaufdatum berechnet. Nach dem Austausch einer Felge beginnt sie nicht erneut.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Versandkosten, Zölle, Steuern und damit verbundene Kosten trägt der Kunde.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Ablauf eines Antrags</h2>
<ul>
<li>Nach Eingang eines Antrags kontaktiert Sie unser Kundendienst innerhalb von 24 Stunden, um die Angaben zu prüfen.</li>
<li><div id="crash-replacement-return-damaged-product">In den meisten Fällen müssen Sie die beschädigte Ausrüstung für einen Ersatz nicht zurücksenden.</div></li>
</ul></div>
$body$),
        ('en', $body$
<h2>Scope</h2>
<p>This policy covers accidental crashes or misuse, such as jumps or falls, collisions, or impacts with rocks.</p>
<h2>Product Group</h2>
<div id="crash-replacement-eligible-products">Applies to all eligible Wheels/Rims. You can use the product filter on our website to identify which series your wheelset belongs to.</div>
<h2>Coverage</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">Crash replacement is available within three years from the date of purchase.</div></li>
<li><div id="crash-replacement-replacement-discount">Replacement products are offered at a 10% discount.</div></li>
</ul>
<h2>Conditions</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">The Standard Crash Replacement Policy is non-transferable and applies only to the original purchaser.</div></li>
<li><div id="crash-replacement-report-replacement-issue">If there are any issues with the replacement product, claims must be submitted within 7 days of receipt; otherwise, the case will be considered resolved.</div><blockquote><div id="crash-replacement-replacement-warranty">Warranty coverage is calculated from the original purchase date. The warranty period does not reset after a rim replacement.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Please note that all shipping fees, duties, taxes, and related costs are the responsibility of the customer.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Claim Process</h2>
<ul>
<li>Once a claim is submitted, our after-sales team will contact you within 24 hours to verify details.</li>
<li><div id="crash-replacement-return-damaged-product">In most cases, you will not be required to return the damaged equipment to receive a replacement.</div></li>
</ul></div>
$body$),
        ('es', $body$
<h2>Alcance</h2>
<p>Esta política cubre accidentes o daños por uso indebido, como saltos o caídas, colisiones o impactos contra rocas.</p>
<h2>Grupo de productos</h2>
<div id="crash-replacement-eligible-products">Se aplica a todas las ruedas y llantas aptas. Puedes usar el filtro de productos de nuestro sitio para identificar la serie a la que pertenece tu juego de ruedas.</div>
<h2>Cobertura</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">La sustitución por accidente está disponible durante los tres años posteriores a la fecha de compra.</div></li>
<li><div id="crash-replacement-replacement-discount">Los productos de sustitución se ofrecen con un 10 % de descuento.</div></li>
</ul>
<h2>Condiciones</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">La política estándar de sustitución por accidente no es transferible y solo se aplica al comprador original.</div></li>
<li><div id="crash-replacement-report-replacement-issue">Si surge algún problema con el producto de sustitución, debes presentar la reclamación en los 7 días siguientes a su recepción. De lo contrario, el caso se considerará resuelto.</div><blockquote><div id="crash-replacement-replacement-warranty">La garantía se calcula desde la fecha de compra original. La sustitución de una llanta no reinicia el periodo de garantía.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Ten en cuenta que el cliente debe pagar los gastos de envío, aranceles, impuestos y costes relacionados.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Proceso de reclamación</h2>
<ul>
<li>Una vez presentada la solicitud, nuestro equipo de posventa se pondrá en contacto contigo en un plazo de 24 horas para verificar los datos.</li>
<li><div id="crash-replacement-return-damaged-product">En la mayoría de los casos, no tendrás que devolver el equipo dañado para recibir un producto de sustitución.</div></li>
</ul></div>
$body$),
        ('fi', $body$
<h2>Soveltamisala</h2>
<p>Tämä käytäntö kattaa onnettomuudet ja väärinkäytöstä johtuvat vahingot, kuten hypyt, kaatumiset, törmäykset tai kiveniskut.</p>
<h2>Tuoteryhmä</h2>
<div id="crash-replacement-eligible-products">Käytäntö koskee kaikkia ehtojen mukaisia kiekkoja ja vanteita. Voit tarkistaa kiekkosarjan sivustomme tuotesuodattimella.</div>
<h2>Korvaus</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">Tapaturman jälkeistä vaihtoa voi hakea kolmen vuoden kuluessa ostopäivästä.</div></li>
<li><div id="crash-replacement-replacement-discount">Vaihtotuotteet tarjotaan 10 %:n alennuksella.</div></li>
</ul>
<h2>Ehdot</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">Tapaturman jälkeistä vaihtoa koskeva vakiokäytäntö ei ole siirrettävissä, ja se koskee vain alkuperäistä ostajaa.</div></li>
<li><div id="crash-replacement-report-replacement-issue">Vaihtotuotteen ongelmista on ilmoitettava 7 päivän kuluessa vastaanottamisesta. Muussa tapauksessa tapaus katsotaan käsitellyksi.</div><blockquote><div id="crash-replacement-replacement-warranty">Takuu lasketaan alkuperäisestä ostopäivästä. Vanteen vaihto ei aloita takuuaikaa uudelleen.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Asiakas vastaa toimituskuluista, tulleista, veroista ja niihin liittyvistä kustannuksista.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Hakemuksen käsittely</h2>
<ul>
<li>Hakemuksen jättämisen jälkeen asiakaspalvelumme ottaa yhteyttä 24 tunnin kuluessa tarkistaakseen tiedot.</li>
<li><div id="crash-replacement-return-damaged-product">Useimmissa tapauksissa vaurioitunutta varustetta ei tarvitse palauttaa, jotta saat korvaavan tuotteen.</div></li>
</ul></div>
$body$),
        ('fr', $body$
<h2>Champ d’application</h2>
<p>Cette politique couvre les accidents ou les dommages dus à une mauvaise utilisation, par exemple lors de sauts ou de chutes, de collisions ou d’impacts contre des pierres.</p>
<h2>Groupe de produits</h2>
<div id="crash-replacement-eligible-products">Cette politique s’applique à toutes les roues et jantes éligibles. Utilisez le filtre de produits sur notre site pour identifier la série à laquelle appartient votre paire de roues.</div>
<h2>Couverture</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">Le remplacement après accident est disponible dans les trois ans suivant la date d’achat.</div></li>
<li><div id="crash-replacement-replacement-discount">Les produits de remplacement sont proposés avec une remise de 10 %.</div></li>
</ul>
<h2>Conditions</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">La politique standard de remplacement après accident est non transférable et s’applique uniquement à l’acheteur initial.</div></li>
<li><div id="crash-replacement-report-replacement-issue">Tout problème concernant le produit de remplacement doit être signalé dans les 7 jours suivant sa réception. Passé ce délai, le dossier sera considéré comme résolu.</div><blockquote><div id="crash-replacement-replacement-warranty">La garantie est calculée à partir de la date d’achat initiale. Le remplacement d’une jante ne réinitialise pas la période de garantie.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Veuillez noter que tous les frais d’expédition, droits de douane, taxes et frais connexes sont à la charge du client.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Procédure de réclamation</h2>
<ul>
<li>Après le dépôt d’une réclamation, notre équipe après-vente vous contactera sous 24 heures pour vérifier les informations.</li>
<li><div id="crash-replacement-return-damaged-product">Dans la plupart des cas, vous n’aurez pas besoin de renvoyer l’équipement endommagé pour recevoir un remplacement.</div></li>
</ul></div>
$body$),
        ('hi', $body$
<h2>दायरा</h2>
<p>इस नीति में दुर्घटना या गलत इस्तेमाल से हुई क्षति शामिल है, जैसे छलांग या गिरना, टक्कर या पत्थर लगना।</p>
<h2>उत्पाद समूह</h2>
<div id="crash-replacement-eligible-products">यह नीति वारंटी के पात्र सभी पहियों और रिम पर लागू होती है। व्हीलसेट की सीरीज़ जानने के लिए वेबसाइट का उत्पाद फ़िल्टर इस्तेमाल करें।</div>
<h2>कवरेज</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">खरीद की तारीख से तीन साल के भीतर दुर्घटना के बाद प्रतिस्थापन उपलब्ध है।</div></li>
<li><div id="crash-replacement-replacement-discount">प्रतिस्थापन उत्पाद 10% छूट पर दिए जाते हैं।</div></li>
</ul>
<h2>शर्तें</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">दुर्घटना के बाद प्रतिस्थापन की मानक नीति हस्तांतरित नहीं की जा सकती और केवल मूल खरीदार पर लागू होती है।</div></li>
<li><div id="crash-replacement-report-replacement-issue">प्रतिस्थापन उत्पाद में समस्या हो तो मिलने के 7 दिनों के भीतर दावा करें। ऐसा न होने पर मामला सुलझा हुआ माना जाएगा।</div><blockquote><div id="crash-replacement-replacement-warranty">वारंटी की गणना मूल खरीद की तारीख से होती है। रिम बदलने पर अवधि दोबारा शुरू नहीं होती।</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">शिपिंग, सीमा शुल्क, कर और अन्य संबंधित लागत ग्राहक को उठानी होगी।</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>दावा प्रक्रिया</h2>
<ul>
<li>दावा जमा करने के 24 घंटों के भीतर हमारी बिक्री-पश्चात टीम जानकारी की पुष्टि के लिए आपसे संपर्क करेगी।</li>
<li><div id="crash-replacement-return-damaged-product">अधिकांश मामलों में प्रतिस्थापन पाने के लिए क्षतिग्रस्त सामान लौटाना ज़रूरी नहीं है।</div></li>
</ul></div>
$body$),
        ('id', $body$
<h2>Cakupan</h2>
<p>Kebijakan ini mencakup kecelakaan atau kerusakan akibat penggunaan yang tidak semestinya, seperti lompatan atau jatuh, tabrakan, maupun benturan batu.</p>
<h2>Kelompok produk</h2>
<div id="crash-replacement-eligible-products">Berlaku untuk semua roda dan pelek yang memenuhi syarat. Gunakan filter produk di situs kami untuk mengetahui seri wheelset Anda.</div>
<h2>Cakupan penggantian</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">Penggantian akibat kecelakaan tersedia dalam waktu tiga tahun sejak tanggal pembelian.</div></li>
<li><div id="crash-replacement-replacement-discount">Produk pengganti ditawarkan dengan diskon 10%.</div></li>
</ul>
<h2>Ketentuan</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">Kebijakan penggantian akibat kecelakaan standar tidak dapat dialihkan dan hanya berlaku bagi pembeli pertama.</div></li>
<li><div id="crash-replacement-report-replacement-issue">Masalah pada produk pengganti harus dilaporkan dalam 7 hari sejak diterima. Jika tidak, kasus akan dianggap selesai.</div><blockquote><div id="crash-replacement-replacement-warranty">Garansi dihitung dari tanggal pembelian awal. Penggantian pelek tidak memulai ulang masa garansi.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Biaya pengiriman, bea masuk, pajak, dan biaya terkait ditanggung pelanggan.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Proses klaim</h2>
<ul>
<li>Setelah klaim diajukan, tim purnajual kami akan menghubungi Anda dalam 24 jam untuk memverifikasi detail.</li>
<li><div id="crash-replacement-return-damaged-product">Dalam kebanyakan kasus, Anda tidak perlu mengembalikan barang yang rusak untuk menerima penggantinya.</div></li>
</ul></div>
$body$),
        ('it', $body$
<h2>Ambito</h2>
<p>Questa politica copre incidenti o danni dovuti a uso improprio, ad esempio salti o cadute, collisioni o urti contro rocce.</p>
<h2>Gruppo di prodotti</h2>
<div id="crash-replacement-eligible-products">Si applica a tutte le ruote e i cerchi idonei. Puoi usare il filtro prodotti sul nostro sito per individuare la serie della tua coppia di ruote.</div>
<h2>Copertura</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">La sostituzione in caso di incidente è disponibile entro tre anni dalla data d’acquisto.</div></li>
<li><div id="crash-replacement-replacement-discount">I prodotti sostitutivi sono offerti con uno sconto del 10%.</div></li>
</ul>
<h2>Condizioni</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">La politica standard di sostituzione per incidente non è trasferibile e si applica solo all’acquirente originale.</div></li>
<li><div id="crash-replacement-report-replacement-issue">Eventuali problemi con il prodotto sostitutivo devono essere segnalati entro 7 giorni dalla ricezione. In caso contrario, la pratica sarà considerata risolta.</div><blockquote><div id="crash-replacement-replacement-warranty">La garanzia decorre dalla data d’acquisto originale e non riparte dopo la sostituzione del cerchio.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Le spese di spedizione, i dazi, le imposte e i costi correlati sono a carico del cliente.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Procedura di reclamo</h2>
<ul>
<li>Dopo l’invio della richiesta, il nostro team di assistenza post-vendita ti contatterà entro 24 ore per verificare i dettagli.</li>
<li><div id="crash-replacement-return-damaged-product">Nella maggior parte dei casi, per ricevere la sostituzione non sarà necessario restituire l’attrezzatura danneggiata.</div></li>
</ul></div>
$body$),
        ('ja', $body$
<h2>適用範囲</h2>
<p>このポリシーは、ジャンプや転倒、衝突、石への衝撃などの事故や誤使用による損傷を対象とします。</p>
<h2>製品グループ</h2>
<div id="crash-replacement-eligible-products">保証対象となるホイールとリムに適用されます。ウェブサイトの商品フィルターで、お使いのホイールセットのシリーズを確認できます。</div>
<h2>補償内容</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">購入日から3年以内は事故後の交換を申請できます。</div></li>
<li><div id="crash-replacement-replacement-discount">交換品は10%割引でご提供します。</div></li>
</ul>
<h2>条件</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">標準の事故後交換制度は譲渡できず、最初の購入者にのみ適用されます。</div></li>
<li><div id="crash-replacement-report-replacement-issue">交換品に問題がある場合は、受領後7日以内に申請してください。期限を過ぎると、対応済みとして扱われます。</div><blockquote><div id="crash-replacement-replacement-warranty">保証期間は最初の購入日を基準とします。リム交換後も保証期間はリセットされません。</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">送料、関税、税金、その他関連費用はお客様のご負担となります。</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>申請手順</h2>
<ul>
<li>申請を受け付けてから24時間以内に、アフターサービス担当者が内容確認のためにご連絡します。</li>
<li><div id="crash-replacement-return-damaged-product">ほとんどの場合、交換品を受け取る際に破損品を返送する必要はありません。</div></li>
</ul></div>
$body$),
        ('ko', $body$
<h2>적용 범위</h2>
<p>이 정책은 점프나 낙상, 충돌, 바위 충격 등 사고 또는 오용으로 인한 손상을 다룹니다.</p>
<h2>제품 그룹</h2>
<div id="crash-replacement-eligible-products">보증 대상인 모든 휠과 림에 적용됩니다. 웹사이트의 제품 필터로 휠셋 시리즈를 확인하세요.</div>
<h2>보장 내용</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">구매 후 3년 이내에 사고 후 교체를 신청할 수 있습니다.</div></li>
<li><div id="crash-replacement-replacement-discount">교체 제품은 10% 할인된 가격으로 제공됩니다.</div></li>
</ul>
<h2>조건</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">표준 사고 후 교체 정책은 양도할 수 없으며 최초 구매자에게만 적용됩니다.</div></li>
<li><div id="crash-replacement-report-replacement-issue">교체 제품에 문제가 있으면 수령 후 7일 이내에 신고해야 합니다. 이 기간이 지나면 처리가 완료된 것으로 간주됩니다.</div><blockquote><div id="crash-replacement-replacement-warranty">보증 기간은 최초 구매일부터 계산되며 림 교체 후 다시 시작되지 않습니다.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">배송비, 관세, 세금 및 관련 비용은 고객 부담입니다.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>청구 절차</h2>
<ul>
<li>청구서를 제출하면 사후 지원팀이 세부 정보를 확인하기 위해 24시간 이내에 연락합니다.</li>
<li><div id="crash-replacement-return-damaged-product">대부분의 경우 교체품을 받기 위해 파손된 장비를 반송할 필요가 없습니다.</div></li>
</ul></div>
$body$),
        ('ms', $body$
<h2>Skop</h2>
<p>Polisi ini meliputi kemalangan atau kerosakan akibat penyalahgunaan, seperti lompatan atau jatuh, perlanggaran atau hentaman batu.</p>
<h2>Kumpulan produk</h2>
<div id="crash-replacement-eligible-products">Terpakai kepada semua roda dan rim yang memenuhi syarat. Gunakan penapis produk pada laman web kami untuk mengenal pasti siri set roda anda.</div>
<h2>Perlindungan</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">Penggantian akibat kemalangan tersedia dalam tempoh tiga tahun dari tarikh pembelian.</div></li>
<li><div id="crash-replacement-replacement-discount">Produk gantian ditawarkan dengan diskaun 10%.</div></li>
</ul>
<h2>Syarat</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">Polisi standard penggantian akibat kemalangan tidak boleh dipindah milik dan hanya terpakai kepada pembeli asal.</div></li>
<li><div id="crash-replacement-report-replacement-issue">Masalah produk gantian mesti dilaporkan dalam masa 7 hari selepas penerimaan. Jika tidak, kes akan dianggap selesai.</div><blockquote><div id="crash-replacement-replacement-warranty">Tempoh waranti dikira dari tarikh pembelian asal. Penggantian rim tidak memulakan semula tempoh waranti.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Kos penghantaran, duti, cukai dan kos berkaitan ditanggung oleh pelanggan.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Proses tuntutan</h2>
<ul>
<li>Selepas tuntutan dihantar, pasukan selepas jualan kami akan menghubungi anda dalam masa 24 jam untuk mengesahkan butiran.</li>
<li><div id="crash-replacement-return-damaged-product">Dalam kebanyakan kes, anda tidak perlu memulangkan peralatan yang rosak untuk menerima penggantian.</div></li>
</ul></div>
$body$),
        ('nl', $body$
<h2>Toepassingsgebied</h2>
<p>Dit beleid geldt voor ongevallen of schade door verkeerd gebruik, bijvoorbeeld bij sprongen of valpartijen, botsingen of steenslag.</p>
<h2>Productgroep</h2>
<div id="crash-replacement-eligible-products">Geldt voor alle in aanmerking komende wielen en velgen. Met het productfilter op onze website kun je zien tot welke serie je wielset behoort.</div>
<h2>Dekking</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">Vervanging na een ongeval is mogelijk binnen drie jaar na de aankoopdatum.</div></li>
<li><div id="crash-replacement-replacement-discount">Vervangende producten worden aangeboden met 10% korting.</div></li>
</ul>
<h2>Voorwaarden</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">De standaardregeling voor vervanging na een ongeval is niet overdraagbaar en geldt alleen voor de oorspronkelijke koper.</div></li>
<li><div id="crash-replacement-report-replacement-issue">Problemen met het vervangende product moeten binnen 7 dagen na ontvangst worden gemeld. Daarna wordt de zaak als afgehandeld beschouwd.</div><blockquote><div id="crash-replacement-replacement-warranty">De garantieperiode wordt berekend vanaf de oorspronkelijke aankoopdatum en begint na vervanging van een velg niet opnieuw.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Verzendkosten, invoerrechten, belastingen en bijkomende kosten zijn voor rekening van de klant.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Claimprocedure</h2>
<ul>
<li>Na het indienen van een claim neemt onze klantenservice binnen 24 uur contact met je op om de gegevens te controleren.</li>
<li><div id="crash-replacement-return-damaged-product">Meestal hoef je de beschadigde uitrusting niet terug te sturen om een vervanging te ontvangen.</div></li>
</ul></div>
$body$),
        ('pt', $body$
<h2>Aplicação da política</h2>
<p>Esta política abrange acidentes ou danos por utilização indevida, como saltos ou quedas, colisões ou impactos com pedras.</p>
<h2>Grupo de produtos</h2>
<div id="crash-replacement-eligible-products">Aplica-se a todas as rodas e aos aros elegíveis. Pode utilizar o filtro de produtos do nosso site para identificar a série do seu conjunto de rodas.</div>
<h2>Cobertura</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">A substituição em caso de acidente está disponível nos três anos seguintes à data de compra.</div></li>
<li><div id="crash-replacement-replacement-discount">Os produtos de substituição são disponibilizados com um desconto de 10%.</div></li>
</ul>
<h2>Condições</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">A política padrão de substituição em caso de acidente é intransmissível e aplica-se apenas ao comprador original.</div></li>
<li><div id="crash-replacement-report-replacement-issue">Qualquer problema com o produto de substituição deve ser comunicado nos 7 dias seguintes à receção. Caso contrário, o caso será considerado resolvido.</div><blockquote><div id="crash-replacement-replacement-warranty">A garantia é calculada desde a data de compra original. A substituição de um aro não reinicia o prazo da garantia.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Os portes, direitos aduaneiros, impostos e custos relacionados ficam a cargo do cliente.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Processo de reclamação</h2>
<ul>
<li>Após a apresentação de um pedido, a nossa equipa de pós-venda irá contactá-lo no prazo de 24 horas para confirmar os detalhes.</li>
<li><div id="crash-replacement-return-damaged-product">Na maioria dos casos, não terá de devolver o equipamento danificado para receber uma substituição.</div></li>
</ul></div>
$body$),
        ('ru', $body$
<h2>Область действия</h2>
<p>Политика распространяется на аварии и повреждения вследствие неправильного использования, например прыжков, падений, столкновений или ударов камней.</p>
<h2>Группа товаров</h2>
<div id="crash-replacement-eligible-products">Политика распространяется на все колёса и ободья, отвечающие условиям. Используйте фильтр товаров на нашем сайте, чтобы определить серию вашей пары колёс.</div>
<h2>Покрытие</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">Замена после аварии доступна в течение трёх лет с даты покупки.</div></li>
<li><div id="crash-replacement-replacement-discount">Товары на замену предлагаются со скидкой 10%.</div></li>
</ul>
<h2>Условия</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">Стандартная программа замены после аварии не передаётся другому лицу и действует только для первоначального покупателя.</div></li>
<li><div id="crash-replacement-report-replacement-issue">О проблемах с заменённым товаром необходимо сообщить в течение 7 дней с момента получения, иначе обращение будет считаться закрытым.</div><blockquote><div id="crash-replacement-replacement-warranty">Срок гарантии рассчитывается с даты первоначальной покупки. После замены обода он не начинается заново.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Все расходы на доставку, пошлины, налоги и сопутствующие затраты оплачивает покупатель.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Порядок подачи претензии</h2>
<ul>
<li>После подачи обращения наша служба поддержки свяжется с вами в течение 24 часов для проверки сведений.</li>
<li><div id="crash-replacement-return-damaged-product">В большинстве случаев для получения замены не нужно возвращать повреждённый товар.</div></li>
</ul></div>
$body$),
        ('sv', $body$
<h2>Omfattning</h2>
<p>Villkoren omfattar olyckor eller skador på grund av felanvändning, till exempel hopp, fall, kollisioner eller stenskott.</p>
<h2>Produktgrupp</h2>
<div id="crash-replacement-eligible-products">Gäller alla hjul och fälgar som uppfyller kraven. Använd produktfiltret på vår webbplats för att se vilken serie ditt hjulset tillhör.</div>
<h2>Ersättning</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">Ersättning efter olycka kan begäras inom tre år från inköpsdatumet.</div></li>
<li><div id="crash-replacement-replacement-discount">Ersättningsprodukter erbjuds med 10 % rabatt.</div></li>
</ul>
<h2>Villkor</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">Standardvillkoren för ersättning efter olycka kan inte överlåtas och gäller endast den ursprungliga köparen.</div></li>
<li><div id="crash-replacement-report-replacement-issue">Problem med ersättningsprodukten måste anmälas inom 7 dagar efter mottagandet. Annars betraktas ärendet som avslutat.</div><blockquote><div id="crash-replacement-replacement-warranty">Garantitiden beräknas från det ursprungliga inköpsdatumet. Byte av fälg startar inte om garantitiden.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Kunden betalar frakt, tull, skatter och relaterade kostnader.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Så går reklamationen till</h2>
<ul>
<li>Efter att du har skickat in ett ärende kontaktar vårt kundtjänstteam dig inom 24 timmar för att kontrollera uppgifterna.</li>
<li><div id="crash-replacement-return-damaged-product">I de flesta fall behöver du inte returnera den skadade utrustningen för att få en ersättningsprodukt.</div></li>
</ul></div>
$body$),
        ('th', $body$
<h2>ขอบเขต</h2>
<p>นโยบายนี้ครอบคลุมอุบัติเหตุหรือความเสียหายจากการใช้งานผิดวิธี เช่น การกระโดดหรือล้ม การชน หรือการกระแทกกับหิน</p>
<h2>กลุ่มสินค้า</h2>
<div id="crash-replacement-eligible-products">ใช้กับล้อและขอบล้อที่เข้าเงื่อนไขทั้งหมด ใช้ตัวกรองสินค้าบนเว็บไซต์เพื่อดูว่าชุดล้อของคุณอยู่ในซีรีส์ใด</div>
<h2>ความคุ้มครอง</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">สามารถขอเปลี่ยนสินค้าหลังเกิดอุบัติเหตุได้ภายในสามปีนับจากวันที่ซื้อ</div></li>
<li><div id="crash-replacement-replacement-discount">สินค้าทดแทนมีส่วนลด 10%</div></li>
</ul>
<h2>เงื่อนไข</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">นโยบายเปลี่ยนสินค้าหลังเกิดอุบัติเหตุมาตรฐานโอนสิทธิ์ไม่ได้และใช้กับผู้ซื้อเดิมเท่านั้น</div></li>
<li><div id="crash-replacement-report-replacement-issue">ต้องแจ้งปัญหาของสินค้าทดแทนภายใน 7 วันหลังได้รับสินค้า มิฉะนั้นจะถือว่าปิดเรื่องแล้ว</div><blockquote><div id="crash-replacement-replacement-warranty">คำนวณระยะรับประกันจากวันที่ซื้อครั้งแรก การเปลี่ยนขอบล้อจะไม่เริ่มนับระยะใหม่</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">ลูกค้ารับผิดชอบค่าจัดส่ง อากร ภาษี และค่าใช้จ่ายอื่นที่เกี่ยวข้อง</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>ขั้นตอนการเคลม</h2>
<ul>
<li>หลังจากส่งคำร้องแล้ว ทีมบริการหลังการขายจะติดต่อกลับภายใน 24 ชั่วโมงเพื่อตรวจสอบรายละเอียด</li>
<li><div id="crash-replacement-return-damaged-product">โดยส่วนใหญ่ไม่จำเป็นต้องส่งอุปกรณ์ที่เสียหายคืนเพื่อรับสินค้าทดแทน</div></li>
</ul></div>
$body$),
        ('tr', $body$
<h2>Kapsam</h2>
<p>Bu politika, atlama veya düşme, çarpışma ya da taşa çarpma gibi kazaları veya yanlış kullanımdan doğan hasarları kapsar.</p>
<h2>Ürün grubu</h2>
<div id="crash-replacement-eligible-products">Koşulları karşılayan tüm tekerlek ve jantlar için geçerlidir. Tekerlek setinizin serisini bulmak için web sitemizdeki ürün filtresini kullanabilirsiniz.</div>
<h2>Kapsam</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">Satın alma tarihinden itibaren üç yıl içinde kaza sonrası değişim talep edilebilir.</div></li>
<li><div id="crash-replacement-replacement-discount">Yedek ürünler %10 indirimle sunulur.</div></li>
</ul>
<h2>Koşullar</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">Standart kaza sonrası değişim politikası devredilemez ve yalnızca ilk alıcı için geçerlidir.</div></li>
<li><div id="crash-replacement-report-replacement-issue">Yedek üründe sorun varsa teslim aldıktan sonraki 7 gün içinde bildirim yapılmalıdır. Aksi durumda dosya çözümlenmiş sayılır.</div><blockquote><div id="crash-replacement-replacement-warranty">Garanti ilk satın alma tarihinden itibaren hesaplanır. Jant değişimi garanti süresini yeniden başlatmaz.</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">Gönderim ücretleri, gümrük vergileri, diğer vergiler ve ilgili masraflar müşteriye aittir.</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>Talep süreci</h2>
<ul>
<li>Talep gönderildikten sonra satış sonrası ekibimiz ayrıntıları doğrulamak için 24 saat içinde sizinle iletişime geçer.</li>
<li><div id="crash-replacement-return-damaged-product">Çoğu durumda yedek ürün alabilmek için hasarlı ürünü geri göndermeniz gerekmez.</div></li>
</ul></div>
$body$),
        ('zh_cn', $body$
<h2>适用范围</h2>
<p>本政策涵盖意外撞车或误用，例如跳跃或摔落、碰撞以及撞击岩石等情况。</p>
<h2>适用产品组</h2>
<div id="crash-replacement-eligible-products">适用于所有符合条件的轮组/轮圈。您可以使用网站上的产品筛选器，确认您的轮组所属系列。</div>
<h2>保障内容</h2>
<ul>
<li><div id="crash-replacement-claim-deadline">自购买日起 3 年内可申请撞车替换。</div></li>
<li><div id="crash-replacement-replacement-discount">替换产品可享受 10% 折扣。</div></li>
</ul>
<h2>申请条件</h2>
<ol>
<li><div id="crash-replacement-secondhand-purchase">标准撞车替换政策不可转让，仅适用于原始购买者。</div></li>
<li><div id="crash-replacement-report-replacement-issue">替换产品出现任何问题，必须在签收后 7 天内提交申请，否则将视为案件已解决。</div><blockquote><div id="crash-replacement-replacement-warranty">质保期限从原始购买日期起计算。更换轮圈后，质保期不会重新开始计算。</div></blockquote></li>
<li><div id="crash-replacement-shipping-and-taxes">请注意，所有运输费、关税、税费及相关费用均由客户承担。</div></li>
</ol>
<div id="crash-replacement-claim-process"><h2>申请流程</h2>
<ul>
<li>提交申请后，我们的售后团队将在 24 小时内联系您核实详情。</li>
<li><div id="crash-replacement-return-damaged-product">在大多数情况下，您无需退回损坏的设备即可获得替换产品。</div></li>
</ul></div>
$body$))
INSERT INTO settings (key, value, type, locale, "group", is_public, description, created_at, updated_at)
SELECT 'accidental_damage_crash_replacement_policy',
       json_build_object('sections', json_build_array(json_build_object(
           'id', 'policy-body', 'title', '', 'body', trim(BOTH E'\n' FROM body)
       )))::text,
       'json', locale, 'accidental_damage_crash_replacement', FALSE,
       'Editable accidental damage and crash replacement policy content', NOW(), NOW()
FROM localized_drafts
ON CONFLICT (key, locale) DO NOTHING;
