'use client';

import { useState, useMemo } from 'react';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import Paper from '@mui/material/Paper';
import Typography from '@mui/material/Typography';
import Chip from '@mui/material/Chip';
import Button from '@mui/material/Button';
import IconButton from '@mui/material/IconButton';
import EditIcon from '@mui/icons-material/Edit';
import DeleteIcon from '@mui/icons-material/Delete';
import { formatCurrencyWithConversion } from '@/lib/utils';
import { Asset } from '@/domain/types/portfolio.types';
import { portfolioApi } from '@/lib/api-client';

const columnLabels: Record<string, string> = {
  ticker: 'Тикер',
  name: 'Название',
  type: 'Тип',
  quantity: 'Количество',
  avgPrice: 'Средняя цена',
  marketPrice: 'Рын. цена',
  value: 'Стоимость',
  pnl: 'PnL',
  actions: 'Действия',
};

interface AssetTableProps {
  assets: Asset[];
  onSync: () => void;
}

export default function AssetTable({ assets, onSync }: AssetTableProps) {
  const [sortField, setSortField] = useState('value');
  const [sortDirection, setSortDirection] = useState<'asc' | 'desc'>('desc');

  const sortedAssets = useMemo(() => {
    const sorted = [...assets];

    if (sortField === 'ticker') {
      sorted.sort((a, b) => sortDirection === 'asc' ? a.ticker.localeCompare(b.ticker) : b.ticker.localeCompare(a.ticker));
    } else if (sortField === 'name') {
      sorted.sort((a, b) => sortDirection === 'asc' ? a.name.localeCompare(b.name) : b.name.localeCompare(a.name));
    } else if (sortField === 'type') {
      sorted.sort((a, b) => sortDirection === 'asc' ? a.type.localeCompare(b.type) : b.type.localeCompare(a.type));
    } else if (sortField === 'quantity') {
      sorted.sort((a, b) => sortDirection === 'asc' ? a.quantity - b.quantity : b.quantity - a.quantity);
    } else if (sortField === 'avgPrice') {
      sorted.sort((a, b) => sortDirection === 'asc' ? a.averagePrice - b.averagePrice : b.averagePrice - a.averagePrice);
    } else if (sortField === 'marketPrice') {
      sorted.sort((a, b) => sortDirection === 'asc' ? a.marketPrice - b.marketPrice : b.marketPrice - a.marketPrice);
    } else if (sortField === 'value') {
      sorted.sort((a, b) => sortDirection === 'asc' 
        ? a.marketPrice * a.quantity - b.marketPrice * b.quantity 
        : b.marketPrice * b.quantity - a.marketPrice * a.quantity);
     } else if (sortField === 'pnl') {
       sorted.sort((a, b) => {
         const pnlA = a.marketPrice * a.quantity - a.averagePrice * a.quantity;
         const pnlB = b.marketPrice * b.quantity - b.averagePrice * b.quantity;
         return sortDirection === 'asc' ? pnlA - pnlB : pnlB - pnlA;
       });
     }

    return sorted;
  }, [assets, sortField, sortDirection]);

  const toggleSort = (field: string) => {
    if (field === sortField) {
      setSortDirection(sortDirection === 'asc' ? 'desc' : 'asc');
    } else {
      setSortField(field);
      setSortDirection(field === 'ticker' || field === 'name' || field === 'type' ? 'asc' : 'desc');
    }
  };

  const handleDelete = async (ticker: string) => {
    if (confirm(`Удалить "${ticker}"?`)) {
      try {
        await portfolioApi.deleteAsset(ticker);
        onSync();
      } catch (error) {
        alert(`Ошибка удаления: ${error}`);
      }
    }
  };

  const formatAssetValue = (asset: Asset): string => {
    return asset.currency === 'USD' 
      ? formatCurrencyWithConversion(asset.marketPrice * asset.quantity, 'USD')
      : formatCurrencyWithConversion(asset.marketPrice * asset.quantity, 'RUB');
  };

  const formatAssetPrice = (asset: Asset, price: number): string => {
    return asset.currency === 'USD' 
      ? formatCurrencyWithConversion(price, 'USD')
      : formatCurrencyWithConversion(price, 'RUB');
  };

  const calculatePnL = (asset: Asset) => {
    const current_value = asset.marketPrice * asset.quantity;
    const cost_basis = asset.averagePrice * asset.quantity;
    const pnl = current_value - cost_basis;
    const pnlPercent = cost_basis > 0 ? (pnl / cost_basis) * 100 : 0;
    return { pnl, pnlPercent };
  };

  return (
    <TableContainer component={Paper}>
      <Table sx={{ minWidth: 800 }} aria-label="asset table">
        <TableHead>
          <TableRow sx={{ backgroundColor: '#f5f5f5' }}>
            <TableCell onClick={() => toggleSort('ticker')} style={{ cursor: 'pointer' }}>
              {columnLabels.ticker} {sortField === 'ticker' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('name')} style={{ cursor: 'pointer' }}>
              {columnLabels.name} {sortField === 'name' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('type')} style={{ cursor: 'pointer' }} align="right">
              {columnLabels.type} {sortField === 'type' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('quantity')} style={{ cursor: 'pointer' }} align="right">
              {columnLabels.quantity} {sortField === 'quantity' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('avgPrice')} style={{ cursor: 'pointer' }} align="right">
              {columnLabels.avgPrice} {sortField === 'avgPrice' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('marketPrice')} style={{ cursor: 'pointer' }} align="right">
              {columnLabels.marketPrice} {sortField === 'marketPrice' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('value')} style={{ cursor: 'pointer' }} align="right">
              {columnLabels.value} {sortField === 'value' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('pnl')} style={{ cursor: 'pointer' }} align="right">
              {columnLabels.pnl} {sortField === 'pnl' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell align="center">{columnLabels.actions}</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {sortedAssets.map((asset) => {
            const { pnl, pnlPercent } = calculatePnL(asset);
            return (
              <TableRow
                key={asset.id}
                sx={{ '&:last-child td, &:last-child th': { border: 0 } }}
              >
                <TableCell component="th" scope="row">
                  {asset.ticker}
                </TableCell>
                <TableCell>{asset.name}</TableCell>
                <TableCell align="right">
                  <Chip
                    label={asset.type}
                    size="small"
                    sx={{
                      bgcolor: getAssetTypeColor(asset.type),
                      color: '#fff',
                      fontWeight: 'bold',
                    }}
                  />
                </TableCell>
                <TableCell align="right">{asset.quantity.toFixed(2)}</TableCell>
                <TableCell align="right">{formatAssetPrice(asset, asset.averagePrice)}</TableCell>
                <TableCell align="right">{formatAssetPrice(asset, asset.marketPrice)}</TableCell>
                <TableCell align="right">{formatAssetValue(asset)}</TableCell>
                <TableCell
                  align="right"
                  sx={{ color: pnl >= 0 ? 'success.main' : 'error.main' }}
                >
                  {formatCurrencyWithConversion(pnl, asset.currency === 'USD' ? 'USD' : 'RUB')} ({pnlPercent.toFixed(2)}%)
                </TableCell>
                <TableCell align="center">
                  <IconButton 
                    size="small" 
                    color="primary"
                    onClick={() => alert(`Редактирование ${asset.ticker} - реализовать диалог`)}
                  >
                    <EditIcon fontSize="small" />
                  </IconButton>
                  <IconButton 
                    size="small" 
                    color="error"
                    onClick={() => handleDelete(asset.ticker)}
                  >
                    <DeleteIcon fontSize="small" />
                  </IconButton>
                </TableCell>
              </TableRow>
            );
          })}
          {sortedAssets.length === 0 && (
            <TableRow>
              <TableCell colSpan={9} align="center">
                <Typography variant="body1" color="textSecondary">
                   Активы не найдены. Нажмите &quot;Синхронизировать&quot; для заполнения портфеля.
                </Typography>
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </TableContainer>
  );
}

const getAssetTypeColor = (type: string): string => {
  const colors: Record<string, string> = {
    STOCK: '#1976d2',
    BOND: '#4caf50',
    CRYPTO: '#ff9800',
  };
  return colors[type] || '#9e9e9e';
};
