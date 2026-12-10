export const RESTAURANT_TIMEZONE = 'Asia/Dubai'
export const RESTAURANT_UTC_OFFSET = '+04:00'
export const MIN_GUESTS = 1
export const MAX_GUESTS = 10
export const MAX_DAYS_AHEAD = 60
export const MIN_LEAD_MINUTES = 30

const OPENS_AT_MINUTES = 12 * 60
const LAST_SEATING_MINUTES = 23 * 60
const SLOT_STEP_MINUTES = 30

const pad = (n) => String(n).padStart(2, '0')
const toClock = (minutes) => `${pad(Math.floor(minutes / 60))}:${pad(minutes % 60)}`

export const TIME_SLOTS = Array.from(
  { length: (LAST_SEATING_MINUTES - OPENS_AT_MINUTES) / SLOT_STEP_MINUTES + 1 },
  (_, i) => toClock(OPENS_AT_MINUTES + i * SLOT_STEP_MINUTES),
)

export const RESERVATION_STATUSES = ['pending', 'confirmed', 'cancelled', 'completed']

export const STATUS_TRANSITIONS = {
  pending: ['confirmed', 'cancelled'],
  confirmed: ['completed', 'cancelled'],
  cancelled: [],
  completed: [],
}

const dateFormatter = new Intl.DateTimeFormat('en-CA', {
  timeZone: RESTAURANT_TIMEZONE,
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
})

const clockFormatter = new Intl.DateTimeFormat('en-GB', {
  timeZone: RESTAURANT_TIMEZONE,
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

export function restaurantToday(now = new Date()) {
  return dateFormatter.format(now)
}

export function addDays(isoDate, days) {
  const [year, month, day] = isoDate.split('-').map(Number)
  const date = new Date(Date.UTC(year, month - 1, day + days))
  return date.toISOString().slice(0, 10)
}

export function toRestaurantTimestamp(isoDate, clock = '00:00') {
  return `${isoDate}T${clock}:00${RESTAURANT_UTC_OFFSET}`
}

export function availableSlots(isoDate, now = new Date()) {
  if (isoDate !== restaurantToday(now)) {
    return TIME_SLOTS
  }
  const [hours, minutes] = clockFormatter.format(now).split(':').map(Number)
  const earliest = hours * 60 + minutes + MIN_LEAD_MINUTES
  return TIME_SLOTS.filter((slot) => {
    const [h, m] = slot.split(':').map(Number)
    return h * 60 + m >= earliest
  })
}
