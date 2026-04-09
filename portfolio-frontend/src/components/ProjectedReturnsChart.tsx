'use client';

import { useState, useEffect, useMemo } from 'react';
import { Line } from 'react-chartjs-2';
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend,
  Filler,
  Tick,
} from 'chart.js';
import { Box, Typography, CircularProgress, Alert } from '@mui/material';
import { portfolioApi } from '@/lib/api-client';
import { Asset } from '@/domain/types/portfolio.types';

ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, Title, Tooltip, Legend, Filler);

interface Dividend {
  registryclosedate: string;
  value: number;
  currencyid: string;
}

const formatCurrency = (value: number, currency: string) => {
  return new Intl.NumberFormat('ru-RU', {
    style: 'currency',
    currency: currency === 'USD' ? 'USD' : 'RUB',
    maximumFractionDigits: 0,
  }).format(value);
};

interface ProjectedReturnsChartProps {
  assets: Asset[];
}

const ProjectedReturnsChart: React.FC<ProjectedReturnsChartProps> = ({ assets }) => {
  const [dividendsData, setDividendsData] = useState<Record<string, Dividend[]>>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchDividends = async () => {
      setLoading(true);
      const dividendsMap: Record<string, Dividend[]> = {};
      let completed = 0;
      const total = assets.length;

      for (const asset of assets) {
        if (asset.type === 'STOCK' && asset.currency === 'RUB') {
          try {
            const response = await fetch(`http://localhost:8080/api/v1/dividends/${asset.ticker}`);
            if (response.ok) {
              const data = await response.json();
              dividendsMap[asset.ticker] = data.data.dividends || [];
            }
          } catch (err) {
            console.warn(`Failed to fetch dividends for ${asset.ticker}:`, err);
          }
        }
        completed++;
        if (completed === total) {
          setDividendsData(dividendsMap);
          setLoading(false);
        }
      }
    };

    if (assets.length > 0) {
      fetchDividends();
    } else {
      setLoading(false);
    }
  }, [assets]);

  const chartData = useMemo(() => {
    if (assets.length === 0) {
      return {
        labels: [],
        datasets: [],
      };
    }

    const years = 5;
    const currentBalance = assets.reduce((sum, a) => sum + a.marketPrice * a.quantity, 0);
    
    let projectedDividendIncome = 0;

    for (const asset of assets) {
      if (asset.type === 'STOCK' && asset.currency === 'RUB') {
        const recentDividends = dividendsData[asset.ticker] || [];
        if (recentDividends.length > 0) {
          const latestDividend = recentDividends[recentDividends.length - 1];
          projectedDividendIncome += latestDividend.value * asset.quantity;
        }
      }
    }

    const baseGrowthRate = 0.07;
    
    const dataPoints: { period: string; base: number; withDividends: number }[] = [];
    
    let baseValue = currentBalance;
    let withDividendsValue = currentBalance;
    
    for (let year = 0; year <= years; year++) {
      if (year > 0) {
        baseValue *= 1 + baseGrowthRate;
        withDividendsValue += projectedDividendIncome;
        withDividendsValue *= 1 + baseGrowthRate;
      }
      
      dataPoints.push({
        period: `Год ${year}`,
        base: baseValue,
        withDividends: withDividendsValue,
      });
    }

    return {
      labels: dataPoints.map((point) => point.period),
      datasets: [
        {
          label: 'Базовый рост (7% годовых)',
          data: dataPoints.map((point) => point.base),
          borderColor: '#1976d2',
          backgroundColor: 'rgba(25, 118, 210, 0.1)',
          borderWidth: 2,
          tension: 0.4,
          fill: true,
          pointRadius: 4,
          pointHoverRadius: 6,
        },
        {
          label: 'С дивидендами',
          data: dataPoints.map((point) => point.withDividends),
          borderColor: '#4caf50',
          backgroundColor: 'rgba(76, 175, 80, 0.1)',
          borderWidth: 2,
          tension: 0.4,
          fill: true,
          pointRadius: 4,
          pointHoverRadius: 6,
        },
      ],
    };
  }, [assets, dividendsData]);

  const options = {
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      legend: {
        position: 'top' as const,
      },
      title: {
        display: true,
        text: 'Прогнозируемая доходность портфеля',
        font: {
          size: 16,
        },
      },
    },
    scales: {
      y: {
        beginAtZero: false,
        ticks: {
          callback: (value: number | string, index: number, ticks: Tick[]) => {
            if (typeof value === 'number') {
              return formatCurrency(value, 'RUB');
            }
            return value as string;
          },
          maxTicksLimit: 6,
        },
      },
    },
  };

  if (loading) {
    return (
      <Box sx={{ height: '100%', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
        <CircularProgress />
      </Box>
    );
  }

  if (error) {
    return (
      <Alert severity="error" sx={{ mt: 2 }}>
        {error}
      </Alert>
    );
  }

  const currentBalance = assets.reduce((sum, a) => sum + a.marketPrice * a.quantity, 0);
  const projectedValue = chartData.datasets[1]?.data[5] || 0;
  const totalDividendIncome = assets.reduce((sum, a) => {
    if (a.type === 'STOCK' && a.currency === 'RUB') {
      const recentDividends = dividendsData[a.ticker] || [];
      if (recentDividends.length > 0) {
        const latestDividend = recentDividends[recentDividends.length - 1];
        return sum + latestDividend.value * a.quantity;
      }
    }
    return sum;
  }, 0);

  return (
    <Box sx={{ height: '100%' }}>
      <Box sx={{ pb: 2 }}>
        <Typography variant="h6" sx={{ mb: 2 }}>
          Прогнозируемая доходность портфеля
        </Typography>
        <Box sx={{ height: 250 }}>
          <Line data={chartData} options={options} />
        </Box>
        <Typography variant="body2" color="textSecondary" sx={{ mt: 2 }}>
          Текущий баланс: <strong>{formatCurrency(currentBalance, 'RUB')}</strong> | 
          Прогноз на 5 лет: <strong>{formatCurrency(projectedValue, 'RUB')}</strong> | 
          Ожидаемые дивиденды: <strong>{formatCurrency(totalDividendIncome, 'RUB')}/год</strong>
        </Typography>
      </Box>
    </Box>
  );
};

export default ProjectedReturnsChart;
