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

interface CurrencyDistributionChartProps {
  assets: Asset[];
  title?: string;
}

const CurrencyDistributionChart: React.FC<CurrencyDistributionChartProps> = ({
  assets,
  title,
}) => {
  const chartData = useMemo(() => {
    const currencyMap: Record<string, { value: number; quantity: number; color: string }> = {};

    assets.forEach((asset) => {
      const currency = getCurrencyForAsset(asset);
      if (!currencyMap[currency]) {
        currencyMap[currency] = {
          value: 0,
          quantity: 0,
          color: getColorForCurrency(currency),
        };
      }
      currencyMap[currency].value += asset.marketPrice * asset.quantity;
      currencyMap[currency].quantity += asset.quantity;
    });

    return {
      labels: Object.keys(currencyMap).map((c) => c || 'Unknown'),
      datasets: [
        {
          data: Object.values(currencyMap).map((item) => item.value),
          backgroundColor: Object.values(currencyMap).map((item) => item.color),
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
          generateLabels: (chart: any) => {
            const data = chart.data;
            if (data.labels.length && data.datasets.length) {
              return data.labels.map((label: string, i: number) => {
                const value = chart.data.datasets[0].data[i] as number;
                const currency = data.labels[i] as string;
                const currencyData = getChartData();
                const qty = currencyData[currency]?.quantity || 0;
                const valueText = new Intl.NumberFormat('en-US', {
                  style: 'currency',
                  currency: currency || 'USD',
                  minimumFractionDigits: 2,
                  maximumFractionDigits: 2,
                }).format(value);
                return {
                  text: `${currency} (${valueText})`,
                  fillStyle: data.datasets[0].backgroundColor[i],
                  hidden: false,
                  index: i,
                };
              });
            }
            return [];
          },
        },
      },
      title: {
        display: !!title,
        text: title || '',
        font: {
          size: 16,
        },
      },
      tooltip: {
        callbacks: {
          label: (context: any) => {
            const Currency = context.label;
            const value = context.raw as number;
            const currencyData = getChartData();
            const qty = currencyData[Currency]?.quantity || 0;
            const percent =
              context.dataset.data[context.dataIndex]
                ? (value / context.dataset.data.reduce((a: number, b: number) => a + b, 0)) * 100
                : 0;
            const valueText = new Intl.NumberFormat('en-US', {
              style: 'currency',
              currency: Currency || 'USD',
              minimumFractionDigits: 2,
              maximumFractionDigits: 2,
            }).format(value);
            return `${valueText} (${percent.toFixed(1)}%)`;
          },
        },
      },
    },
  } as const;

  const getChartData = () => {
    const currencyMap: Record<string, { value: number; quantity: number }> = {};
    assets.forEach((asset) => {
      const currency = getCurrencyForAsset(asset);
      if (!currencyMap[currency]) {
        currencyMap[currency] = { value: 0, quantity: 0 };
      }
      currencyMap[currency].value += asset.marketPrice * asset.quantity;
      currencyMap[currency].quantity += asset.quantity;
    });
    return currencyMap;
  };

   const getColorForCurrency = (currency: string): string => {
     const colors: Record<string, string> = {
       RUB: '#2e7d32',
       USD: '#1976d2',
       EUR: '#9c27b0',
       GBP: '#795548',
       CNY: '#fbc02d',
       JPY: '#e91e63',
       Unknown: '#9e9e9e',
     };
     return colors[currency] || colors['Unknown'];
   };

   const getCurrencyForAsset = (asset: Asset): string => {
     if (asset.currency) {
       return asset.currency;
     }
     return 'Unknown';
   };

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

export default CurrencyDistributionChart;
