'use client';

import { useMemo } from 'react';
import { Box, Typography, Paper, LinearProgress, Divider, Grid, Card, CardContent } from '@mui/material';
import {
  TrendingUp,
  TrendingDown,
  Shield,
  PieChart,
} from '@mui/icons-material';
import { RiskMetrics, SectorMetrics } from '@/domain/types/portfolio.types';
import { useTranslation } from '@/lib/translation';

interface RiskMetricsDisplayProps {
  riskMetrics?: RiskMetrics;
  sectorMetrics?: SectorMetrics;
}

const getRiskColor = (riskLevel: 'Low' | 'Medium' | 'High'): string => {
  const colors: Record<string, string> = {
    Low: '#4caf50',
    Medium: '#ff9800',
    High: '#f44336',
  };
  return colors[riskLevel];
};

const getProgressColor = (riskLevel: 'Low' | 'Medium' | 'High'): 'success' | 'warning' | 'error' => {
  const map: Record<string, 'success' | 'warning' | 'error'> = {
    Low: 'success',
    Medium: 'warning',
    High: 'error',
  };
  return map[riskLevel];
};

const formatPercent = (value: number): string => {
  return `${value.toFixed(2)}%`;
};

const formatRatio = (value: number): string => {
  return value.toFixed(3);
};

