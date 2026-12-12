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
    case 'play':
      if (!/^\d{1,24}$/.test(args)) throw Error('missing')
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
