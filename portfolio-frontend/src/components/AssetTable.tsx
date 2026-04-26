'use client';

import { useState, useMemo, useEffect, useCallback, useRef } from 'react';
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
import AddIcon from '@mui/icons-material/Add';
import EditIcon from '@mui/icons-material/Edit';
import DeleteIcon from '@mui/icons-material/Delete';
import {
  Dialog, DialogActions, DialogContent, DialogTitle,
  Stack, Box, TextField, FormControl, InputLabel, Select, MenuItem,
  Autocomplete, CircularProgress, Alert
} from '@mui/material';
import { formatCurrencyWithConversion } from '@/lib/utils';
import { Asset } from '@/domain/types/portfolio.types';
import { portfolioApi } from '@/lib/api-client';
import { useTranslation } from '@/lib/translation';

interface AssetForm {
  ticker: string;
  name: string;
  type: string;
  quantity: number;
  averagePrice: number;
}

interface AssetTableProps {
  assets: Asset[];
  onSync: () => void;
}

interface TickerSuggestion {
  ticker: string;
  name: string;
  type: 'STOCK' | 'BOND' | 'CRYPTO';
}

interface AssetTypeOption {
  value: string;
  label: string;
}

const assetTypeOptions: AssetTypeOption[] = [
  { value: 'STOCK', label: 'Акция (STOCK)' },
  { value: 'BOND', label: 'Облигация (BOND)' },
  { value: 'CRYPTO', label: 'Крипто (CRYPTO)' },
];

const getNameFromType = (type: string): string => {
  const options: Record<string, string> = {
    STOCK: 'Акция',
    BOND: 'Облигация',
    CRYPTO: 'Крипто',
  };
  return options[type] || type;
};

