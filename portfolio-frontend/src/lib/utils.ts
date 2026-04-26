const RUB_TO_USD_RATE = 95.0;

export function formatCurrency(value: number, currency?: string): string {
  const currencyCode = currency || 'USD';
  return new Intl.NumberFormat('ru-RU', {
    style: 'currency',
    currency: currencyCode,
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
}

export function formatCurrencyWithConversion(value: number, currency?: string): string {
  const currencyCode = currency || 'USD';
  
  let formatted = new Intl.NumberFormat('ru-RU', {
    style: 'currency',
    currency: currencyCode,
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);

  if (currencyCode === 'RUB') {
    const usdValue = value / RUB_TO_USD_RATE;
    const usdFormatted = new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(usdValue);
    return `${formatted} (~${usdFormatted})`;
  }

  return formatted;
}

export function formatPercentage(value: number): string {
  return `${value >= 0 ? '+' : ''}${value.toFixed(2)}%`;
}

export function formatRUB(value: number): string {
  return new Intl.NumberFormat('ru-RU', {
    style: 'currency',
    currency: 'RUB',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
}

export function formatUSD(value: number): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
}

export function convertRUBtoUSD(rub: number, rate: number = 95.0): number {
  return rub / rate;
 }

export function getFallbackCurrencyRate(): number {
  return 95.0;
 }

export function getClientEnvironment() {
  return {
    NEXT_PUBLIC_API_URL: process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080',
  };
}
