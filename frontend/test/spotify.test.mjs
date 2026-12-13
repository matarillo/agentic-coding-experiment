import assert from 'node:assert/strict'
import test from 'node:test'
import { canLookup, lookup, UnavailableVideo } from '../src/model.ts'

const id = '0123456789ABCDEFGHIJkl'
const base = 'https://open.spotify.com/'

test('Spotify は通常と地域付きの楽曲 URL だけを対象にする', () => {
  assert.ok(canLookup(base + 'track/' + id))
  assert.ok(canLookup(base + 'intl-ja/track/' + id + '?si=abc'))
  for (const type of ['album', 'artist', 'playlist']) assert.ok(!canLookup(base + type + '/' + id))
  assert.ok(!canLookup(base + 'track/short'))
  assert.ok(!canLookup('https://open.spotify.com.example.org/track/' + id))
})

test('Spotify の取得失敗を YouTube の補完対象外に分類しない', async (t) => {
  const url = base + 'track/' + id
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    assert.equal(path, '/api/metadata')
    assert.deepEqual(JSON.parse(options.body), { url })
    return new Response('Spotify HTTP 404', { status: 422 })
  })
  await assert.rejects(lookup(url), (e) => !(e instanceof UnavailableVideo) && e.message === 'Spotify HTTP 404')
})
