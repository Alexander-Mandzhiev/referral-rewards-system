# Referral Rewards System

Система реферальных наград с задачами и бонусами.

## Требования

- Go 1.25+
- PostgreSQL 17+
- Docker и Docker Compose (опционально)

## Настройка

Создайте файл `.env` в корне проекта и добавьте следующие переменные окружения:

## Переменные окружения

Создайте файл `.env` в корне проекта со следующим содержимым:

### Приложение

```env
# Хост и порт приложения
APP_HOST=0.0.0.0
APP_PORT=8080

# Таймауты HTTP сервера (в секундах)
APP_READ_TIMEOUT_SEC=15
APP_WRITE_TIMEOUT_SEC=15
APP_IDLE_TIMEOUT_SEC=60
```

### База данных

```env
# Настройки подключения к PostgreSQL
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=referral_rewards
DB_SSLMODE=disable
DB_QUERY_TIMEOUT_SEC=30
```

### PostgreSQL (для Docker Compose)

```env
# Настройки PostgreSQL контейнера
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=referral_rewards
POSTGRES_PORT=5432
```

### JWT

```env
# Секретный ключ для JWT токенов (минимум 32 символа для production)
JWT_SECRET_KEY=your-secret-key-change-in-production-min-32-chars

# Срок действия токенов (в часах)
JWT_TOKEN_EXPIRY=24
JWT_REFRESH_EXPIRY=168
```

### Логирование

```env
# Уровень логирования (debug, info, warn, error)
LOG_LEVEL=info

# Формат логов (true для JSON, false для текстового)
LOG_AS_JSON=true
```

### Окружение

```env
# Окружение (dev, prod, production)
ENV=dev
```

## Пример полного .env файла

```env
# Application
APP_HOST=0.0.0.0
APP_PORT=8080
APP_READ_TIMEOUT_SEC=15
APP_WRITE_TIMEOUT_SEC=15
APP_IDLE_TIMEOUT_SEC=60

# Database
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=referral_rewards
DB_SSLMODE=disable
DB_QUERY_TIMEOUT_SEC=30

# PostgreSQL
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=referral_rewards
POSTGRES_PORT=5432

# JWT
JWT_SECRET_KEY=your-secret-key-change-in-production-min-32-chars
JWT_TOKEN_EXPIRY=24
JWT_REFRESH_EXPIRY=168

# Logger
LOG_LEVEL=info
LOG_AS_JSON=true

# Environment
ENV=dev
```

## Запуск

### С Docker Compose

1. Убедитесь, что файл `.env` создан и заполнен
2. Запустите приложение:
```bash
docker-compose up -d
```

3. Проверьте статус:
```bash
docker-compose ps
```

4. Просмотрите логи:
```bash
docker-compose logs -f app
```

### Без Docker

Убедитесь, что PostgreSQL запущен и доступен, затем:
```bash
go run ./cmd/main.go
```

## API Endpoints

### Аутентификация

- `POST /auth/register` - Регистрация нового пользователя
- `POST /auth/login` - Вход в систему

### Пользователи (требуют авторизации)

- `GET /users/me` - Получить информацию о текущем пользователе
- `GET /users/:id/status` - Получить статус пользователя
- `GET /users/leaderboard` - Получить лидерборд
- `POST /users/referrer` - Установить реферера

### Задачи (требуют авторизации)

- `GET /tasks/active` - Получить список активных задач
- `POST /users/:id/task/complete` - Выполнить задачу

### Система

- `GET /health` - Проверка здоровья приложения

## Генерация моков

Для генерации моков используется `mockery`:

```bash
task mocks
```

Или вручную:
```bash
mockery
```

Для удаления моков:
```bash
task mocks-clean
```

## Тестирование

Тесты запускаются через Taskfile:

```bash
# Запуск всех тестов
task test

# Запуск тестов с покрытием
task test-cover

# Запуск тестов с подробным выводом
task test-verbose
```

Или напрямую через `go test`:

```bash
# Запуск всех тестов
go test ./...

# Запуск тестов с покрытием
go test ./... -cover

# Запуск тестов конкретного пакета
go test ./internal/service/auth/test -v
```

## Миграции

Миграции выполняются автоматически при запуске приложения.

## Структура проекта

```
referral-rewards-system/
├── cmd/
│   └── main.go              # Точка входа приложения
├── internal/
│   ├── api/                 # API handlers
│   │   ├── auth/
│   │   ├── task/
│   │   └── user/
│   ├── config/              # Конфигурация
│   ├── model/              # Доменные модели
│   ├── repository/         # Слой доступа к данным
│   └── service/            # Бизнес-логика
├── migrations/              # SQL миграции
├── pkg/                     # Вспомогательные пакеты
│   ├── jwt/                # JWT утилиты
│   ├── logger/             # Логирование
│   └── middleware/         # HTTP middleware
├── .env                     # Переменные окружения (создать вручную)
├── docker-compose.yml       # Docker Compose конфигурация
├── Dockerfile              # Docker образ
├── Taskfile.yml            # Task runner конфигурация
└── README.md               # Этот файл
```
