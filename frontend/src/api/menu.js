import { buildQuery, request } from './client'

export async function fetchMenu(signal) {
  const data = await request('/menu', { signal })
  return data.sections
}

export async function fetchCategories(signal) {
  const data = await request('/menu/categories', { signal })
  return data.categories
}

export async function fetchAdminDishes(categoryId, signal) {
  const data = await request(`/admin/dishes${buildQuery({ category_id: categoryId })}`, { auth: true, signal })
  return data.dishes
}

export function createDish(dish) {
  return request('/admin/dishes', { method: 'POST', body: dish, auth: true })
}

export function updateDish(id, dish) {
  return request(`/admin/dishes/${id}`, { method: 'PUT', body: dish, auth: true })
}

export function deleteDish(id) {
  return request(`/admin/dishes/${id}`, { method: 'DELETE', auth: true })
}

export function createCategory(category) {
  return request('/admin/categories', { method: 'POST', body: category, auth: true })
}

export function updateCategory(id, category) {
  return request(`/admin/categories/${id}`, { method: 'PUT', body: category, auth: true })
}

export function deleteCategory(id) {
  return request(`/admin/categories/${id}`, { method: 'DELETE', auth: true })
}
