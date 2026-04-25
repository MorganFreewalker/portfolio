package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/gorilla/mux"

	"portfolio-backend/internal/domain"
	"portfolio-backend/internal/usecases"
)

var (
	createAssetSchema     *jsonschema.Resolved
	updateAssetSchema     *jsonschema.Resolved
	deleteAssetSchema     *jsonschema.Resolved
	getSecuritySchema     *jsonschema.Resolved
	getHistoricalSchema   *jsonschema.Resolved
	getBondPaymentsSchema *jsonschema.Resolved
	getSecuritiesSchema   *jsonschema.Resolved
	getDividendsSchema    *jsonschema.Resolved
)

func init() {
	var err error
	createAssetSchema, err = loadSchema("schemas/create-asset.schema.json")
	if err != nil {
		panic(fmt.Sprintf("failed to load create-asset schema: %v", err))
	}
	updateAssetSchema, err = loadSchema("schemas/update-asset.schema.json")
	if err != nil {
		panic(fmt.Sprintf("failed to load update-asset schema: %v", err))
	}
	deleteAssetSchema, err = loadSchema("schemas/delete-asset.schema.json")
	if err != nil {
		panic(fmt.Sprintf("failed to load delete-asset schema: %v", err))
	}
	getSecuritySchema, err = loadSchema("schemas/get-security.schema.json")
	if err != nil {
		panic(fmt.Sprintf("failed to load get-security schema: %v", err))
	}
	getHistoricalSchema, err = loadSchema("schemas/get-historical.schema.json")
	if err != nil {
		panic(fmt.Sprintf("failed to load get-historical schema: %v", err))
	}
	getBondPaymentsSchema, err = loadSchema("schemas/get-bond-payments.schema.json")
	if err != nil {
		panic(fmt.Sprintf("failed to load get-bond-payments schema: %v", err))
	}
	getSecuritiesSchema, err = loadSchema("schemas/get-securities.schema.json")
	if err != nil {
		panic(fmt.Sprintf("failed to load get-securities schema: %v", err))
	}
	getDividendsSchema, err = loadSchema("schemas/get-dividends.schema.json")
	if err != nil {
		panic(fmt.Sprintf("failed to load get-dividends schema: %v", err))
	}
}

func loadSchema(path string) (*jsonschema.Resolved, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read schema file: %w", err)
	}

	schema := new(jsonschema.Schema)
	if err := json.Unmarshal(content, schema); err != nil {
		return nil, fmt.Errorf("failed to unmarshal schema: %w", err)
	}

	resolved, err := schema.Resolve(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve schema: %w", err)
	}

	return resolved, nil
}

type PortfolioAssets struct {
	MOEX    []Asset `json:"moex"`
	Binance []Asset `json:"binance"`
}

type Portfolio struct {
	ID              string          `json:"id"`
	TotalBalance    float64         `json:"totalBalance"`
	TotalCostBasis  float64         `json:"totalCostBasis"`
	TotalPnL        float64         `json:"totalPnL"`
	TotalPnLPercent float64         `json:"totalPnLPercent"`
	LastSyncAt      *string         `json:"lastSyncAt"`
	AssetCount      int             `json:"assetCount"`
	Assets          PortfolioAssets `json:"assets"`
}

type Security struct {
	ID              string   `json:"id"`
	Ticker          string   `json:"ticker"`
	Name            string   `json:"name"`
	Type            string   `json:"type"`
	Currency        string   `json:"currency"`
	Sector          string   `json:"sector"`
	ShortName       string   `json:"shortName"`
	BondCouponValue *float64 `json:"bondCouponValue,omitempty"`
	ISIN            *string  `json:"isin,omitempty"`
	Description     *string  `json:"description,omitempty"`
	Rating          *string  `json:"rating,omitempty"`
}

