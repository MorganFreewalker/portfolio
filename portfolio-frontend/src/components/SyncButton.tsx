import React, { useState } from 'react';
import { Button, CircularProgress, Stack, Typography } from '@mui/material';
import RefreshIcon from '@mui/icons-material/Refresh';

interface SyncButtonProps {
  onSync: () => Promise<void>;
  disabled?: boolean;
}

const SyncButton: React.FC<SyncButtonProps> = ({ onSync, disabled }) => {
  const [isSyncing, setIsSyncing] = useState(false);
  const [lastSynced, setLastSynced] = useState<Date | null>(null);

  const handleSync = async () => {
    setIsSyncing(true);
    try {
      await onSync();
      setLastSynced(new Date());
    } finally {
      setIsSyncing(false);
    }
  };

  const formatLastSynced = (date: Date | null) => {
    if (!date) return '';
    return `Last synced: ${date.toLocaleTimeString()}`;
  };

  return (
    <Stack direction="row" spacing={2} alignItems="center">
      <Button
        variant="contained"
        color="primary"
        onClick={handleSync}
        disabled={disabled || isSyncing}
        startIcon={isSyncing ? <CircularProgress size={20} color="inherit" /> : <RefreshIcon />}
      >
        {isSyncing ? 'Syncing...' : 'Sync Now'}
      </Button>
      {lastSynced && (
        <Typography variant="body2" color="textSecondary">
          {formatLastSynced(lastSynced)}
        </Typography>
      )}
    </Stack>
  );
};

export default SyncButton;
