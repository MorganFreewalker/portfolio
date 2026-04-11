'use client';

import React from 'react';
import { Box, Container, Typography, Grid, Stack, Paper } from '@mui/material';
import Dashboard from '@/components/Dashboard';
import AllocationChart from '@/components/AllocationChart';
import AssetTable from '@/components/AssetTable';
import ProjectedReturnsChart from '@/components/ProjectedReturnsChart';
import EventsTable from '@/components/EventsTable';
import SyncButton from '@/components/SyncButton';
import RiskMetricsDisplay from '@/components/RiskMetricsDisplay';
import { useTranslation } from '@/lib/translation';
import { portfolioApi } from '@/lib/api-client';
import { AnalyticsResponse } from '@/domain/types/portfolio.types';

interface Asset {
  id: string;
  ticker: string;
  name: string;
  type: 'STOCK' | 'BOND' | 'CRYPTO';
  quantity: number;
  averagePrice: number;
  marketPrice: number;
  bondCouponValue?: number | null;
}

interface Portfolio {
  id: string;
  assets: Asset[];
  totalBalance: number;
  totalCostBasis: number;
  totalPnL: number;
  totalPnLPercent: number;
  lastSyncAt?: string | null;
  assetCount: number;
}

export default function PortfolioPage() {
  const { t } = useTranslation();
  const [portfolio, setPortfolio] = React.useState<Portfolio | null>(null);
  const [loading, setLoading] = React.useState(true);
  const [syncStatus, setSyncStatus] = React.useState<string | null>(null);
  const [analytics, setAnalytics] = React.useState<AnalyticsResponse | null>(null);
  const [analyticsLoading, setAnalyticsLoading] = React.useState(false);

  React.useEffect(() => {
    const fetchPortfolio = async () => {
      try {
        const data = await portfolioApi.getPortfolio();
        setPortfolio(data);

        const analyticsData = await portfolioApi.getAnalytics();
        setAnalytics(analyticsData);
      } catch (error) {
        console.error('Failed to fetch portfolio:', error);
      } finally {
        setLoading(false);
      }
    };

    fetchPortfolio();
  }, []);

  const handleSync = async () => {
    setSyncStatus(t('dashboard.syncing'));
    try {
      const response = await portfolioApi.syncAssets();
      setSyncStatus(t('dashboard.synced').replace('{count}', response.data.syncedCount.toString()));

      const updatedPortfolio = await portfolioApi.getPortfolio();
      setPortfolio(updatedPortfolio);

      const analyticsData = await portfolioApi.getAnalytics();
      setAnalytics(analyticsData);
    } catch (error) {
      setSyncStatus(t('dashboard.syncFailed'));
    } finally {
      setTimeout(() => setSyncStatus(null), 3000);
    }
  };

  if (loading || !portfolio) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', mt: 8 }}>
        <Typography>Loading portfolio...</Typography>
      </Box>
    );
  }

  const projectedValue = portfolio.totalBalance * 1.07;

  return (
    <Container maxWidth="lg" sx={{ mt: 4, mb: 4 }}>
      <Stack direction="row" justifyContent="space-between" alignItems="center" mb={4}>
        <Typography variant="h4" fontWeight={600}>
          {t('dashboard.title')}
        </Typography>
        <SyncButton onSync={handleSync} disabled={loading} />
      </Stack>

      {syncStatus && (
        <Paper sx={{ p: 2, mb: 3, backgroundColor: '#e8f5e9' }}>
          <Typography variant="body2" color="success.main">
            {syncStatus}
          </Typography>
        </Paper>
      )}

      <Dashboard portfolio={portfolio} />

      <Box sx={{ mt: 4 }}>
        <Grid container spacing={3}>
          <Grid item xs={12}>
            <Typography variant="h5" fontWeight={600} mb={2}>
              {t('charts.allocationChart')}
            </Typography>
            <AllocationChart assets={portfolio.assets} />
          </Grid>

          <Grid item xs={12} md={6}>
            <RiskMetricsDisplay riskMetrics={analytics?.data.risk_metrics} sectorMetrics={analytics?.data.sector_metrics} />
          </Grid>

          <Grid item xs={12} md={6}>
            <ProjectedReturnsChart
              assets={portfolio.assets}
            />
          </Grid>

          <Grid item xs={12}>
            <Typography variant="h5" fontWeight={600} mb={2}>
              {t('charts.projectedReturns')}
            </Typography>
            <EventsTable assets={portfolio.assets} />
          </Grid>

          <Grid item xs={12}>
            <Typography variant="h5" fontWeight={600} mb={2}>
              {t('dashboard.assets')}
            </Typography>
             <AssetTable assets={portfolio.assets} onSync={handleSync} />
          </Grid>
        </Grid>
      </Box>
    </Container>
  );
}
