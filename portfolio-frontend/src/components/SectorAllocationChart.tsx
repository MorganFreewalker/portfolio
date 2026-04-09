'use client';

import { useMemo } from 'react';
import { Pie } from 'react-chartjs-2';
import {
  Chart as ChartJS,
  ArcElement,
  Tooltip,
  Legend,
  Title,
} from 'chart.js';
import { Box, Typography } from '@mui/material';
import { Asset } from '@/domain/types/portfolio.types';

ChartJS.register(ArcElement, Tooltip, Legend, Title);

const mapTickerToSector = (asset: Asset): string => {
  if (asset.type === 'CRYPTO') return 'Crypto';
  if (asset.type === 'BOND') return 'Bonds';
  if (asset.sector) return asset.sector;
  return 'Other';
};

interface SectorData {
  value: number;
  quantity: number;
}

interface SectorAllocationChartProps {
  assets: Asset[];
  title?: string;
}

const SECTOR_COLORS: Record<string, string> = {
  Finance: '#1976d2',
  Energy: '#f57c00',
  Technology: '#7b1fa2',
  'Consumer Discretionary': '#d32f2f',
  'Consumer Staples': '#388e3c',
  Healthcare: '#9c27b0',
  Industrials: '#ff9800',
  'Basic Materials': '#607d8b',
  Telecommunications: '#2e7d32',
  'Real Estate': '#e64a19',
  Utilities: '#00796b',
  Crypto: '#ffeb3b',
  Bonds: '#6d4c41',
  Other: '#9e9e9e',
};

const SectorAllocationChart: React.FC<SectorAllocationChartProps> = ({
  assets,
  title,
}) => {
  const chartData = useMemo(() => {
    const sectorMap: Record<string, SectorData> = {};

    assets.forEach((asset) => {
      const sector = mapTickerToSector(asset);
      if (!sectorMap[sector]) {
        sectorMap[sector] = {
          value: 0,
          quantity: 0,
        };
      }
      const value = asset.marketPrice * asset.quantity;
      sectorMap[sector].value += value;
      sectorMap[sector].quantity += asset.quantity;
    });

    const sortedSectors = Object.entries(sectorMap).sort(
      (a, b) => b[1].value - a[1].value
    );

    const labels = sortedSectors.map(([sector]) => sector);
    const values = sortedSectors.map(([, data]) => data.value);
    const colors = sortedSectors.map(([sector]) => SECTOR_COLORS[sector] || SECTOR_COLORS['Other']);

    return {
      labels,
      datasets: [
        {
          data: values,
          backgroundColor: colors,
          borderWidth: 1,
        },
      ],
    };
  }, [assets]);

  const options = {
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      legend: {
        position: 'bottom' as const,
        labels: {
          usePointStyle: true,
          boxWidth: 8,
        },
      },
      title: {
        display: !!title,
        text: title || 'Sector Allocation',
        font: {
          size: 16,
        },
      },
      tooltip: {
        callbacks: {
          label: (context: any) => {
            const value = context.raw as number;
            const total = context.dataset.data.reduce((a: number, b: number) => a + b, 0);
            const percent = total > 0 ? ((value / total) * 100).toFixed(1) : '0';
            return `${context.label}: ₽${(value / 1000000).toFixed(2)}M (${percent}%)`;
          },
        },
      },
    },
  } as const;

  if (assets.length === 0) {
    return (
      <Box sx={{ height: 350, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
        <Box sx={{ p: 4, textAlign: 'center' }}>
          <Box sx={{ mb: 2, fontSize: 48, color: 'text.secondary' }}>📊</Box>
          <Typography variant="body1" color="text.secondary">
            No assets to display
          </Typography>
          <Typography variant="body2" color="text.disabled">
            Add stocks to see sector allocation
          </Typography>
        </Box>
      </Box>
    );
  }

  return (
    <Box sx={{ height: 350, position: 'relative' }}>
      <Pie data={chartData} options={options} />
      
      {(chartData.labels.includes('Other') || chartData.labels.includes('Crypto') || chartData.labels.includes('Bonds')) && (
        <Box
          sx={{
            position: 'absolute',
            bottom: 0,
            left: 0,
            right: 0,
            p: 1,
            textAlign: 'center',
            fontSize: '0.75rem',
            color: 'text.secondary',
            background: 'rgba(255,255,255,0.8)',
          }}
        >
          * Crypto, Bonds, and unmapped assets shown separately
        </Box>
      )}
    </Box>
  );
};

export default SectorAllocationChart;
