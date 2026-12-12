import { test } from 'node:test'
import assert from 'node:assert/strict'
import { inspect, selectNode } from './client.ts'

test('invalid targets never issue requests',async t=>{
 const fetch=t.mock.method(globalThis,'fetch',()=>{throw Error('unexpected request')})
 for (const port of [0,-1,1.5,65536,NaN]) await assert.rejects(inspect(port,''),/連接埠/)
 for (const group of ['','.','..']) await assert.rejects(selectNode(9090,'',group,'x'),/無效/)
 assert.equal(fetch.mock.callCount(),0)
})
test('only manual groups are exposed',async t=>{
 const fetch=t.mock.method(globalThis,'fetch',async (url:string,init:RequestInit)=>{
   assert.equal(init.redirect,'error')
   assert.equal(new URL(url).hostname,'127.0.0.1')
   return Response.json(url.endsWith('/version')?{version:'test'}:{proxies:{auto:{type:'URLTest',now:'B',all:['B']}}})
 })
 assert.deepEqual(await inspect(9090,''),{version:'test',groups:[]})
 assert.equal(fetch.mock.callCount(),2)
})
test('no secret included in failure message',async t=>{
 t.mock.method(globalThis,'fetch',async()=>{throw Error('private')})
 await assert.rejects(inspect(9090,'private'),/無法讀取本機/)
})
