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
    return {id: trim(String(id), 128), title: trim(a.name), artist: trim(a.artistName),
      album: trim(a.albumName), durationMS: Math.round(a.durationInMillis || 0),
      artwork: artwork(a.artwork?.url || a.artworkUrl)}
  }

  async function libraryPage(path, offset) {
    if (!Number.isSafeInteger(offset) || offset < 0) throw Error('invalid offset')
    if (mk.isAuthorized === false) throw Error('auth')
    let page
    try {
      const response = await mk.api.music(path, {limit: 50, offset})
      page = response.data
    } catch (e) {
      const status = Number(e.status || e.response?.status || e.errors?.[0]?.status)
      if (status === 401 || status === 403) throw Error('auth')
      throw e
    }
    if (!Array.isArray(page?.data) || page.data.length > 50) throw Error('invalid library page')
    let next = 0
    if (page.next) {
      const link = new URL(page.next, 'https://api.music.apple.com')
      next = Number(link.searchParams.get('offset'))
      if (link.origin !== 'https://api.music.apple.com' || link.pathname !== path ||
          !Number.isSafeInteger(next) || next <= offset) throw Error('invalid library continuation')
    }
    return {rows: page.data, next, total: page.meta?.total || 0}
  }

  switch (op) {
    case 'status': {
      const item = mk.nowPlayingItem
      return {track: item ? song(item, queue.currentOccurrenceId || item.id) : null,
        playing: Boolean(mk.isPlaying), positionMS: Math.round((mk.currentPlaybackTime || 0) * 1000),
        volume: Math.round(mk.volume * 100), repeat: mk.repeatMode || 0, shuffle: Boolean(mk.shuffleMode)}
    }
    case 'queue':
      return {current: queue.currentOccurrenceId, items: queue.items.map(i => song(i, i.occurrenceId))}
    case 'search': {
      if (!/^[a-z]{2}$/i.test(mk.storefrontId)) throw Error('loading')
      const result = await mk.api.music('/v1/catalog/' + mk.storefrontId + '/search',
        {term: args.term, types: 'songs', limit: Math.min(25, Math.max(1, args.limit))})
      return (result.data.results.songs?.data || []).slice(0, 25).map(i => song(i, i.id))
    }
    case 'recent': {
      if (mk.isAuthorized === false) throw Error('auth')
      const result = await mk.api.music('/v1/me/recent/played/tracks', {types: 'songs', limit: args})
      return result.data.data.slice(0, args).map(i => song(i, i.id))
    }
    case 'playlists': {
      const page = await libraryPage('/v1/me/library/playlists', args.offset)
      return {next: page.next, items: page.rows.map(i => ({id: trim(i.id, 128),
        name: trim(i.attributes?.name), artwork: artwork(i.attributes?.artwork?.url)}))}
    }
    case 'playlistTracks': {
      if (!/^p\.[a-z\d-]+$/i.test(args.id)) throw Error('missing')
      const page = await libraryPage('/v1/me/library/playlists/' + args.id + '/tracks', args.offset)
      return {next: page.next, total: page.total, items: page.rows.map(i => ({
        ...song(i, i.id), type: i.type, playable: Boolean(i.attributes?.playParams)
      }))}
    }
    case 'playPlaylist':
      if (!/^p\.[a-z\d-]+$/i.test(args.id) || !Number.isSafeInteger(args.index) || args.index < 0) throw Error('missing')
      if (mk.isAuthorized === false) throw Error('auth')
      await mk.setQueue({playlist: args.id, startWith: args.index})
      await mk.play()
      return null
    case 'play':
      if (!/^(\d{1,24}|i\.[a-z\d-]+)$/i.test(args)) throw Error('missing')
      if (mk.isAuthorized === false) throw Error('auth')
      await mk.setQueue({song: args})
      await mk.play()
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
