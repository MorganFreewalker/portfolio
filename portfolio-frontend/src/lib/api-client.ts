import { Portfolio, PortfolioResponse, SyncResponse } from '@/domain/types/portfolio.types';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

export const portfolioApi = {
  async getPortfolio(): Promise<Portfolio> {
    const response = await fetch(`${API_BASE_URL}/api/v1/portfolio`);
    if (!response.ok) {
      throw new Error(`Failed to fetch portfolio: ${response.statusText}`);
    }
    const data: PortfolioResponse = await response.json();
    return data.data.portfolio;
  },

  async syncAssets(): Promise<SyncResponse> {
    const response = await fetch(`${API_BASE_URL}/api/v1/sync/assets`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
    });
    if (!response.ok) {
      throw new Error(`Failed to sync assets: ${response.statusText}`);
    }
    const data: SyncResponse = await response.json();
    return data;
  },

  async getSecurities(): Promise<Portfolio> {
    const response = await fetch(`${API_BASE_URL}/api/v1/securities`);
    if (!response.ok) {
      throw new Error(`Failed to fetch securities: ${response.statusText}`);
    }
    const securities = await response.json();
    const totalBalance = securities.reduce((sum: number, s: any) => sum + s.marketPrice * s.quantity, 0);
    const totalCostBasis = securities.reduce((sum: number, s: any) => sum + s.averagePrice * s.quantity, 0);
    const totalPnL = totalBalance - totalCostBasis;
    const totalPnLPercent = totalCostBasis > 0 ? (totalPnL / totalCostBasis) * 100 : 0;
    return {
      id: 'default',
      assets: securities,
      totalBalance,
      totalCostBasis,
      totalPnL,
      totalPnLPercent,
      assetCount: securities.length,
    };
  },

  async getCryptoPrice(symbol: string): Promise<number> {
    const response = await fetch(`${API_BASE_URL}/api/v1/crypto/${symbol}`);
    if (!response.ok) {
      throw new Error(`Failed to fetch crypto price: ${response.statusText}`);
    }
    const data = await response.json();
    return data.data.price;
  },
};
