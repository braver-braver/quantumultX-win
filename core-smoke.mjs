import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { setTimeout as delay } from 'node:timers/promises'
import { createServer } from 'node:net'
import { resolve } from 'node:path'
import assert from 'node:assert/strict'
import { inspect } from './client.ts'

const [manager, core, nsh = 'nsh'] = process.argv.slice(2)
if (!manager || !core) throw Error('Usage: node core-smoke.mjs <manager> <sing-box> [nsh]')

async function verifyFreePort() {
  const probe = createServer()
  probe.listen(19097, '127.0.0.1')
  await once(probe, 'listening')
  await new Promise(resolve => probe.close(resolve))
}

await verifyFreePort()
const child = spawn(resolve(manager), [
  '-core', resolve(core), '-config', resolve('testdata/loopback.json')
], { stdio: ['pipe', 'inherit', 'inherit'] })
const done = once(child, 'exit')
try {
  let state
  for (let i = 0; i < 50 && child.exitCode === null; i++) {
    try {
      state = await inspect(19097, 'demo')
      break
    } catch {
      await delay(100)
    }
  }
  assert.match(state?.version ?? '', /^sing-box /)
  const selection = data => data.groups.find(g => g.name === '串流 / 影音')?.now
  assert.equal(selection(state), '日本 03')
  assert.equal(child.exitCode, null)
  const test = spawn(nsh, ['test', 'windows.test.tsx', '--target', 'windows'], {
    stdio: 'inherit', timeout: 30000
  })
  const [status] = await once(test, 'exit')
  assert.equal(status, 0)
  assert.equal(selection(await inspect(19097, 'demo')), '香港 02')
  console.log(state.version, 'UI switch verified')
} finally {
  child.stdin.end()
  const [code] = await done
  assert.equal(code, 0)
  await verifyFreePort()
}
