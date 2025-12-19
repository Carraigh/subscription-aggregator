# Subscription Aggregator API

REST-сервис для агрегации данных об онлайн-подписках пользователей.

Реализовано в рамках тестового задания для позиции **Junior Golang Developer**.

## ✅ Возможности

- ✅ Создание, получение, список, удаление и редактирование подписок (CRUDL)  
- ✅ Агрегация суммарной стоимости подписок за заданный период  
- ✅ Фильтрация по `user_id` и `service_name`  
- ✅ Полная документация через Swagger UI  
- ✅ Запуск в Docker Compose (PostgreSQL + Go-приложение)  
- ✅ Конфигурация через переменные окружения  
- ✅ Graceful shutdown и логирование

## 🚀 Быстрый старт

1. Убедитесь, что установлены:
   - Docker и Docker Compose
   - (опционально) `curl`, `jq`

2. Запустите сервис:
   ```bash
   docker-compose -f deployments/docker-compose.yml up --build

3. Откройте Swagger UI в браузере:
   🔗 http://localhost:8080/swagger/index.html

4. Или проверьте вручную:
   ```bash
   curl http://localhost:8080/ping
   # → {"status":"ok","time":"2025-12-19T12:00:00Z"}

   curl http://localhost:8080/health
   # → OK

📦 Структура проекта
.
├── cmd/app/            # точка входа
├── deployments/        # docker-compose.yml
├── internal/           # внутренние слои: config, handler, service, repository
├── migrations/         # SQL-миграции (альтернативный способ)
├── pkg/logging/        # кастомный логгер
├── go.mod, go.sum      # зависимости
└── Dockerfile          # сборка образа

🛠 Технологии
Go 1.24 (чистый net/http, без сторонних роутеров)
PostgreSQL 16
Swagger UI (swaggo)
Docker & Docker Compose
