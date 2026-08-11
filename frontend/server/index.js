import crypto from 'node:crypto'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

import express from 'express'
import grpc from '@grpc/grpc-js'
import protoLoader from '@grpc/proto-loader'

const here = path.dirname(fileURLToPath(import.meta.url))
const protoPath = path.resolve(here, '../../api/web/v1/web.proto')
const port = Number(process.env.W2PP_BFF_PORT || 8787)
const host = process.env.W2PP_BFF_HOST || '127.0.0.1'
const webAddress = process.env.W2PP_WEBSERVER_ADDR || '127.0.0.1:7600'
const statusURL = process.env.W2PP_STATUS_URL || 'http://127.0.0.1/serv00.htm'
const staticDir = path.resolve(here, '../dist')

const definition = protoLoader.loadSync(protoPath, {
  keepCase: false,
  longs: String,
  enums: String,
  defaults: true,
  oneofs: true,
})
const api = grpc.loadPackageDefinition(definition).web.v1
const accountClient = new api.AccountWebService(webAddress, grpc.credentials.createInsecure())
const rankingClient = new api.RankingWebService(webAddress, grpc.credentials.createInsecure())
const characterClient = new api.CharacterWebService(webAddress, grpc.credentials.createInsecure())
const mobAdminClient = new api.MobTemplateAdminService(webAddress, grpc.credentials.createInsecure())
const npcAdminClient = new api.NpcAdminService(webAddress, grpc.credentials.createInsecure())
const moderationClient = new api.AccountModerationService(webAddress, grpc.credentials.createInsecure())
const sessions = new Map()

function rpc(client, method, payload) {
  return new Promise((resolve, reject) => {
    client[method](payload, (error, response) => (error ? reject(error) : resolve(response)))
  })
}

function cookies(header = '') {
  return Object.fromEntries(
    header.split(';').flatMap((entry) => {
      const [key, ...rest] = entry.trim().split('=')
      return key ? [[key, decodeURIComponent(rest.join('='))]] : []
    }),
  )
}

function session(req) {
  return sessions.get(cookies(req.headers.cookie).w2pp_session)
}

function requireSession(req, res, next) {
  const current = session(req)
  if (!current) {
    res.status(401).json({ error: 'Sessão expirada. Entre novamente.' })
    return
  }
  req.session = current
  next()
}

function publicSession(current) {
  return { accountId: String(current.accountId), role: current.role, name: current.name }
}

const app = express()
app.use(express.json({ limit: '32kb' }))

app.post('/api/auth/register', async (req, res) => {
  try {
    const reply = await rpc(accountClient, 'createAccount', {
      name: req.body.name || '',
      password: req.body.password || '',
      email: req.body.email || '',
    })
    res.status(reply.result === 'CREATE_RESULT_OK' ? 201 : 400).json({
      result: reply.result,
      accountId: reply.accountId || null,
    })
  } catch {
    res.status(502).json({ error: 'Não foi possível alcançar o serviço de contas.' })
  }
})

app.post('/api/auth/login', async (req, res) => {
  try {
    const reply = await rpc(accountClient, 'verifyCredentials', {
      name: req.body.name || '',
      password: req.body.password || '',
    })
    if (!reply.ok || reply.blocked) {
      res.status(401).json({ error: reply.blocked ? 'Esta conta está bloqueada.' : 'Usuário ou senha inválidos.' })
      return
    }
    const id = crypto.randomUUID()
    const current = { accountId: reply.accountId, role: reply.role, name: req.body.name.trim().toLowerCase() }
    sessions.set(id, current)
    res.cookie('w2pp_session', id, { httpOnly: true, sameSite: 'lax', secure: false, maxAge: 1000 * 60 * 60 * 8 })
    res.json({ session: publicSession(current) })
  } catch {
    res.status(502).json({ error: 'Não foi possível alcançar o serviço de contas.' })
  }
})

app.post('/api/auth/logout', (req, res) => {
  sessions.delete(cookies(req.headers.cookie).w2pp_session)
  res.clearCookie('w2pp_session')
  res.status(204).end()
})

app.get('/api/auth/session', (req, res) => {
  const current = session(req)
  res.json({ session: current ? publicSession(current) : null })
})

