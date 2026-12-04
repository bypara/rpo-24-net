# Лабораторная №0
 Дописать http-сервер используя framework fiber, чистую архитектуру, базу данных (sqlite, postgresql, mongodb)

## Запуск

Из папки с `go.mod` выполни `go run ./cmd`. Fiber запустится на порту `3000`, а gRPC-сервис авторизации будет слушать на `127.0.0.1:50051`. Оба используют файл `users.db` в текущей папке.

## Запросы

| Метод и путь | Действие | Успешный ответ |
| --- | --- | --- |
| `GET /users` | Получить список пользователей | `200 OK`, список в поле `data` |
| `POST /users` | Создать пользователя | `201 Created` |
| `PUT /users/:id` | Обновить пользователя по ID | `204 No Content` |
| `DELETE /users/:id` | Удалить свой аккаунт с access-токеном | `204 No Content` |
| `POST /register` | Создать аккаунт с логином и паролем | `201 Created`, ID в поле `id` |
| `POST /login` | Войти или обновить пару токенов | `200 OK`, токены и сроки их действия |

Для создания и обновления передай JSON, например `{"name":"Анна","age":20}`. ID создаёт SQLite. Его можно узнать из ответа `GET /users`.

Маршруты из заготовки тоже работают. Для `PUT /` и `DELETE /` передай ID в параметре запроса, например `/?id=1`.

## Регистрация, вход и удаление

Пример для PowerShell

```powershell
$api = 'http://localhost:3000'
$user = Invoke-RestMethod "$api/register" -Method Post -ContentType 'application/json' -Body '{"name":"Anna","age":20,"login":"anna","password":"lab-password"}'
$tokens = Invoke-RestMethod "$api/login" -Method Post -ContentType 'application/json' -Body '{"login":"anna","password":"lab-password"}'
$refresh = @{ refresh_token = $tokens.refresh_token } | ConvertTo-Json
$tokens = Invoke-RestMethod "$api/login" -Method Post -ContentType 'application/json' -Body $refresh
Invoke-RestMethod "$api/users/$($user.id)" -Method Delete -Headers @{ Authorization = "Bearer $($tokens.access_token)" }
```

Для входа нужен аккаунт, созданный через `POST /register`. `POST /users` создаёт профиль без данных для входа. При занятом логине регистрация возвращает `409`.

Access-токен действует 15 минут, refresh-токен — 7 дней. В ответе `/login` поля `access_expires_at` и `refresh_expires_at` содержат время истечения в секундах Unix. При обновлении старая пара сразу теряет силу. При удалении аккаунта отзываются все его сессии.

Для обоих маршрутов удаления нужен заголовок `Authorization: Bearer <access_token>`. Некорректный или просроченный токен даёт `401`, попытка удалить чужой аккаунт — `403`. При недоступности gRPC сервер отвечает `503`.

## Где находится код

- `cmd/main.go` открывает SQLite, связывает слои и запускает Fiber и gRPC.
- `internal/handlers` принимает запросы и формирует HTTP-ответы.
- `api/auth/v1/auth.proto` описывает gRPC-методы `Login`, `ValidateToken` и `RefreshToken`. Их реализация находится в `internal/grpcserver`.
- `internal/usecase` проверяет данные и вызывает репозиторий через интерфейс.
- `internal/repositorys` создаёт таблицу и выполняет SQL-запросы.
- `internal/models` содержит структуры пользователя и входных данных.
