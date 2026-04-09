'use client';

import { useMemo } from 'react';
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
import { Box, Typography } from '@mui/material';

ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, Title, Tooltip, Legend, Filler);

interface ProjectedReturnsChartProps {
  currentBalance: number;
  projectedValue: number;
  years: number;
}

const formatCurrency = (value: number) => {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
    maximumFractionDigits: 0,
  }).format(value);
};

const ProjectedReturnsChart: React.FC<ProjectedReturnsChartProps> = ({
  currentBalance,
  projectedValue,
  years,
}) => {
  const chartData = useMemo(() => {
    const growthRate = Math.pow(projectedValue / currentBalance, 1 / years) - 1;
    const dataPoints: { period: string; value: number }[] = [];

    let currentValue = currentBalance;
    for (let year = 0; year <= years; year++) {
      if (year > 0) {
        currentValue *= 1 + growthRate;
      }
      dataPoints.push({
        period: `Year ${year}`,
        value: currentValue,
      });
    }

    return {
      labels: dataPoints.map((point) => point.period),
      datasets: [
        {
          label: 'Projected Value',
          data: dataPoints.map((point) => point.value),
          borderColor: '#1976d2',
          backgroundColor: 'rgba(25, 118, 210, 0.1)',
          borderWidth: 2,
          tension: 0.4,
          fill: true,
          pointRadius: 4,
          pointHoverRadius: 6,
        },
      ],
    };
  }, [currentBalance, projectedValue, years]);

  const options = {
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      legend: {
        position: 'top' as const,
      },
      title: {
        display: true,
        text: 'Projected Portfolio Growth',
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
              return formatCurrency(value);
            }
            return value as string;
          },
          maxTicksLimit: 6,
        },
      },
    },
  };

  return (
    <Box sx={{ height: '100%' }}>
      <Box sx={{ pb: 2 }}>
        <Typography variant="h6" sx={{ mb: 2 }}>
          Projected Returns (Based on 7% Annual Growth)
        </Typography>
        <Box sx={{ height: 250 }}>
          <Line data={chartData} options={options} />
        </Box>
        <Typography variant="body2" color="textSecondary" sx={{ mt: 2 }}>
          Projected value in {years} years: <strong>{formatCurrency(projectedValue)}</strong>
        </Typography>
      </Box>
    </Box>
  );
};

export default ProjectedReturnsChart;
