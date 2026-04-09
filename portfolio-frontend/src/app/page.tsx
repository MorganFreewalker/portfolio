'use client';

import React from 'react';
import { Box, Container, Typography, Grid, Stack, Paper } from '@mui/material';
import Dashboard from '@/components/Dashboard';
import AllocationChart from '@/components/AllocationChart';
import AssetTable from '@/components/AssetTable';
import ProjectedReturnsChart from '@/components/ProjectedReturnsChart';
import SyncButton from '@/components/SyncButton';
import { portfolioApi } from '@/lib/api-client';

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
  const [portfolio, setPortfolio] = React.useState<Portfolio | null>(null);
  const [loading, setLoading] = React.useState(true);
  const [syncStatus, setSyncStatus] = React.useState<string | null>(null);

  React.useEffect(() => {
    const fetchPortfolio = async () => {
      try {
        const data = await portfolioApi.getPortfolio();
        setPortfolio(data);
      } catch (error) {
        console.error('Failed to fetch portfolio:', error);
      } finally {
        setLoading(false);
      }
    };

    fetchPortfolio();
  }, []);

  const handleSync = async () => {
    setSyncStatus('Syncing...');
    try {
      const response = await portfolioApi.syncAssets();
      setSyncStatus(`Synced ${response.data.syncedCount} assets successfully`);
      
      const updatedPortfolio = await portfolioApi.getPortfolio();
      setPortfolio(updatedPortfolio);
    } catch (error) {
      setSyncStatus('Sync failed. Please check the backend.');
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
          Portfolio Dashboard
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
          <Grid item xs={12} md={6}>
            <Typography variant="h5" fontWeight={600} mb={2}>
              Asset Allocation
            </Typography>
            <AllocationChart assets={portfolio.assets} />
          </Grid>

          <Grid item xs={12} md={6}>
            <ProjectedReturnsChart
              currentBalance={portfolio.totalBalance}
              projectedValue={projectedValue}
              years={5}
            />
          </Grid>

          <Grid item xs={12}>
            <Typography variant="h5" fontWeight={600} mb={2}>
              Assets
            </Typography>
             <AssetTable assets={portfolio.assets} onSync={handleSync} />
          </Grid>
        </Grid>
      </Box>
    </Container>
  );
}
