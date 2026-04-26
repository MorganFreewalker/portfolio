# Portfolio Investment Tracker - Architecture Design

## Tech Stack

### Backend
- **Framework**: Go (Gorilla Mux)
- **ORM**: GORM with SQLite (PostgreSQL-ready)
- **Pattern**: Clean Architecture - Repository, Use Case patterns
- **External APIs**: MOEX ISS XML API, Binance API
- **Documentation**: Swagger (OpenAPI)

### Frontend
- **Build Tool**: Next.js 14 (App Router)
- **Framework**: React 18 + TypeScript
- **Styling**: MaterialUI + Tailwind CSS
- **Charts**: Chart.js + react-chartjs-2
- **Data Fetching**: @tanstack/react-query (server state management)

---

## Diagrams

### Database Schema (ER Diagram)

```mermaid
erDiagram
    ASSETS {
        string id PK
        string ticker UK
        string name
        string type
        float quantity
        float average_price
        float market_price
        float nullable bond_coupon_value
        datetime nullable last_sync_at
        datetime created_at
        datetime updated_at
    }
    
    ASSETS ||--o| ASSETS : "" 
    
    note for ASSETS
      type: STOCK | BOND | CRYPTO
      UK: Unique constraint on ticker
      PK: Primary key
    end note
```

### Data Flow (Backend Request Processing)

```mermaid
sequenceDiagram
    participant Client
    participant Router
    participant Handler
    participant UseCase
    participant Repository
    participant Database
    participant ExternalAPI

    Client->>Router: GET /api/v1/portfolio
    Router->>Handler: Route to GetPortfolioHandler
    Handler->>UseCase: Execute GetPortfolioUseCase
    UseCase->>Repository: FindAll(ctx)
    Repository->>Database: SELECT * FROM assets
    Database-->>Repository: Asset records
    Repository-->>UseCase: []domain.Asset
    alt Crypto assets found
        UseCase->>ExternalAPI: GET Binance price
        ExternalAPI-->>UseCase: Crypto price
    end
    alt MOEX assets found
        UseCase->>ExternalAPI: GET MOEX XML
        ExternalAPI-->>UseCase: Security data
    end
    UseCase->>UseCase: Calculate portfolio totals
    UseCase-->>Handler: *domain.Portfolio
    Handler-->>Client: JSON response
```

### Portfolio Sync Sequence Diagram

```mermaid
sequenceDiagram
    participant User
    participant Frontend
    participant Backend
    participant UseCase
    participant Repo
    participant MOEX
    participant DB

    User->>Frontend: Click "Sync Now"
    Frontend->>Frontend: Set loading state
    Frontend->>Backend: POST /api/v1/sync/assets
    Backend->>UseCase: Execute SyncAssetsUseCase
    
    loop For each asset
        UseCase->>MOEX: GET security price by ticker
        MOEX-->>UseCase: XML response with price
        UseCase->>UseCase: Parse XML data
        UseCase->>Repo: Upsert(asset)
        Repo->>DB: INSERT OR UPDATE
        DB-->>Repo: Success
        Repo-->>UseCase: Success
    end
    
    UseCase->>UseCase: Return syncedCount, errors
    UseCase-->>Backend: SyncResult
    Backend-->>Frontend: JSON {success, count}
    Frontend->>Frontend: Refetch portfolio
    Frontend-->>User: Update UI with new prices
```


---

## Dependency Rule

```
Presentation → Domain (√)
Data → Domain (implements) (√)
Domain → Data (×) - MUST NOT DEPEND
Domain → Presentation (×) - MUST NOT DEPEND
```

---

## Directory Structure

```
portfolio-backend/
├── cmd/
│   └── server/
│       └── main.go                    # Application entry point
├── internal/
│   ├── api/                          # HTTP handlers (Gorilla Mux)
│   │   ├── handler.go                # Request router
│   │   └── doc.go                    # Swagger annotations
│   ├── domain/                       # Domain Layer
│   │   ├── models.go                 # Asset, Portfolio entities
│   │   └── usecases/                 # Use case interfaces
│   │       ├── get-portfolio.go
│   │       ├── sync-assets.go
│   │       ├── create-asset.go
│   │       ├── update-asset.go
│   │       ├── delete-asset.go
│   │       └── get-securities-info.go
│   ├── persistence/                  # Database
│   │   └── sqlite.go                 # GORM SQLite implementation
│   └── clients/                      # External API clients
│       ├── moex/                     # MOEX ISS XML client
│       └── binance/                  # Binance API client
├── portfolio.db                      # SQLite database
└── go.mod


portfolio-frontend/
├── src/
│   ├── app/                          # Next.js App Router
│   │   ├── layout.tsx                # Root layout with theme
│   │   └── page.tsx                  # Dashboard page
│   ├── components/                   # React components
│   │   ├── Dashboard.tsx             # Portfolio KPI dashboard
│   │   ├── AllocationChart.tsx       # Asset allocation Pie chart
│   │   ├── AssetTable.tsx            # Asset data table
│   │   ├── ProjectedReturnsChart.tsx # Income predictions
│   │   ├── SyncButton.tsx            # Sync action button
│   │   └── ThemeWrapper.tsx          # MaterialUI theme provider
│   ├── lib/                          # Shared utilities
│   │   ├── theme.ts                  # MaterialUI theme config
│   │   ├── utils.ts                  # Helper functions
│   │   └── api-client.ts             # API client
│   ├── domain/                       # Clean Architecture - Domain
│   │   ├── types/
│   │   │   ├── portfolio.types.ts
│   │   │   └── index.ts
│   │   ├── interfaces/
│   │   │   ├── portfolio.repository.ts
│   │   │   ├── use-cases.ts
│   │   │   └── index.ts
│   │   └── services/
│   │       ├── portfolio.service.ts
│   │       └── index.ts
│   └── data/                         # Clean Architecture - Data
│       ├── index.ts
│       ├── api/
│       │   └── portfolio-api.ts
│       └── repositories/
│           └── portfolio.repository.ts
├── next.config.js
└── package.json
```

