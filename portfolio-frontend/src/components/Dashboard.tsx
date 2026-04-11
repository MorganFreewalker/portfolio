'use client';

import { Portfolio } from '@/domain/types/portfolio.types';
import { Box, Typography, Paper } from '@mui/material';
import { useTranslation } from '@/lib/translation';

interface DashboardProps {
  portfolio: Portfolio;
}

const Dashboard: React.FC<DashboardProps> = ({ portfolio }) => {
  const { t } = useTranslation();
  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
      maximumFractionDigits: 0,
    }).format(value);
  };

  const formatPercent = (value: number) => {
    return `${value > 0 ? '+' : ''}${value.toFixed(2)}%`;
  };

  return (
    <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 2, mt: 4 }}>
      <Paper sx={{ p: 3, minWidth: 200 }}>
        <Typography color="textSecondary" gutterBottom>{t('dashboard.totalBalance')}</Typography>
        <Typography variant="h4" fontWeight={600} color="primary">
          {formatCurrency(portfolio.totalBalance)}
        </Typography>
      </Paper>

      <Paper sx={{ p: 3, minWidth: 200 }}>
        <Typography color="textSecondary" gutterBottom>{t('dashboard.totalPnL')}</Typography>
        <Typography
          variant="h4"
          fontWeight={600}
          color={portfolio.totalPnL >= 0 ? 'success.main' : 'error.main'}
        >
          {formatCurrency(portfolio.totalPnL)}
        </Typography>
        <Typography variant="body2" color={portfolio.totalPnL >= 0 ? 'success.main' : 'error.main'}>
          {formatPercent(portfolio.totalPnLPercent)}
        </Typography>
      </Paper>

      <Paper sx={{ p: 3, minWidth: 200 }}>
        <Typography color="textSecondary" gutterBottom>{t('dashboard.assetCount')}</Typography>
        <Typography variant="h4" fontWeight={600} color="primary">
          {portfolio.assetCount}
        </Typography>
      </Paper>

      <Paper sx={{ p: 3, minWidth: 200 }}>
        <Typography color="textSecondary" gutterBottom>{t('dashboard.pnlPercent')}</Typography>
        <Typography variant="h4" fontWeight={600} color={portfolio.totalPnLPercent >= 0 ? 'success.main' : 'error.main'}>
          {formatPercent(portfolio.totalPnLPercent)}
        </Typography>
      </Paper>
    </Box>
  );
};

export default Dashboard;
