'use client';

import React from 'react';
import { Box, IconButton, Menu, MenuItem, Tooltip } from '@mui/material';
import { Language } from '@mui/icons-material';
import { useTranslation } from '@/lib/translation';

const LanguageSwitcher: React.FC = () => {
  const { language, t, setLanguage } = useTranslation();
  const [anchorEl, setAnchorEl] = React.useState<null | HTMLElement>(null);

  const handleOpenMenu = (event: React.MouseEvent<HTMLElement>) => {
    setAnchorEl(event.currentTarget);
  };

  const handleCloseMenu = () => {
    setAnchorEl(null);
  };

  const handleLanguageChange = (lang: 'en' | 'ru') => {
    setLanguage(lang);
    handleCloseMenu();
  };

  return (
    <Box sx={{ display: 'flex', alignItems: 'center' }}>
      <Tooltip title={language === 'en' ? t('language.switchToRussian') : t('language.switchToEnglish')}>
         <IconButton
           onClick={handleOpenMenu}
           size="small"
           sx={{
             color: 'text.primary',
             '&:hover': {
               backgroundColor: 'action.hover',
             },
           }}
         >
           <Language fontSize="small" />
         </IconButton>
      </Tooltip>
      <Menu
        anchorEl={anchorEl}
        open={Boolean(anchorEl)}
        onClose={handleCloseMenu}
        anchorOrigin={{
          vertical: 'bottom',
          horizontal: 'right',
        }}
        transformOrigin={{
          vertical: 'top',
          horizontal: 'right',
        }}
      >
        <MenuItem
          selected={language === 'en'}
          onClick={() => handleLanguageChange('en')}
          sx={{
            display: 'flex',
            justifyContent: 'space-between',
          }}
        >
          <span>English</span>
          {language === 'en' && <span>✓</span>}
        </MenuItem>
        <MenuItem
          selected={language === 'ru'}
          onClick={() => handleLanguageChange('ru')}
          sx={{
            display: 'flex',
            justifyContent: 'space-between',
          }}
        >
          <span>Русский</span>
          {language === 'ru' && <span>✓</span>}
        </MenuItem>
      </Menu>
    </Box>
  );
};

export default LanguageSwitcher;