---

## Domain Model

### Entity: Asset

```go
// Domain entity (no database decorators)
type Asset struct {
    ID              string
    Ticker          string
    Name            string
    Type            AssetType
    Quantity        float64
    AveragePrice    float64
    MarketPrice     float64
    BondCouponValue *float64
    LastSyncAt      *time.Time
    CreatedAt       time.Time
    UpdatedAt       time.Time
}

type AssetType string

const (
    AssetTypeStock  AssetType = "STOCK"
    AssetTypeBond   AssetType = "BOND"
    AssetTypeCrypto AssetType = "CRYPTO"
)
```

### Entity: Portfolio

```go
type Portfolio struct {
    ID              string
    Assets          []Asset
    TotalBalance    float64
    TotalCostBasis  float64
    TotalPnL        float64
    TotalPnLPercent float64
    LastSyncAt      *time.Time
    AssetCount      int
}
```

---

## Repository Interfaces (Domain Layer)

```go
type AssetRepository interface {
    FindAll(ctx context.Context) ([]Asset, error)
    FindByTicker(ctx context.Context, ticker string) (*Asset, error)
    Upsert(ctx context.Context, asset *Asset) error
    Delete(ctx context.Context, id string) error
}
```

---

## Use Cases

### 1. GetPortfolioUseCase

**Description**: Calculate portfolio totals from assets on-the-fly.

```go
type GetPortfolioUseCase struct {
    assetRepo domain.AssetRepository
    cryptoCli domain.CryptoClient
    fiatCli   domain.FiatClient
}

func (u *GetPortfolioUseCase) Execute(ctx context.Context) (*domain.Portfolio, error) {
    // 1. Fetch all assets
    assets, err := u.assetRepo.FindAll(ctx)
    
    // 2. Fetch market prices (crypto from Binance, fiat from MOEX)
    // 3. Calculate totals
    // 4. Return portfolio with calculated metrics
}
```

### 2. SyncAssetsUseCase (MOEX Integration)

**Description**: Fetch current market prices from MOEX API and update assets.

```go
type SyncAssetsUseCase struct {
    assetRepo domain.AssetRepository
    moexCli   domain.FiatClient
}

func (u *SyncAssetsUseCase) Execute(ctx context.Context) (int, []error) {
    // 1. Fetch from MOEX XML endpoints
    // 2. Parse responses
    // 3. Upsert assets
    // 4. Return count and errors
}
```

### 3. Asset Persistence (Infrastructure Layer)

```go
type sqliteDB struct {
    db *gorm.DB
}

func (s *sqliteDB) FindAll(ctx context.Context) ([]domain.Asset, error) {
    var dbAssets []persistence.Asset
    err := s.db.WithContext(ctx).Find(&dbAssets).Error
    
    // Convert to domain entities
    result := make([]domain.Asset, len(dbAssets))
    for i, a := range dbAssets {
        result[i] = *a.ToDomain()
    }
    return result, nil
}

func (s *sqliteDB) Upsert(ctx context.Context, asset *domain.Asset) error {
    dbAsset := FromDomain(asset)
    return s.db.WithContext(ctx).Clauses(clause.OnConflict{
        Columns:   []clause.Column{{Name: "ticker"}},
        DoUpdates: clause.AssignmentColumns([]string{"name", "quantity", "average_price", "market_price", "bond_coupon_value"}),
    }).Create(dbAsset).Error
}
```

---

## SQLite Schema

```sql
-- assets table
CREATE TABLE assets (
    id TEXT PRIMARY KEY,
    ticker TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    type TEXT NOT NULL,
    quantity REAL NOT NULL DEFAULT 0,
    average_price REAL NOT NULL DEFAULT 0,
    market_price REAL NOT NULL DEFAULT 0,
    bond_coupon_value REAL,
    last_sync_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_assets_ticker ON assets(ticker);
CREATE INDEX idx_assets_type ON assets(type);
```

---

## REST API Contracts

### Get Portfolio

