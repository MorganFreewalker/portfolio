import { Asset, PortfolioAssets } from '@/domain/types/portfolio.types';

export function getAllAssets(portfolioAssets: PortfolioAssets): Asset[] {
  if (!portfolioAssets) {
    return [];
  }
  return [...(portfolioAssets.moex || []), ...(portfolioAssets.binance || [])];
}

export function getStockBondAssets(portfolioAssets: PortfolioAssets): Asset[] {
  if (!portfolioAssets) {
    return [];
  }
  return [...(portfolioAssets.moex || []), ...(portfolioAssets.binance || [])];
}
