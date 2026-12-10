import { clearToken, request, setToken } from './client'

export async function login(username, password) {
  const data = await request('/auth/login', { method: 'POST', body: { username, password } })
  setToken(data.access_token)
  return data
}

export function fetchMe(signal) {
  return request('/admin/me', { auth: true, signal })
}

export function logout() {
  clearToken()
}
