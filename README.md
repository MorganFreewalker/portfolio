# Portfolio Investment Tracker

Full-stack portfolio tracking application with clean architecture, integrating real-time data from Moscow Exchange (MOEX).

## Architecture

This project follows **Domain-Driven Design (DDD)** with **Clean Architecture** principles:

```
/ 
├── portfolio-backend/      # Backend (Go)
│   ├── cmd/                 # Application entry points
│   ├── internal/            # Application-specific code
│   │   ├── api/            # HTTP handlers and transport layer
│   │   ├── domain/         # Business logic, entities, interfaces
│   │   ├── persistence/    # Database implementations
│   │   └── usecases/       # Business use cases
│   └── internal/clients/   # External API clients (MOEX, Binance)
│
├── portfolio-frontend/     # Frontend (Next.js + MaterialUI + Chart.js)
│   ├── src/
│   │   ├── app/            # Next.js App Router pages
│   │   ├── components/     # React components
│   │   │   ├── Dashboard.tsx          # Portfolio dashboard
│   │   │   ├── AllocationChart.tsx    # Asset allocation chart
│   │   │   ├── AssetTable.tsx         # Asset data table
│   │   │   └── ProjectedReturnsChart.tsx  # Predictions chart
│   │   ├── lib/            # Shared utilities
│   │   ├── domain/         # Clean architecture - domain layer
│   │   │   ├── types/      # Domain types and interfaces
│   │   │   ├── interfaces/ # Repository and use case interfaces
│   │   │   └── services/   # Domain services
│   │   └── data/           # Clean architecture - data layer
│   │       ├── api/        # API clients
│   │       └── repositories/ # Repository implementations
│   └── public/             # Static assets
```

### Dependency Flow (Clean Architecture)

```
 ┌─────────────┐
 │ Presentation│
 │   Layer     │───▶ Controllers/Harders
 └──────┬──────┘
        ▼
 ┌─────────────┐
 │   Domain    │───▶ Use Cases, Interfaces
 │   Layer     │
 └──────┬──────┘
        ▼
 ┌─────────────┐
 │   Data      │───▶ Repositories, API Clients
 │   Layer     │
 └─────────────┘
```

## Technology Stack

### Backend
- **Framework**: Go (Gorilla Mux, GORM)
- **Database**: SQLite (PostgreSQL-ready via GORM)
- **External APIs**: MOEX ISS XML API, Binance API
- **Pattern**: Clean Architecture with Repository and Use Case patterns
- **Documentation**: Swagger (OpenAPI)

### Frontend
- **Build Tool**: Next.js 14 (App Router)
- **Framework**: React 18 + TypeScript
- **Styling**: MaterialUI + Tailwind CSS
- **Charts**: Chart.js + react-chartjs-2 (Pie, Line)
- **Data Fetching**: React Query (@tanstack/react-query)

## Features

- ✅ **Portfolio tracking**: View total balance, PnL (% and absolute)
- ✅ **Asset allocation**: Donut chart showing stocks vs bonds vs crypto distribution
- ✅ **Currency distribution**: Pie chart for currency breakdown
- ✅ **Predictions**: Projected income with confidence intervals
- ✅ **Asset table**: Ticker, quantity, average price, market price, current PnL
- ✅ **Real-time sync**: Click "Sync Now" to fetch current prices from MOEX
 - ✅ **Clean API**: RESTful endpoints with Swagger docs
 - ✅ **Dividends tracking**: Fetch dividends from MOEX for portfolio assets

## Getting Started

### Prerequisites

- Node.js 18+
- npm 10+
- Go 1.21+ (for backend)

### Backend Setup

```bash
cd portfolio-backend

# Run the backend server
go run cmd/server/main.go
```

Backend runs on `http://localhost:8080`
- API: `http://localhost:8080/api/v1/portfolio`
- Swagger Docs: `http://localhost:8080/swagger.json`

### Frontend Setup

```bash
cd portfolio-frontend

# Install dependencies
npm install

# Start development server
npm run dev
```

Frontend runs on `http://localhost:3000`

## Data Flow

1. **Initial Setup**: The backend seeds the database with sample assets from MOEX
2. **Manual Sync**: Click "Sync Now" to fetch current prices from MOEX
3. **Calculation**: PnL calculated as: `(marketPrice - averagePrice) × quantity`

### API Endpoints

