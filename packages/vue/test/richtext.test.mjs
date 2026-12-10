// Runs against the build in dist/: run `npm run build` first (`npm test` does it).

import assert from 'node:assert/strict'
import { test } from 'node:test'
import { h } from 'vue'
import { renderToString } from 'vue/server-renderer'

import { TesseraRichText } from '../dist/index.js'

const render = async (value) => (await renderToString(h(TesseraRichText, { value }))).replace(/<!--.*?-->/g, '')
const paragraph = (...children) => ({ type: 'paragraph', children })

test('draws paragraphs, marks and links', async () => {
  assert.equal(
    await render([
      paragraph({ text: 'I have ' }, { text: 'eight years', marks: ['bold', 'italic'] }),
      paragraph({ text: 'case studies', href: 'https://example.com' }),
    ]),
    '<p>I have <em><strong>eight years</strong></em></p>' +
      '<p><a href="https://example.com" rel="ugc nofollow noopener">case studies</a></p>',
  )
})

test('shows HTML in the text as text', async () => {
  assert.equal(
    await render([paragraph({ text: '<script>alert(1)</script>' })]),
    '<p>&lt;script&gt;alert(1)&lt;/script&gt;</p>',
  )
})

test('draws unknown marks as plain text', async () => {
  assert.equal(await render([paragraph({ text: 'hi', marks: ['blink', 'constructor'] })]), '<p>hi</p>')
})
