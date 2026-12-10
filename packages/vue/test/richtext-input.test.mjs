// Runs against the build in dist/: run `npm run build` first (`npm test` does it).

import { GlobalRegistrator } from '@happy-dom/global-registrator'
GlobalRegistrator.register()

import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { after, test } from 'node:test'

const { readRichText, writeRichText } = await import('../dist/index.js')

after(() => GlobalRegistrator.unregister())

const allowed = { marks: ['bold', 'italic'], links: true }
const read = (html, rules = allowed) => {
  const div = document.createElement('div')
  div.innerHTML = html // test input only: the editor itself never parses HTML strings
  return readRichText(div, rules)
}
const p = (...children) => ({ type: 'paragraph', children })

test('reads the tags browsers make for bold and italic', () => {
  assert.deepEqual(read('<p>a <b>b</b> <strong>c</strong> <i>d</i> <em>e</em></p>'), [
    p({ text: 'a ' }, { text: 'b', marks: ['bold'] }, { text: ' ' }, { text: 'c', marks: ['bold'] }, { text: ' ' },
      { text: 'd', marks: ['italic'] }, { text: ' ' }, { text: 'e', marks: ['italic'] }),
  ])
})

test('keeps marks in the schema order and joins pieces with the same format', () => {
  assert.deepEqual(read('<p><i><b>bo</b></i><b><i>th</i></b></p>'), [p({ text: 'both', marks: ['bold', 'italic'] })])
})

test('drops marks and links the schema does not allow', () => {
  assert.deepEqual(read('<p><b>x</b><a href="https://a.example">y</a></p>', { marks: ['italic'], links: false }), [
    p({ text: 'xy' }),
  ])
})

test('keeps only text from any other HTML', () => {
  const html =
    '<div>one</div><h1 onclick="x()">two<img src=x onerror="alert(1)"></h1>' +
    '<p>three<script>alert(1)</script><style>p{}</style></p><span style="color:red">four</span>'
  assert.deepEqual(read(html), [p({ text: 'one' }), p({ text: 'two' }), p({ text: 'three' }), p({ text: 'four' })])
})

test('a line break starts a paragraph, no-break spaces become spaces, empty means undefined', () => {
  assert.deepEqual(read('<p>a b<br>c</p>'), [p({ text: 'a b' }), p({ text: 'c' })])
  assert.equal(read('<p><br></p>'), undefined)
})

test('what is written reads back the same', async () => {
  const page = JSON.parse(
    await readFile(new URL('../../../examples/profile/page.json', import.meta.url), 'utf8'),
  )
  const body = page.root.slots.content[1].props.body
  const div = document.createElement('div')
  writeRichText(div, body)
  assert.equal(div.querySelectorAll('p').length, 2)
  assert.equal(div.querySelector('strong').textContent, 'eight years')
  assert.deepEqual(readRichText(div, allowed), body)
})

test('text that looks like HTML is written as text', () => {
  const div = document.createElement('div')
  writeRichText(div, [p({ text: '<img src=x onerror=alert(1)>' })])
  assert.equal(div.querySelector('img'), null)
  assert.equal(div.textContent, '<img src=x onerror=alert(1)>')
})