| Method | Endpoint | Description |
|--------|----------|--------|
| GET | `/api/v1/portfolio` | Get portfolio summary and all assets |
| POST | `/api/v1/sync/assets` | Sync asset prices from MOEX |
| GET | `/api/v1/securities` | Get list of all securities |
| GET | `/api/v1/crypto/{symbol}` | Get crypto price from Binance |
| GET | `/api/v1/dividends/{ticker}` | Get dividends from MOEX for a ticker |

## Project Structure

### Backend (`portfolio-backend/`)

```
internal/
├── api/                    # HTTP handlers (Gorilla Mux)
│   ├── handler.go         # Main request router
│   └── doc.go             # Swagger annotations
├── domain/                # Business logic layer
│   ├── models.go          # Asset, Portfolio entities
│   └── usecases/          # Use case interfaces
 │       ├── get-portfolio.go
 │       ├── sync-assets.go
 │       ├── create-asset.go
 │       ├── update-asset.go
 │       ├── delete-asset.go
 │       ├── get-securities-info.go
 │       └── get-dividends.go
├── persistence/           # Database layer
│   └── sqlite.go          # GORM SQLite implementation
└── clients/               # External API clients
    ├── moex/              # MOEX ISS XML client
    └── binance/           # Binance API client
cmd/
└── server/                # Application entry point
    └── main.go
```

### Frontend (`portfolio-frontend/`)

```
src/
├── app/                   # Next.js App Router
│   ├── layout.tsx         # Root layout with theme provider
│   └── page.tsx           # Dashboard page
├── components/            # React components
│   ├── Dashboard.tsx             # Portfolio KPI dashboard
│   ├── AllocationChart.tsx       # Asset allocation Pie chart
│   ├── AssetTable.tsx            # Asset data table
│   ├── ProjectedReturnsChart.tsx # Income predictions
│   ├── SyncButton.tsx            # Sync action button
│   └── ThemeWrapper.tsx          # MaterialUI theme provider
├── lib/
│   ├── theme.ts           # MaterialUI theme configuration
│   ├── utils.ts           # Shared utilities (formatCurrency, etc.)
│   └── api-client.ts      # API client
├── domain/                # Clean Architecture - Domain Layer
│   ├── types/
│   │   ├── index.ts
│   │   └── portfolio.types.ts
│   ├── interfaces/
│   │   ├── index.ts
│   │   ├── portfolio.repository.ts
│   │   └── use-cases.ts
│   └── services/
│       ├── index.ts
│       └── portfolio.service.ts
└── data/                  # Clean Architecture - Data Layer
    ├── index.ts
    ├── api/
    │   └── portfolio-api.ts
    └── repositories/
        └── portfolio.repository.ts
```

## Architecture Principles

### Clean Architecture Layers

1. **Domain Layer** (innermost) 
   - Pure business logic
   - No external dependencies
   - Repository interfaces defined here
   - Use case interfaces

2. **Data Layer**
   - Repository implementations
   - API clients
   - Depends on Domain interfaces only

3. **Presentation Layer**
   - HTTP handlers (Go backend)
   - React components (Next.js frontend)
   - Routing and view rendering

### Key Patterns

- **Repository Pattern**: Decouples business logic from data access
- **Use Case Pattern**: Each business action is a self-contained unit
- **Dependency Inversion**: High-level modules depend on abstractions
- **Separation of Concerns**: Clear boundaries between layers

## Development

### Running in Development

```bash
# Terminal 1: Backend
cd portfolio-backend && go run cmd/server/main.go

# Terminal 2: Frontend
cd portfolio-frontend && npm run dev
```

### Building for Production

```bash
# Backend
cd portfolio-backend && go build -o server cmd/server/main.go

# Frontend
cd portfolio-frontend && npm run build
npm run start
```

## Testing

### Backend Tests

```bash
cd portfolio-backend
go test ./...
```

### Frontend E2E Tests

```bash
cd portfolio-frontend
npm test  # Playwright tests
```

## Migration Guide: SQLite → PostgreSQL

The data layer is abstracted, so switching databases is simple:

1. **Go Backend**: Change SQLite driver to PostgreSQL driver in `persistence/sqlite.go`
2. **Next.js Frontend**: Update `NEXT_PUBLIC_API_URL` environment variable
3. **No changes needed in Domain or Use Cases**

## License

MIT