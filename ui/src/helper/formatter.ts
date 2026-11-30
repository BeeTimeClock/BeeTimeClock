import { date } from 'quasar';

export function formatTimestamp(value?: Date | string | null, format = 'DD.MM.YYYY HH:mm') : string {
  if (!value) {
    return '-';
  }

  const parsed = new Date(value);
  if (isNaN(parsed.getTime()) || parsed.getFullYear() < 1999) {
    return '-';
  }

  return date.formatDate(parsed, format);
}

export function formatTimeRange(from?: Date | string | null, till?: Date | string | null) : string {
  return `${formatTimestamp(from, 'HH:mm')} - ${formatTimestamp(till, 'HH:mm')}`;
}

export function formatIndustryHourMinutes(hourMinutes: number) : string {
  let mins = hourMinutes;
  if (hourMinutes < 0) {
    mins = mins * -1;
  }

  const realHours = Math.floor(mins);
  const realMinutes = (mins - realHours) * 100 * 0.6;

  return `${hourMinutes.toFixed(2)} (${hourMinutes < 0 ? '-' : ''}${realHours}:${(realMinutes).toFixed(0).padStart(2, '0')})`
}

export function formatCurrency(value: number) {
  if (typeof value !== 'number') {
    return value;
  }

  const formatter = new Intl.NumberFormat('de-DE', {
    style: 'currency',
    currency: 'EUR'
  });
  return formatter.format(value);
}