app.get('/api/characters', requireSession, async (req, res) => {
  try {
    const reply = await rpc(characterClient, 'listMyCharacters', { accountId: req.session.accountId })
    res.json({ characters: reply.characters || [] })
  } catch {
    res.status(502).json({ error: 'Não foi possível carregar os personagens.' })
  }
})

app.get('/api/ranking', async (_req, res) => {
  try {
    const reply = await rpc(rankingClient, 'listExpRanking', { limit: 10 })
    res.json({ entries: reply.entries || [] })
  } catch {
    res.status(502).json({ error: 'Não foi possível carregar o ranking.' })
  }
})

app.get('/api/status', async (_req, res) => {
  try {
    const reply = await fetch(statusURL)
    const body = await reply.text()
    res.json({ online: reply.ok, raw: body.trim().split(/\s+/).map(Number) })
  } catch {
    res.json({ online: false, raw: [] })
  }
})

function requireAdmin(req, res, next) {
  const current = session(req)
  if (!current || current.role !== 'admin') { res.status(403).json({ error: 'Apenas administradores podem alterar regras.' }); return }
  req.session = current
  next()
}

app.get('/api/admin/mobs', requireAdmin, async (req, res) => {
  try { const reply = await rpc(mobAdminClient, 'listMobTemplates', { moderatorId: req.session.accountId }); res.json({ templates: reply.templates || [] }) }
  catch { res.status(502).json({ error: 'Não foi possível listar os mobs.' }) }
})

app.get('/api/admin/mobs/:template', requireAdmin, async (req, res) => {
  try { const reply = await rpc(mobAdminClient, 'getMobTemplateStat', { moderatorId: req.session.accountId, templateName: req.params.template }); res.json({ result: reply.result, stat: reply.stat }) }
  catch { res.status(502).json({ error: 'Não foi possível carregar os atributos do mob.' }) }
})

app.put('/api/admin/mobs/:template', requireAdmin, async (req, res) => {
  try {
    const stat = { ...req.body, templateName: req.params.template }
    const reply = await rpc(mobAdminClient, 'upsertMobTemplateStat', { moderatorId: req.session.accountId, stat })
    if (reply.result !== 'ADMIN_RESULT_OK') { res.status(400).json({ error: 'A regra foi recusada pelo servidor.' }); return }
    res.json({ result: reply.result })
  } catch { res.status(502).json({ error: 'Não foi possível publicar os atributos do mob.' }) }
})

app.get('/api/admin/drops', requireAdmin, async (req, res) => {
  try { const reply = await rpc(npcAdminClient, 'listMobDrops', { moderatorId: req.session.accountId, mobQuery: req.query.q || '' }); res.json({ mobs: reply.mobs || [] }) }
  catch { res.status(502).json({ error: 'Não foi possível consultar os drops.' }) }
})

app.get('/api/admin/npcs', requireAdmin, async (req, res) => {
  try {
    const reply = await rpc(npcAdminClient, 'listNpcs', { moderatorId: req.session.accountId })
    if (reply.result !== 'ADMIN_RESULT_OK') { res.status(400).json({ error: 'Consulta recusada pelo servidor.' }); return }
    res.json({ npcs: reply.npcs || [] })
  } catch { res.status(502).json({ error: 'Não foi possível listar os NPCs.' }) }
})

app.get('/api/admin/npcs/:npcId', requireAdmin, async (req, res) => {
  const npcId = Number(req.params.npcId)
  if (!Number.isSafeInteger(npcId) || npcId <= 0) { res.status(400).json({ error: 'NPC inválido.' }); return }
  try {
    const reply = await rpc(npcAdminClient, 'getNpc', { moderatorId: req.session.accountId, npcId })
    if (reply.result !== 'ADMIN_RESULT_OK') { res.status(400).json({ error: 'NPC não encontrado.' }); return }
    res.json({ npc: reply.npc })
  } catch { res.status(502).json({ error: 'Não foi possível carregar a loja.' }) }
})

app.put('/api/admin/npcs/:npcId/shop', requireAdmin, async (req, res) => {
  const npcId = Number(req.params.npcId)
  if (!Number.isSafeInteger(npcId) || npcId <= 0 || !Array.isArray(req.body.items)) { res.status(400).json({ error: 'Loja inválida.' }); return }
  try {
    const reply = await rpc(npcAdminClient, 'setNpcShop', { moderatorId: req.session.accountId, npcId, items: req.body.items })
    if (reply.result !== 'ADMIN_RESULT_OK') { res.status(400).json({ error: 'Alteração recusada pelo servidor.' }); return }
    res.json({ result: reply.result })
  } catch { res.status(502).json({ error: 'Não foi possível publicar a loja.' }) }
})

