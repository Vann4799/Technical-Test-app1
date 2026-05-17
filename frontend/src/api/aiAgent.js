import { apiClient, unwrap } from './client'

export const aiAgentApi = {
  send({ mode, prompt, file, conversationContext }) {
    const formData = new FormData()
    formData.append('mode', mode)
    formData.append('prompt', prompt)
    if (conversationContext) {
      formData.append('conversation_context', conversationContext)
    }
    if (file) {
      formData.append('file', file)
    }

    return apiClient
      .post('/ai/agent', formData, {
        timeout: 120000,
        headers: { 'Content-Type': 'multipart/form-data' },
      })
      .then(unwrap)
  },

  execute(actionPlan) {
    return apiClient
      .post('/ai/agent/execute', { action_plan: actionPlan }, { timeout: 120000 })
      .then(unwrap)
  },
}
