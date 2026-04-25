# MOEX ISS API Reference

## Главный мануал

Документация Moscow Exchange ISS API: https://iss.moex.com/iss/reference/

---

## Используемые endpoints

### 1. Акции (Stocks)

#### 1.1 Поиск по тикеру

**Endpoint:** `/iss/securities.json`

**Method:** GET

**Description:** Поиск акций и других ценных бумаг по тикеру или части названия

**URL:** `https://iss.moex.com/iss/securities.json?q={query}`

**Response Format:** JSON

**Key Fields:**
- `SECID` — тикер инструмента
- `SECNAME` — полное название
- `TYPE` — тип инструмента (common_share, preferred_share, exchange_bond, ofz_bond и др.)
- `PREVPRICE` — цена закрытия предыдущей торговой сессии

**Implementation:** `FetchSecurities(ctx, query)`

---

#### 1.2 Получение текущей цены

**Endpoint:** `/engines/stock/markets/shares/boards/tqbr/securities.xml`

**Method:** GET

**Description:** Получение текущих данных по акциям на основном рынке (TQBR)

**URL:** `https://iss.moex.com/iss/engine/{engine}/markets/{market}/boards/{board}/securities.xml`

**URL Example:** `https://iss.moex.com/iss/engines/stock/markets/shares/boards/tqbr/securities.xml?iss.meta=off`

**Response Format:** XML

**Key Fields:**
- `SECID` — тикер
- `SECNAME` — название
- `PREVPRICE` — цена закрытия

**Implementation:** `FetchPrice(ctx, ticker, AssetTypeStock)`

---

### 2. Облигации (Bonds)

#### 2.1 Поиск

**Endpoint:** `/iss/securities.json`

**Method:** GET

**Description:** Поиск облигаций по тикеру или части названия (тот же endpoint, что для акций)

**URL:** `https://iss.moex.com/iss/securities.json?q={query}`

**Filter by Type:** В ответе поле `TYPE` указывает на тип:
- `exchange_bond` — биржевая облигация
- `ofz_bond` — облигация ФОЗ
- `exchange_coupon` — биржевой купон
- `exchange_note` — биржевая вексельная запись

**Implementation:** `FetchSecurities(ctx, query)` (проверка типа в response)

---

#### 2.2 Получение текущей цены

**Endpoint:** `/engines/stock/markets/bonds/boards/{board}/securities.xml`

**Method:** GET

**Description:** Получение текущих данных по облигациям на指定 режиме торгов

**URL Pattern:** `https://iss.moex.com/iss/engines/stock/markets/bonds/boards/{board}/securities.xml?iss.meta=off`

**Supported Boards (is_traded=1):**
- `TQOB` — Т+: Гособлигации
- `TQOD` — Т+: Облигации (USD)
- `TQOE` — Т+: Облигации (EUR)
- `TQUS` — Т+: Облигации внеспис. в ин.валюте
- `TQOB` — по умолчанию для рублевых облигаций

**URL Example (TQOB):** `https://iss.moex.com/iss/engines/stock/markets/bonds/boards/TQOB/securities.xml?iss.meta=off`

**Response Format:** XML

**Key Fields:**
- `SECID` — тикер
- `SECNAME` — название
- `PREVPRICE` — цена закрытия (% к номиналу)
- `BOARDID` — режим торгов (например, TQOB)

**Implementation:** `FetchPrice(ctx, ticker, AssetTypeBond)`

**Note:** Текущая реализация использует `TQOB` для всех типов облигаций. Для облигаций в других валютах или специальных категориях может потребоваться другой board ID.

> **Важно:** `TQOB` — это код режима торгов (Board ID), а не тикер инструмента. В URL он указывается как часть пути: `boards/{board}/securities`.

---

#### 2.3 Получение данных о купоне

**Endpoint:** `/statistics/engines/stock/markets/bonds/bondization.json`

**Method:** GET

**Description:** Получение информации о купонных платежах и амортизации по облигации

**URL:** `https://iss.moex.com/iss/statistics/engines/stock/markets/bonds/bondization.json?ticker={ticker}&from={date}&till={date}`

**URL Example:** `https://iss.moex.com/iss/statistics/engines/stock/markets/bonds/bondization.json?ticker=SU26253RMFS9&from=2024-01-01&till=2026-12-31`

**Response Format:** JSON

**Key Data Groups:**
- `coupons` — купонные платежи
  - `COUPONVALUE` — размер купона
  - `FACEVALUE` — номинал
  - `REGISTRYCLOSEDATE` — дата закрытия реестра
  - `PAYMENTDATE` — дата выплаты
- `amortizations` — амортизационные платежи
  - `PAYMENTVALUE` — размер платежа
  - `FACEVALUE` — номинал
  - `REGISTRYCLOSEDATE` — дата закрытия реестра
  - `PAYMENTDATE` — дата выплаты

**Implementation:** `GetBondPayments(ticker, from, till)`

---

## Используемая функциональность в коде

### File: `internal/clients/moex/moex-client.go`

| Function | Endpoint Used | Purpose |
|----------|--------------|---------|
| `FetchPrice` | `/engines/stock/markets/shares/boards/tqbr/securities.xml` (stock) `/engines/stock/markets/bonds/boards/TQOB/securities.xml` (bond) | Получение текущей цены актива |
| `FetchSecurities` | `/iss/securities.json` | Поиск акций и облигаций по тикеру |
| `GetDividends` | `/securities/{ticker}/dividends.xml` | Получение истории дивидендов |

### File: `internal/clients/moex/bondization.go`

| Function | Endpoint Used | Purpose |
|----------|--------------|---------|
| `GetBondPayments` | `/statistics/engines/stock/markets/bonds/bondization.json` | Получение купонных и амортизационных платежей |

---

## Дополнительные endpoints (не используются, но документированы в API)

- `/iss/engines/[engine]/markets/[market]/securities/[security]` — детальная информация по инструменту
- `/iss/engines/[engine]/markets/[market]/securities/[security]/candles` — свечные данные
- `/iss/history/engines/[engine]/markets/[market]/securities/[security]` — исторические данные
- `/iss/statistics/engines/stock/markets/shares/currentprices` — текущие цены всех акций

---

## Примечания

1. Все запросы поддерживают параметр `iss.meta=off` для уменьшения объема ответа (без метаданных)
2. XML responses структурированы: `document → data → rows → row`
3. JSON responses структурированы: `data → rows → row` (массив объектов)
4. Для акций используется режим торгов `TQBR`
5. Для облигаций используется режим торгов `TQOB`
