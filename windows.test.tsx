import {test,open,expect} from 'nsh/test'
test('Windows demo',async()=>{
 const app=await open('./App.tsx',{network:'live',width:1080,height:720})
 await app.type('id:port','19097')
 await app.type('id:secret','demo')
 await app.press('text:連線')
 await app.waitFor('text:使用中')
 await app.press('text:串流 / 影音')
 await app.waitFor('text:DIRECT')
 await app.press('text:香港 02')
 await app.waitFor('text:重新整理')
 expect(app.texts().filter(text => text === '香港 02').length).toBe(2)
})
