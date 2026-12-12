const test = require('node:test')
const assert = require('node:assert/strict')
const operate = require('../operation.cjs')
const fixture = require('./fixture.cjs')

test('search uses the active storefront, and duplicate queue entries can be played independently', async () => {
  const events = []
  global.window = fixture((...args) => events.push(args))
  const call = (op, args) => operate({op, args})
  const results = await call('search', {term: 'waltz', limit: 99})
  const [song] = results
  assert.deepEqual(results.map(i => i.type), ['songs','albums','artists','playlists'])
  assert.deepEqual(events.shift(), ['search', {route:'/v1/catalog/pe/search',term:'waltz',types:'songs,albums,artists,playlists',limit:25}])
  assert.equal((await call('recent', 25))[0].id, song.id)
  await call('start', {kind:'song', id:song.id, index:0})
  assert.deepEqual(events, [['setQueue', '725'], ['play']])
  const q = await call('queue')
  assert.notEqual(q.items[0].id, q.items[1].id)
  await call('goTo', q.items[1].id)
  await call('seek', 12)
  assert.equal(await call('adjustVolume', 70), 100)
  await call('shuffle')
  await call('repeat')
  const s = await call('status')
  assert.equal(s.track.id, q.items[1].id)
  assert.deepEqual([s.positionMS,s.playing,s.shuffle,s.repeat,s.volume], [12000,true,true,1,100])
  await assert.rejects(call('goTo', 'd9_i9_o9'), /missing/)
})

test('sign-in and document changes have explicit outcomes', async () => {
  global.window = fixture()
  window.__sidraHookedMk.isAuthorized = false
  await assert.rejects(operate({op:'start', args:{kind:'song',id:'123',index:0}}), /auth/)
  window.location.origin = 'https://idmsa.apple.com'
  await assert.rejects(operate({op: 'status'}), /loading/)
})

test('the lyric clock follows actual playback state and speed during a stall', async () => {
  global.window = fixture()
  const mk = window.__sidraHookedMk
  const states = window.MusicKit.PlaybackStates
  states.stalled = 8
  mk.isPlaying = true
  mk.currentPlaybackTime = 12.75
  mk.playbackRate = 1.25
  mk.playbackState = states.stalled
  const read = () => operate({op:'status'})
  let s = await read()
  assert.deepEqual([s.playing,s.positionMS], [false,12750])
  mk.playbackState = states.playing
  s = await read()
  assert.deepEqual([s.playing,s.positionMS,s.rate], [true,12750,1.25])
})

test('personal playlists use the library session and preserve track order when playing', async () => {
  const events = []
  global.window = fixture((...args) => events.push(args))
  const call = (op, args) => operate({op, args})
  const page = await call('playlists', {offset: 0})
  const next = await call('playlists', {offset: page.next})
  assert.equal(page.items[0].id, 'p.first')
  assert.equal(next.items[0].name, 'Another Mix')
  assert.equal(next.next, 0)
  const tracks = await call('playlistTracks', {id: 'p.first', offset: 0})
  assert.equal(tracks.items[0].id, 'i.local')
  assert.equal(tracks.items[0].playable, true)
  await call('start', {kind:'playlist', id: 'p.first', index: 0})
  assert.deepEqual(events.at(-2), ['setQueue', {playlist: 'p.first', startWith: 0}])
  await assert.rejects(call('playlistTracks', {id: '../songs', offset: 0}), /missing/)
  window.__sidraHookedMk.api.music = async () => ({data: {data: [], next: '?offset=0'}})
  await assert.rejects(call('playlists', {offset: 0}), /continuation/)
  window.__sidraHookedMk.api.music = async () => { throw {response: {status: 403}} }
  await assert.rejects(call('playlists', {offset: 0}), /auth/)
})

test('SDK rejections propagate through the installed hook and leave the next command usable', async () => {
  global.window = fixture()
  const mk = window.__sidraHookedMk
  mk.play = async () => { throw Error('unavailable') }
  const call = (op, args) => operate({op,args})
  await assert.rejects(call('playPause'), /unavailable/)
  await assert.rejects(call('start', {kind:'song', id:'725', index:0}), /unavailable/)
  await call('seek', 3)
  assert.equal((await call('status')).positionMS, 3000)
})

