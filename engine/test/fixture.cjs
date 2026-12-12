// Simulate the SDK and load the same Sidra hook the Electron window uses.
const fs = require('node:fs')
const vm = require('node:vm')
const hook = fs.readFileSync(require.resolve('../upstream/musicKitHook.js'), 'utf8')
module.exports = function fixture(record = () => {}, {longQueue = false} = {}) {
  const track = {id: '725', type:'songs', attributes: {name:'Terminal Waltz', artistName:'Test Ensemble',
    durationInMillis:90000, playParams:{id:'725',kind:'song'}}}
  const local = {id:'i.local', type:'library-songs', attributes:{...track.attributes, name:'Library Waltz'}}
  const album = {id:'621', type:'albums', attributes:{name:'Dance Album', artistName:'Test Ensemble'}}
  const artist = {id:'590', type:'artists', attributes:{name:'Test Ensemble'}}
  const playlist = {id:'pl.abc', type:'playlists', attributes:{name:'Dance Selection'}}
  const results = {songs:track, albums:album, artists:artist, playlists:playlist}
  const rows = []
  const queue = {position:-1, get items(){return rows.map(row=>row.item)}, queueItem(i){return rows[i]},
    splice(i,n){record("remove",rows.splice(i,n).map(row=>row.item.id))}, spliceQueueItems(i,n,segment){rows.splice(i,n,...segment);record("splice")},
    clearAfterCurrent(){rows.splice(this.position+1)}}
  const mk = {queue, isAuthorized:true, isPlaying:false, nowPlayingItem:null, currentPlaybackTime:0,
    volume:0.5, repeatMode:0, shuffleMode:0, storefrontId:'pe', addEventListener(){},
    api:{async music(route,query,options){
      if (options?.fetchOptions?.method === 'POST') {
        record('write',{route,query,body:options.fetchOptions.body && JSON.parse(options.fetchOptions.body)})
        return {data:{}}
      }
      if (route === '/v1/me/library/songs/i.local/catalog') return {data:{data:[track]}}
      if (route.endsWith('/search/suggestions')) return {data:{results:{suggestions:[
        {kind:'topResult',content:track},{kind:'term',searchTerm:'Dance Classics'}]}}}
      if (route.endsWith('/charts')) return {data:{results:{songs:[{name:'Regional hits',data:[track]}]}}}
      if (route === '/v1/me/recommendations') return {data:{data:[
        {attributes:{title:{stringForDisplay:'Chosen for you'}},relationships:{contents:{data:[playlist]}}}]}}

      if(route==='/v1/me/library/playlists'){
        record('playlists',query.offset)
        return {data:{data:[{id:query.offset?'p.second':'p.first',type:'library-playlists',
          attributes:{name:query.offset?'Another Mix':'Morning Mix'}}], next:query.offset?undefined:route+'?offset=1'}}
      }
      if(route==='/v1/me/library/playlists/p.first/tracks'){
        record('tracks',query.offset); return {data:{data:[local]}}
      }
      if(route==='/v1/catalog/pe/songs/725/syllable-lyrics'){
        const language = query['l[lyrics]']
        record('lyricsLanguage',language)
        const translation = ({es:'Amanecer de plata',fr:"Aube argentée"})[language]
        const ttmlLocalizations = `<tt xmlns:i="http://music.apple.com/lyric-ttml-internal">
          <head><metadata>
            ${translation ? '<translation xml:lang="' + language + '"><text for="L1">' + translation + '</text></translation>' : ''}
            <transliteration xml:lang="ja-Latn"><text for="L1">Gin no asa</text></transliteration>
          </metadata></head>
          <body><div>
            <p begin="0s" i:key="L1">銀の朝</p>
            <p begin="5s" i:key="L2">青い空</p>
          </div></body></tt>`
        return {data:{data:[{attributes:{ttmlLocalizations}}]}}
      }
      if(route==='/v1/me/recent/played/tracks') return {data:{data:[track]}}
      if(route==='/v1/catalog/pe/search'){
        record('search',{route,...query})
        return {data:{results:Object.fromEntries(query.types.split(',').map(t=>[t,{data:[results[t]]}]))}}
      }
      const library = route.startsWith('/v1/me/library/')
      const parts = route.replace(/^\/v1\/(me\/library|catalog\/pe)\//,'').split('/')
      record('resource',parts.join('/'))
      const collection = parts[2] || parts[0]
      let r = results[collection==='tracks'?'songs':collection==='recently-added'?'albums':collection]
      if (!r) throw Error('missing fixture')
      if(library) r = r.type==='songs'?local:{...r,type:'library-'+r.type,id:({artists:'r.',albums:'l.'})[r.type]+r.id}
      return {data:{data:[r]}}
    }},
    async setQueue(descriptor){
      record('setQueue',descriptor.song || descriptor)
      const make=()=>({item:{...track,id:descriptor.song||track.id}})
      rows.splice(0,rows.length,make(),make())
      if (longQueue) for (let i=0;i<105;i++) {
        rows.push({item:{...track,id:String(9000+i),attributes:{...track.attributes,name:i===104?'Distant Waltz':'Track '+i}}})
      }
      queue.position=0
      mk.nowPlayingItem=rows[0].item
    },
    async play(){mk.isPlaying=true;record('play')}, async pause(){mk.isPlaying=false;record('pause')},
    async seekToTime(v){mk.currentPlaybackTime=v;record('seek',v)},
    async changeToMediaAtIndex(i){queue.position=i;mk.nowPlayingItem=rows[i].item;record('goTo',i)},
    async skipToNextItem(){record('next')}, async skipToPreviousItem(){record('previous')},
    async loadItems({items}){return items.map(d=>({...track,id:d.id}))},
    deferPlayback(){}, getPlaybackController(){return {
      appendToQueue(items){rows.push(...items.map(item=>({item})))},
      prependToQueue(items){rows.splice(queue.position+1,0,...items.map(item=>({item})))}
    }},
    async playLater({items}){rows.push(...items.map(d=>({item:{...track,id:d.id}})));record('playLater')},
    async playNext({items}){rows.splice(queue.position+1,0,...items.map(d=>({item:{...track,id:d.id}})));record('playNext')}}
  const MusicKit={getInstance:()=>mk,PlaybackStates:{playing:2,paused:3}}
  const window={location:{origin:'https://music.apple.com',hostname:'music.apple.com'},MusicKit,addEventListener(){}}
  const timers=[]
  vm.runInNewContext(hook,{window,MusicKit,__SIDRA_DOCUMENT_GENERATION__:1,__SIDRA_SERVICE_HOSTS__:['music.apple.com'],
    console:{log(){},warn(){},error:console.error},setInterval(fn){timers.push(fn);return timers.length},
    clearInterval(){},setTimeout,clearTimeout,URL})
  timers[0]()
  return window
}
