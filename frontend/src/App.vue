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
const adminTemplates = ref([])
const selectedMob = ref('')
const mobRule = ref(null)
const adminDrops = ref([])
const adminMessage = ref('')
const adminTab = ref('mobs')
const moderationAccounts = ref([])
const moderationQuery = ref('')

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

async function loadAdmin() {
  if (auth.session?.role !== 'admin') return
  try { adminTemplates.value = (await api.adminMobs()).templates } catch (error) { adminMessage.value = error.message }
}

async function selectMob() {
  if (!selectedMob.value) return
  try { mobRule.value = (await api.adminMob(selectedMob.value)).stat } catch (error) { adminMessage.value = error.message }
}

async function publishMob() {
  if (!mobRule.value) return
  try { await api.saveAdminMob(selectedMob.value, mobRule.value); adminMessage.value = 'Regra publicada. Reinicie o TMServer para aplicar.' } catch (error) { adminMessage.value = error.message }
}

async function loadDrops() {
  try { adminDrops.value = (await api.adminDrops(selectedMob.value)).mobs } catch (error) { adminMessage.value = error.message }
}

async function loadModerationAccounts() {
  try { moderationAccounts.value = (await api.adminAccounts(moderationQuery.value)).accounts || [] } catch (error) { adminMessage.value = error.message }
}

async function accountAction(accountId, action) {
  try { await api.adminAccountAction(accountId, action); await loadModerationAccounts(); adminMessage.value = 'Bloqueio atualizado.' } catch (error) { adminMessage.value = error.message }
}

onMounted(async () => {
  try {
    await Promise.all([auth.restore(), loadPublicData()])
    if (auth.authenticated) { await loadCharacters(); await loadAdmin(); if (auth.session?.role === 'admin') await loadModerationAccounts() }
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

    <section v-if="auth.authenticated && auth.session.role === 'admin'" class="panel admin-panel">
      <div class="panel-heading"><p class="eyebrow">ADMINISTRAÇÃO</p><h2>Balanceamento de mobs</h2></div>
      <p class="empty">Edite atributos no PostgreSQL e publique a regra para o próximo boot do TMServer.</p>
      <div class="admin-toolbar"><select v-model="selectedMob" @change="selectMob"><option value="">Escolha um template</option><option v-for="mob in adminTemplates" :key="mob.templateName" :value="mob.templateName">{{ mob.displayName }} — {{ mob.templateName }}</option></select><button class="secondary" @click="loadDrops">Consultar drops</button></div>
      <form v-if="mobRule" class="admin-grid" @submit.prevent="publishMob">
        <label>EXP<input v-model.number="mobRule.exp" type="number" min="0" /></label><label>Nível<input v-model.number="mobRule.level" type="number" min="1" /></label><label>HP máximo<input v-model.number="mobRule.maxHp" type="number" min="1" /></label><label>Dano<input v-model.number="mobRule.damage" type="number" min="0" /></label><label>Defesa<input v-model.number="mobRule.ac" type="number" /></label><label>Ouro<input v-model.number="mobRule.coin" type="number" min="0" /></label><button class="primary">Publicar regra</button>
      </form>
      <p v-if="adminMessage" :class="{ error: adminMessage.includes('Não foi') || adminMessage.includes('Apenas') }">{{ adminMessage }}</p>
      <ul v-if="adminDrops.length" class="characters"><li v-for="mob in adminDrops.slice(0, 8)" :key="mob.templateName"><div><b>{{ mob.mobName }}</b><small>{{ mob.items?.length || 0 }} drops cadastrados</small></div></li></ul>
    </section>

    <section v-if="auth.authenticated && auth.session.role === 'admin'" class="panel admin-panel">
      <div class="panel-heading"><p class="eyebrow">ADMINISTRAÇÃO</p><h2>Bloqueio de contas</h2><button class="secondary compact" @click="loadModerationAccounts">Atualizar</button></div>
      <div class="admin-toolbar"><input v-model.trim="moderationQuery" placeholder="Filtrar por conta" @keyup.enter="loadModerationAccounts" /><button class="secondary" @click="loadModerationAccounts">Buscar</button></div>
      <p v-if="moderationAccounts.length === 0" class="empty">Nenhuma conta encontrada.</p>
      <ul v-else class="characters"><li v-for="account in moderationAccounts" :key="account.accountId"><div><b>{{ account.characterName || account.accountName }}</b><small>{{ account.accountName }} · nível {{ account.level }}<template v-if="account.permanentlyBlocked"> · ban permanente</template><template v-else-if="account.blockedUntil"> · ban até {{ new Date(account.blockedUntil).toLocaleString() }}</template></small></div><div class="player-actions"><button @click="accountAction(account.accountId, 'ban_3h')">Ban 3h</button><button @click="accountAction(account.accountId, 'ban_1d')">Ban 1d</button><button @click="accountAction(account.accountId, 'ban_3d')">Ban 3d</button><button @click="accountAction(account.accountId, 'ban_permanent')">Ban permanente</button><button v-if="account.blocked" @click="accountAction(account.accountId, 'unban')">Unban</button></div></li></ul>
    </section>
  </main>
</template>
