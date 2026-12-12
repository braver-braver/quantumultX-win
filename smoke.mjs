import { spawn } from 'node:child_process'
import { once } from 'node:events'
import assert from 'node:assert/strict'
import { inspect, selectNode } from './client.ts'

const server = spawn(process.execPath, ['demo.mjs'], { stdio: ['ignore', 'pipe', 'inherit'] })
try {
  const started = await Promise.race([
    once(server.stdout, 'data'),
    once(server, 'exit').then(() => { throw Error('Could not start demo') }),
  ])
  assert.match(String(started[0]), /SingDesk demo/)
  const port = 19097
  await assert.rejects(inspect(port, 'incorrect'))
  const before = await inspect(port, 'demo')
  assert.equal(before.version, 'demo-local')
  const group = '串流 / 影音'
  assert.equal(before.groups.find(g => g.name === group)?.now, '日本 03')
  await selectNode(port, 'demo', group, '香港 02')
  const after = await inspect(port, 'demo')
  assert.equal(after.groups.find(g => g.name === group)?.now, '香港 02')
  console.log('PASS: auth, inspect, switch, read back')
} finally {
  server.kill()
}
