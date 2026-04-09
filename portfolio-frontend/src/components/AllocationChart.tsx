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
import { Box } from '@mui/material';
import { Asset } from '@/domain/types/portfolio.types';

ChartJS.register(ArcElement, Tooltip, Legend, Title);

interface AllocationChartProps {
  assets: Asset[];
  title?: string;
}

const getColorForType = (type: string): string => {
  const colors: Record<string, string> = {
    STOCK: '#1976d2',
    BOND: '#4caf50',
    CRYPTO: '#ff9800',
  };
  return colors[type] || '#9e9e9e';
};

const AllocationChart: React.FC<AllocationChartProps> = ({ assets, title }) => {
  const chartData = useMemo(() => {
    const allocation: Record<string, { value: number; color: string }> = {};

    assets.forEach((asset) => {
      const key = asset.type;
      if (!allocation[key]) {
        allocation[key] = {
          value: 0,
          color: getColorForType(key),
        };
      }
      allocation[key].value += asset.marketPrice * asset.quantity;
    });

    return {
      labels: Object.keys(allocation),
      datasets: [
        {
          data: Object.values(allocation).map((item) => item.value),
          backgroundColor: Object.values(allocation).map((item) => item.color),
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
        text: title || '',
        font: {
          size: 16,
        },
      },
    },
  } as const;

  if (assets.length === 0) {
    return (
      <Box sx={{ height: 300, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
        <Box sx={{ p: 3 }}>No assets to display</Box>
      </Box>
    );
  }

  return (
    <Box sx={{ height: 300 }}>
      <Pie data={chartData} options={options} />
    </Box>
  );
};

export default AllocationChart;
