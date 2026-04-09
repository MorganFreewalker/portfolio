'use client';

import { useMemo } from 'react';
import { Box, Typography, Paper, LinearProgress, Divider } from '@mui/material';
import { Asset } from '@/domain/types/portfolio.types';

interface RiskMetricsProps {
  assets: Asset[];
  totalBalance: number;
}

interface RiskMetrics {
  estimatedVolatility: number;
  riskLevel: 'Low' | 'Medium' | 'High';
  maxDrawdownEstimate: number;
  allocationDiversityScore: number;
  pnlVolatilityScore: number;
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

const calculateRiskMetrics = (assets: Asset[], totalBalance: number): RiskMetrics => {
  if (assets.length === 0 || totalBalance === 0) {
    return {
      estimatedVolatility: 0,
      riskLevel: 'Low',
      maxDrawdownEstimate: 0,
      allocationDiversityScore: 100,
      pnlVolatilityScore: 0,
    };
  }

  // Calculate allocation diversity score (0-100)
  // Based on how diversified the portfolio is across asset types
  const assetTypeCounts: Record<string, number> = {};
  assets.forEach((asset) => {
    assetTypeCounts[asset.type] = (assetTypeCounts[asset.type] || 0) + 1;
  });

  const uniqueTypes = Object.keys(assetTypeCounts).length;
  const maxTypes = 3; // STOCK, BOND, CRYPTO
  const typeDiversityScore = (uniqueTypes / maxTypes) * 50;

  // Calculate weight diversity within each type
  let weightDiversityScore = 0;
  const typeWeights: Record<string, number> = {};
  const typeAllocations: Record<string, number> = {};

  assets.forEach((asset) => {
    const weight = (asset.marketPrice * asset.quantity) / totalBalance;
    typeWeights[asset.type] = (typeWeights[asset.type] || 0) + weight;
    typeAllocations[asset.type] = (typeAllocations[asset.type] || 0) + 1;
  });

  // penalize concentration
  const concentrations = Object.values(typeWeights).map((weight) => weight * 100);
  const maxConcentration = Math.max(...concentrations, 0);
  const concentrationPenalty = Math.max(0, 50 - maxConcentration);
  weightDiversityScore = typeDiversityScore + concentrationPenalty;

  const allocationDiversityScore = Math.min(100, Math.round(weightDiversityScore));

  // Calculate PnL volatility score based on asset type mix
  // Crypto is high volatility, stocks medium, bonds low
  const typeVolatilityMap: Record<string, number> = {
    STOCK: 0.15,
    BOND: 0.05,
    CRYPTO: 0.40,
  };

  let weightedVolatility = 0;
  let totalValue = 0;

  assets.forEach((asset) => {
    const value = asset.marketPrice * asset.quantity;
    totalValue += value;
    const volatility = typeVolatilityMap[asset.type] || 0.15;
    weightedVolatility += (value / totalValue) * volatility * 100;
  });

  // Adjust for correlation (simplified: assume partial correlation)
  const correlationFactor = Math.max(0.5, 1 - (uniqueTypes - 1) * 0.1);
  const pnlVolatilityScore = Math.round(weightedVolatility * correlationFactor);

  // Calculate estimated overall volatility (annualized %)
  const estimatedVolatility = Math.round(pnlVolatilityScore * 0.7);

  // Determine risk level
  let riskLevel: 'Low' | 'Medium' | 'High' = 'Low';
  if (estimatedVolatility >= 20) {
    riskLevel = 'High';
  } else if (estimatedVolatility >= 10) {
    riskLevel = 'Medium';
  }

  // Calculate max drawdown estimate (simplified heuristic)
  // Based on volatility and risk level
  const baseDrawdown = estimatedVolatility * 1.5;
  const riskMultiplier: Record<string, number> = {
    Low: 0.7,
    Medium: 1.0,
    High: 1.5,
  };
  const maxDrawdownEstimate = Math.round(baseDrawdown * riskMultiplier[riskLevel]);

  return {
    estimatedVolatility,
    riskLevel,
    maxDrawdownEstimate,
    allocationDiversityScore,
    pnlVolatilityScore,
  };
};

const RiskMetrics: React.FC<RiskMetricsProps> = ({ assets, totalBalance }) => {
  const riskMetrics = useMemo(() => {
    return calculateRiskMetrics(assets, totalBalance);
  }, [assets, totalBalance]);

  const riskColor = getRiskColor(riskMetrics.riskLevel);
  const progressColor = getProgressColor(riskMetrics.riskLevel);

  return (
    <Paper sx={{ p: 3, mt: 2 }}>
       <Box sx={{ mb: 3 }}>
         <Typography variant="h6" fontWeight={600} color="primary">
           Risk Metrics
         </Typography>
         <Typography variant="body2" color="textSecondary">
           Volatility analysis and risk assessment
         </Typography>
       </Box>

      {/* Main Risk Metrics */}
      <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 3, mb: 3 }}>
        {/* Estimated Volatility */}
        <Box sx={{ flex: '1 1 150px', minWidth: 150 }}>
          <Typography variant="body2" color="textSecondary" gutterBottom>
            Estimated Volatility
          </Typography>
          <Typography variant="h3" fontWeight={600} color={riskColor}>
            {riskMetrics.estimatedVolatility}%
          </Typography>
        </Box>

