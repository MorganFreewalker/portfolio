package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"

	"portfolio-backend/internal/domain"
	"portfolio-backend/internal/usecases"
)

type Portfolio struct {
	ID              string  `json:"id"`
	TotalBalance    float64 `json:"totalBalance"`
	TotalCostBasis  float64 `json:"totalCostBasis"`
	TotalPnL        float64 `json:"totalPnL"`
	TotalPnLPercent float64 `json:"totalPnLPercent"`
	LastSyncAt      *string `json:"lastSyncAt"`
	AssetCount      int     `json:"assetCount"`
	Assets          []Asset `json:"assets"`
}

type Security struct {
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
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Access-Control-Expose-Headers", "Content-Type, Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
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
	ctx := context.Background()
	portfolio, err := h.getPortfolioUC.Execute(ctx)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": err.Error(),
		})
		return
	}

	assets := make([]Asset, len(portfolio.Assets))
	for i, a := range portfolio.Assets {
		assets[i] = Asset{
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
		Assets:          assets,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": map[string]interface{}{
			"portfolio": response,
		},
	})
}

func (h *Handler) syncAssets(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	synced, errors := h.syncAssetsUC.Execute(ctx)

	errs := make([]string, len(errors))
	for i, e := range errors {
		errs[i] = e.Error()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": map[string]interface{}{
			"success":     len(errors) == 0,
			"syncedCount": synced,
			"errors":      errs,
		},
	})
}

func (h *Handler) getSecurities(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")

	ctx := context.Background()
	if query != "" {
		tickers, err := h.getSecuritiesUC.FetchAllTickers(ctx, query)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"message": err.Error(),
			})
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

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"tickers": tickerList,
		})
	} else {
		assets, err := h.getSecuritiesUC.Execute(ctx)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"message": err.Error(),
			})
			return
		}

		securityList := make([]Security, len(assets))
		for i, a := range assets {
			securityList[i] = Security{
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
				ISIN:            a.ISIN,
				Description:     a.Description,
				Rating:          a.Rating,
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(securityList)
	}
}

func (h *Handler) getCrypto(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	symbol := vars["symbol"]

	ctx := context.Background()
	price, err := h.binanceCli.FetchPrice(ctx, symbol)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": map[string]interface{}{
			"symbol": symbol,
			"price":  price,
		},
	})
}

func (h *Handler) getHistorical(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	ticker := vars["ticker"]

	period := r.URL.Query().Get("period")
	dateFrom := r.URL.Query().Get("from")
	dateTo := r.URL.Query().Get("till")

	ctx := context.Background()
	response, err := h.getHistoricalUC.Execute(ctx, ticker, period, dateFrom, dateTo)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) createAsset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Ticker       string  `json:"ticker"`
		Name         string  `json:"name"`
		Type         string  `json:"type"`
		Quantity     float64 `json:"quantity"`
		AveragePrice float64 `json:"averagePrice"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Invalid request body",
		})
		return
	}

	if req.Ticker == "" || req.Name == "" || req.Type == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Missing required fields: ticker, name, type",
		})
		return
	}

	assetType := domain.AssetType(req.Type)
	if assetType != domain.AssetTypeStock && assetType != domain.AssetTypeBond && assetType != domain.AssetTypeCrypto {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Invalid asset type",
		})
		return
	}

	ctx := context.Background()
	asset, err := h.createAssetUC.Execute(ctx, req.Ticker, req.Name, assetType, req.Quantity, req.AveragePrice)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": map[string]interface{}{
			"asset": asset,
		},
	})
}

func (h *Handler) updateAsset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Ticker string                 `json:"ticker"`
		Fields map[string]interface{} `json:"fields"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Invalid request body",
		})
		return
	}

	if req.Ticker == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Missing ticker",
		})
		return
	}

	ctx := context.Background()
	asset, err := h.updateAssetUC.Execute(ctx, req.Ticker, req.Fields)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": map[string]interface{}{
			"asset": asset,
		},
	})
}

func (h *Handler) deleteAsset(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	ticker := vars["ticker"]

	ctx := context.Background()
	err := h.deleteAssetUC.Execute(ctx, ticker)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": map[string]interface{}{
			"success": true,
		},
	})
}

func (h *Handler) getDividends(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	ticker := vars["ticker"]

	ctx := context.Background()
	response, err := h.getDividendsUC.Execute(ctx, ticker)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": map[string]interface{}{
			"ticker":    response.Ticker,
			"dividends": response.Dividends,
		},
	})
}

func (h *Handler) getBondPayments(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	ticker := vars["ticker"]

	from := r.URL.Query().Get("from")
	till := r.URL.Query().Get("till")

	ctx := context.Background()
	response, err := h.getBondPaymentsUC.Execute(ctx, ticker, from, till)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": map[string]interface{}{
			"ticker":               ticker,
			"couponpayments":       response.CouponPayments,
			"amortizationpayments": response.AmortizationPayments,
		},
	})
}

func (h *Handler) getAnalytics(w http.ResponseWriter, r *http.Request) {
	if h.portfolioAnalytics == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotImplemented)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Analytics service not configured",
		})
		return
	}

	ctx := context.Background()
	portfolio, err := h.getPortfolioUC.Execute(ctx)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": err.Error(),
		})
		return
	}

	riskMetrics, err := h.portfolioAnalytics.CalculateRiskMetrics(ctx, portfolio)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": fmt.Sprintf("failed to calculate risk metrics: %v", err),
		})
		return
	}

	sectorMetrics := h.portfolioAnalytics.CalculateSectorMetrics(portfolio)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": map[string]interface{}{
			"risk_metrics":   riskMetrics,
			"sector_metrics": sectorMetrics,
		},
	})
}

func (h *Handler) getSecurityByTicker(w http.ResponseWriter, r *http.Request) {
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
	asset, err := h.getSecuritiesUC.FetchAssetInfo(ctx, ticker, assetType)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"ticker":      asset.Ticker,
		"name":        asset.Name,
		"type":        string(asset.Type),
		"marketPrice": asset.MarketPrice,
	})
}