type Asset struct {
	ID              string   `json:"id"`
	Ticker          string   `json:"ticker"`
	Name            string   `json:"name"`
	Type            string   `json:"type"`
	Quantity        float64  `json:"quantity"`
	AveragePrice    float64  `json:"averagePrice"`
	MarketPrice     float64  `json:"marketPrice"`
	Currency        string   `json:"currency"`
	Sector          string   `json:"sector"`
	ShortName       string   `json:"shortName"`
	BondCouponValue *float64 `json:"bondCouponValue,omitempty"`
	ISIN            *string  `json:"isin,omitempty"`
	Description     *string  `json:"description,omitempty"`
	Rating          *string  `json:"rating,omitempty"`
}

type Handler struct {
	getPortfolioUC     *usecases.GetPortfolioUseCase
	syncAssetsUC       *usecases.SyncAssetsUseCase
	getSecuritiesUC    *usecases.GetSecuritiesInfoUseCase
	getHistoricalUC    *usecases.GetHistoricalPricesUseCase
	getDividendsUC     *usecases.GetDividendsUseCase
	getBondPaymentsUC  *usecases.GetBondPaymentsUseCase
	createAssetUC      *usecases.CreateAssetUseCase
	updateAssetUC      *usecases.UpdateAssetUseCase
	deleteAssetUC      *usecases.DeleteAssetUseCase
	binanceCli         domain.CryptoClient
	portfolioAnalytics *usecases.PortfolioAnalytics
}

