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

app.use(express.static(staticDir))
app.get(/.*/, (_req, res) => res.sendFile(path.join(staticDir, 'index.html')))

app.listen(port, host, () => {
  console.log(`OpenWYD BFF listening at http://${host}:${port} → ${webAddress}`)
})
