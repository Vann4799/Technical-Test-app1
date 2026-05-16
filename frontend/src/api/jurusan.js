import { apiClient, unwrap } from './client'

export const jurusanApi = {
  list(params = {}) {
    return apiClient.get('/jurusan', { params }).then(unwrap)
  },
  detail(id) {
    return apiClient.get(`/jurusan/${id}`).then(unwrap)
  },
  create(payload) {
    return apiClient.post('/jurusan', payload).then(unwrap)
  },
  update(id, payload) {
    return apiClient.put(`/jurusan/${id}`, payload).then(unwrap)
  },
  remove(id) {
    return apiClient.delete(`/jurusan/${id}`).then(unwrap)
  },
}

