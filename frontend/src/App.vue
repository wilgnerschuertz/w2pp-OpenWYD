<script setup>
import { computed, onMounted, ref } from 'vue'
import { useAuthStore } from './stores/auth'
import { api } from './services/api'

const auth = useAuthStore()
const mode = ref('login')
const name = ref('developer')
const password = ref('123456')
const email = ref('')
const status = ref({ online: false })
const ranking = ref([])
const characters = ref([])
const dataError = ref('')

const title = computed(() => (mode.value === 'login' ? 'Entre no seu destino' : 'Crie sua jornada'))

async function loadPublicData() {
  const [server, board] = await Promise.all([api.status(), api.ranking()])
  status.value = server
  ranking.value = board.entries
}

async function submit() {
  if (mode.value === 'login') await auth.login(name.value, password.value)
  else await auth.register(name.value, password.value, email.value)
  if (auth.authenticated) await loadCharacters()
}

async function loadCharacters() {
  try {
    const reply = await api.characters()
    characters.value = reply.characters
  } catch (error) {
    dataError.value = error.message
  }
}

async function leave() {
  await auth.logout()
  characters.value = []
}

onMounted(async () => {
  try {
    await Promise.all([auth.restore(), loadPublicData()])
    if (auth.authenticated) await loadCharacters()
  } catch (error) {
    dataError.value = 'O portal não conseguiu carregar os dados do servidor.'
  }
})
</script>

<template>
  <main class="shell">
    <header class="topbar">
      <a class="brand" href="#"><span>W</span> OpenWYD</a>
      <div class="server-state"><i :class="{ live: status.online }"></i>{{ status.online ? 'Servidor online' : 'Servidor indisponível' }}</div>
    </header>

    <section class="hero">
      <div class="hero-copy">
        <p class="eyebrow">WITH YOUR DESTINY</p>
        <h1>Seu mundo.<br /><em>Sua história.</em></h1>
        <p>Entre no portal, acompanhe seus personagens e descubra quem domina o reino.</p>
        <div class="facts"><span><b>3.322</b> itens</span><span><b>151</b> skills</span><span><b>1</b> mundo</span></div>
      </div>

      <form v-if="!auth.authenticated" class="account-card" @submit.prevent="submit">
        <div class="tabs"><button type="button" :class="{ active: mode === 'login' }" @click="mode = 'login'">Entrar</button><button type="button" :class="{ active: mode === 'register' }" @click="mode = 'register'">Criar conta</button></div>
        <h2>{{ title }}</h2>
        <label>Usuário<input v-model.trim="name" autocomplete="username" minlength="4" maxlength="12" required /></label>
        <label v-if="mode === 'register'">E-mail <small>(opcional)</small><input v-model.trim="email" type="email" autocomplete="email" /></label>
        <label>Senha<input v-model="password" type="password" autocomplete="current-password" minlength="6" required /></label>
        <p v-if="auth.error" class="error">{{ auth.error }}</p>
        <button class="primary" :disabled="auth.loading">{{ auth.loading ? 'Aguarde…' : mode === 'login' ? 'Entrar no portal' : 'Criar conta' }}</button>
      </form>

      <aside v-else class="account-card player-card">
        <p class="eyebrow">BEM-VINDO</p><h2>{{ auth.session.name }}</h2>
        <p class="role">Conta {{ auth.session.role }}</p>
        <div class="character-count"><b>{{ characters.length }}</b><span>personagens<br />encontrados</span></div>
        <button class="secondary" @click="leave">Sair</button>
      </aside>
    </section>

    <section class="content-grid">
      <article class="panel"><div class="panel-heading"><p class="eyebrow">SEUS PERSONAGENS</p><h2>Heróis do reino</h2></div>
        <p v-if="!auth.authenticated" class="empty">Entre para ver seus personagens.</p>
        <p v-else-if="dataError" class="error">{{ dataError }}</p>
        <p v-else-if="characters.length === 0" class="empty">Nenhum personagem ainda. Crie o primeiro dentro do cliente WYD.</p>
        <ul v-else class="characters"><li v-for="character in characters" :key="`${character.name}-${character.slot}`"><span class="avatar">{{ character.name.slice(0, 1) }}</span><div><b>{{ character.name }}</b><small>Nível {{ character.level }} · Classe {{ character.class }}</small></div></li></ul>
      </article>

      <article class="panel ranking"><div class="panel-heading"><p class="eyebrow">HALL DA FAMA</p><h2>Ranking de experiência</h2></div>
        <ol><li v-for="(entry, index) in ranking" :key="entry.name"><span>{{ String(index + 1).padStart(2, '0') }}</span><b>{{ entry.name }}</b><small>Nv. {{ entry.level }}</small></li></ol>
        <p v-if="ranking.length === 0" class="empty">O ranking aparecerá quando houver personagens no servidor.</p>
      </article>
    </section>
  </main>
</template>
