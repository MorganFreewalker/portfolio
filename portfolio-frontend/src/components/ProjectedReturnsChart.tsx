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

import { Dividend, CouponPayment, AmortizationPayment, DividendsResponse, BondPaymentsResponse } from '@/lib/api-client';

ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, Title, Tooltip, Legend, Filler);

interface CashFlowEvent {
  date: string;
  amount: number;
  type: 'dividend' | 'coupon' | 'amortization';
  ticker: string;
  quantity: number;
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
  const [bondPaymentsData, setBondPaymentsData] = useState<Record<string, { couponpayments: CouponPayment[]; amortizationpayments: AmortizationPayment[] }>>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      setLoading(true);
      const dividendsMap: Record<string, Dividend[]> = {};
      const bondPaymentsMap: Record<string, { couponpayments: CouponPayment[]; amortizationpayments: AmortizationPayment[] }> = {};
      let completed = 0;
      const total = assets.length;

      for (const asset of assets) {
        try {
          if (asset.type === 'STOCK') {
            const response = await portfolioApi.getDividends(asset.ticker);
            dividendsMap[asset.ticker] = response.data.dividends || [];
          } else if (asset.type === 'BOND') {
            const response = await portfolioApi.getBondPayments(asset.ticker);
            bondPaymentsMap[asset.ticker] = {
              couponpayments: response.data.couponpayments || [],
              amortizationpayments: response.data.amortizationpayments || [],
            };
          }
        } catch (err) {
          console.warn(`Failed to fetch data for ${asset.ticker}:`, err);
        }
        completed++;
        if (completed === total) {
          setDividendsData(dividendsMap);
          setBondPaymentsData(bondPaymentsMap);
          setLoading(false);
        }
      }
    };

    if (assets.length > 0) {
      fetchData();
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

    let annualDividendIncome = 0;
    for (const asset of assets) {
      if (asset.type === 'STOCK') {
        const dividends = dividendsData[asset.ticker] || [];
        if (dividends.length > 0) {
          const sortedDividends = [...dividends].sort((a, b) => 
            new Date(b.registryclosedate).getTime() - new Date(a.registryclosedate).getTime()
          );
          annualDividendIncome += sortedDividends[0].value * asset.quantity;
        }
      }
    }

    const dataPoints: { year: number; period: string; base: number; withFlows: number }[] = [];
    
    let baseValue = currentBalance;
    let withFlowsValue = currentBalance;

    for (let year = 0; year <= years; year++) {
      const yearLabel = year === 0 ? 'Текущий' : `Год ${year}`;
      
      if (year > 0) {
        withFlowsValue += annualDividendIncome;
      }
      
      dataPoints.push({
        year,
        period: yearLabel,
        base: baseValue,
        withFlows: withFlowsValue,
      });
    }

    return {
      labels: dataPoints.map((point) => point.period),
      datasets: [
        {
          label: 'Текущий баланс',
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
          label: 'С реинвестицией дивидендов',
          data: dataPoints.map((point) => point.withFlows),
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
      tooltip: {
        callbacks: {
          label: function(context: any) {
            const currentBalance = assets.reduce((sum, a) => sum + a.marketPrice * a.quantity, 0);
            const years = 5;
            let annualDividendIncome = 0;
            for (const asset of assets) {
              if (asset.type === 'STOCK') {
                const dividends = dividendsData[asset.ticker] || [];
                if (dividends.length > 0) {
                  const sortedDividends = [...dividends].sort((a, b) => 
                    new Date(b.registryclosedate).getTime() - new Date(a.registryclosedate).getTime()
                  );
                  annualDividendIncome += sortedDividends[0].value * asset.quantity;
                }
              }
            }
            const projectedValue = currentBalance + annualDividendIncome * years;
            return `${context.dataset.label}: ${formatCurrency(context.raw, 'RUB')} | Ожидаемые дивиденды: ${formatCurrency(annualDividendIncome, 'RUB')}/год`;
          },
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

  const currentBalance = assets.reduce((sum, a) => sum + a.marketPrice * a.quantity, 0);
  const projectedValue = chartData.datasets[1]?.data[5] || 0;
  
  let annualDividendIncome = 0;
  for (const asset of assets) {
    if (asset.type === 'STOCK') {
      const dividends = dividendsData[asset.ticker] || [];
      if (dividends.length > 0) {
        const sortedDividends = [...dividends].sort((a, b) => 
          new Date(b.registryclosedate).getTime() - new Date(a.registryclosedate).getTime()
        );
        annualDividendIncome += sortedDividends[0].value * asset.quantity;
      }
    }
  }

  const totalExpectedFlows = chartData.datasets[1]?.data[5] - chartData.datasets[0]?.data[5] || 0;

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
          Прогноз с дивидендами (5 лет): <strong>{formatCurrency(projectedValue, 'RUB')}</strong> | 
          Ожидаемые дивиденды: <strong>{formatCurrency(annualDividendIncome, 'RUB')}/год</strong>
        </Typography>
      </Box>
    </Box>
  );
};

export default ProjectedReturnsChart;
