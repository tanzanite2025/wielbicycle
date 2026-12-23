-- GORM includes this field on message inserts. SQL-only installations created
-- by migration 007 can lack it even after the read-cursor migration (491).
ALTER TABLE ticket_messages ADD COLUMN IF NOT EXISTS is_read BOOLEAN NOT NULL DEFAULT FALSE;

-- One editable, unscoped welcome rule per storefront language. A disabled
-- administrator rule also owns its locale and must stay disabled.
WITH welcome_copy (locale, greeting, wheelset_question, wheelset_answer, rim_question, rim_answer,
                   tire_question, tire_answer, warranty_question, warranty_answer) AS (
    VALUES
    (
        'en',
        'Welcome to WIEL! How can we help? We’ll reply as soon as we can. Thanks for your patience.',
        'How do I choose a wheelset?',
        'Start with the terrain you ride and what you want to improve. Check the wheel size, brakes, axles and cassette. Send us your bike model and budget if you’d like help narrowing it down.',
        'How do I choose a rim?',
        'Match the wheel diameter, brake type and hub spoke count. Choose the internal rim width for your tires and the rim depth for your riding conditions.',
        'How do I choose tires?',
        'Check that the tire fits the rim diameter, internal width and bead design, then check frame and fork clearance. Slick tread suits smooth roads. More pronounced tread helps on loose surfaces.',
        'How long is the warranty?',
        'Eligible wheelsets and rims come with a five-year standard warranty from the date of purchase. Some products offer a lifetime option. Send us your model or order number and we can confirm your coverage.'
    ),
    (
        'zh_cn',
        '欢迎光临 WIEL！请问有什么可以帮您？我们会尽快回复，感谢您的耐心等待。',
        '如何选择适合我的轮组？',
        '先看您常骑的路况和想改善的地方，再确认轮径、刹车类型、车轴和飞轮是否匹配。告诉我们您的车型和预算，我们可以帮您挑选。',
        '我该如何选择车圈？',
        '先确认轮径、刹车类型和花鼓孔数，再根据外胎宽度选圈内宽，根据骑行路况选框高。',
        '我该如何选择外胎？',
        '先确认外胎与车圈的直径、内宽和胎唇类型兼容，再检查车架和前叉的间隙。光滑路面可选光头胎，松散路面适合抓地力更强的胎纹。',
        '售后保修期是多久？',
        '符合条件的轮组和车圈自购买日起享有 5 年标准质保。部分产品可选终身质保。您可以发来产品型号或订单号，我们帮您确认。'
    ),
    (
        'fr',
        'Bienvenue chez WIEL ! Comment pouvons-nous vous aider ? Nous vous répondrons dès que possible. Merci de votre patience.',
        'Comment choisir une paire de roues ?',
        'Partez de vos parcours habituels et de ce que vous souhaitez améliorer. Vérifiez le diamètre des roues, les freins, les axes et la cassette. Indiquez-nous le modèle de votre vélo et votre budget pour un conseil.',
        'Comment choisir une jante ?',
        'Vérifiez le diamètre, le type de frein et le nombre de trous du moyeu. Choisissez la largeur interne selon vos pneus et la hauteur de jante selon vos parcours.',
        'Comment choisir mes pneus ?',
        'Vérifiez la compatibilité avec le diamètre, la largeur interne et le profil de la jante, puis le dégagement du cadre et de la fourche. Préférez un pneu lisse sur route et un profil plus marqué sur terrain meuble.',
        'Quelle est la durée de la garantie ?',
        'Les roues et jantes éligibles bénéficient d’une garantie standard de cinq ans à compter de l’achat. Certains produits proposent une garantie à vie en option. Communiquez-nous le modèle ou le numéro de commande pour vérifier votre couverture.'
    ),
    (
        'de',
        'Willkommen bei WIEL! Wie können wir Ihnen helfen? Wir antworten so bald wie möglich. Vielen Dank für Ihre Geduld.',
        'Wie wähle ich einen Laufradsatz aus?',
        'Berücksichtigen Sie, wo Sie fahren und was Sie verbessern möchten. Prüfen Sie Laufradgröße, Bremssystem, Achsen und Kassette. Mit Ihrem Fahrradmodell und Budget können wir die Auswahl eingrenzen.',
        'Wie wähle ich eine Felge aus?',
        'Durchmesser, Bremssystem und Lochzahl der Nabe müssen passen. Wählen Sie die Maulweite passend zur Reifenbreite und die Felgenhöhe passend zu Ihren Strecken.',
        'Wie wähle ich die richtigen Reifen aus?',
        'Prüfen Sie Felgendurchmesser, Maulweite, Felgenprofil und den Platz in Rahmen und Gabel. Auf glattem Asphalt eignen sich Slicks, auf losem Untergrund hilft mehr Profil.',
        'Wie lange gilt die Garantie?',
        'Für die abgedeckten Laufradsätze und Felgen gilt ab Kauf eine fünfjährige Standardgarantie. Für manche Produkte ist eine lebenslange Garantie wählbar. Mit Modell oder Bestellnummer prüfen wir Ihren Garantieumfang.'
    ),
    (
        'es',
        '¡Te damos la bienvenida a WIEL! ¿En qué podemos ayudarte? Te responderemos lo antes posible. Gracias por tu paciencia.',
        '¿Cómo elijo un juego de ruedas?',
        'Piensa en el terreno por el que ruedas y en lo que quieres mejorar. Comprueba el tamaño de las ruedas, los frenos, los ejes y el casete. Dinos el modelo de tu bici y tu presupuesto para que podamos orientarte.',
        '¿Cómo elijo una llanta?',
        'Comprueba el diámetro, el tipo de freno y el número de orificios del buje. Elige el ancho interno según la cubierta y la altura del perfil según tus recorridos.',
        '¿Cómo elijo las cubiertas?',
        'Comprueba que la cubierta sea compatible con el diámetro, el ancho interno y el perfil de la llanta, y que quede espacio en el cuadro y la horquilla. En asfalto liso van bien las cubiertas lisas. En terreno suelto conviene más dibujo.',
        '¿Cuánto dura la garantía?',
        'Los juegos de ruedas y las llantas que cumplen los requisitos tienen cinco años de garantía estándar desde la compra. Algunos productos ofrecen garantía de por vida opcional. Envíanos el modelo o el número de pedido y comprobaremos tu cobertura.'
    ),
    (
        'ja',
        'WIELへようこそ！どのようなご用件でしょうか。できるだけ早くお返事しますので、少々お待ちください。',
        'ホイールセットはどのように選べばよいですか？',
        'よく走る路面と改善したい点を考え、ホイール径、ブレーキ、アクスル、カセットの規格を確認してください。車種とご予算をお知らせいただければ、候補をご案内します。',
        'リムはどのように選べばよいですか？',
        'リム径、ブレーキの種類、ハブのスポーク穴数を確認してください。リム内幅はタイヤ幅に、リム高は走行条件に合わせて選びます。',
        'タイヤはどのように選べばよいですか？',
        'リム径、リム内幅、リムのビード部の形状に適合するか、フレームやフォークに十分な隙間があるかを確認してください。滑らかな舗装路にはスリックタイヤ、砂利道には凹凸のあるトレッドが向いています。',
        '保証期間はどれくらいですか？',
        '対象のホイールセットとリムの標準保証は購入日から5年間です。一部の製品では生涯保証も選べます。モデル名または注文番号をお知らせいただければ、保証内容を確認します。'
    ),
    (
        'ko',
        'WIEL에 오신 것을 환영합니다! 무엇을 도와드릴까요? 최대한 빨리 답변드리겠습니다. 기다려 주셔서 감사합니다.',
        '휠셋은 어떻게 고르나요?',
        '주로 타는 노면과 개선하고 싶은 점을 먼저 생각해 보세요. 휠 크기, 브레이크, 액슬, 카세트 규격을 확인하고 자전거 모델과 예산을 알려 주시면 선택을 도와드리겠습니다.',
        '림은 어떻게 고르나요?',
        '림 지름, 브레이크 방식, 허브의 스포크 홀 수를 확인하세요. 림 내폭은 타이어 폭에, 림 높이는 주행 환경에 맞춰 선택하세요.',
        '타이어는 어떻게 고르나요?',
        '타이어가 림 지름, 내폭, 비드 구조와 호환되는지 확인하고 프레임과 포크의 여유 공간도 살펴보세요. 매끈한 포장도로에는 슬릭 타이어가, 자갈길에는 트레드가 뚜렷한 타이어가 적합합니다.',
        '보증 기간은 얼마나 되나요?',
        '보증 대상 휠셋과 림에는 구매일로부터 5년간 기본 보증이 적용됩니다. 일부 제품은 평생 보증을 선택할 수 있습니다. 모델명이나 주문 번호를 알려 주시면 보증 내용을 확인해 드리겠습니다.'
    ),
    (
        'it',
        'Benvenuti da WIEL! Come possiamo aiutarvi? Risponderemo il prima possibile. Grazie per la pazienza.',
        'Come scelgo una coppia di ruote?',
        'Parti dal terreno su cui pedali e da ciò che vuoi migliorare. Verifica diametro delle ruote, freni, perni e cassetta. Indicaci il modello della bici e il budget per un consiglio.',
        'Come scelgo il cerchio?',
        'Controlla diametro, tipo di freno e numero di fori del mozzo. Scegli la larghezza interna in base agli pneumatici e l’altezza del cerchio in base ai tuoi percorsi.',
        'Come scelgo gli pneumatici?',
        'Verifica la compatibilità con diametro, larghezza interna e profilo del cerchio, poi lo spazio nel telaio e nella forcella. Su asfalto liscio va bene un battistrada liscio, mentre sui fondi smossi serve più scolpitura.',
        'Quanto dura la garanzia?',
        'Le ruote e i cerchi idonei hanno una garanzia standard di cinque anni dalla data di acquisto. Per alcuni prodotti è disponibile una garanzia a vita opzionale. Inviaci il modello o il numero d’ordine per verificare la copertura.'
    ),
    (
        'pt',
        'Bem-vindo à WIEL! Como podemos ajudar? Responderemos assim que possível. Agradecemos a sua paciência.',
        'Como escolher um par de rodas?',
        'Pense no terreno em que pedala e no que quer melhorar. Verifique o tamanho das rodas, os travões, os eixos e a cassete. Diga-nos o modelo da bicicleta e o seu orçamento para o ajudarmos a escolher.',
        'Como escolher um aro?',
        'Verifique o diâmetro, o tipo de travão e o número de furos do cubo. Escolha a largura interna em função dos pneus e a altura do aro de acordo com os seus percursos.',
        'Como escolher os pneus?',
        'Verifique a compatibilidade com o diâmetro, a largura interna e o perfil do aro, bem como a folga no quadro e na forqueta. Pneus lisos são adequados para asfalto liso. Em terreno solto, prefira um piso com mais relevo.',
        'Qual é a duração da garantia?',
        'Os pares de rodas e aros abrangidos têm uma garantia standard de cinco anos a contar da data de compra. Alguns produtos permitem optar por uma garantia vitalícia. Envie-nos o modelo ou o número da encomenda para confirmarmos a sua cobertura.'
    ),
    (
        'ru',
        'Добро пожаловать в WIEL! Чем мы можем помочь? Мы ответим как можно скорее. Спасибо за терпение.',
        'Как выбрать комплект колёс?',
        'Учитывайте, по каким дорогам вы ездите и что хотите улучшить. Проверьте размер колёс, тип тормозов, оси и кассету. Сообщите модель велосипеда и бюджет, и мы поможем с выбором.',
        'Как выбрать обод?',
        'Сверьте диаметр, тип тормозов и число отверстий под спицы во втулке. Внутреннюю ширину обода подбирайте под покрышку, а высоту профиля — под условия езды.',
        'Как выбрать покрышки?',
        'Проверьте совместимость покрышки с диаметром, внутренней шириной и профилем обода, а также зазоры в раме и вилке. Для гладкого асфальта подойдут слики, для рыхлого грунта — более выраженный протектор.',
        'Сколько действует гарантия?',
        'Стандартная гарантия на комплекты колёс и обода, подпадающие под условия программы, действует пять лет с даты покупки. Для некоторых моделей доступна пожизненная гарантия. Пришлите модель или номер заказа, и мы уточним условия.'
    ),
    (
        'ar',
        'أهلًا بك في WIEL! كيف يمكننا مساعدتك؟ سنرد في أقرب وقت ممكن. شكرًا لصبرك.',
        'كيف أختار طقم العجلات؟',
        'ضع في الحسبان نوع الطرق التي تركب عليها وما تود تحسينه. تحقق من مقاس العجلات ونوع المكابح والمحاور ومجموعة التروس الخلفية. أرسل لنا طراز دراجتك وميزانيتك لنساعدك في الاختيار.',
        'كيف أختار جنط العجلة؟',
        'تحقق من القطر ونوع المكابح وعدد ثقوب الأسلاك في محور العجلة. اختر العرض الداخلي للجنط بما يلائم الإطار، وارتفاع الجنط بما يناسب مساراتك.',
        'كيف أختار الإطارات الخارجية؟',
        'تأكد من توافق الإطار مع قطر الجنط وعرضه الداخلي وشكل حافته، ومن وجود خلوص كافٍ في هيكل الدراجة والشوكة. تناسب الإطارات الملساء الطرق المعبّدة الناعمة، بينما تساعد النقشة الأعمق على التماسك فوق الحصى.',
        'ما مدة الضمان؟',
        'يسري الضمان القياسي لأطقم العجلات والجنوط المشمولة لمدة خمس سنوات من تاريخ الشراء. يتوفر خيار الضمان مدى الحياة لبعض المنتجات. أرسل لنا طراز المنتج أو رقم الطلب لنتحقق من تغطيتك.'
    ),
    (
        'nl',
        'Welkom bij WIEL! Waarmee kunnen we je helpen? We antwoorden zo snel mogelijk. Bedankt voor je geduld.',
        'Hoe kies ik een wielset?',
        'Bedenk waar je rijdt en wat je wilt verbeteren. Controleer de wielmaat, remmen, assen en cassette. Geef ons je fietsmodel en budget door, dan helpen we je kiezen.',
        'Hoe kies ik een velg?',
        'Controleer de diameter, het remtype en het aantal spaakgaten in de naaf. Stem de binnenbreedte af op je banden en de velghoogte op je ritten.',
        'Hoe kies ik buitenbanden?',
        'Controleer of de band past bij de diameter, binnenbreedte en het profiel van de velg. Kijk ook naar de ruimte in frame en vork. Een glad loopvlak past bij asfalt, meer profiel geeft grip op losse ondergrond.',
        'Hoe lang geldt de garantie?',
        'Voor wielsets en velgen die onder de regeling vallen, geldt een standaardgarantie van vijf jaar vanaf de aankoop. Bij sommige producten kun je kiezen voor levenslange garantie. Met je model of bestelnummer kunnen we je dekking nagaan.'
    ),
    (
        'tr',
        'WIEL’e hoş geldiniz! Size nasıl yardımcı olabiliriz? En kısa sürede yanıt vereceğiz. Beklediğiniz için teşekkür ederiz.',
        'Tekerlek setini nasıl seçmeliyim?',
        'Sürdüğünüz yolları ve neyi iyileştirmek istediğinizi düşünün. Tekerlek ölçüsünü, frenleri, aksları ve rubleyi kontrol edin. Bisiklet modelinizi ve bütçenizi paylaşırsanız seçimde yardımcı olabiliriz.',
        'Jant çemberini nasıl seçmeliyim?',
        'Çapı, fren tipini ve göbekteki tel deliği sayısını kontrol edin. Çemberin iç genişliğini lastiğe, profil yüksekliğini ise sürüş koşullarınıza göre seçin.',
        'Dış lastiği nasıl seçmeliyim?',
        'Lastiğin jant çapı, iç genişliği ve kenar profiliyle uyumlu olduğunu, kadro ve maşada yeterli boşluk bulunduğunu kontrol edin. Düz asfaltta desensiz lastikler, gevşek zeminde ise daha belirgin dişler işe yarar.',
        'Garanti süresi ne kadar?',
        'Kapsama giren tekerlek setleri ve jant çemberleri satın alma tarihinden itibaren beş yıl standart garantilidir. Bazı ürünlerde ömür boyu garanti seçeneği vardır. Modeli veya sipariş numaranızı gönderirseniz kapsamı kontrol edebiliriz.'
    ),
    (
        'id',
        'Selamat datang di WIEL! Ada yang bisa kami bantu? Kami akan membalas secepatnya. Terima kasih sudah menunggu.',
        'Bagaimana cara memilih wheelset?',
        'Pertimbangkan medan yang sering Anda lalui dan apa yang ingin ditingkatkan. Periksa ukuran roda, rem, as roda, dan kaset. Beri tahu kami model sepeda dan anggaran Anda agar kami bisa membantu memilih.',
        'Bagaimana cara memilih pelek?',
        'Periksa diameter, jenis rem, dan jumlah lubang jari-jari pada hub. Sesuaikan lebar dalam pelek dengan ban dan tinggi profil pelek dengan kondisi rute Anda.',
        'Bagaimana cara memilih ban luar?',
        'Pastikan ban sesuai dengan diameter, lebar dalam, dan profil bibir pelek. Periksa juga ruang pada rangka dan garpu. Ban licin cocok untuk aspal mulus, sedangkan tapak yang lebih menonjol membantu di permukaan berkerikil.',
        'Berapa lama masa garansinya?',
        'Wheelset dan pelek yang memenuhi syarat mendapat garansi standar lima tahun sejak tanggal pembelian. Beberapa produk menawarkan opsi garansi seumur hidup. Kirimkan model atau nomor pesanan Anda untuk memeriksa cakupannya.'
    ),
    (
        'th',
        'ยินดีต้อนรับสู่ WIEL! มีอะไรให้เราช่วยไหมคะ เราจะตอบกลับโดยเร็วที่สุด ขอบคุณที่รอค่ะ',
        'ควรเลือกชุดล้ออย่างไร?',
        'เริ่มจากเส้นทางที่ขี่เป็นประจำและสิ่งที่อยากปรับปรุง แล้วตรวจสอบขนาดล้อ ระบบเบรก แกนล้อ และเฟืองหลัง แจ้งรุ่นจักรยานและงบประมาณให้เราช่วยเลือกได้ค่ะ',
        'ควรเลือกขอบล้ออย่างไร?',
        'ตรวจสอบเส้นผ่านศูนย์กลาง ประเภทเบรก และจำนวนรูซี่ลวดที่ดุม เลือกความกว้างด้านในของขอบล้อให้เหมาะกับยาง และเลือกความสูงของขอบล้อตามเส้นทางที่ขี่',
        'ควรเลือกยางนอกอย่างไร?',
        'ตรวจสอบว่ายางเข้ากับเส้นผ่านศูนย์กลาง ความกว้างด้านใน และรูปทรงขอบล้อ รวมทั้งมีระยะห่างจากเฟรมและตะเกียบเพียงพอ ยางหน้าเรียบเหมาะกับถนนเรียบ ส่วนดอกยางที่ชัดขึ้นช่วยยึดเกาะบนพื้นกรวด',
        'รับประกันนานเท่าไร?',
        'ชุดล้อและขอบล้อที่เข้าเงื่อนไขมีการรับประกันมาตรฐาน 5 ปีนับจากวันที่ซื้อ สินค้าบางรุ่นเลือกการรับประกันตลอดอายุการใช้งานได้ ส่งชื่อรุ่นหรือหมายเลขคำสั่งซื้อมาให้เราตรวจสอบสิทธิ์ได้ค่ะ'
    ),
    (
        'sv',
        'Välkommen till WIEL! Vad kan vi hjälpa dig med? Vi svarar så snart vi kan. Tack för ditt tålamod.',
        'Hur väljer jag ett hjulset?',
        'Utgå från underlaget du cyklar på och vad du vill förbättra. Kontrollera hjulstorlek, bromsar, axlar och kassett. Skicka din cykelmodell och budget så hjälper vi dig att välja.',
        'Hur väljer jag fälg?',
        'Kontrollera diameter, bromstyp och antalet ekerhål i navet. Välj invändig fälgbredd efter däcken och fälghöjd efter dina rundor.',
        'Hur väljer jag däck?',
        'Kontrollera att däcket passar fälgens diameter, innerbredd och kantprofil och att det får plats i ram och gaffel. Släta däck passar på jämn asfalt. På löst underlag ger ett grövre mönster bättre grepp.',
        'Hur länge gäller garantin?',
        'För hjulset och fälgar som omfattas gäller fem års standardgaranti från inköpsdatumet. För vissa produkter finns livstidsgaranti som tillval. Skicka modell eller ordernummer så kontrollerar vi vad som gäller.'
    ),
    (
        'da',
        'Velkommen til WIEL! Hvad kan vi hjælpe dig med? Vi svarer så hurtigt som muligt. Tak for din tålmodighed.',
        'Hvordan vælger jeg et hjulsæt?',
        'Tag udgangspunkt i dit terræn, og hvad du vil forbedre. Tjek hjulstørrelse, bremser, aksler og kassette. Send os din cykelmodel og dit budget, så hjælper vi dig med at vælge.',
        'Hvordan vælger jeg en fælg?',
        'Tjek diameter, bremsetype og antal egerhuller i navet. Vælg indvendig fælgbredde efter dækkene og fælghøjde efter dine ruter.',
        'Hvordan vælger jeg dæk?',
        'Tjek, at dækket passer til fælgens diameter, indvendige bredde og kantprofil, og at der er plads i stel og forgaffel. Glatte dæk egner sig til jævn asfalt. På løst underlag giver et grovere mønster bedre greb.',
        'Hvor længe gælder garantien?',
        'Hjulsæt og fælge, der er omfattet, har fem års standardgaranti fra købsdatoen. På nogle produkter kan du tilvælge livstidsgaranti. Send os model eller ordrenummer, så tjekker vi din dækning.'
    ),
    (
        'fi',
        'Tervetuloa WIELille! Kuinka voimme auttaa? Vastaamme mahdollisimman pian. Kiitos kärsivällisyydestäsi.',
        'Miten valitsen kiekkoparin?',
        'Mieti, millaisessa maastossa ajat ja mitä haluat parantaa. Tarkista kiekkokoko, jarrut, akselit ja takapakka. Kerro pyöräsi malli ja budjettisi, niin autamme valinnassa.',
        'Miten valitsen vanteen?',
        'Tarkista halkaisija, jarrutyyppi ja navan pinnanreikien määrä. Valitse vanteen sisäleveys renkaan mukaan ja vanteen korkeus ajoreittiesi mukaan.',
        'Miten valitsen ulkorenkaat?',
        'Tarkista renkaan yhteensopivuus vanteen halkaisijan, sisäleveyden ja reunaprofiilin kanssa sekä rungon ja haarukan rengastila. Sileä rengas sopii tasaiselle asfaltille. Irtosoralla karkeampi kuvio parantaa pitoa.',
        'Kuinka pitkä takuu on?',
        'Takuun piiriin kuuluvilla kiekkopareilla ja vanteilla on viiden vuoden perustakuu ostopäivästä alkaen. Joihinkin tuotteisiin voi valita elinikäisen takuun. Lähetä malli tai tilausnumero, niin tarkistamme takuusi.'
    ),
    (
        'hi',
        'WIEL में आपका स्वागत है! हम आपकी कैसे मदद कर सकते हैं? हम जल्द से जल्द जवाब देंगे। इंतज़ार करने के लिए धन्यवाद।',
        'मैं सही व्हीलसेट कैसे चुनूँ?',
        'सोचें कि आप किन रास्तों पर साइकिल चलाते हैं और क्या सुधारना चाहते हैं। पहिए का आकार, ब्रेक, ऐक्सल और कैसेट की अनुकूलता जाँचें। अपनी साइकिल का मॉडल और बजट बताएँ, हम चुनने में मदद करेंगे।',
        'मैं सही रिम कैसे चुनूँ?',
        'रिम का व्यास, ब्रेक का प्रकार और हब में स्पोक के छेदों की संख्या जाँचें। रिम की अंदरूनी चौड़ाई टायर के अनुसार और उसकी ऊँचाई अपने रास्तों के अनुसार चुनें।',
        'मैं सही टायर कैसे चुनूँ?',
        'जाँचें कि टायर रिम के व्यास, अंदरूनी चौड़ाई और किनारे की बनावट के अनुकूल है और फ़्रेम व फ़ोर्क में पर्याप्त जगह है। चिकनी सड़क पर चिकने टायर और ढीली बजरी पर उभरे ट्रेड वाले टायर बेहतर रहते हैं।',
        'वारंटी कितने समय तक रहती है?',
        'पात्र व्हीलसेट और रिम पर खरीद की तारीख से पाँच साल की मानक वारंटी मिलती है। कुछ उत्पादों पर आजीवन वारंटी का विकल्प भी है। अपना मॉडल या ऑर्डर नंबर भेजें, हम आपकी वारंटी की पुष्टि करेंगे।'
    ),
    (
        'ms',
        'Selamat datang ke WIEL! Apa yang boleh kami bantu? Kami akan membalas secepat mungkin. Terima kasih kerana menunggu.',
        'Bagaimanakah cara memilih set roda?',
        'Pertimbangkan laluan yang biasa anda lalui dan apa yang ingin ditambah baik. Semak saiz roda, brek, gandar dan kaset. Beritahu kami model basikal serta bajet anda supaya kami dapat membantu.',
        'Bagaimanakah cara memilih rim?',
        'Semak diameter, jenis brek dan bilangan lubang jejari pada hab. Pilih lebar dalaman rim mengikut tayar dan ketinggian rim mengikut keadaan laluan anda.',
        'Bagaimanakah cara memilih tayar luar?',
        'Pastikan tayar serasi dengan diameter, lebar dalaman dan profil bibir rim. Semak juga ruang pada rangka dan garpu. Tayar licin sesuai untuk jalan berturap rata, manakala bunga tayar yang lebih ketara membantu di atas kerikil.',
        'Berapa lamakah tempoh jaminan?',
        'Set roda dan rim yang layak mendapat jaminan standard lima tahun dari tarikh pembelian. Sesetengah produk menawarkan pilihan jaminan seumur hidup. Hantarkan model atau nombor pesanan anda untuk kami semak perlindungannya.'
    )
)
INSERT INTO ticket_auto_replies (type, locale, reply_message, message_type, metadata, agent_id,
                                 is_active, priority, cooldown_seconds, created_at, updated_at)
SELECT 'welcome', locale, greeting, 'text',
       jsonb_build_object(
           '_preset', 'wiel_welcome_faq_539',
           'welcome_faqs', jsonb_build_array(
               jsonb_build_object('question', wheelset_question, 'answer', wheelset_answer),
               jsonb_build_object('question', rim_question, 'answer', rim_answer),
               jsonb_build_object('question', tire_question, 'answer', tire_answer),
               jsonb_build_object('question', warranty_question, 'answer', warranty_answer)
           )
       )::text, '', TRUE, 0, 86400, NOW(), NOW()
FROM welcome_copy
WHERE NOT EXISTS (
    SELECT 1 FROM ticket_auto_replies AS existing
    WHERE existing.type = 'welcome' AND existing.locale = welcome_copy.locale
      AND COALESCE(existing.agent_id, '') = '' AND existing.group_id IS NULL
);