        {/* Risk Level */}
        <Box sx={{ flex: '1 1 120px', minWidth: 120 }}>
          <Typography variant="body2" color="textSecondary" gutterBottom>
            Risk Level
          </Typography>
          <Box
            sx={{
              display: 'inline-block',
              px: 2,
              py: 0.5,
              borderRadius: 1,
              backgroundColor: `${riskColor}15`,
              border: `1px solid ${riskColor}`,
            }}
          >
            <Typography
              variant="h5"
              fontWeight={600}
              sx={{ color: riskColor, textTransform: 'uppercase' }}
            >
              {riskMetrics.riskLevel}
            </Typography>
          </Box>
        </Box>

        {/* Max Drawdown */}
        <Box sx={{ flex: '1 1 150px', minWidth: 150 }}>
          <Typography variant="body2" color="textSecondary" gutterBottom>
            Max Drawdown Estimate
          </Typography>
          <Typography variant="h3" fontWeight={600} color="error.main">
            -{riskMetrics.maxDrawdownEstimate}%
          </Typography>
        </Box>
      </Box>

      {/* Risk Component Progress Bars */}
      <Box sx={{ mb: 2 }}>
        <Typography variant="body2" fontWeight={500} sx={{ mb: 1 }}>
          Allocation Diversity
        </Typography>
        <LinearProgress
          variant="determinate"
          value={riskMetrics.allocationDiversityScore}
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
            Low concentration risk
          </Typography>
          <Typography variant="caption" fontWeight={600}>
            {riskMetrics.allocationDiversityScore}%
          </Typography>
        </Box>
      </Box>

      <Box sx={{ mt: 3 }}>
        <Typography variant="body2" fontWeight={500} sx={{ mb: 1 }}>
          PnL Volatility
        </Typography>
        <LinearProgress
          variant="determinate"
          value={Math.min(100, riskMetrics.pnlVolatilityScore)}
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
            Based on asset mix
          </Typography>
          <Typography variant="caption" fontWeight={600}>
            {riskMetrics.pnlVolatilityScore}%
          </Typography>
        </Box>
      </Box>

       {/* Risk Assessment Notes */}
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
             {riskMetrics.riskLevel === 'Low' && (
               <>
                 Your portfolio has{' '}
                 <strong>
                   {riskMetrics.allocationDiversityScore}% allocation diversity
                 </strong>
                 . With a {riskMetrics.estimatedVolatility}% estimated volatility, your risk
                 exposure is minimal.
               </>
             )}
             {riskMetrics.riskLevel === 'Medium' && (
               <>
                 Your portfolio shows{' '}
                 <strong>
                   {riskMetrics.allocationDiversityScore}% allocation diversity
                 </strong>
                 . With a {riskMetrics.estimatedVolatility}% estimated volatility, moderate risk
                 is present. Consider diversifying further to reduce volatility.
               </>
             )}
             {riskMetrics.riskLevel === 'High' && (
               <>
                 Your portfolio has{' '}
                 <strong>
                   {riskMetrics.allocationDiversityScore}% allocation diversity
                 </strong>
                 . With a {riskMetrics.estimatedVolatility}% estimated volatility,{' '}
                 <strong>high risk exposure</strong> is detected. Recommended: reduce concentrated
                 positions or add lower-volatility assets.
               </>
             )}
           </Typography>
         </Box>
       </Box>
     </Paper>
   );
};

export default RiskMetrics;
