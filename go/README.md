# установка зависимостей
go mod tidy

# запуск тестов с покрытием
## Запуск всех тестов + профиль покрытия
go test ./... -coverprofile=coverage.out -covermode=atomic

## Просмотр сводки в терминале
go tool cover -func=coverage.out

# Генерация HTML-отчёта
go tool cover -html=coverage.out -o coverage.html