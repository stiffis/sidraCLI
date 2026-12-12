const test = require('node:test')
const assert = require('node:assert/strict')
const operate = require('../operation.cjs')
const fixture = require('./fixture.cjs')

test('search uses the active storefront, and duplicate queue entries can be played independently', async () => {
  const events = []
  global.window = fixture((...args) => events.push(args))
  const call = (op, args) => operate({op, args})
  const [song] = await call('search', {term: 'waltz', limit: 99})
  assert.deepEqual(events.shift(), ['search', {route:'/v1/catalog/pe/search',term:'waltz',types:'songs',limit:25}])
  assert.deepEqual(await call('recent', 25), [song])
  await call('play', song.id)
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
  await assert.rejects(operate({op: 'play', args: '123'}), /auth/)
  window.location.origin = 'https://idmsa.apple.com'
  await assert.rejects(operate({op: 'status'}), /loading/)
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
  await call('playPlaylist', {id: 'p.first', index: 0})
  assert.deepEqual(events.at(-2), ['setQueue', {playlist: 'p.first', startWith: 0}])
  await assert.rejects(call('playlistTracks', {id: '../songs', offset: 0}), /missing/)
  window.__sidraHookedMk.api.music = async () => ({data: {data: [], next: '?offset=0'}})
  await assert.rejects(call('playlists', {offset: 0}), /continuation/)
  window.__sidraHookedMk.api.music = async () => { throw {response: {status: 403}} }
  await assert.rejects(call('playlists', {offset: 0}), /auth/)
})
