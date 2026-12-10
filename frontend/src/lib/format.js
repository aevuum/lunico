import { RESTAURANT_TIMEZONE } from './restaurant'

const priceFormatter = new Intl.NumberFormat('en-AE', {
  style: 'currency',
  currency: 'AED',
  minimumFractionDigits: 0,
  maximumFractionDigits: 2,
})

const dateTimeFormatter = new Intl.DateTimeFormat('en-GB', {
  timeZone: RESTAURANT_TIMEZONE,
  weekday: 'short',
  day: 'numeric',
  month: 'short',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

export function formatPrice(minorUnits) {
  return priceFormatter.format(minorUnits / 100)
}

export function formatDateTime(iso) {
  return dateTimeFormatter.format(new Date(iso))
}