app.put('/api/admin/item-prices/:itemIndex', requireAdmin, async (req, res) => {
  const itemIndex = Number(req.params.itemIndex)
  const price = Number(req.body.price)
  if (!Number.isSafeInteger(itemIndex) || itemIndex <= 0 || !Number.isSafeInteger(price) || price < 0) { res.status(400).json({ error: 'Item ou preço inválido.' }); return }
  try {
    const reply = await rpc(npcAdminClient, 'setItemPrice', { moderatorId: req.session.accountId, itemIndex, price })
    if (reply.result !== 'ADMIN_RESULT_OK') { res.status(400).json({ error: 'Preço recusado pelo servidor.' }); return }
    res.json({ result: reply.result })
  } catch { res.status(502).json({ error: 'Não foi possível atualizar o preço.' }) }
})

app.get('/api/admin/item-prices', requireAdmin, async (req, res) => {
  try {
    const reply = await rpc(npcAdminClient, 'listItemPrices', { moderatorId: req.session.accountId })
    if (reply.result !== 'ADMIN_RESULT_OK') { res.status(400).json({ error: 'Consulta recusada pelo servidor.' }); return }
    res.json({ prices: reply.prices || [] })
  } catch { res.status(502).json({ error: 'Não foi possível carregar os preços.' }) }
})

app.get('/api/admin/item-catalog', requireAdmin, async (req, res) => {
  try {
    const reply = await rpc(npcAdminClient, 'listItemCatalog', { moderatorId: req.session.accountId })
    if (reply.result !== 'ADMIN_RESULT_OK') { res.status(400).json({ error: 'Consulta recusada pelo servidor.' }); return }
    res.json({ items: reply.items || [] })
  } catch { res.status(502).json({ error: 'Não foi possível carregar o catálogo de itens.' }) }
})

app.get('/api/admin/accounts', requireAdmin, async (req, res) => {
  try {
    const reply = await rpc(moderationClient, 'listModerationAccounts', { moderatorId: req.session.accountId, query: req.query.q || '' })
    if (reply.result !== 'ADMIN_RESULT_OK') { res.status(400).json({ error: 'Consulta recusada pelo servidor.' }); return }
    res.json({ accounts: reply.accounts || [] })
  } catch { res.status(502).json({ error: 'NÃ£o foi possÃ­vel consultar as contas.' }) }
})

const moderationActions = { ban_3h: 'ACCOUNT_MODERATION_ACTION_BAN_3H', ban_1d: 'ACCOUNT_MODERATION_ACTION_BAN_1D', ban_3d: 'ACCOUNT_MODERATION_ACTION_BAN_3D', ban_permanent: 'ACCOUNT_MODERATION_ACTION_BAN_PERMANENT', unban: 'ACCOUNT_MODERATION_ACTION_UNBAN' }

app.post('/api/admin/accounts/:accountId/moderation', requireAdmin, async (req, res) => {
  const action = moderationActions[req.body.action]
  const accountId = Number(req.params.accountId)
  if (!action || !Number.isSafeInteger(accountId) || accountId <= 0) { res.status(400).json({ error: 'AÃ§Ã£o ou conta invÃ¡lida.' }); return }
  try {
    const reply = await rpc(moderationClient, 'moderateAccount', { moderatorId: req.session.accountId, accountId, action })
    if (reply.result !== 'ADMIN_RESULT_OK') { res.status(400).json({ error: 'A operaÃ§Ã£o foi recusada pelo servidor.' }); return }
    res.json({ account: reply.account })
  } catch { res.status(502).json({ error: 'NÃ£o foi possÃ­vel atualizar o bloqueio da conta.' }) }
})

app.use(express.static(staticDir, { setHeaders(res, file) { if (file.endsWith('index.html')) res.setHeader('Cache-Control', 'no-store') } }))
app.get(/.*/, (_req, res) => res.sendFile(path.join(staticDir, 'index.html')))

app.listen(port, host, () => {
  console.log(`OpenWYD BFF listening at http://${host}:${port} → ${webAddress}`)
})
