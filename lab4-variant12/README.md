# Lab 4 - Variant 12 (Mobile Tariff)

## Описание
Проект для расчета стоимости услуг мобильной связи (звонки, интернет), применения скидок и формирования отчета пользователя.

## Структура проекта
- `cmd/app/main.go` - главная точка входа.
- `pkg/mobiletariff/mobiletariff.go` - пакет бизнес-логики.
- `go.mod` / `go.sum` - файлы управления зависимостями.

## Запуск
```bash
go run cmd/app/main.go
```

## Документация
Просмотр через консоль:
```bash
go doc ./...
```

Или через веб-сервер (godoc):
```bash
godoc -http=:6060
# Перейдите по ссылке http://localhost:6060/pkg/lab4-variant12/pkg/mobiletariff
```