const RiskMetricsDisplay: React.FC<RiskMetricsDisplayProps> = ({ riskMetrics, sectorMetrics }) => {
  const { t } = useTranslation();
  if (!riskMetrics || !sectorMetrics) {
    return (
      <Paper sx={{ p: 3, mt: 2 }}>
        <Typography variant="h6" fontWeight={600} color="textSecondary">
          {t('riskMetrics.title')}
        </Typography>
        <Typography variant="body2" color="textSecondary" mt={1}>
          {t('riskMetrics.subtitle')}
        </Typography>
      </Paper>
    );
  }

  const riskColor = getRiskColor(riskMetrics.risk_level);
  const progressColor = getProgressColor(riskMetrics.risk_level);

  return (
    <Paper sx={{ p: 3, mt: 2 }}>
      <Box sx={{ mb: 3 }}>
        <Typography variant="h6" fontWeight={600} color="primary">
          {t('riskMetrics.title')}
        </Typography>
        <Typography variant="body2" color="textSecondary">
          {t('riskMetrics.subtitle')}
        </Typography>
      </Box>

      <Grid container spacing={3}>
        <Grid item xs={12} md={6}>
          <Typography variant="subtitle1" fontWeight={600} mb={2} color="primary">
            {t('riskMetrics.riskMetrics')}
          </Typography>

          <Grid container spacing={2}>
            <Grid item xs={6}>
              <Card sx={{ textAlign: 'center', height: '100%' }}>
                <CardContent>
                  <TrendingUp sx={{ fontSize: 40, color: riskColor }} />
                  <Typography variant="body2" color="textSecondary" mt={1}>
                    {t('riskMetrics.volatility')}
                  </Typography>
                  <Typography variant="h5" fontWeight={600} color={riskColor}>
                    {formatPercent(riskMetrics.estimated_volatility)}
                  </Typography>
                </CardContent>
              </Card>
            </Grid>
            <Grid item xs={6}>
              <Card sx={{ textAlign: 'center', height: '100%' }}>
                <CardContent>
                  <Shield sx={{ fontSize: 40, color: riskColor }} />
                  <Typography variant="body2" color="textSecondary" mt={1}>
                    {t('riskMetrics.riskLevel')}
                  </Typography>
                  <Typography
                    variant="h5"
                    fontWeight={600}
                    sx={{ color: riskColor, textTransform: 'uppercase' }}
                  >
                    {riskMetrics.risk_level}
                  </Typography>
                </CardContent>
              </Card>
            </Grid>
            <Grid item xs={6}>
              <Card sx={{ textAlign: 'center', height: '100%' }}>
                <CardContent>
                  <TrendingDown sx={{ fontSize: 40, color: 'error.main' }} />
                  <Typography variant="body2" color="textSecondary" mt={1}>
                    {t('riskMetrics.maxDrawdown')}
                  </Typography>
                  <Typography variant="h5" fontWeight={600} color="error.main">
                    -{formatPercent(riskMetrics.maximum_drawdown)}
                  </Typography>
                </CardContent>
              </Card>
            </Grid>
            <Grid item xs={6}>
              <Card sx={{ textAlign: 'center', height: '100%' }}>
                <CardContent>
                  <Shield sx={{ fontSize: 40, color: 'info.main' }} />
                  <Typography variant="body2" color="textSecondary" mt={1}>
                    {t('riskMetrics.sharpeRatio')}
                  </Typography>
                  <Typography variant="h5" fontWeight={600} color="info.main">
                    {formatRatio(riskMetrics.sharpe_ratio)}
                  </Typography>
                </CardContent>
              </Card>
            </Grid>
          </Grid>

          <Box sx={{ mt: 3 }}>
            <Typography variant="body2" fontWeight={500} sx={{ mb: 1 }}>
              {t('riskMetrics.estimatedVolatility')}
            </Typography>
            <LinearProgress
              variant="determinate"
              value={riskMetrics.estimated_volatility}
              sx={{
                height: 8,
                borderRadius: 4,
                backgroundColor: 'divider',
                '& .MuiLinearProgress-bar': {
                  borderRadius: 4,
                },
              }}
              color={progressColor}
            />
            <Box sx={{ display: 'flex', justifyContent: 'space-between', mt: 0.5 }}>
              <Typography variant="caption" color="textSecondary">
                {t('riskMetrics.estimatedVolatility')}
              </Typography>
              <Typography variant="caption" fontWeight={600}>
                {formatPercent(riskMetrics.estimated_volatility)}
              </Typography>
            </Box>
          </Box>

          <Box sx={{ mt: 2 }}>
            <Typography variant="body2" fontWeight={500} sx={{ mb: 1 }}>
              {t('riskMetrics.maximumDrawdown')}
            </Typography>
            <LinearProgress
              variant="determinate"
              value={Math.min(100, riskMetrics.maximum_drawdown)}
              sx={{
                height: 8,
                borderRadius: 4,
                backgroundColor: 'divider',
                '& .MuiLinearProgress-bar': {
                  borderRadius: 4,
                },
              }}
              color="error"
            />
            <Box sx={{ display: 'flex', justifyContent: 'space-between', mt: 0.5 }}>
              <Typography variant="caption" color="textSecondary">
                {t('riskMetrics.maximumDrawdown')}
              </Typography>
              <Typography variant="caption" fontWeight={600}>
                {formatPercent(riskMetrics.maximum_drawdown)}
              </Typography>
            </Box>
          </Box>

          <Box sx={{ mt: 3 }}>
            <Divider />
            <Box sx={{ display: 'flex', justifyContent: 'space-between', mt: 2 }}>
              <Box>
                <Typography variant="body2" color="textSecondary">
                  {t('riskMetrics.sharpeRatio')}
                </Typography>
                <Typography variant="h6" fontWeight={600} color="info.main">
                  {formatRatio(riskMetrics.sharpe_ratio)}
                </Typography>
              </Box>
              <Box>
                <Typography variant="body2" color="textSecondary">
                  {t('riskMetrics.beta')}
                </Typography>
                <Typography variant="h6" fontWeight={600}>
                  {formatRatio(riskMetrics.beta)}
                </Typography>
              </Box>
              <Box>
                <Typography variant="body2" color="textSecondary">
                  {t('riskMetrics.alpha')}
                </Typography>
                <Typography variant="h6" fontWeight={600}>
                  {formatPercent(riskMetrics.alpha)}
                </Typography>
              </Box>
            </Box>
          </Box>
        </Grid>

        <Grid item xs={12} md={6}>
          <Typography variant="subtitle1" fontWeight={600} mb={2} color="primary">
            {t('riskMetrics.sectorAllocation')}
          </Typography>

          <Card sx={{ mb: 2 }}>
            <CardContent>
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
                <PieChart sx={{ fontSize: 40, color: 'primary.main' }} />
                <Box>
                  <Typography variant="body2" color="textSecondary">
                    {t('riskMetrics.topSector')}
                  </Typography>
                  <Typography variant="h6" fontWeight={600}>
                    {sectorMetrics.top_sector}
                  </Typography>
                  <Typography variant="body2" color="primary.main">
                    {formatPercent(sectorMetrics.top_sector_weight)} {t('sectorMetrics.topSectorOfPortfolio')}
                  </Typography>
                </Box>
              </Box>
            </CardContent>
          </Card>

          <Box sx={{ mt: 2 }}>
            <Typography variant="body2" fontWeight={500} sx={{ mb: 1 }}>
              {t('riskMetrics.detailedBreakdown')}
             </Typography>
             {sectorMetrics.sectors && sectorMetrics.sectors.map((sector) => (
              <Box key={sector.sector} sx={{ mb: 2 }}>
                <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 0.5 }}>
                  <Typography variant="body2" fontWeight={500}>
                    {sector.sector}
                  </Typography>
                  <Typography variant="body2" fontWeight={600}>
                    {formatPercent(sector.weight)}
                  </Typography>
                </Box>
                <LinearProgress
                  variant="determinate"
                  value={sector.weight}
                  sx={{
                    height: 6,
                    borderRadius: 3,
                    backgroundColor: 'divider',
                    '& .MuiLinearProgress-bar': {
                      borderRadius: 3,
                    },
                  }}
                  color="primary"
                />
                <Box sx={{ display: 'flex', justifyContent: 'space-between', mt: 0.5 }}>
                  <Typography variant="caption" color="textSecondary">
                    {sector.asset_count} {t('sectorMetrics.assets')}
                  </Typography>
                  <Typography variant="caption" color="textSecondary">
                    {t('sectorMetrics.value')}: ${sector.value.toLocaleString('en-US', { style: 'currency', currency: 'USD' })}
                  </Typography>
                </Box>
              </Box>
            ))}
          </Box>
        </Grid>
      </Grid>

      <Box sx={{ mt: 3, pt: 2, borderTop: '1px solid', borderColor: 'divider' }}>
        <Typography variant="caption" color="textSecondary" sx={{ display: 'block', mb: 1 }}>
          {t('riskMetrics.assessmentNotes')}
        </Typography>
        <Box
          sx={{
            p: 2,
            borderRadius: 1,
            backgroundColor: `${riskColor}08`,
          }}
        >
          <Typography variant="body2">
            {riskMetrics.risk_level === 'Low' && (
              <>
                {t('sectorMetrics.lowRisk').replace('{volatility}', formatPercent(riskMetrics.estimated_volatility)).replace('{ratio}', formatRatio(riskMetrics.sharpe_ratio))}
              </>
            )}
            {riskMetrics.risk_level === 'Medium' && (
              <>
                {t('sectorMetrics.mediumRisk').replace('{volatility}', formatPercent(riskMetrics.estimated_volatility)).replace('{ratio}', formatRatio(riskMetrics.sharpe_ratio))}
              </>
            )}
            {riskMetrics.risk_level === 'High' && (
              <>
                {t('sectorMetrics.highRisk').replace('{volatility}', formatPercent(riskMetrics.estimated_volatility)).replace('{ratio}', formatRatio(riskMetrics.sharpe_ratio))}
              </>
            )}
          </Typography>
        </Box>
      </Box>
    </Paper>
  );
};

export default RiskMetricsDisplay;
