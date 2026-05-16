import axios from 'axios'

export const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080/api',
  timeout: 8000,
  headers: {
    'Content-Type': 'application/json',
  },
})

export function getErrorMessage(error) {
  const response = error?.response?.data
  if (response?.errors && typeof response.errors === 'object') {
    return Object.values(response.errors).join(', ')
  }
  return response?.message ?? error?.message ?? 'Terjadi kesalahan'
}

export function unwrap(response) {
  return response.data
}
