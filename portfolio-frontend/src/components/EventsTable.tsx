'use client';

import { useState, useMemo, useEffect, useCallback } from 'react';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import Paper from '@mui/material/Paper';
import Typography from '@mui/material/Typography';
import { Box, Stack } from '@mui/material';
import { formatCurrency } from '@/lib/utils';
import { Asset } from '@/domain/types/portfolio.types';
import { portfolioApi, Dividend, CouponPayment } from '@/lib/api-client';

interface Event {
  date: string;
  ticker: string;
  name: string;
  type: string;
  amount: number;
  currency: string;
}

interface EventsTableProps {
  assets: Asset[];
}

const columnLabels = {
  date: 'Дата',
  ticker: 'Тикер',
  name: 'Название',
  type: 'Тип',
  amount: 'Сумма',
  currency: 'Валюта',
};

export default function EventsTable({ assets }: EventsTableProps) {
  const [events, setEvents] = useState<Event[]>([]);
  const [isLoading, setIsLoading] = useState(false);

  const fetchEvents = useCallback(async () => {
    if (assets.length === 0) {
      setEvents([]);
      return;
    }

    setIsLoading(true);
    try {
       const eventsPromises = assets.map(async (asset) => {
         if (asset.type === 'STOCK') {
           try {
             const response = await portfolioApi.getDividends(asset.ticker);
             const dividends = response.data.dividends || [];
             return dividends.map((d: Dividend): Event => ({
              date: d.registryclosedate,
              ticker: asset.ticker,
              name: asset.name,
              type: 'Дивиденд',
              amount: d.value,
              currency: d.currencyid,
            }));
          } catch (error) {
            console.error(`Failed to fetch dividends for ${asset.ticker}:`, error);
            return [];
          }
        } else if (asset.type === 'BOND') {
          try {
            const from = '2024-04-01';
            const till = '2026-12-31';
            const response = await fetch(
              `${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/api/v1/bond-payments/${asset.ticker}?from=${from}&till=${till}`
            );
            if (!response.ok) {
              throw new Error(`Failed to fetch bond payments: ${response.statusText}`);
            }
            const data = await response.json();
            return (data.data.couponpayments || []).map((cp: CouponPayment): Event => ({
              date: cp.paymentdate,
              ticker: asset.ticker,
              name: asset.name,
              type: 'Купон',
              amount: cp.couponvalue,
              currency: 'RUB',
            }));
          } catch (error) {
            console.error(`Failed to fetch bond payments for ${asset.ticker}:`, error);
            return [];
          }
        }
        return [];
      });

      const results = await Promise.all(eventsPromises);
      const allEvents = results.flat();
      setEvents(allEvents);
    } catch (error) {
      console.error('Error fetching events:', error);
      setEvents([]);
    } finally {
      setIsLoading(false);
    }
  }, [assets]);

  useEffect(() => {
    fetchEvents();
  }, [fetchEvents]);

  const filteredEvents = useMemo(() => {
    const today = new Date();
    today.setHours(0, 0, 0, 0);

    return events
      .filter((e) => {
        const eventDate = new Date(e.date);
        return eventDate >= today;
      })
      .sort((a, b) => new Date(a.date).getTime() - new Date(b.date).getTime());
  }, [events]);

  if (isLoading) {
    return (
      <Box sx={{ p: 3 }}>
        <Typography variant="body1" color="textSecondary">
          Загрузка событий...
        </Typography>
      </Box>
    );
  }

  return (
    <TableContainer component={Paper}>
      <Stack direction="row" alignItems="center" sx={{ mb: 2, p: 2 }}>
        <Typography variant="h6">Будущие выплаты</Typography>
      </Stack>
      <Table sx={{ minWidth: 800 }} aria-label="events table">
        <TableHead>
          <TableRow sx={{ backgroundColor: '#f5f5f5' }}>
            <TableCell align="left">{columnLabels.date}</TableCell>
            <TableCell align="left">{columnLabels.ticker}</TableCell>
            <TableCell align="left">{columnLabels.name}</TableCell>
            <TableCell align="left">{columnLabels.type}</TableCell>
            <TableCell align="right">{columnLabels.amount}</TableCell>
            <TableCell align="left">{columnLabels.currency}</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {filteredEvents.length > 0 ? (
            filteredEvents.map((event) => (
              <TableRow
                key={`${event.ticker}-${event.date}-${event.type}`}
                sx={{ '&:last-child td, &:last-child th': { border: 0 } }}
              >
                <TableCell component="th" scope="row">
                  {new Date(event.date).toLocaleDateString('ru-RU')}
                </TableCell>
                <TableCell>{event.ticker}</TableCell>
                <TableCell>{event.name}</TableCell>
                <TableCell>{event.type}</TableCell>
                <TableCell align="right">
                  {formatCurrency(event.amount, event.currency)}
                </TableCell>
                <TableCell>{event.currency}</TableCell>
              </TableRow>
            ))
          ) : (
            <TableRow>
              <TableCell colSpan={6} align="center">
                <Typography variant="body1" color="textSecondary">
                  Нет upcoming событий
                </Typography>
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </TableContainer>
  );
}
