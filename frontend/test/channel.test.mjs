import assert from 'node:assert/strict'
import test from 'node:test'
import { exclusionReason, youtubeCollection, needsFill, lookup } from '../src/model.ts'

test('チャンネルとそのタブは問い合わせずに補完対象外にする', async () => {
  for (const path of [
    'youtube.com/@artist',
    'www.youtube.com/@artist/shorts',
    'm.youtube.com/@音楽/featured?view=1',
    'www.youtube.com/channel/UCexample/videos/',
    'www.youtube.com/user/artist',
    'www.youtube.com/c/band',
    'music.youtube.com/channel/UCexample',
  ]) {
    const url = 'https://' + path
    const entry = { url, artist: '', title: '' }
    assert.equal(youtubeCollection(url), 'channel', path)
    assert.equal(exclusionReason(entry), 'channel')
    assert.equal(needsFill(entry), false)
    assert.equal(exclusionReason({ ...entry, artist: '歌手', title: '曲' }), undefined)
    await assert.rejects(lookup(url), /チャンネル/)
  }
})

test('再生リスト単体は問い合わせずに補完対象外にする', async () => {
  for (const path of [
    'www.youtube.com/playlist?list=PLexample',
    'music.youtube.com/playlist?si=abc&list=PLexample',
    'm.youtube.com/playlist/?list=PLexample',
    'youtube.com/watch?list=PLexample',
  ]) {
    const url = 'https://' + path
    const entry = { url, title: '', artist: '' }
    assert.equal(exclusionReason(entry), 'playlist', path)
    assert.equal(needsFill(entry), false)
    assert.equal(exclusionReason({ ...entry, artist: '歌手', title: '曲' }), undefined)
    await assert.rejects(lookup(url), /再生リスト/)
  }
})

test('再生リスト内の個別動画や判別できない URL は補完待ちに残す', () => {
  for (const path of [
    'youtube.com/watch?v=abcdefghijk',
    'youtu.be/abcdefghijk',
    'youtube.com/shorts/abcdefghijk',
    'youtube.com/live/abcdefghijk',
    'youtube.com/watch?list=PLexample&v=abcdefghijk',
    'youtu.be/abcdefghijk?list=PLexample',
    'youtube.com/shorts/abcdefghijk?list=PLexample',
    'other.example/playlist?list=PLexample',
    'youtube.com/channel/',
    'youtube.com/artist',
    'other.example/@artist',
  ]) {
    const url = 'https://' + path
    assert.equal(youtubeCollection(url), undefined, path)
    assert.equal(needsFill({ url, title: '', artist: '' }), true)
  }
})
