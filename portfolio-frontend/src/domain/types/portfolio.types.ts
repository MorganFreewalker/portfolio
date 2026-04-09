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
