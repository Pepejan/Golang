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

        .contacts-layout { display: flex; gap: 20px; flex-wrap: wrap; margin-bottom: 20px; }

        .contact-info {
            flex: 1;
            min-width: 260px;
            background: white;
            border-radius: 8px;
            padding: 28px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.08);
        }
        .contact-info h3 { color: #1a3a5c; margin-bottom: 20px; font-size: 1.2em; }
        .contact-row {
            display: flex;
            align-items: flex-start;
            margin-bottom: 18px;
            gap: 14px;
        }
        .contact-row .icon {
            font-size: 1.5em;
            min-width: 34px;
            text-align: center;
        }
        .contact-row .text strong { display: block; color: #1a3a5c; font-size: 0.95em; }
        .contact-row .text span { color: #666; font-size: 0.9em; }

        .contact-form {
            flex: 1;
            min-width: 260px;
            background: white;
            border-radius: 8px;
            padding: 28px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.08);
        }
        .contact-form h3 { color: #1a3a5c; margin-bottom: 20px; font-size: 1.2em; }
        .form-group { margin-bottom: 16px; }
        .form-group label {
            display: block;
            font-size: 0.9em;
            color: #555;
            margin-bottom: 6px;
            font-weight: bold;
        }
        .form-group input,
        .form-group textarea {
            width: 100%;
            padding: 10px 14px;
            border: 1px solid #d0dce8;
            border-radius: 5px;
            font-size: 0.95em;
            font-family: Arial, sans-serif;
            transition: border-color 0.2s;
        }
        .form-group input:focus,
        .form-group textarea:focus {
            outline: none;
            border-color: #2c5f8a;
        }
        .form-group textarea { height: 100px; resize: vertical; }
        .btn-submit {
            background: #2c5f8a;
            color: white;
            border: none;
            padding: 12px 28px;
            border-radius: 5px;
            font-size: 1em;
            cursor: pointer;
            transition: background 0.2s;
        }
        .btn-submit:hover { background: #1a3a5c; }

        .map-placeholder {
            background: linear-gradient(135deg, #2c5f8a, #1a3a5c);
            border-radius: 8px;
            height: 200px;
            display: flex;
            align-items: center;
            justify-content: center;
            color: white;
            font-size: 1.1em;
            box-shadow: 0 2px 8px rgba(0,0,0,0.1);
            margin-bottom: 20px;
        }
        .map-placeholder span { font-size: 2em; margin-right: 12px; }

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
        <li><a href="/gallery">Галерея</a></li>
        <li><a href="/contacts" class="active">Контакти</a></li>
    </ul>
</nav>

<main>
    <div class="page-title">
        <h2>{{ .Heading }}</h2>
    </div>

    <div class="map-placeholder">
        <span>&#128205;</span> Житомир, Україна — 50.2547° N, 28.6587° E
    </div>

    <div class="contacts-layout">
        <div class="contact-info">
            <h3>&#128222; Контактна інформація</h3>

            <div class="contact-row">
                <div class="icon">&#128205;</div>
                <div class="text">
                    <strong>Адреса</strong>
                    <span>м. Житомир, вул. Велика Бердичівська, 2<br>10014, Україна</span>
                </div>
            </div>

            <div class="contact-row">
                <div class="icon">&#128222;</div>
                <div class="text">
                    <strong>Телефон</strong>
                    <span>+38 (0412) 47-25-00</span>
                </div>
            </div>

            <div class="contact-row">
                <div class="icon">&#128140;</div>
                <div class="text">
                    <strong>Email</strong>
                    <span>info@zhytomyr.ua</span>
                </div>
            </div>

            <div class="contact-row">
                <div class="icon">&#128336;</div>
                <div class="text">
                    <strong>Години роботи</strong>
                    <span>Пн–Пт: 9:00 – 18:00<br>Сб–Нд: 10:00 – 16:00</span>
                </div>
            </div>
        </div>

        <div class="contact-form">
            <h3>&#9993; Написати нам</h3>
            <form action="/contacts" method="POST">
                <div class="form-group">
                    <label for="name">Ваше ім'я</label>
                    <input type="text" id="name" name="name" placeholder="Іван Петренко">
                </div>
                <div class="form-group">
                    <label for="email">Email</label>
                    <input type="email" id="email" name="email" placeholder="ivan@example.com">
                </div>
                <div class="form-group">
                    <label for="message">Повідомлення</label>
                    <textarea id="message" name="message" placeholder="Ваше повідомлення..."></textarea>
                </div>
                <button type="submit" class="btn-submit">Надіслати</button>
            </form>
        </div>
    </div>
</main>

<footer>
    <p>&copy; 2026 Моє місто — Житомир. Лабораторна робота №7.</p>
</footer>

</body>
</html>