test('queue mutations identify duplicates, preserve order and undo the full change', async () => {
  global.window = fixture()
  const call = (op, args) => operate({op,args})
  const ids = async () => (await call('queue')).items.map(i=>i.id)
  await call('start', {kind:'song',id:'725',index:0})
  const [current,old] = await ids()
  const enqueue = await call('enqueue', {next:true, items:[{kind:'occurrence',id:old}]})
  const inserted = (await ids())[1]
  assert.notEqual(inserted,old)
  await call('replayEdit',{token:enqueue,redo:false})
  assert.deepEqual(await ids(),[current,old])
  await call('replayEdit',{token:enqueue,redo:true})
  const move = await call('editQueue',{action:'move',ids:[old],destination:inserted})
  assert.deepEqual(await ids(),[current,old,inserted])
  await assert.rejects(call('editQueue',{action:'remove',ids:[current]}), /missing/)
  await assert.rejects(call('editQueue',{action:'remove',ids:[old,'stale']}), /missing/)
  const remove = await call('editQueue',{action:'remove',ids:[old,inserted]})
  assert.deepEqual(await ids(),[current])
  await assert.rejects(call('replayEdit',{token:move,redo:false}), /busy/)
  await call('replayEdit',{token:remove,redo:false})
  await call('replayEdit',{token:move,redo:false})
  assert.deepEqual(await ids(),[current,inserted,old])
  for(let i=0;i<22;i++) await call('enqueue',{next:false,items:[{id:'725',kind:'song'}]})
  const before = window.__sidraHookedMk.queue.items
  assert.equal((await ids()).length,21)
  const clear = await call('editQueue',{action:'clear'})
  assert.deepEqual(await ids(),[current])
  await call('replayEdit',{token:clear,redo:false})
  assert.deepEqual(window.__sidraHookedMk.queue.items,before)
})

test('library sections and details preserve resource origin across pages', async () => {
  global.window = fixture()
  const call = (op, args) => operate({op,args})
  const songs = await call('section',{section:'songs',offset:0})
  assert.equal(songs.items[0].type,'library-songs')
  const artist = await call('section',{section:'artists',offset:0})
  assert.equal(artist.items[0].type,'library-artists')
  const albums = await call('detail',{type:'artists',id:artist.items[0].id,library:true,offset:0})
  assert.equal(albums.items[0].type,'library-albums')
  const tracks = await call('detail',{type:'albums',id:albums.items[0].id,library:true,offset:0})
  assert.equal(tracks.items[0].id,songs.items[0].id)
})

test('multi-selection keeps duplicate occurrences in their original order', async () => {
  global.window = fixture()
  const call = (op,args) => operate({op,args})
  await call('start',{kind:'song',id:'725',index:0})
  const ids = ['22','55','22','91']
  await call('enqueue',{next:true,items:ids.map(id=>({kind:'song',id}))})
  const q = window.__sidraHookedMk.queue
  assert.deepEqual(q.items.slice(1,5).map(item=>item.id),ids)
  assert.notEqual(q.items[1],q.items[3])
})

test('lyrics resolve library ids, request localized TTML and fall back to line timing', async () => {
  global.window = fixture()
  const mk = window.__sidraHookedMk
  const call = id => operate({op:'lyrics', args:{id, language:'es-MX'}})
  const routes = []
  mk.api.music = async (route, query) => {
    routes.push(route)
    if (route.endsWith('/catalog')) return {data:{data:[{id:'725'}]}}
    assert.deepEqual(query, {'l[lyrics]':'es-MX','l[script]':'en-Latn',extend:'ttmlLocalizations'})
    if (route.endsWith('/syllable-lyrics')) throw {status:404}
    return {data:{data:[{attributes:{ttml:'original',ttmlLocalizations:'localized'}}]}}
  }
  assert.deepEqual(await call('i.local'), {ttml:'localized',language:'es-MX'})
  assert.deepEqual(routes, ['/v1/me/library/songs/i.local/catalog','/v1/catalog/pe/songs/725/syllable-lyrics','/v1/catalog/pe/songs/725/lyrics'])
  await assert.rejects(call('d1_i9_o9'), /missing/)
  assert.equal(routes.length, 3)
  mk.api.music = async route => ({data:{data:[{attributes:route.endsWith('/syllable-lyrics')
    ? {ttml:'original'} : {ttmlLocalizations:'localized lines'}}]}})
  assert.equal((await call('725')).ttml,'localized lines')
  mk.api.music = async () => ({data:{data:[{attributes:{ttml:'original'}}]}})
  assert.equal((await call('725')).ttml,'original')
  mk.api.music = async () => ({data:{data:[]}})
  await assert.rejects(call('725'), /missing/)
  mk.isAuthorized = false
  await assert.rejects(call('725'), /auth/)
})

