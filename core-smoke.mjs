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

async function session({ crash = false, fallback = false } = {}) {
  await verifyFreePort()
  const profile = resolve('testdata/loopback.json')
  const args = ['-core', resolve(core), '-config', profile]
  if (fallback) {
    args[3] = resolve('testdata/invalid.json')
    args.push('-fallback', profile)
  }
  const child = spawn(resolve(manager), args, { stdio: ['pipe', 'inherit', 'inherit'] })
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
    if (crash || fallback) return

    const test = spawn(nsh, ['test', 'windows.test.tsx', '--target', 'windows'], {
      stdio: 'inherit', timeout: 30000
    })
    const [status] = await once(test, 'exit')
    assert.equal(status, 0)
    assert.equal(selection(await inspect(19097, 'demo')), '香港 02')
    console.log(state.version, 'UI switch verified')
  } finally {
    if (crash) child.kill('SIGKILL')
    else child.stdin.end()
    const [code, signal] = await done
    if (crash) assert.equal(signal, 'SIGKILL')
    else assert.equal(code, 0)
    for (let i = 0; ; i++) {
      try {
        await verifyFreePort()
        break
      } catch (err) {
        if (err.code !== 'EADDRINUSE' || i >= 40) throw err
        await delay(50)
      }
    }
  }
}

await session()
if (process.platform === 'win32') {
  await session({ crash: true })
  console.log('Forced termination released the core port')
}
await session({ fallback: true })
console.log('Validated fallback started and stopped')
