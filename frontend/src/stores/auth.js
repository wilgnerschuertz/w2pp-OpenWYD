import { defineStore } from 'pinia'
import { api } from '../services/api'

export const useAuthStore = defineStore('auth', {
  state: () => ({ session: null, loading: false, error: '' }),
  getters: { authenticated: (state) => Boolean(state.session) },
  actions: {
    async restore() {
      const { session } = await api.session()
      this.session = session
    },
    async login(name, password) {
      this.loading = true
      this.error = ''
      try {
        const { session } = await api.login(name, password)
        this.session = session
      } catch (error) {
        this.error = error.message
      } finally {
        this.loading = false
      }
    },
    async register(name, password, email) {
      this.loading = true
      this.error = ''
      try {
        const reply = await api.register(name, password, email)
        if (reply.result !== 'CREATE_RESULT_OK') throw new Error('Não foi possível criar esta conta.')
        await this.login(name, password)
      } catch (error) {
        this.error = error.message
      } finally {
        this.loading = false
      }
    },
    async logout() {
      await api.logout()
      this.session = null
    },
  },
})
