import { buildQuery, request } from './client'

export function createReservation(reservation) {
  return request('/reservations', { method: 'POST', body: reservation })
}

export function fetchReservations(params, signal) {
  return request(`/admin/reservations${buildQuery(params)}`, { auth: true, signal })
}

export function updateReservationStatus(id, status) {
  return request(`/admin/reservations/${id}/status`, { method: 'PATCH', body: { status }, auth: true })
}
