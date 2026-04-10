export type AssetType = 'STOCK' | 'BOND' | 'CRYPTO';

export interface Asset {
  id: string;
  ticker: string;
  name: string;
  type: AssetType;
  quantity: number;
  averagePrice: number;
  marketPrice: number;
  currency?: string;
  sector?: string;
  bondCouponValue?: number | null;
  lastSyncAt?: string | null;
  createdAt?: string;
  updatedAt?: string;
}

export interface Portfolio {
  id: string;
  assets: Asset[];
  totalBalance: number;
  totalCostBasis: number;
  totalPnL: number;
  totalPnLPercent: number;
  lastSyncAt?: string | null;
  assetCount: number;
}

export interface PortfolioResponse {
  data: {
    portfolio: Portfolio;
  };
}

export interface SyncResponse {
  data: {
    success: boolean;
    syncedCount: number;
    errors: string[];
  };
}
// Analytics types
export interface RiskMetrics {
  standard_deviation: number;
  estimated_volatility: number;
  risk_level: 'Low' | 'Medium' | 'High';
  maximum_drawdown: number;
  sharpe_ratio: number;
  beta: number;
  alpha: number;
  sortino_ratio: number;
}

export interface SectorMetrics {
  sectors: SectorAllocation[];
  top_sector: string;
  top_sector_weight: number;
}

export interface SectorAllocation {
  sector: string;
  weight: number;
  value: number;
  asset_count: number;
}

export interface DividendMetrics {
  annual_dividend_yield: number;
  annual_dividend_income: number;
  upcoming_dividends: ExDividend[];
}

export interface ExDividend {
  ticker: string;
  payment_date: string;
  amount: number;
  currency: string;
  yield: number;
  annualized_yield: number;
}

export interface TrendMetrics {
  sma20: number;
  sma50: number;
  sma200: number;
  rsi14: number;
  macd: number;
}

export interface AnalyticsResponse {
  data: {
    risk_metrics: RiskMetrics;
    sector_metrics: SectorMetrics;
  };
}
