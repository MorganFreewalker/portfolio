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
import { useTranslation } from '@/lib/translation';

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
  const { t } = useTranslation();
  const [dividendsData, setDividendsData] = useState<Record<string, Dividend[]>>({});
  const [bondPaymentsData, setBondPaymentsData] = useState<Record<string, { couponpayments: CouponPayment[]; amortizationpayments: AmortizationPayment[] }>>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchDividends = async () => {
      setLoading(true);
      try {
        const dividendsMap: Record<string, Dividend[]> = {};
        for (const asset of assets) {
          if (asset.type === 'STOCK') {
            try {
              const response = await portfolioApi.getDividends(asset.ticker);
              dividendsMap[asset.ticker] = response.data.dividends || [];
            } catch {
              dividendsMap[asset.ticker] = [];
            }
          }
        }
        setDividendsData(dividendsMap);
      } catch (err) {
        setError('Failed to fetch dividends');
      } finally {
        setLoading(false);
      }
    };

    const fetchBondPayments = async () => {
      try {
        const bondPaymentsMap: Record<string, { couponpayments: CouponPayment[]; amortizationpayments: AmortizationPayment[] }> = {};
        for (const asset of assets) {
          if (asset.type === 'BOND') {
            try {
               const response = await portfolioApi.getBondPayments(asset.ticker);
              bondPaymentsMap[asset.ticker] = response.data;
            } catch {
              bondPaymentsMap[asset.ticker] = { couponpayments: [], amortizationpayments: [] };
            }
          }
        }
        setBondPaymentsData(bondPaymentsMap);
      } catch (err) {
        setError('Failed to fetch bond payments');
      }
    };

    if (assets.length > 0) {
      fetchDividends();
      fetchBondPayments();
    } else {
      setLoading(false);
    }
  }, [assets]);

  const chartData = useMemo(() => {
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
      const yearLabel = year === 0 ? t('charts.currentBalance') : `${t('charts.dividendReinvestment')} ${year}`;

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
          label: t('charts.currentBalance'),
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
          label: t('charts.dividendReinvestment'),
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
  }, [assets, dividendsData, t]);

  const options = {
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      legend: {
        position: 'top' as const,
      },
      title: {
        display: true,
        text: t('charts.projectedReturnsTitle'),
        font: {
          size: 16,
        },
      },
      tooltip: {
        callbacks: {
          label: function(context: any) {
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
            const projectedValue = currentBalance + annualDividendIncome * 5;
            return `${context.dataset.label}: ${formatCurrency(context.raw, 'RUB')} | ${t('charts.expectedDividends')}: ${formatCurrency(annualDividendIncome, 'RUB')}/год`;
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
          {t('charts.projectedReturnsTitle')}
        </Typography>
        <Box sx={{ height: 250 }}>
          <Line data={chartData} options={options} />
        </Box>
        <Typography variant="body2" color="textSecondary" sx={{ mt: 2 }}>
          {t('charts.currentBalance')}: <strong>{formatCurrency(currentBalance, 'RUB')}</strong> |
          {t('charts.projectedReturns')} (5 лет): <strong>{formatCurrency(projectedValue, 'RUB')}</strong> |
          {t('charts.expectedDividends')}: <strong>{formatCurrency(annualDividendIncome, 'RUB')}/год</strong>
        </Typography>
      </Box>
    </Box>
  );
};

export default ProjectedReturnsChart;
