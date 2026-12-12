// Minimal MusicKit session for bridge tests with no account, network or audio.
module.exports = function fixture(record = () => {}) {
  const track = {id: '725', attributes: {name: 'Terminal Waltz', artistName: 'Test Ensemble', durationInMillis: 90000}}
  const queue = {items: [], currentOccurrenceId: null}
  const mk = {isAuthorized: true, isPlaying: false, nowPlayingItem: null, currentPlaybackTime: 0,
    volume: 0.5, repeatMode: 0, shuffleMode: 0, storefrontId: 'pe',
    api: {async music(route, query) {
      if (route === '/v1/me/recent/played/tracks') return {data: {data: [track]}}
      record('search', {route, ...query})
      return {data: {results: {songs: {data: [track]}}}}
    }},
    async setQueue({song}) {
      record('setQueue', song)
      mk.nowPlayingItem = track
      queue.items = [1, 2].map(i => ({...track.attributes, trackId: song, occurrenceId: 'd1_i1_o' + i}))
      queue.currentOccurrenceId = queue.items[0].occurrenceId
    },
    async play() { mk.isPlaying = true; record('play') }}
  const controls = {
    playPause() { mk.isPlaying = !mk.isPlaying; record('playPause') },
    next() { record('next') }, previous() { record('previous') },
    setVolume(v) { mk.volume = v }, setRepeat(v) { mk.repeatMode = v },
    setShuffle(v) { mk.shuffleMode = v }, seek(v) { mk.currentPlaybackTime = v },
    goTo(id) { queue.currentOccurrenceId = id; record('goTo', id) }}
  return {location: {origin: 'https://music.apple.com'}, __sidraHookedMk: mk, __sidra: controls, __sidraCLIQueue: queue}
}