```
GET /api/v1/portfolio

Response: 200 OK
{
    "data": {
        "portfolio": {
            "id": "default",
            "totalBalance": 3596415.00,
            "totalCostBasis": 1569300.00,
            "totalPnL": 2027115.00,
            "totalPnLPercent": 129.2,
            "assetCount": 5,
            "lastSyncAt": null,
            "assets": [...]
        }
    }
}
```

### Sync Assets

```
POST /api/v1/sync/assets

Response: 200 OK
{
    "data": {
        "success": true,
        "syncedCount": 5,
        "errors": []
    }
}
```

### Get Securities

```
GET /api/v1/securities

Response: 200 OK
[
    {
        "id": "uuid",
        "ticker": "SBER",
        "name": "Sberbank",
        "type": "STOCK",
        "quantity": 1000,
        "averagePrice": 250.00,
        "marketPrice": 315.92,
        "bondCouponValue": null
    }
]
```

### Get Crypto Price

```
GET /api/v1/crypto/BTC

Response: 200 OK
{
    "data": {
        "symbol": "BTC",
        "price": 45230.50
    }
}
```

---

## Frontend Components

### Dashboard Structure

```
Portfolio Tracker
[Sync Now] [Sync Status]

┌──────┬──────┬──────┬──────┐
│Total │Cost  │ PnL  │ % PnL│
│Balance│Basis │      │      │
└──────┴──────┴──────┴──────┘

┌─────────────────┬──────────────────┐
│Allocation Chart │Projected Returns │
│(Donut)          │(Line chart)      │
└─────────────────┴──────────────────┘

┌─────────────────────────────────────┐
│          Asset Table                │
│(Ticker, Type, Qty, Price, PnL)     │
└─────────────────────────────────────┘
```

### Component Specifications

#### Chart.js Components
- **AllocationChart**: Pie chart showing stocks vs bonds vs crypto distribution
- **CurrencyChart**: Pie chart for currency breakdown (RUB)
- **ProjectedReturnsChart**: Line chart with 7% annual growth projection

---

## Environment Variables

### Backend (.env)
```env
PORT=8080
DATABASE_PATH=portfolio.db
MOEX_BASE_URL=https://iss.moex.com/iss
```

### Frontend (.env.local)
```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

---

## Migration Path to PostgreSQL

1. **Update GORM driver in `internal/persistence/sqlite.go`:**
   ```go
   import "gorm.io/driver/postgres"
   
   func OpenPostgresDB() *gorm.DB {
       dsn := "host=localhost user=postgres password=postgres dbname=portfolio port=5432"
       return gorm.Open(postgres.Open(dsn), &gorm.Config{})
   }
   ```

2. **Domain layer remains unchanged** - only infrastructure changes

**Why Clean Architecture helps:**
- Domain layer remains unchanged
- Only Infrastructure layer (GORM entities) needs adapter changes
- Repository interface contracts stay the same
- API layer (handlers) stays the same

---

## Build Order

1. ✅ Analysis (this document)
2. Backend: Domain Layer (entities, interfaces, use cases)
3. Backend: Infrastructure Layer (GORM, repositories)
4. Backend: MOEX client integration
5. Backend: API Layer (handlers, Swagger)
6. Frontend: Setup Next.js with MaterialUI
7. Frontend: Components (charts, table, dashboard)
8. Integration: Connect frontend to backend
9. Verification: Test E2E with Playwright

---

## Architecture Revisions (April 2026)

### April 8, 2026 - Business Logic Centralization

**Problem**: Frontend was implementing ticker-specific logic (sector/currency lookup) instead of receiving this data from backend.

**Changes**:

#### Backend Changes

1. **New `AssetEnricherService`** (`internal/usecases/asset-enricher.go`)
   - Centralized sector/currency mapping logic
   - Provides `GetSectorForTicker()` and `GetCurrencyForTicker()` methods
   - Implemented via map lookups (same data as previously in use-cases)

2. **Updated Use Cases**
   - `GetPortfolioUseCase`: Now accepts `AssetEnricherService` and calls `EnrichPortfolio()`
   - `SyncAssetsUseCase`: Now accepts `AssetEnricherService` and enriches assets before persistence
   - `GetSecuritiesInfoUseCase`: Now accepts `AssetEnricherService` and enriches all assets
   - `CreateAssetUseCase`: Now accepts `AssetEnricherService` and enriches new assets

3. **Updated Handler** (`internal/api/handler.go`)
   - Added `currency`, `sector`, `shortName` fields to `/api/v1/portfolio` response

#### Frontend Changes

1. **Updated `CurrencyDistributionChart.tsx`**
   - Removed ticker pattern matching (`isUSDTicker`, `isMOEXTicker`)
   - Now uses `asset.currency` from backend data
   - Falls back to 'Unknown' if backend doesn't provide currency

2. **Updated Types** (`src/domain/types/portfolio.types.ts`)
   - Already had `currency`, `sector` as optional fields

**Architecture Principles Maintained**:
- Frontend has NO knowledge of ticker patterns
- Frontend uses backend-provided sector/currency data
- All business logic for ticker analysis remains in backend
- Backend domain layer is still free of framework dependencies

---

*Document last updated: 2026-04-08*