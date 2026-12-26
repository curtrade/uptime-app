# Uptime App

## Запуск базы данных

Требуются Go 1.22 или новее, Docker и Docker Compose. В корне проекта запустите:

```sh
docker compose up -d
```

Compose запускает только PostgreSQL на `127.0.0.1:5432`. Если порт занят, задайте `POSTGRES_PORT=55432` перед командой и используйте этот порт в `DATABASE_URL`. Учётные данные для локальной разработки по умолчанию: база, пользователь и пароль `uptime`. Их можно изменить через `POSTGRES_DB`, `POSTGRES_USER` и `POSTGRES_PASSWORD` при первом создании тома. Данные сохраняются в Docker volume `postgres_data`. Остановка: `docker compose stop`.

## Запуск бэкенда

Из каталога `backend/` экспортируйте переменные из `.env.example`, заменив `JWT_SECRET` на случайный секрет длиной не менее 32 байт. Затем выполните:

```sh
set -a
. ./.env
set +a
go run ./cmd/server
```

Предварительно создайте `.env` на основе `.env.example`. Сервер при запуске применяет новые версионируемые SQL-миграции из `backend/internal/database/migrations/` в транзакции. `DATABASE_URL`, `JWT_SECRET` и `ALLOWED_ORIGINS` обязательны. Доступны `ADDRESS` (по умолчанию `:8080`), `ACCESS_TTL` (`24h`), `REFRESH_TTL` (`720h`) и `COOKIE_SECURE` (`true`). Origin задаются точными значениями через запятую, например `http://localhost:3000`.

## API и браузер

Все запросы должны содержать разрешённый заголовок `Origin`. `POST /auth/register` и `POST /auth/login` принимают JSON `{"email":"user@example.com","password":"password123"}`. Пароль должен содержать от 8 до 72 байт. Регистрация возвращает HTTP 201, вход — 200; ответ содержит `access_token`. Конфликт email возвращает 409, неверные учётные данные — 401. `POST /auth/refresh` возвращает новый access-токен и заменяет refresh cookie. `POST /auth/logout` отзывает текущую сессию и очищает cookie, возвращая 204. Выход не отзывает уже выданный access JWT до истечения его срока.

Браузерный клиент должен указывать `credentials: 'include'` в `fetch` для всех запросов авторизации. Для локальной разработки на `localhost` с разными портами используйте `COOKIE_SECURE=false`: cookie получит `SameSite=Lax`. Для фронтенда и API на разных сайтах нужны HTTPS и `COOKIE_SECURE=true`, что включает `SameSite=None; Secure`. Браузеры могут блокировать сторонние cookie даже при этих настройках. CORS разрешает только перечисленные origin; запросы, меняющие состояние, без разрешённого `Origin` отклоняются.

## Проверка

Из `backend/` выполните `go test ./...` и `go build ./...`. Для интеграционных тестов укажите `TEST_DATABASE_URL`, например `TEST_DATABASE_URL='postgres://uptime:uptime@localhost:5432/uptime?sslmode=disable' go test ./...`. Эти тесты применяют миграции и создают временного пользователя в указанной базе; используйте тестовую базу.
