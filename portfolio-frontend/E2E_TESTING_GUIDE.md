# Portfolio Investment Tracker - E2E Testing Guide

## Running E2E Tests with Playwright

### Prerequisites

- Node.js 18+
- Backend server running on `http://localhost:8080`
- Frontend server running on `http://localhost:3000`

### Quick Start

```bash
# Terminal 1: Start Backend
cd portfolio-backend
go run cmd/server/main.go

# Terminal 2: Start Frontend
cd portfolio-frontend
npm run dev

# Terminal 3: Run E2E tests
cd portfolio-frontend
npm test
```

### Test Scripts

```bash
# Run all tests
npm test

# Run tests in headed mode (open browser)
npm run test:headed

# Run tests in UI mode (playwright inspector)
npm run test:ui

# Run specific test file
npx playwright test tests/asset-crud.spec.ts

# Run with specific browser
npx playwright test --project=chromium
```

### Test Coverage

| Category | File | Tests |
|----------|------|-----:|
| Dashboard & Portfolio | `src/e2e/dashboard.spec.ts` | 7 |
| Ticker Search | `tests/ticker-search.test.ts` | 2 |
| CRUD Operations | `tests/asset-crud.spec.ts` | 9 |
| Charts & UI | `tests/charts-and-ui.spec.ts` | 14 |
| **TOTAL** | **4 test files** | **32+ tests** |

### Test Categories

**Critical Path Tests:**
- ✅ Portfolio loading and data display
- ✅ Asset table CRUD operations (create, read, delete)
- ✅ Ticker search with autocomplete
- ✅ Asset synchronization
- ✅ Data persistence after refresh

**Visual & UI Tests:**
- ✅ Chart rendering (allocation, projected returns)
- ✅ Responsive design (mobile, tablet, desktop)
- ✅ Sorting functionality
- ✅ Error handling and loading states

**Edge Cases:**
- ✅ Empty state handling
- ✅ Network error simulation
- ✅ Concurrent requests
- ✅ Rapid button clicks
- ✅ Browser navigation (back/forward, refresh)

### Known Test Limitations

1. **Database state dependencies**: Tests expect pre-seeded database with sample assets (SBER, GAZP, LKOH, ALRS, MAGN)
2. **MOEX API rate limits**: Ticker search depends on external MOEX API
3. **Timing sensitivity**: Some tests use `waitForTimeout()` for async UI updates

### Continuous Integration

Add to CI/CD pipeline:

```yaml
# .github/workflows/e2e-tests.yml
name: E2E Tests
on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '18'
          cache: 'npm'
          
      - name: Install dependencies
        run: npm ci
        
      - name: Install Playwright
        run: npx playwright install --with-deps
        
      - name: Start backend
        run: |
          cd portfolio-backend
          go run cmd/server/main.go &
          sleep 5
        
      - name: Build frontend
        run: cd portfolio-frontend && npm run build
        
      - name: Start frontend
        run: |
          cd portfolio-frontend
          npm run start &
          sleep 5
        
      - name: Run E2E tests
        run: cd portfolio-frontend && npm test
        
      - name: Upload test results
        uses: actions/upload-artifact@v3
        if: always()
        with:
          name: playwright-report
          path: playwright-report/
```

### Manual Testing

For local development with live browser:

```bash
npm run test:headed
# or
npm run test:ui
```

This opens a Playwright inspector with:
- Step-by-step execution
- Element picker
- DOM inspection
- Network tab

### Troubleshooting

**Test fails with ERR_CONNECTION_REFUSED:**
```
Ensure both servers are running:
cd portfolio-backend && go run cmd/server/main.go
cd portfolio-frontend && npm run dev
```

**Tests timeout:**
```
Increase timeout in test or dev server response time
npm run test:headed -- --timeout=300000
```

**Database empty:**
```
Backend seeds database on startup. Delete portfolio.db to reset.
rm /path/to/portfolio/db
```

### Reporting

Test results are saved to:
- `playwright-report/index.html` - Interactive HTML report
- `playwright-results.json` - Machine-readable results
- `test-results/` - Screenshots and videos of failures

---

**Last Updated:** 2026-04-25  
**Total Test Files:** 4  
**Total Tests:** 32+  
**Status:** Active Development
