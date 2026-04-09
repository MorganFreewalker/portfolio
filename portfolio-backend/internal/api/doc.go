package api

// swagger:route GET /api/v1/portfolio portfolio getPortfolio
//
// Get portfolio summary with all assets
//
// responses:
//   200: PortfolioResponse
//   500: ErrorResponse

// swagger:route POST /api/v1/sync/assets portfolio syncAssets
//
// Sync assets from MOEX
//
// responses:
//   200: SyncResponse
//   500: ErrorResponse

// swagger:route GET /api/v1/securities portfolio getSecurities
//
// Get list of all securities
//
// responses:
//   200: SecuritiesResponse
//   500: ErrorResponse

// swagger:route GET /api/v1/crypto/{symbol} portfolio getCrypto
//
// Get crypto asset price from Binance
//
// responses:
//   200: CryptoPriceResponse
//   400: ErrorResponse
//   500: ErrorResponse