test('queue pages retain every occurrence across concurrent edits and play distant entries', async () => {
  global.window = fixture(undefined,{longQueue:true})
  const call = (op,args) => operate({op,args})
  await call('start',{kind:'song',id:'725',index:0})
  const first = await call('queuePage',{offset:0})
  assert.equal(first.next,50)
  await call('enqueue',{next:true,items:[{kind:'song',id:'333'}]})
  const second = await call('queuePage',{offset:first.next,token:first.token})
  const third = await call('queuePage',{offset:second.next,token:second.token})
  const rows = [...first.items,...second.items,...third.items]
  assert.equal(third.next,0)
  assert.equal(rows.length,107)
  assert.equal(new Set(rows.map(r=>r.id)).size,rows.length)
  assert.equal(rows.at(-1).title,'Distant Waltz')
  assert.equal(rows.at(-1).catalogId,'9104')
  await assert.rejects(call('queuePage',{offset:50,token:first.token}),/busy/)
  await call('goTo',rows.at(-1).id)
  assert.equal((await call('status')).track.id,rows.at(-1).id)
})

test('song actions resolve library and queue identities and submit Apple Music request bodies', async () => {
  const events=[]
  global.window=fixture((...args)=>events.push(args))
  const call=(op,args)=>operate({op,args})
  await call('start',{kind:'song',id:'725',index:0})
  const id=(await call('status')).track.id
  const save=(action,id,params={})=>call('saveSong',{action,id,...params})
  await save('favorite',id)
  await save('library','i.local')
  await save('playlist','725',{playlist:'p.second'})
  await save('create','725',{name:'  Favorites  '})
  const writes=events.filter(([op])=>op==='write').map(([,value])=>value)
  const tracks={data:[{id:'725',type:'songs'}]}
  assert.deepEqual(writes.map(w=>w.route),['/v1/me/favorites','/v1/me/library','/v1/me/library/playlists/p.second/tracks','/v1/me/library/playlists'])
  assert.deepEqual(writes[0].query,{'ids[songs]':'725'})
  assert.deepEqual(writes[1].query,{'ids[songs]':'725'})
  assert.deepEqual(writes[2].body,tracks)
  assert.deepEqual(writes[3].body,{attributes:{name:'Favorites'},relationships:{tracks}})
  await assert.rejects(save('create','725',{name:' '}),/missing/)
  await assert.rejects(save('playlist','725',{playlist:'../'}),/missing/)
  window.__sidraHookedMk.isAuthorized=false
  await assert.rejects(save('favorite',id),/auth/)
  assert.equal(events.filter(([op])=>op==='write').length,4)
})

test('discovery keeps regional charts when personal recommendations are unavailable', async () => {
  global.window=fixture()
  const call=(op,args)=>operate({op,args})
  assert.deepEqual((await call('discover')).map(s=>s.kind),['recommendations','charts'])
  const mk=window.__sidraHookedMk
  const read=mk.api.music
  mk.api.music=(route,...args)=>route.includes('/me/')?Promise.reject({status:403}):read(route,...args)
  assert.deepEqual((await call('discover')).map(s=>s.title),['Regional hits'])
  assert.deepEqual(await call('suggest',{term:'dan'}),['Terminal Waltz Test Ensemble','Dance Classics'])
})

test('desktop absolute seeks ignore a stale track and relative seeks use the current media time',async()=>{
  global.window=fixture()
  const call=(op,args)=>operate({op,args})
  await call('start',{kind:'song',id:'725',index:0})
  const track=(await call('status')).track.id
  const desktop=(command,value,track)=>call('desktop',{command,value,track})
  await desktop('setPosition',7000000,'stale')
  assert.equal((await call('status')).positionMS,0)
  assert.deepEqual(await desktop('setPosition',7000000,track),{track,position:7000000})
  await desktop('seek',-2000000)
  assert.equal((await call('status')).positionMS,5000)
})
