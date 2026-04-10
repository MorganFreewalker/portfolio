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
  if (!riskMetrics || !sectorMetrics) {
    return (
      <Paper sx={{ p: 3, mt: 2 }}>
        <Typography variant="h6" fontWeight={600} color="textSecondary">
          Risk & Sector Analytics
        </Typography>
        <Typography variant="body2" color="textSecondary" mt={1}>
          Analytics data will be displayed after backend calculation.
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
          Portfolio Analytics
        </Typography>
        <Typography variant="body2" color="textSecondary">
          Comprehensive risk assessment and sector allocation
        </Typography>
      </Box>

       <Grid container spacing={3}>
         <Grid item xs={12} md={6}>
          <Typography variant="subtitle1" fontWeight={600} mb={2} color="primary">
            Risk Metrics
          </Typography>

          <Grid container spacing={2}>
            <Grid item xs={6}>
              <Card sx={{ textAlign: 'center', height: '100%' }}>
                <CardContent>
                  <TrendingUp sx={{ fontSize: 40, color: riskColor }} />
                  <Typography variant="body2" color="textSecondary" mt={1}>
                    Volatility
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
                    Risk Level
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
                    Max Drawdown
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
                   <TrendingUp sx={{ fontSize: 40, color: 'info.main' }} />
                  <Typography variant="body2" color="textSecondary" mt={1}>
                    Sharpe Ratio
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
               Estimated Volatility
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
                Annualized volatility
              </Typography>
              <Typography variant="caption" fontWeight={600}>
                {formatPercent(riskMetrics.estimated_volatility)}
              </Typography>
            </Box>
          </Box>

          <Box sx={{ mt: 2 }}>
            <Typography variant="body2" fontWeight={500} sx={{ mb: 1 }}>
              Maximum Drawdown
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
              Risk exposure
              </Typography>
              <Typography variant="caption" fontWeight={600}>
                {formatPercent(riskMetrics.maximum_drawdown)}
              </Typography>
            </Box>
          </Box>

          <Box sx={{ mt: 3 }}>
            < Divider />
            <Box sx={{ display: 'flex', justifyContent: 'space-between', mt: 2 }}>
              <Box>
                <Typography variant="body2" color="textSecondary">
                  Sharpe Ratio
                </Typography>
                <Typography variant="h6" fontWeight={600} color="info.main">
                  {formatRatio(riskMetrics.sharpe_ratio)}
                </Typography>
              </Box>
              <Box>
                <Typography variant="body2" color="textSecondary">
                  Beta
                </Typography>
                <Typography variant="h6" fontWeight={600}>
                  {formatRatio(riskMetrics.beta)}
                </Typography>
              </Box>
              <Box>
                <Typography variant="body2" color="textSecondary">
                  Alpha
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
             Sector Allocation
           </Typography>

          <Card sx={{ mb: 2 }}>
            <CardContent>
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
                <PieChart sx={{ fontSize: 40, color: 'primary.main' }} />
                <Box>
                  <Typography variant="body2" color="textSecondary">
                    Top Sector
                  </Typography>
                  <Typography variant="h6" fontWeight={600}>
                    {sectorMetrics.top_sector}
                  </Typography>
                  <Typography variant="body2" color="primary.main">
                    {formatPercent(sectorMetrics.top_sector_weight)} of portfolio
                  </Typography>
                </Box>
              </Box>
            </CardContent>
          </Card>

          <Box sx={{ mt: 2 }}>
            <Typography variant="body2" fontWeight={500} sx={{ mb: 1 }}>
              Sector Breakdown
            </Typography>
            {sectorMetrics.sectors.map((sector) => (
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
                    {sector.asset_count} assets
                  </Typography>
                  <Typography variant="caption" color="textSecondary">
                    Value: ${sector.value.toLocaleString('en-US', { style: 'currency', currency: 'USD' })}
                  </Typography>
                </Box>
              </Box>
            ))}
          </Box>
         </Grid>
       </Grid>

       <Box sx={{ mt: 3, pt: 2, borderTop: '1px solid', borderColor: 'divider' }}>
        <Typography variant="caption" color="textSecondary" sx={{ display: 'block', mb: 1 }}>
          Assessment Notes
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
                Your portfolio shows <strong>{riskMetrics.estimated_volatility}% volatility</strong> with a
                <strong> Sharpe Ratio of {formatRatio(riskMetrics.sharpe_ratio)}</strong>. This indicates
                <strong>low risk exposure</strong> with reasonable risk-adjusted returns.
              </>
            )}
            {riskMetrics.risk_level === 'Medium' && (
              <>
                Your portfolio shows <strong>{riskMetrics.estimated_volatility}% volatility</strong> with a
                <strong> Sharpe Ratio of {formatRatio(riskMetrics.sharpe_ratio)}</strong>. This indicates
                <strong>moderate risk</strong> with balanced returns. Consider further diversification to reduce volatility.
              </>
            )}
            {riskMetrics.risk_level === 'High' && (
              <>
                Your portfolio shows <strong>{riskMetrics.estimated_volatility}% volatility</strong> with a
                <strong> Sharpe Ratio of {formatRatio(riskMetrics.sharpe_ratio)}</strong>. This indicates
                <strong>high risk exposure</strong>. Recommended: reduce concentrated positions or add lower-volatility assets.
              </>
            )}
          </Typography>
        </Box>
      </Box>
    </Paper>
  );
};

export default RiskMetricsDisplay;
