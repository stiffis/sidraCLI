// Runs inside the Apple Music main frame. Keep the function self-contained.
module.exports = async function operate({op, args}) {
  if (window.location.origin !== 'https://music.apple.com') throw Error('loading')
  const mk = window.__sidraHookedMk
  const controls = window.__sidra
  if (!mk || !controls) throw Error('loading')

  const queue = window.__sidraCLIQueue || {items: [], currentOccurrenceId: null}
  const trim = (v, n = 512) => typeof v === 'string' ? v.slice(0, n) : ''
  const artwork = url => trim(url, 2048).replace('{w}', '512').replace('{h}', '512')
  function song(item, id) {
    const a = item.attributes || item
    const catalogId = [a.playParams?.catalogId, item.playParams?.catalogId, item.id].find(v => /^\d{1,24}$/.test(v))
    return {id: trim(String(id), 128), catalogId: catalogId ? String(catalogId) : '', title: trim(a.name), artist: trim(a.artistName || a.curatorName),
      album: trim(a.albumName), durationMS: Math.round(a.durationInMillis || 0),
      artwork: artwork(a.artwork?.url || a.artworkUrl)}
  }

  const collections = ['songs', 'albums', 'artists', 'playlists']
  function apiRoot(library) {
    if (library) {
      if (mk.isAuthorized === false) throw Error('auth')
      return '/v1/me/library'
    }
    if (!/^[a-z]{2}$/i.test(mk.storefrontId)) throw Error('loading')
    return '/v1/catalog/' + mk.storefrontId
  }
  function resource(item) {
    return {...song(item, item.id), type: item.type, playable: Boolean(item.attributes?.playParams)}
  }
  async function get(path, params) {
    try {
      return (await mk.api.music(path, params)).data
    } catch (e) {
      const status = Number(e.status || e.response?.status || e.errors?.[0]?.status)
      if (status === 401 || status === 403) throw Error('auth')
      if (status === 404) throw Error('missing')
      if (status === 429) throw Error('limited')
      throw e
    }
  }
  async function readPage(path, offset, limit = 50) {
    if (!Number.isSafeInteger(offset) || offset < 0) throw Error('invalid offset')
    const page = await get(path, {limit, offset})
    if (!Array.isArray(page?.data) || page.data.length > limit) throw Error('invalid page')
    let next = 0
    if (page.next) {
      const link = new URL(page.next, 'https://api.music.apple.com')
      next = Number(link.searchParams.get('offset'))
      if (link.origin !== 'https://api.music.apple.com' || link.pathname !== path ||
          !Number.isSafeInteger(next) || next <= offset || !page.data.length) throw Error('invalid library continuation')
    }
    return {rows: page.data, next, total: page.meta?.total || 0}
  }

  async function playableDescriptor(d) {
    if (!['song','album','playlist','artist','musicVideo','occurrence'].includes(d.kind) ||
        !/^[a-z0-9][a-z0-9._-]{0,127}$/i.test(d.id)) throw Error('missing')
    if (d.kind !== 'artist') return {kind: d.kind, id: d.id}
    const path = apiRoot(d.id.startsWith('r.')) + '/artists/' + d.id + '/albums'
    const album = (await get(path, {limit: 1})).data?.[0]
    if (!album?.id) throw Error('missing')
    return {kind: 'album', id: album.id}
  }

  switch (op) {
    case 'status': {
      const item = mk.nowPlayingItem
      const playingState = window.MusicKit?.PlaybackStates?.playing
      const playing = typeof mk.playbackState === 'number' && typeof playingState === 'number'
        ? mk.playbackState === playingState : Boolean(mk.isPlaying)
      return {track: item ? song(item, queue.currentOccurrenceId || item.id) : null,
        playing, rate: Number.isFinite(mk.playbackRate) ? mk.playbackRate : 1,
        positionMS: Math.round((mk.currentPlaybackTime || 0) * 1000),
        volume: Math.round(mk.volume * 100), repeat: mk.repeatMode || 0, shuffle: Boolean(mk.shuffleMode)}
    }
    case 'lyrics': {
      const libraryRoot = apiRoot(true)
      let id = args.id
      // Local queue occurrences can be replaced while an async request is pending.
      if (id === queue.currentOccurrenceId && mk.nowPlayingItem) {
        const item = mk.nowPlayingItem
        id = item.attributes?.playParams?.catalogId || item.playParams?.catalogId || item.id
      }
      if (/^i\.[a-z0-9-]{1,126}$/i.test(id)) {
        const catalog = await get(libraryRoot + '/songs/' + id + '/catalog', {})
        id = catalog.data?.[0]?.id
      }
      if (!/^\d{1,24}$/.test(id)) throw Error('missing')
      const language = args.language || 'es'
      const params = {'l[lyrics]': language, 'l[script]': 'en-Latn', extend: 'ttmlLocalizations'}
      let xml = ''
      for (const relation of ['syllable-lyrics', 'lyrics']) {
        let page
        try {
          page = await get(apiRoot(false) + '/songs/' + id + '/' + relation, params)
        } catch (e) {
          if (e.message === 'missing') continue
          if (xml) break
          throw e
        }
        const a = page.data?.[0]?.attributes
        if (typeof a?.ttmlLocalizations === 'string' && a.ttmlLocalizations.length) {
          xml = a.ttmlLocalizations
          break
        }
        // A song with plain syllable lyrics can still have localized line lyrics.
        if (!xml && typeof a?.ttml === 'string') xml = a.ttml
      }
      if (!xml) throw Error('missing')
      // Bound the encoded native reply, including JSON escaping of the XML.
      if (new TextEncoder().encode(JSON.stringify(xml)).length > 1000000) throw Error('unsupported')
      return {ttml:xml, language}
    }
    case 'queue':
      return {current: queue.currentOccurrenceId, items: queue.items.map(i => song(i, i.occurrenceId))}
    case 'search': {
      const library = Boolean(args.library)
      const types = (args.types || collections).filter(type => collections.includes(type))
        .map(type => library ? 'library-' + type : type)
      if (!types.length) return []
      const result = await get(apiRoot(library) + '/search',
        {term: args.term, types: types.join(','), limit: Math.min(25, Math.max(1, args.limit))})
      return types.flatMap(type => (result.results[type]?.data || []).slice(0, 25).map(resource))
    }
    case 'section': {
      if (!['songs', 'albums', 'artists', 'recently-added'].includes(args.section)) throw Error('unsupported')
      const page = await readPage(apiRoot(true) + '/' + args.section, args.offset,
        args.section === 'recently-added' ? 25 : 50)
      return {next: page.next, total: page.total, items: page.rows.map(resource)}
    }
    case 'detail': {
      if (![...collections, 'music-videos'].includes(args.type) || !/^[a-z0-9][a-z0-9._-]{0,127}$/i.test(args.id)) throw Error('missing')
      const path = apiRoot(args.library) + '/' + args.type + '/' + args.id
      const info = args.offset === 0 ? (await get(path, {})).data?.[0] : null
      if (!info && args.offset === 0) throw Error('missing')
      if (args.type === 'songs' || args.type === 'music-videos') return {info: resource(info), items: [resource(info)]}
      const relation = args.type === 'artists' ? 'albums' : 'tracks'
      const page = await readPage(path + '/' + relation, args.offset, 25)
      return {info: info && resource(info), next: page.next, items: page.rows.map(resource)}
    }
    case 'recent': {
      if (mk.isAuthorized === false) throw Error('auth')
      const result = await mk.api.music('/v1/me/recent/played/tracks', {types: 'songs', limit: args})
      return result.data.data.slice(0, args).map(i => song(i, i.id))
    }
    case 'playlists': {
      const page = await readPage(apiRoot(true) + '/playlists', args.offset)
      return {next: page.next, items: page.rows.map(i => ({id: trim(i.id, 128),
        name: trim(i.attributes?.name), artwork: artwork(i.attributes?.artwork?.url)}))}
    }
    case 'playlistTracks': {
      if (!/^p\.[a-z\d-]+$/i.test(args.id)) throw Error('missing')
      const page = await readPage(apiRoot(true) + '/playlists/' + args.id + '/tracks', args.offset)
      return {next: page.next, total: page.total, items: page.rows.map(resource)}
    }
    case 'start': {
      apiRoot(true)
      if (!Number.isSafeInteger(args.index) || args.index < 0 || args.kind === 'occurrence') throw Error('missing')
      const d = await playableDescriptor(args)
      const descriptor = {[d.kind]: d.id}
      if (d.kind === 'album' || d.kind === 'playlist') descriptor.startWith = args.index
      await controls.setQueueAndPlay(descriptor)
      return null
    }
    case 'enqueue':
      apiRoot(true)
      if (!Array.isArray(args.items) || !args.items.length) throw Error('missing')
      return controls.enqueue(args.next, await Promise.all(args.items.map(playableDescriptor)))
    case 'editQueue':
      return controls.editQueue(args.action, args.ids, args.destination)
    case 'replayEdit':
      await controls.replayEdit(args.token, args.redo)
      return null
    case 'goTo':
      if (!queue.items.some(i => i.occurrenceId === args)) throw Error('missing')
      await controls.goTo(args)
      return null
    case 'adjustVolume':
    case 'setVolume': {
      const value = Math.max(0, Math.min(100, args + (op === 'adjustVolume' ? Math.round(mk.volume * 100) : 0)))
      controls.setVolume(value / 100)
      return value
    }
    case 'repeat': controls.setRepeat(((mk.repeatMode || 0) + 1) % 3); return null
    case 'shuffle': controls.setShuffle(mk.shuffleMode ? 0 : 1); return null
    case 'seek': await controls.seek(args); return null
    case 'playPause':
    case 'next':
    case 'previous': await controls[op](); return null
    default: throw Error('unsupported')
  }
}
