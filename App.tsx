import {mount,signal,View,Text,Scroll} from 'nsh'
import { Input } from 'nsh/base'
import {inspect,selectNode} from './client'

function App(){
  const port=signal(''), secret=signal(''), error=signal(''), busy=signal(false)
  const state=signal<Awaited<ReturnType<typeof inspect>>|null>(null)
  const current=signal('')
  const group=()=>state()?.groups.find(g=>g.name===current())
  let revision=0
  function reset(){
    revision++
    state.set(null)
    error.set('')
    current.set('')
  }
  async function reload(node?:string){
    if(busy())return
    const id=revision, target=current(), p=Number(port()), key=secret()
    busy.set(true)
    error.set('')
    try{
      if(!/^[0-9]{1,5}$/.test(port()))throw Error('請輸入控制埠')
      if(node!==undefined) await selectNode(p,key,target,node)
      const next=await inspect(p,key)
      if(id!==revision)return
      state.set(next)
      current.set(next.groups.find(g=>g.name===target)?.name??next.groups[0]?.name??'')
      if(node!==undefined && group()?.now!==node) error.set('核心未確認切換，請重新整理')
    }catch(e){
      if(id===revision){
        state.set(null)
        error.set(e instanceof Error?e.message:'連線失敗')
      }
    }finally{busy.set(false)}
  }
  const ink='#142f3a',muted='#627985',accent='#11786c'
  const field={backgroundColor:'#ffffff',color:ink,borderRadius:8,padding:12,height:44,fontSize:15}
  return <View style={{flex:1,flexDirection:'row',backgroundColor:'#f4f7f8'}}>
    <View style={{width:278,backgroundColor:'#132f3a',padding:24,gap:16}}>
      <Text style={{fontSize:26,fontWeight:'700',color:'#ffffff'}}>SingDesk</Text>
      <Text style={{fontSize:13,color:'#90cfc6'}}>WINDOWS   /   CLASH API</Text>
      <View style={{height:20}}/>
      <Text style={{color:'#c6d9df'}}>本機控制埠 · 127.0.0.1</Text>
      <Input testID="port" style={field} placeholder="例如 9090" value={port()} onChange={({value})=>{reset();port.set(value)}}/>
      <Text style={{color:'#c6d9df'}}>API 密鑰</Text>
      <Input testID="secret" style={field} masked placeholder="未設定可留空" value={secret()} onChange={({value})=>{reset();secret.set(value)}} onSubmit={()=>reload()}/>
      <View onPress={()=>reload()} style={{backgroundColor:'#86e1c8',padding:14,borderRadius:9,alignItems:'center'}}>
        <Text style={{fontWeight:'700',color:ink}}>{busy()?'處理中…':state()?'重新整理':'連線'}</Text>
      </View>
      <Text style={{fontSize:13,color:'#b5cbd3'}}>密鑰只保留在本次工作階段。</Text>
      <View style={{flex:1}}/>
      <Text style={{fontSize:14,color:'#86e1c8'}}>{state()?'已連線  /  '+state()!.version:'尚未連線'}</Text>
    </View>
    <View style={{flex:1,padding:32,gap:18}}>
      <Text style={{fontSize:28,fontWeight:'700',color:ink}}>策略組</Text>
      <Text style={{color:muted,fontSize:15}}>{state()?'選取節點後會立即套用至目前核心。':'連接已啟用 Clash API 的本機核心，即可檢視與切換節點。'}</Text>
      {error()?<Text style={{color:'#a93925'}}>{error()}</Text>:null}
      {!state()||!group()?<View style={{padding:30,borderRadius:16,backgroundColor:'#ffffff',gap:10}}>
        <Text style={{fontSize:19,fontWeight:'600',color:ink}}>{state()?'沒有可手動切換的策略組':'等待核心連線'}</Text>
        <Text style={{color:muted}}>{state()?'請檢查設定中的 selector。':'請填入控制埠，避免使用 HTTP 或 SOCKS 代理埠。'}</Text>
      </View>:<View style={{flex:1,flexDirection:'row',gap:20}}>
        <Scroll style={{width:220,flexShrink:0}}>
          {state()!.groups.map(g=><View onPress={()=>{if(!busy())current.set(g.name)}} style={{padding:16,gap:6,borderRadius:10,backgroundColor:current()===g.name?'#d6eee8':'#f4f7f8'}}>
            <Text style={{color:ink,fontWeight:'600'}}>{g.name}</Text><Text style={{color:accent}}>{g.now}</Text>
          </View>)}
        </Scroll>
        <Scroll style={{flex:1,minWidth:200}}>
          {group()!.all.map(node=><View onPress={()=>{if(node!==group()?.now)reload(node)}} style={{padding:18,marginBottom:8,borderRadius:10,backgroundColor:'#ffffff',flexDirection:'row',gap:12}}>
            <Text style={{flex:1,color:ink,fontSize:16}}>{node}</Text>
            <Text style={{color:node===group()?.now?accent:muted}}>{node===group()?.now?'使用中':'切換'}</Text>
          </View>)}
        </Scroll>
      </View>}
    </View>
  </View>
}
import {Window} from 'nsh/desktop'
mount(()=> <Window id="main" title="SingDesk" width={1040} height={700}>{App}</Window>)
