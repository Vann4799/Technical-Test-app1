import { apiClient, unwrap } from './client'

export const mahasiswaApi = {
  list(params = {}) {
    return apiClient.get('/mahasiswa', { params }).then(unwrap)
  },
  detail(id) {
    return apiClient.get(`/mahasiswa/${id}`).then(unwrap)
  },
  create(payload) {
    return apiClient.post('/mahasiswa', payload).then(unwrap)
  },
  update(id, payload) {
    return apiClient.put(`/mahasiswa/${id}`, payload).then(unwrap)
  },
  remove(id) {
    return apiClient.delete(`/mahasiswa/${id}`).then(unwrap)
  },
}

