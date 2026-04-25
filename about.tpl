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
            display: block; color: white; text-decoration: none;
            padding: 14px 22px; transition: background 0.2s;
        }
        nav ul li a:hover { background: #1a3a5c; }
        nav ul li a.active { background: #1a3a5c; border-bottom: 3px solid #f0a500; }

        main { max-width: 1000px; margin: 35px auto; padding: 0 20px; }

        .page-title {
            background: white;
            border-radius: 8px;
            padding: 25px 30px;
            margin-bottom: 25px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.08);
            border-left: 5px solid #2c5f8a;
        }
        .page-title h2 { color: #1a3a5c; font-size: 1.8em; }

        .section {
            background: white;
            border-radius: 8px;
            padding: 28px 30px;
            margin-bottom: 20px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.08);
        }
        .section h3 { color: #2c5f8a; font-size: 1.3em; margin-bottom: 12px; padding-bottom: 8px; border-bottom: 1px solid #e0e8f0; }
        .section p { line-height: 1.75; color: #555; margin-bottom: 10px; }

        .stats {
            display: flex;
            gap: 20px;
            flex-wrap: wrap;
            margin-bottom: 20px;
        }
        .stat-box {
            background: linear-gradient(135deg, #1a3a5c, #2c5f8a);
            color: white;
            border-radius: 8px;
            padding: 22px;
            flex: 1;
            min-width: 150px;
            text-align: center;
            box-shadow: 0 2px 8px rgba(0,0,0,0.15);
        }
        .stat-box .number { font-size: 2em; font-weight: bold; color: #f0a500; }
        .stat-box .label { font-size: 0.9em; color: #cce0f5; margin-top: 5px; }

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
        <li><a href="/about" class="active">Про місто</a></li>
        <li><a href="/attractions">Пам'ятки</a></li>
        <li><a href="/gallery">Галерея</a></li>
        <li><a href="/contacts">Контакти</a></li>
    </ul>
</nav>

<main>
    <div class="page-title">
        <h2>{{ .Heading }}</h2>
    </div>

    <div class="stats">
        <div class="stat-box">
            <div class="number">267 тис</div>
            <div class="label">Мешканців</div>
        </div>
        <div class="stat-box">
            <div class="number">61 км²</div>
            <div class="label">Площа міста</div>
        </div>
        <div class="stat-box">
            <div class="number">1140+</div>
            <div class="label">Років історії</div>
        </div>
        <div class="stat-box">
            <div class="number">2</div>
            <div class="label">Райони</div>
        </div>
    </div>

    <div class="section">
        <h3>&#128218; Коротка історія</h3>
        <p>Житомир — одне з найдавніших міст України. За легендою, місто заснував варяг Житомир — дружинник
           князів Аскольда і Діра — близько 884 року. Перша письмова згадка про місто датується 1392 роком.</p>
        <p>Впродовж століть Житомир входив до складу різних держав: Київської Русі, Великого князівства
           Литовського, Речі Посполитої та Російської імперії. У 1804 році місто стало центром Волинської губернії.
           Сьогодні Житомир — обласний центр із багатою культурною спадщиною.</p>
    </div>

    <div class="section">
        <h3>&#127774; Географія</h3>
        <p>Житомир розташований у північно-західній частині України, на берегах річок Тетерів та Кам'янка.
           Місто знаходиться на Придніпровській височині. Клімат помірно-континентальний: тепле літо та
           відносно м'яка зима з достатньою кількістю опадів.</p>
    </div>

    <div class="section">
        <h3>&#127981; Економіка та культура</h3>
        <p>Житомир є важливим регіональним центром. Тут діють підприємства легкої промисловості, машинобудування
           та харчової галузі. Місто пишається своїми уродженцями: тут народились конструктор ракетно-космічної
           техніки Сергій Корольов та поет Семен Гулак-Артемовський. Житомир відомий як «місто солов'їв»
           завдяки щорічному співу цих птахів у міських парках навесні.</p>
    </div>
</main>

<footer>
    <p>&copy; 2026 Моє місто — Житомир. Лабораторна робота №7.</p>
</footer>

</body>
</html>