func NewHandler(
	getPortfolioUC *usecases.GetPortfolioUseCase,
	syncAssetsUC *usecases.SyncAssetsUseCase,
	getSecuritiesUC *usecases.GetSecuritiesInfoUseCase,
	getHistoricalUC *usecases.GetHistoricalPricesUseCase,
	getDividendsUC *usecases.GetDividendsUseCase,
	getBondPaymentsUC *usecases.GetBondPaymentsUseCase,
	createAssetUC *usecases.CreateAssetUseCase,
	updateAssetUC *usecases.UpdateAssetUseCase,
	deleteAssetUC *usecases.DeleteAssetUseCase,
	binanceCli domain.CryptoClient,
	portfolioAnalytics *usecases.PortfolioAnalytics,
) *Handler {
	return &Handler{
		getPortfolioUC:     getPortfolioUC,
		syncAssetsUC:       syncAssetsUC,
		getSecuritiesUC:    getSecuritiesUC,
		getHistoricalUC:    getHistoricalUC,
		getDividendsUC:     getDividendsUC,
		getBondPaymentsUC:  getBondPaymentsUC,
		createAssetUC:      createAssetUC,
		updateAssetUC:      updateAssetUC,
		deleteAssetUC:      deleteAssetUC,
		binanceCli:         binanceCli,
		portfolioAnalytics: portfolioAnalytics,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rw := NewResponseWriter(w)

	if r.Method == http.MethodOptions {
		rw.WriteOK()
		return
	}

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/securities/{ticker}", h.getSecurityByTicker).Methods(http.MethodGet)
	router.HandleFunc("/api/v1/portfolio", h.getPortfolio).Methods(http.MethodGet)
	router.HandleFunc("/api/v1/sync/assets", h.syncAssets).Methods(http.MethodPost)
	router.HandleFunc("/api/v1/securities", h.getSecurities).Methods(http.MethodGet)
	router.HandleFunc("/api/v1/crypto/{symbol}", h.getCrypto).Methods(http.MethodGet)
	router.HandleFunc("/api/v1/historical/{ticker}", h.getHistorical).Methods(http.MethodGet)
	router.HandleFunc("/api/v1/dividends/{ticker}", h.getDividends).Methods(http.MethodGet)
	router.HandleFunc("/api/v1/bond-payments/{ticker}", h.getBondPayments).Methods(http.MethodGet)
	router.HandleFunc("/api/v1/asset", h.createAsset).Methods(http.MethodPost)
	router.HandleFunc("/api/v1/asset/{ticker}", h.updateAsset).Methods(http.MethodPut)
	router.HandleFunc("/api/v1/asset/{ticker}", h.deleteAsset).Methods(http.MethodDelete)
	router.HandleFunc("/api/v1/analytics", h.getAnalytics).Methods(http.MethodGet)

	router.ServeHTTP(w, r)
}

func (h *Handler) getPortfolio(w http.ResponseWriter, r *http.Request) {
	rw := NewResponseWriter(w)
	ctx := context.Background()

	portfolio, err := h.getPortfolioUC.Execute(ctx)
	if err != nil {
		rw.WriteError(http.StatusInternalServerError, err.Error())
		return
	}

	moexAssets := make([]Asset, len(portfolio.Assets.MOEX))
	for i, a := range portfolio.Assets.MOEX {
		moexAssets[i] = Asset{
			ID:              a.ID,
			Ticker:          a.Ticker,
			Name:            a.Name,
			Type:            string(a.Type),
			Quantity:        a.Quantity,
			AveragePrice:    a.AveragePrice,
			MarketPrice:     a.MarketPrice,
			Currency:        a.Currency,
			Sector:          a.Sector,
			ShortName:       a.ShortName,
			BondCouponValue: a.BondCouponValue,
		}
	}

	binanceAssets := make([]Asset, len(portfolio.Assets.Binance))
	for i, a := range portfolio.Assets.Binance {
		binanceAssets[i] = Asset{
			ID:              a.ID,
			Ticker:          a.Ticker,
			Name:            a.Name,
			Type:            string(a.Type),
			Quantity:        a.Quantity,
			AveragePrice:    a.AveragePrice,
			MarketPrice:     a.MarketPrice,
			Currency:        a.Currency,
			Sector:          a.Sector,
			ShortName:       a.ShortName,
			BondCouponValue: a.BondCouponValue,
		}
	}

	response := Portfolio{
		ID:              "default",
		TotalBalance:    portfolio.TotalBalance,
		TotalCostBasis:  portfolio.TotalCostBasis,
		TotalPnL:        portfolio.TotalPnL,
		TotalPnLPercent: portfolio.TotalPnLPercent,
		LastSyncAt:      nil,
		AssetCount:      portfolio.AssetCount,
		Assets: PortfolioAssets{
			MOEX:    moexAssets,
			Binance: binanceAssets,
		},
	}

	rw.WriteResponse(map[string]interface{}{
		"portfolio": response,
	})
}

func (h *Handler) syncAssets(w http.ResponseWriter, r *http.Request) {
	rw := NewResponseWriter(w)
	ctx := context.Background()

	synced, errors := h.syncAssetsUC.Execute(ctx)

	errs := make([]string, len(errors))
	for i, e := range errors {
		errs[i] = e.Error()
	}

	rw.WriteResponse(map[string]interface{}{
		"success":     len(errors) == 0,
		"syncedCount": synced,
		"errors":      errs,
	})
}

func (h *Handler) getSecurities(w http.ResponseWriter, r *http.Request) {
	rw := NewResponseWriter(w)
	query := r.URL.Query().Get("query")
	ctx := context.Background()

	if query != "" {
		tickers, err := h.getSecuritiesUC.FetchAllTickers(ctx, query)
		if err != nil {
			rw.WriteError(http.StatusInternalServerError, err.Error())
			return
		}

		tickerList := make([]map[string]interface{}, len(tickers))
		for i, t := range tickers {
			tickerList[i] = map[string]interface{}{
				"ticker":    t.SecID,
				"name":      t.ShortName,
				"type":      t.Type,
				"is_traded": t.IsTraded,
			}
		}

		rw.WriteJSON(tickerList)
		return
	}

	assets, err := h.getSecuritiesUC.Execute(ctx)
	if err != nil {
		rw.WriteError(http.StatusInternalServerError, err.Error())
		return
	}

	securityList := make([]Security, len(assets))
	for i, a := range assets {
		securityList[i] = Security{
			ID:              a.ID,
			Ticker:          a.Ticker,
			Name:            a.Name,
			Type:            string(a.Type),
			Currency:        a.Currency,
			Sector:          a.Sector,
			ShortName:       a.ShortName,
			BondCouponValue: a.BondCouponValue,
			ISIN:            a.ISIN,
			Description:     a.Description,
			Rating:          a.Rating,
		}
	}

	rw.WriteJSON(securityList)
}

func (h *Handler) getCrypto(w http.ResponseWriter, r *http.Request) {
	rw := NewResponseWriter(w)
	vars := mux.Vars(r)
	symbol := vars["symbol"]

	ctx := context.Background()
	price, err := h.binanceCli.FetchPrice(ctx, symbol)
	if err != nil {
		rw.WriteError(http.StatusInternalServerError, err.Error())
		return
	}

	rw.WriteResponse(map[string]interface{}{
		"symbol": symbol,
		"price":  price,
	})
}

func (h *Handler) getHistorical(w http.ResponseWriter, r *http.Request) {
	rw := NewResponseWriter(w)
	vars := mux.Vars(r)
	ticker := vars["ticker"]

	period := r.URL.Query().Get("period")
	dateFrom := r.URL.Query().Get("from")
	dateTo := r.URL.Query().Get("till")

	ctx := context.Background()
	response, err := h.getHistoricalUC.Execute(ctx, ticker, period, dateFrom, dateTo)
	if err != nil {
		rw.WriteError(http.StatusBadRequest, err.Error())
		return
	}

	rw.WriteJSON(response)
}

func (h *Handler) createAsset(w http.ResponseWriter, r *http.Request) {
	rw := NewResponseWriter(w)

	var req struct {
		Ticker       string  `json:"ticker"`
		Name         string  `json:"name"`
		Type         string  `json:"type"`
		Quantity     float64 `json:"quantity"`
		AveragePrice float64 `json:"averagePrice"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		rw.WriteError(http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Ticker == "" || req.Name == "" || req.Type == "" {
		rw.WriteError(http.StatusBadRequest, "Missing required fields: ticker, name, type")
		return
	}

	if err := validateRequest(createAssetSchema, req); err != nil {
		rw.WriteError(http.StatusBadRequest, err.Error())
		return
	}

	assetType := domain.AssetType(req.Type)
	if assetType != domain.AssetTypeStock && assetType != domain.AssetTypeBond && assetType != domain.AssetTypeCrypto {
		rw.WriteError(http.StatusBadRequest, "Invalid asset type")
		return
	}

	ctx := context.Background()
	asset, err := h.createAssetUC.Execute(ctx, req.Ticker, req.Name, assetType, req.Quantity, req.AveragePrice)
	if err != nil {
		rw.WriteError(http.StatusInternalServerError, err.Error())
		return
	}

	rw.WriteResponseWithStatus(http.StatusCreated, map[string]interface{}{
		"asset": asset,
	})
}

func (h *Handler) updateAsset(w http.ResponseWriter, r *http.Request) {
	rw := NewResponseWriter(w)

	ctx := context.Background()

	var req struct {
		Ticker string                 `json:"ticker"`
		Fields map[string]interface{} `json:"fields"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		rw.WriteError(http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validateRequest(updateAssetSchema, req); err != nil {
		rw.WriteError(http.StatusBadRequest, err.Error())
		return
	}

	asset, err := h.updateAssetUC.Execute(ctx, req.Ticker, req.Fields)
	if err != nil {
		rw.WriteError(http.StatusInternalServerError, err.Error())
		return
	}

	rw.WriteResponse(map[string]interface{}{
		"asset": asset,
	})
}

func (h *Handler) deleteAsset(w http.ResponseWriter, r *http.Request) {
	rw := NewResponseWriter(w)
	vars := mux.Vars(r)
	ticker := vars["ticker"]

	ctx := context.Background()

	req := struct {
		Ticker string `json:"ticker"`
	}{Ticker: ticker}

	if err := validateRequest(deleteAssetSchema, req); err != nil {
		rw.WriteError(http.StatusBadRequest, err.Error())
		return
	}

	err := h.deleteAssetUC.Execute(ctx, ticker)
	if err != nil {
		rw.WriteError(http.StatusInternalServerError, err.Error())
		return
	}

	rw.WriteResponse(map[string]interface{}{
		"success": true,
	})
}

func (h *Handler) getDividends(w http.ResponseWriter, r *http.Request) {
	rw := NewResponseWriter(w)
	vars := mux.Vars(r)
	ticker := vars["ticker"]

	ctx := context.Background()

	req := struct {
		Ticker string `json:"ticker"`
	}{Ticker: ticker}

	if err := validateRequest(getDividendsSchema, req); err != nil {
		rw.WriteError(http.StatusBadRequest, err.Error())
		return
	}

	response, err := h.getDividendsUC.Execute(ctx, ticker)
	if err != nil {
		rw.WriteError(http.StatusInternalServerError, err.Error())
		return
	}

	rw.WriteResponse(map[string]interface{}{
		"ticker":    response.Ticker,
		"dividends": response.Dividends,
	})
}

func (h *Handler) getBondPayments(w http.ResponseWriter, r *http.Request) {
	rw := NewResponseWriter(w)
	vars := mux.Vars(r)
	ticker := vars["ticker"]

	from := r.URL.Query().Get("from")
	till := r.URL.Query().Get("till")

	ctx := context.Background()

	req := struct {
		Ticker string `json:"ticker"`
		From   string `json:"from,omitempty"`
		Till   string `json:"till,omitempty"`
	}{Ticker: ticker, From: from, Till: till}

	if err := validateRequest(getBondPaymentsSchema, req); err != nil {
		rw.WriteError(http.StatusBadRequest, err.Error())
		return
	}

	response, err := h.getBondPaymentsUC.Execute(ctx, ticker, from, till)
	if err != nil {
		rw.WriteError(http.StatusBadRequest, err.Error())
		return
	}

	rw.WriteResponse(map[string]interface{}{
		"ticker":               ticker,
		"couponpayments":       response.CouponPayments,
		"amortizationpayments": response.AmortizationPayments,
	})
}

func (h *Handler) getAnalytics(w http.ResponseWriter, r *http.Request) {
	rw := NewResponseWriter(w)

	if h.portfolioAnalytics == nil {
		rw.WriteError(http.StatusNotImplemented, "Analytics service not configured")
		return
	}

	ctx := context.Background()
	portfolio, err := h.getPortfolioUC.Execute(ctx)
	if err != nil {
		rw.WriteError(http.StatusInternalServerError, err.Error())
		return
	}

	riskMetrics, err := h.portfolioAnalytics.CalculateRiskMetrics(ctx, portfolio)
	if err != nil {
		rw.WriteError(http.StatusInternalServerError, fmt.Sprintf("failed to calculate risk metrics: %v", err))
		return
	}

	sectorMetrics := h.portfolioAnalytics.CalculateSectorMetrics(portfolio)

	rw.WriteResponse(map[string]interface{}{
		"risk_metrics":   riskMetrics,
		"sector_metrics": sectorMetrics,
	})
}

func (h *Handler) getSecurityByTicker(w http.ResponseWriter, r *http.Request) {
	rw := NewResponseWriter(w)
	vars := mux.Vars(r)
	ticker := vars["ticker"]
	fmt.Printf("getSecurityByTicker called with ticker: %s\n", ticker)

	assetTypeStr := r.URL.Query().Get("type")
	assetType := domain.AssetTypeStock
	if assetTypeStr == "BOND" {
		assetType = domain.AssetTypeBond
	} else if assetTypeStr == "CRYPTO" {
		assetType = domain.AssetTypeCrypto
	}

	ctx := context.Background()

	req := struct {
		Ticker string `json:"ticker"`
		Type   string `json:"type,omitempty"`
	}{Ticker: ticker, Type: assetTypeStr}

	if err := validateRequest(getSecuritySchema, req); err != nil {
		rw.WriteError(http.StatusBadRequest, err.Error())
		return
	}

	asset, err := h.getSecuritiesUC.FetchAssetInfo(ctx, ticker, assetType)
	if err != nil {
		rw.WriteError(http.StatusInternalServerError, err.Error())
		return
	}

	rw.WriteJSON(map[string]interface{}{
		"ticker":      asset.Ticker,
		"name":        asset.Name,
		"type":        string(asset.Type),
		"marketPrice": asset.MarketPrice,
	})
}

func validateRequest(schema *jsonschema.Resolved, data interface{}) error {
	if schema == nil {
		return nil
	}
	if err := schema.Validate(data); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}
	return nil
}
