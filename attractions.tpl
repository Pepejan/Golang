<!DOCTYPE HTML>
<html lang="uk">
<head>
    <meta charset="UTF-8">
    <title>{{ .Title }}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: Arial, sans-serif; background: #f0f4f8; color: #333; }

        header {
            background: linear-gradient(135deg, #1a3a5c, #2c5f8a);
            color: white; padding: 30px 40px;
        }
        header h1 { font-size: 2.2em; }
        header p { color: #aac4e0; margin-top: 5px; }

        nav { background: #2c5f8a; padding: 0 40px; }
        nav ul { list-style: none; display: flex; }
        nav ul li a {
            display: block; color: white; text-decoration: none;
            padding: 14px 22px; transition: background 0.2s;
        }
        nav ul li a:hover { background: #1a3a5c; }
        nav ul li a.active { background: #1a3a5c; border-bottom: 3px solid #f0a500; }

        main { max-width: 1000px; margin: 35px auto; padding: 0 20px; }

        .page-title {
            background: white; border-radius: 8px; padding: 25px 30px;
            margin-bottom: 25px; box-shadow: 0 2px 8px rgba(0,0,0,0.08);
            border-left: 5px solid #2c5f8a;
        }
        .page-title h2 { color: #1a3a5c; font-size: 1.8em; }

        .attractions-grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(290px, 1fr));
            gap: 20px;
            margin-bottom: 25px;
        }
        .attraction-card {
            background: white;
            border-radius: 8px;
            overflow: hidden;
            box-shadow: 0 2px 8px rgba(0,0,0,0.08);
            transition: transform 0.2s, box-shadow 0.2s;
        }
        .attraction-card:hover {
            transform: translateY(-4px);
            box-shadow: 0 6px 16px rgba(0,0,0,0.14);
        }
        .attraction-img {
            height: 130px;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 3.5em;
            color: white;
        }
        .img-blue   { background: linear-gradient(135deg, #1a3a5c, #2c5f8a); }
        .img-green  { background: linear-gradient(135deg, #1a5c2c, #2c8a4f); }
        .img-gold   { background: linear-gradient(135deg, #8a5c1a, #c4882a); }
        .img-purple { background: linear-gradient(135deg, #3a1a5c, #6a2c8a); }
        .img-teal   { background: linear-gradient(135deg, #1a5c5c, #2c8a8a); }
        .img-red    { background: linear-gradient(135deg, #5c1a1a, #8a2c2c); }

        .attraction-body { padding: 18px 20px; }
        .attraction-body h3 { color: #1a3a5c; margin-bottom: 8px; font-size: 1.1em; }
        .attraction-body p { color: #666; font-size: 0.95em; line-height: 1.6; }
        .attraction-body .tag {
            display: inline-block;
            background: #e8f0f8;
            color: #2c5f8a;
            font-size: 0.8em;
            padding: 3px 10px;
            border-radius: 12px;
            margin-top: 10px;
        }

        footer { background: #1a3a5c; color: #aac4e0; text-align: center; padding: 20px; margin-top: 40px; }
    </style>
</head>
<body>

<header>
    <h1>&#127961; Моє місто — Житомир</h1>
    <p>Місто солов'їв</p>
</header>

<nav>
    <ul>
        <li><a href="/">Головна</a></li>
        <li><a href="/about">Про місто</a></li>
        <li><a href="/attractions" class="active">Пам'ятки</a></li>
        <li><a href="/gallery">Галерея</a></li>
        <li><a href="/contacts">Контакти</a></li>
    </ul>
</nav>

<main>
    <div class="page-title">
        <h2>{{ .Heading }}</h2>
    </div>

    <div class="attractions-grid">

        <div class="attraction-card">
            <div class="attraction-img img-gold">&#9962;</div>
            <div class="attraction-body">
                <h3>Спасо-Преображенський собор</h3>
                <p>Головний православний собор Житомира, збудований у XIX столітті. Одна з найвизначніших архітектурних пам'яток міста.</p>
                <span class="tag">&#127963; Архітектура</span>
            </div>
        </div>

        <div class="attraction-card">
            <div class="attraction-img img-blue">&#128640;</div>
            <div class="attraction-body">
                <h3>Музей космонавтики ім. Корольова</h3>
                <p>Меморіальний музей у будинку, де народився Сергій Корольов — видатний конструктор ракетно-космічної техніки.</p>
                <span class="tag">&#128218; Музей</span>
            </div>
        </div>

        <div class="attraction-card">
            <div class="attraction-img img-green">&#127807;</div>
            <div class="attraction-body">
                <h3>Гідропарк на Тетереві</h3>
                <p>Улюблене місце відпочинку житомирян. Мальовничі береги річки Тетерів, пляжі та зони для прогулянок.</p>
                <span class="tag">&#127807; Природа</span>
            </div>
        </div>

        <div class="attraction-card">
            <div class="attraction-img img-purple">&#127981;</div>
            <div class="attraction-body">
                <h3>Краєзнавчий музей</h3>
                <p>Один з найбільших регіональних музеїв України з колекцією природничих, археологічних та етнографічних матеріалів.</p>
                <span class="tag">&#128218; Музей</span>
            </div>
        </div>

        <div class="attraction-card">
            <div class="attraction-img img-teal">&#127968;</div>
            <div class="attraction-body">
                <h3>Велика Бердичівська вулиця</h3>
                <p>Головна вулиця Житомира з характерною старовинною забудовою, кафе, крамницями та атмосферою провінційного міста.</p>
                <span class="tag">&#127912; Туризм</span>
            </div>
        </div>

        <div class="attraction-card">
            <div class="attraction-img img-red">&#127808;</div>
            <div class="attraction-body">
                <h3>Парк імені Гагаріна</h3>
                <p>Великий міський парк з алеями, фонтанами та зонами для відпочинку. Улюблене місце прогулянок мешканців Житомира.</p>
                <span class="tag">&#127807; Природа</span>
            </div>
        </div>

    </div>
</main>

<footer>
    <p>&copy; 2026 Моє місто — Житомир. Лабораторна робота №7.</p>
</footer>

</body>
</html>
