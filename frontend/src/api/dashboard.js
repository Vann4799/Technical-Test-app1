import { apiClient, unwrap } from './client'

export const dashboardApi = {
  summary() {
    return apiClient.get('/dashboard/summary').then(unwrap)
  },
}

