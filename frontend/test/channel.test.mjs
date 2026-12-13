import assert from 'node:assert/strict'
import test from 'node:test'
import { exclusionReason, isYouTubeChannel, needsFill, lookup } from '../src/model.ts'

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
    assert.equal(isYouTubeChannel(url), true, path)
    assert.equal(exclusionReason(entry), 'channel')
    assert.equal(needsFill(entry), false)
    assert.equal(exclusionReason({ ...entry, artist: '歌手', title: '曲' }), undefined)
    await assert.rejects(lookup(url), /チャンネル/)
  }
})

test('個別動画、再生リスト、判別できない URL はチャンネルに分類しない', () => {
  for (const path of [
    'youtube.com/watch?v=abcdefghijk',
    'youtu.be/abcdefghijk',
    'youtube.com/shorts/abcdefghijk',
    'youtube.com/live/abcdefghijk',
    'youtube.com/playlist?list=example',
    'youtube.com/channel/',
    'youtube.com/artist',
    'other.example/@artist',
  ]) {
    const url = 'https://' + path
    assert.equal(isYouTubeChannel(url), false, path)
    assert.equal(needsFill({ url, title: '', artist: '' }), true)
  }
})
