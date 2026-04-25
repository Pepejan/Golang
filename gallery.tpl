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

        .gallery-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 16px;
            margin-bottom: 25px;
        }
        .gallery-item {
            border-radius: 8px;
            overflow: hidden;
            box-shadow: 0 2px 8px rgba(0,0,0,0.1);
            position: relative;
            transition: transform 0.2s;
            cursor: pointer;
        }
        .gallery-item:hover { transform: scale(1.03); }
        .gallery-item:hover .overlay { opacity: 1; }

        .photo-placeholder {
            height: 200px;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 3em;
        }
        .p1 { background: linear-gradient(135deg, #1a3a5c, #4a7faa); }
        .p2 { background: linear-gradient(135deg, #2a5c1a, #5aaa3a); }
        .p3 { background: linear-gradient(135deg, #5c3a1a, #aa6a3a); }
        .p4 { background: linear-gradient(135deg, #3a1a5c, #7a3aaa); }
        .p5 { background: linear-gradient(135deg, #1a5c5c, #3aaaaa); }
        .p6 { background: linear-gradient(135deg, #5c1a3a, #aa3a6a); }
        .p7 { background: linear-gradient(135deg, #1a4a5c, #2a8aaa); }
        .p8 { background: linear-gradient(135deg, #4a5c1a, #8aaa2a); }
        .p9 { background: linear-gradient(135deg, #5c4a1a, #aaaa2a); }

        .overlay {
            position: absolute;
            bottom: 0; left: 0; right: 0;
            background: rgba(26, 58, 92, 0.85);
            color: white;
            padding: 10px 14px;
            font-size: 0.9em;
            opacity: 0;
            transition: opacity 0.2s;
        }

        .gallery-caption {
            background: white;
            border-radius: 8px;
            padding: 22px 28px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.08);
        }
        .gallery-caption h3 { color: #1a3a5c; margin-bottom: 10px; }
        .gallery-caption p { color: #666; line-height: 1.6; }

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
        <li><a href="/attractions">Пам'ятки</a></li>
        <li><a href="/gallery" class="active">Галерея</a></li>
        <li><a href="/contacts">Контакти</a></li>
    </ul>
</nav>

<main>
    <div class="page-title">
        <h2>{{ .Heading }}</h2>
    </div>

    <div class="gallery-grid">
        <div class="gallery-item">
            <div class="photo-placeholder p1">&#9962;</div>
            <div class="overlay">Спасо-Преображенський собор</div>
        </div>
        <div class="gallery-item">
            <div class="photo-placeholder p2">&#127807;</div>
            <div class="overlay">Гідропарк на Тетереві</div>
        </div>
        <div class="gallery-item">
            <div class="photo-placeholder p3">&#128640;</div>
            <div class="overlay">Музей космонавтики Корольова</div>
        </div>
        <div class="gallery-item">
            <div class="photo-placeholder p4">&#127981;</div>
            <div class="overlay">Краєзнавчий музей</div>
        </div>
        <div class="gallery-item">
            <div class="photo-placeholder p5">&#127758;</div>
            <div class="overlay">Річка Тетерів</div>
        </div>
        <div class="gallery-item">
            <div class="photo-placeholder p6">&#127968;</div>
            <div class="overlay">Велика Бердичівська вулиця</div>
        </div>
        <div class="gallery-item">
            <div class="photo-placeholder p7">&#127808;</div>
            <div class="overlay">Парк імені Гагаріна</div>
        </div>
        <div class="gallery-item">
            <div class="photo-placeholder p8">&#127912;</div>
            <div class="overlay">Соборна площа</div>
        </div>
        <div class="gallery-item">
            <div class="photo-placeholder p9">&#127860;</div>
            <div class="overlay">Житомир вночі</div>
        </div>
    </div>

    <div class="gallery-caption">
        <h3>&#128247; Про галерею</h3>
        <p>Ця галерея відображає найкрасивіші місця Житомира: від старовинних соборів до мальовничих берегів Тетерева.
           Наведіть курсор на зображення, щоб побачити назву. Кожне місце унікальне та варте уваги туристів.</p>
    </div>
</main>

<footer>
    <p>&copy; 2026 Моє місто — Житомир. Лабораторна робота №7.</p>
</footer>

</body>
</html>
