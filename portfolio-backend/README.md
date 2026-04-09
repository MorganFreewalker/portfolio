# Portfolio Investment Tracker - Backend (Go)

Чистая архитектура на Go для отслеживания инвестиционного портфеля с поддержкой разных типов активов.

## Структура

```
portfolio-backend/
├── cmd/
│   └── server/           # Точка входа (main.go)
├── internal/
│   ├── client/           # Клиенты внешних API
│   │   ├── binance-client.go  # Binance API (CRYPTO)
│   │   └── moex-client.go     # MOEX ISS API (FIAT)
│   ├── domain/           # Доменные сущности и интерфейсы
│   │   ├── models.go          # Asset, Portfolio, интерфейсы
│   │   └── models_test.go     # Юнит-тесты
│   ├── persistence/      # Слой доступа к данным
│   │   └── sqlite.go          # GORM репозиторий
│   └── usecases/         # Бизнес-логика
│       └── get-portfolio.go   # GetPortfolioUseCase
└── go.mod
```

## Слои Clean Architecture

- **Domain**: Интерфейсы (CryptoClient, FiatClient, AssetRepository) и доменные сущности
- **Infrastructure**: Реализации (BinanceClient, MOEXClient, SQLiteDB)
- **Use Cases**: Бизнес-логика выбора стратегии по типу актива
- **Presentation**: HTTP обработчики (на уровне cmd/)

## Использование

```bash
# Сборка
go build -o bin/server ./cmd/server

# Запуск
./bin/server

# Проверка
curl http://localhost:8080/api/v1/portfolio
```

## Поддерживаемые активы

- **CRYPTO** → Binance API
- **STOCK** → MOEX (акции)
- **BOND** → MOEX (облигации)

## Тесты

```bash
go test ./... -v
```

## Преимущества Go vs NestJS

- Четкая компиляция на этапе сборки
- Отсутствие проблем с импортами (один путь)
- Простота развертывания (один бинарник)
- Высокая производительность
