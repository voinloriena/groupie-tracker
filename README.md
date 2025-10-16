Groupie Tracker — Ticketon-like demo v3 (Modern frontend)
========================================================

Описание:
- Полностью переработанный frontend: современный дизайн в стиле Apple (glassmorphism, плавные анимации).
- Форма бронирования сохраняет данные в data/bookings.json.
- Интерфейс мультиязычный (ru/kk/en).

Запуск:
1. Убедитесь, что установлен Go (>=1.18).
2. В директории проекта выполните:
   go run main.go
3. Откройте http://localhost:8080

Файлы:
- main.go — backend (Go)
- data/artists.json — артисты
- data/bookings.json — сохранённые брони
- templates/index.html, artist.html — frontend шаблоны
- static/css/style-v3.css — стиль v3
- static/js/app-v3.js — фронтенд логика


v5: Mock FreedomPay integration added. Use /create-payment to create payment and /mock-pay to simulate gateway.
