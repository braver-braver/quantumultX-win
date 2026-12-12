type Group = {name:string,now:string,all:string[]}
async function request(port:number,secret:string,path:string,node?:string) {
  if (!Number.isInteger(port)||port<1||port>65535) throw Error('請輸入有效的連接埠')
  const controller=new AbortController()
  const timer=setTimeout(()=>controller.abort(),5000)
  try {
    const response=await fetch('http://127.0.0.1:'+port+path,{
      redirect:'error', signal:controller.signal, method:node===undefined?'GET':'PUT',
      headers:{...(secret?{Authorization:'Bearer '+secret}:{}),'Content-Type':'application/json'},
      body:node===undefined?undefined:JSON.stringify({name:node})
    })
    if(response.status===401||response.status===403)throw Error('密鑰驗證失敗')
    if(!response.ok) throw Error('控制介面回傳 HTTP '+response.status)
    return node===undefined ? await response.json() : undefined
  } catch(e) {
    if(controller.signal.aborted) throw Error('連線逾時')
    if(e instanceof Error && /^(密鑰|控制介面)/.test(e.message))throw e
    throw Error('無法讀取本機 Clash API，請檢查連接埠與核心狀態')
  } finally {clearTimeout(timer)}
}
export async function inspect(port:number,secret:string) {
  const {version}=await request(port,secret,'/version')
  const {proxies}=await request(port,secret,'/proxies')
  if(typeof version!=='string'||!proxies||typeof proxies!=='object'||Array.isArray(proxies)) throw Error('不支援的控制介面')
  const groups:Group[]=[]
  for(const [name,item] of Object.entries(proxies) as [string,Group & {type:string}][]) {
    if(item?.type==='Selector'&&typeof item.now==='string'&&Array.isArray(item.all)&&item.all.every(v=>typeof v==='string')) groups.push({name,now:item.now,all:item.all})
  }
  return {version,groups}
}
export async function selectNode(port:number,secret:string,group:string,node:string) {
  if(!group||!node||group==='.'||group==='..')throw Error('策略或節點無效')
  await request(port,secret,'/proxies/'+encodeURIComponent(group),node)
}
