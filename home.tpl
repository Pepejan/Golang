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
            color: white;
            padding: 30px 40px;
        }
        header h1 { font-size: 2.2em; }
        header p { color: #aac4e0; margin-top: 5px; }

        nav { background: #2c5f8a; padding: 0 40px; }
        nav ul { list-style: none; display: flex; }
        nav ul li a {
            display: block;
            color: white;
            text-decoration: none;
            padding: 14px 22px;
            transition: background 0.2s;
        }
        nav ul li a:hover { background: #1a3a5c; }
        nav ul li a.active { background: #1a3a5c; border-bottom: 3px solid #f0a500; }

        main { max-width: 1000px; margin: 35px auto; padding: 0 20px; }

        .hero {
            background: linear-gradient(135deg, #1a3a5c, #2c5f8a);
            color: white;
            border-radius: 10px;
            padding: 50px 40px;
            text-align: center;
            margin-bottom: 25px;
        }
        .hero h2 { font-size: 2em; margin-bottom: 15px; }
        .hero p { font-size: 1.1em; color: #cce0f5; line-height: 1.7; }

        .cards { display: flex; gap: 20px; flex-wrap: wrap; margin-bottom: 25px; }
        .card {
            background: white;
            border-radius: 8px;
            padding: 25px;
            flex: 1;
            min-width: 200px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.08);
            border-top: 4px solid #2c5f8a;
        }
        .card h3 { color: #1a3a5c; margin-bottom: 10px; }
        .card p { line-height: 1.6; color: #555; }
        .card .icon { font-size: 2em; margin-bottom: 10px; }

        .info-block {
            background: white;
            border-radius: 8px;
            padding: 30px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.08);
        }
        .info-block h2 { color: #1a3a5c; margin-bottom: 15px; }
        .info-block p { line-height: 1.7; color: #555; margin-bottom: 10px; }

        footer {
            background: #1a3a5c;
            color: #aac4e0;
            text-align: center;
            padding: 20px;
            margin-top: 40px;
        }
    </style>
</head>
<body>

<header>
    <h1>&#127961; Моє місто — Житомир</h1>
    <p>Місто солов'їв</p>
</header>

<nav>
    <ul>
        <li><a href="/" class="active">Головна</a></li>
        <li><a href="/about">Про місто</a></li>
        <li><a href="/attractions">Пам'ятки</a></li>
        <li><a href="/gallery">Галерея</a></li>
        <li><a href="/contacts">Контакти</a></li>
    </ul>
</nav>

<main>
    <div class="hero">
        <h2>{{ .Heading }}</h2>
        <p>Житомир — обласний центр на північному заході України, місто з понад тисячолітньою історією.<br>
           Тут народились видатні особистості, а природа краю вражає своєю красою.</p>
    </div>

    <div class="cards">
        <div class="card">
            <div class="icon">&#127968;</div>
            <h3>Історія</h3>
            <p>Місту понад 1140 років. За легендою, засновником був варяг Житомир — дружинник князя Аскольда.</p>
        </div>
        <div class="card">
            <div class="icon">&#127964;</div>
            <h3>Пам'ятки</h3>
            <p>Спасо-Преображенський собор, музей Корольова, будинок-музей Бердичівської вулиці та інші.</p>
        </div>
        <div class="card">
            <div class="icon">&#127807;</div>
            <h3>Природа</h3>
            <p>Мальовнича річка Тетерів, Гідропарк, парк Гагаріна та численні зелені зони.</p>
        </div>
    </div>

    <div class="info-block">
        <h2>Чому варто відвідати Житомир?</h2>
        <p>Житомир приваблює туристів своєю самобутньою архітектурою, затишними вуличками та щирими людьми.
           Тут можна прогулятись Великою Бердичівською вулицею, відвідати музей космонавтики імені Корольова
           та помилуватися краєвидами з берегів Тетерева.</p>
        <p>Місто відоме своїми солов'ями, що щороку співають у міських парках, смачною регіональною кухнею
           та активним культурним життям: фестивалі, театральні вистави та виставки тут не вщухають цілий рік.</p>
    </div>
</main>

<footer>
    <p>&copy; 2026 Моє місто — Житомир. Лабораторна робота №7.</p>
</footer>

</body>
</html>