export default function AssetTable({ assets, onSync }: AssetTableProps) {
  const { t } = useTranslation();
  const [sortField, setSortField] = useState('value');
  const [sortDirection, setSortDirection] = useState<'asc' | 'desc'>('desc');
  const [showAddDialog, setShowAddDialog] = useState(false);
  const [newAsset, setNewAsset] = useState<AssetForm>({
    ticker: '',
    name: '',
    type: 'STOCK',
    quantity: 0,
    averagePrice: 0,
  });
   const [tickerSuggestions, setTickerSuggestions] = useState<{ ticker: string; name: string; type: string }[]>([]);
   const tickerSuggestionsRef = useRef(tickerSuggestions);
   useEffect(() => {
     tickerSuggestionsRef.current = tickerSuggestions;
   }, [tickerSuggestions]);
   const [searchingTicker, setSearchingTicker] = useState(false);
   const [tickerError, setTickerError] = useState('');
  const [filteredNames, setFilteredNames] = useState<{ label: string; value: string }[]>([]);

  // Debounced ticker search
   useEffect(() => {
     console.log('useEffect: newAsset.ticker changed to:', newAsset.ticker);
     if (!newAsset.ticker || newAsset.ticker.length < 2) {
       console.log('Ticker too short, clearing suggestions');
       setTickerSuggestions([]);
       return;
     }

     const debounceTimer = setTimeout(async () => {
       console.log('Fetching tickers for:', newAsset.ticker);
       setSearchingTicker(true);
       try {
         const response = await portfolioApi.searchTickers(newAsset.ticker);
         console.log('searchTickers response:', response);
         console.log('Ticker suggestions:', response.tickers);
         setTickerSuggestions(response.tickers || []);
         setTickerError('');
       } catch (error) {
         console.error('Error fetching tickers:', error);
         setTickerError(t('assetTable.tickerNotFound').replace('{ticker}', newAsset.ticker));
       } finally {
         setSearchingTicker(false);
       }
     }, 700);

     return () => clearTimeout(debounceTimer);
   }, [newAsset.ticker, t]);

       // Auto-fill name when ticker is selected
       const handleTickerSelect = useCallback(async (selectedTicker: string | null) => {
         console.log('handleTickerSelect CALLED with:', selectedTicker);
         if (selectedTicker) {
           const suggestion = tickerSuggestionsRef.current.find(s => s.ticker === selectedTicker);
           if (suggestion) {
            console.log('handleTickerSelect:', { selectedTicker, suggestion });
            const detectedType = suggestion.type || 'STOCK';
  
            setNewAsset(prev => ({
              ...prev,
              ticker: suggestion.ticker,
              name: suggestion.name,
              type: detectedType,
            }));
            
             console.log('Updated newAsset:', { ticker: suggestion.ticker, name: suggestion.name, type: detectedType });
 
             // Fetch asset info to get current price
             try {
               const assetInfo = await portfolioApi.fetchAssetInfo(suggestion.ticker, detectedType);
               console.log('Asset info:', assetInfo);
               if (assetInfo && assetInfo.marketPrice) {
                 setNewAsset(prev => ({ ...prev, averagePrice: assetInfo.marketPrice }));
               }
             } catch (err) {
               console.error('Failed to fetch asset info:', err);
             }

          console.log('After update, newAsset:', newAsset);
              setTickerError('');
           } else {
             console.warn('No suggestion found for ticker:', selectedTicker, 'Available:', tickerSuggestionsRef.current.map(s => s.ticker));
           }
         }
       }, [newAsset]);

  // Filter names based on selected type
  useEffect(() => {
    if (newAsset.type) {
      const names = tickerSuggestions
        .filter(s => {
          // Try to match type based on ticker patterns
          if (newAsset.type === 'BOND' && (s.ticker.includes('BOND') || s.ticker.match(/^[RU]\d+/))) {
            return true;
          }
          if (newAsset.type === 'CRYPTO' && (s.ticker.includes('BTC') || s.ticker.includes('ETH') || s.ticker.length > 6)) {
            return true;
          }
          if (newAsset.type === 'STOCK' && !s.ticker.includes('BOND') && !s.ticker.match(/^[RU]\d+/) && s.ticker.length <= 6) {
            return true;
          }
          return false;
        })
        .map(s => ({ label: `${s.ticker} - ${s.name}`, value: s.name }));
      setFilteredNames(names);
    }
  }, [tickerSuggestions, newAsset.type]);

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
    if (confirm(t('assetTable.deleteConfirm').replace('{ticker}', ticker))) {
      try {
        await portfolioApi.deleteAsset(ticker);
        onSync();
      } catch (error) {
        alert(`Ошибка удаления: ${error}`);
      }
    }
  };

  const validateTicker = async (ticker: string, assetType: string): Promise<boolean> => {
    if (!ticker || ticker.length < 1) {
      setTickerError(t('assetTable.tickerField').replace('(required)', '(required)'));
      return false;
    }

    setSearchingTicker(true);
    try {
      const response = await portfolioApi.fetchAssetInfo(ticker, assetType);
      if (response && response.ticker) {
        setTickerError('');
        return true;
      }
      setTickerError(t('assetTable.tickerNotFound').replace('{ticker}', ticker));
      return false;
    } catch (error) {
      setTickerError(t('assetTable.tickerNotFound').replace('{ticker}', ticker));
      return false;
    } finally {
      setSearchingTicker(false);
    }
  };

  const handleAddAsset = async () => {
    const isValid = await validateTicker(newAsset.ticker, newAsset.type);
    if (!isValid) {
      return;
    }

    if (!newAsset.name || !newAsset.type) {
      alert(t('assetTable.nameField'));
      return;
    }
    try {
      await portfolioApi.createAsset(
        newAsset.ticker,
        newAsset.name,
        newAsset.type,
        newAsset.quantity,
        newAsset.averagePrice
      );
      setShowAddDialog(false);
      setNewAsset({ ticker: '', name: '', type: 'STOCK', quantity: 0, averagePrice: 0 });
      onSync();
    } catch (error) {
      alert(`Ошибка добавления актива: ${error}`);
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

  const getAssetTypeColor = (type: string): string => {
    const colors: Record<string, string> = {
      STOCK: '#1976d2',
      BOND: '#4caf50',
      CRYPTO: '#ff9800',
    };
    return colors[type] || '#9e9e9e';
  };

  return (
    <TableContainer component={Paper}>
      <Stack direction="row" spacing={2} alignItems="center" sx={{ mb: 2, p: 2 }}>
        <Button
          variant="contained"
          color="primary"
          startIcon={<AddIcon />}
          onClick={() => setShowAddDialog(true)}
        >
          {t('assetTable.addAsset')}
        </Button>
      </Stack>
      <Dialog open={showAddDialog} onClose={() => setShowAddDialog(false)} maxWidth="sm" fullWidth>
        <DialogTitle>{t('assetTable.addAssetDialog')}</DialogTitle>
        <DialogContent>
            <Box sx={{ mt: 2, display: 'flex', flexDirection: 'column', gap: 2 }}>
              {/* Ticker - text input with autocomplete */}
               <Autocomplete
                 freeSolo
                 options={tickerSuggestions.map(s => s.ticker)}
                 value={newAsset.ticker || ''}
                  onChange={(e, value) => {
                    console.log('Autocomplete onChange triggered:', value);
                  }}
                  onClose={(e, reason) => {
                    console.log('Autocomplete onClose triggered:', reason, 'current ticker:', newAsset.ticker);
                    if (newAsset.ticker) {
                      const suggestion = tickerSuggestionsRef.current.find(s => s.ticker === newAsset.ticker);
                      if (suggestion) {
                        console.log('onClose: Found suggestion:', suggestion);
                        setNewAsset(prev => ({
                          ...prev,
                          name: suggestion.name,
                          type: suggestion.type || 'STOCK',
                        }));
                      }
                    }
                  }}
                  onInputChange={(e, value) => setNewAsset({ ...newAsset, ticker: value || '' })}
               renderInput={(params) => (
                 <TextField
                   {...params}
                   label={t('assetTable.tickerField')}
                   variant="outlined"
                   fullWidth
                   required
                   InputProps={{
                     ...params.InputProps,
                     endAdornment: (
                       <>
                         {searchingTicker ? <CircularProgress color="inherit" size={20} /> : null}
                         {params.InputProps.endAdornment}
                       </>
                     ),
                   }}
                 />
               )}
                  renderOption={(props, option) => {
                    const suggestion = tickerSuggestionsRef.current.find(s => s.ticker === option);
                    return (
                      <li {...props}>
                        <Box sx={{ display: 'flex', justifyContent: 'space-between', width: '100%' }}>
                          <strong>{option}</strong>
                          <span style={{ color: '#666' }}>{suggestion?.name || ''}</span>
                        </Box>
                      </li>
                    );
                  }}
             />
             {tickerError && (
               <Alert severity="error">{tickerError}</Alert>
             )}

              {/* Name - read-only, auto-filled from ticker selection */}
              <TextField
                label="Name"
                value={newAsset.name}
                variant="outlined"
                fullWidth
                disabled={true}
              />

              {/* Asset Type - read-only, auto-detected from ticker */}
              <TextField
                label="Type"
                value={getNameFromType(newAsset.type)}
                variant="outlined"
                fullWidth
                disabled={true}
              />

             {/* Quantity */}
             <TextField
               label={t('assetTable.quantityField')}
               type="number"
               variant="outlined"
               value={newAsset.quantity}
               onChange={(e) => setNewAsset({ ...newAsset, quantity: parseFloat(e.target.value) || 0 })}
               fullWidth
             />

             {/* Average Price */}
             <TextField
               label={t('assetTable.avgPriceField')}
               type="number"
               variant="outlined"
               value={newAsset.averagePrice}
               onChange={(e) => setNewAsset({ ...newAsset, averagePrice: parseFloat(e.target.value) || 0 })}
               fullWidth
             />
           </Box>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setShowAddDialog(false)}>{t('assetTable.cancel')}</Button>
          <Button onClick={handleAddAsset} variant="contained" color="primary">
            {t('assetTable.add')}
          </Button>
        </DialogActions>
      </Dialog>
      <Table sx={{ minWidth: 800 }} aria-label="asset table">
        <TableHead>
          <TableRow sx={{ backgroundColor: '#f5f5f5' }}>
            <TableCell onClick={() => toggleSort('ticker')} style={{ cursor: 'pointer' }}>
              {t('assetTable.ticker')} {sortField === 'ticker' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('name')} style={{ cursor: 'pointer' }}>
              {t('assetTable.name')} {sortField === 'name' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('type')} style={{ cursor: 'pointer' }} align="right">
              {t('assetTable.type')} {sortField === 'type' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('quantity')} style={{ cursor: 'pointer' }} align="right">
              {t('assetTable.quantity')} {sortField === 'quantity' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('avgPrice')} style={{ cursor: 'pointer' }} align="right">
              {t('assetTable.avgPrice')} {sortField === 'avgPrice' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('marketPrice')} style={{ cursor: 'pointer' }} align="right">
              {t('assetTable.marketPrice')} {sortField === 'marketPrice' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('value')} style={{ cursor: 'pointer' }} align="right">
              {t('assetTable.value')} {sortField === 'value' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell onClick={() => toggleSort('pnl')} style={{ cursor: 'pointer' }} align="right">
              {t('assetTable.pnl')} {sortField === 'pnl' && (sortDirection === 'asc' ? '↑' : '↓')}
            </TableCell>
            <TableCell align="center">{t('assetTable.actions')}</TableCell>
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
                  {t('assetTable.noAssets')}
                </Typography>
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </TableContainer>
  );
}
