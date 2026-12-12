import {spawn} from 'node:child_process'
import {once} from 'node:events'
const demo=spawn(process.execPath,['demo.mjs'],{stdio:['ignore','pipe','inherit']})
try {
  await Promise.race([once(demo.stdout,'data'),once(demo,'exit').then(()=>{throw Error('Demo unavailable')})])
  const child=spawn(process.argv[2]||'nsh',['test',process.argv[3]||'windows.test.tsx','--target','windows'],{stdio:['pipe','inherit','inherit']})
  child.stdin.end()
  process.exitCode=(await once(child,'exit'))[0]??1
} finally {demo.kill()}
