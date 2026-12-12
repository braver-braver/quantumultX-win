import { spawn, execFile } from 'node:child_process'
import { once } from 'node:events'
import { promisify } from 'node:util'
import { resolve } from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import assert from 'node:assert/strict'
import { inspect } from './client.ts'

const [launcher, binary] = process.argv.slice(2)
if (!launcher || !binary) throw Error('Usage: node pipe-smoke.mjs <launcher> <sing-box>')
const exe = resolve(launcher)
const run = promisify(execFile)
const ctl = async op => {
  const { stdout } = await run(exe, ['ctl', op], { timeout: 8000 })
  return JSON.parse(stdout)
}

async function until(check) {
  let last
  for (let n = 0; n < 40; n++) {
    try {
      return await check()
    } catch (err) {
      last = err
      await delay(100)
    }
  }
  throw last
}

// Never send start/stop to a host that was already running.
await assert.rejects(ctl('status'))
const host = spawn(exe, ['serve', '-core', resolve(binary), '-config', resolve('testdata/loopback.json')], {
  stdio: ['ignore', 'inherit', 'inherit']
})
const exited = once(host, 'exit')
try {
  const initial = await until(() => ctl('status'))
  assert.equal(host.exitCode, null)
  assert.deepEqual(initial, { state: 'stopped' })
  await assert.rejects(ctl('reload'))
  const first = await ctl('start')
  assert.equal(first.state, 'running')
  assert.ok(first.pid > 0)
  assert.deepEqual(await ctl('start'), first)
  const api = await until(() => inspect(19097, 'demo'))
  assert.match(api.version, /^sing-box /)
  assert.deepEqual(await ctl('status'), first)
  assert.deepEqual(await ctl('stop'), { state: 'stopped' })
  assert.deepEqual(await ctl('stop'), { state: 'stopped' })
  await assert.rejects(inspect(19097, 'demo'))
  assert.equal((await ctl('start')).state, 'running')
  await until(() => inspect(19097, 'demo'))
} finally {
  host.kill('SIGKILL')
  await exited
}
await until(() => assert.rejects(inspect(19097, 'demo')))
console.log('Named pipe start, stop, restart and host cleanup verified')
