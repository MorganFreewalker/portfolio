'use client';

import { useMemo } from 'react';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import Paper from '@mui/material/Paper';
import Typography from '@mui/material/Typography';
import Chip from '@mui/material/Chip';
import { formatCurrency } from '@/lib/utils';
import { Asset } from '@/domain/types/portfolio.types';

interface AssetTableProps {
  assets: Asset[];
}

export default function AssetTable({ assets }: AssetTableProps) {
  const sortedAssets = useMemo(() => {
    return [...assets].sort((a, b) => b.marketPrice * b.quantity - a.marketPrice * a.quantity);
  }, [assets]);

  const calculatePnL = (asset: Asset) => {
    const current_value = asset.marketPrice * asset.quantity;
    const cost_basis = asset.averagePrice * asset.quantity;
    const pnl = current_value - cost_basis;
    const pnlPercent = cost_basis > 0 ? (pnl / cost_basis) * 100 : 0;
    return { pnl, pnlPercent };
  };

  return (
    <TableContainer component={Paper}>
      <Table sx={{ minWidth: 650 }} aria-label="asset table">
        <TableHead>
          <TableRow sx={{ backgroundColor: '#f5f5f5' }}>
            <TableCell>Ticker</TableCell>
            <TableCell>Name</TableCell>
            <TableCell align="right">Type</TableCell>
            <TableCell align="right">Quantity</TableCell>
            <TableCell align="right">Avg Price</TableCell>
            <TableCell align="right">Market Price</TableCell>
            <TableCell align="right">Value</TableCell>
            <TableCell align="right">PnL</TableCell>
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
                <TableCell align="right">{formatCurrency(asset.averagePrice)}</TableCell>
                <TableCell align="right">{formatCurrency(asset.marketPrice)}</TableCell>
                <TableCell align="right">{formatCurrency(asset.marketPrice * asset.quantity)}</TableCell>
                <TableCell
                  align="right"
                  sx={{ color: pnl >= 0 ? 'success.main' : 'error.main' }}
                >
                  {formatCurrency(pnl)} ({pnlPercent.toFixed(2)}%)
                </TableCell>
              </TableRow>
            );
          })}
          {sortedAssets.length === 0 && (
            <TableRow>
               <TableCell colSpan={8} align="center">
                 No assets found. Click &quot;Sync Now&quot; to populate the portfolio.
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
