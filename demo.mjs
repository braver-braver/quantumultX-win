import { createServer } from 'node:http'

// Standalone demo. Only in-memory state, no proxy or network configuration.
const nodes = ['台灣 01', '香港 02', '日本 03']
const groups = {
  '預設出口': { type: 'Selector', all: nodes, now: nodes[0] },
  '串流 / 影音': { type: 'Selector', all: [...nodes, 'DIRECT'], now: nodes[2] }
}
createServer(async (req, res) => {
  const reply = (status, data) => {
    res.writeHead(status, { 'Content-Type': 'application/json' })
    res.end(JSON.stringify(data))
  }
  if (req.headers.authorization !== 'Bearer demo') return reply(401, {})
  if (req.method === 'GET' && req.url === '/version') return reply(200, {version:'demo-local'})
  if (req.method === 'GET' && req.url === '/proxies') return reply(200, {proxies: groups})
  if (req.method !== 'PUT' || !req.url.startsWith('/proxies/')) return reply(404, {})
  try {
    const key = decodeURIComponent(req.url.slice('/proxies/'.length))
    if (!Object.hasOwn(groups, key)) return reply(404, {})
    let raw = ''
    req.setEncoding('utf8')
    for await (const chunk of req) {
      raw += chunk
      if (raw.length > 4096) return reply(413, {})
    }
    const {name} = JSON.parse(raw)
    if (!groups[key].all.includes(name)) return reply(400, {})
    groups[key].now = name
    return reply(204)
  } catch { return reply(400, {}) }
}).listen(19097, '127.0.0.1', () => console.log('SingDesk demo · 127.0.0.1:19097 · secret = demo'))
