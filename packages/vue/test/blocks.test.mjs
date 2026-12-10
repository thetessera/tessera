// Runs against the build in dist/: run `npm run build` first (`npm test` does it).

import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'
import { h } from 'vue'
import { renderToString } from 'vue/server-renderer'

import { TesseraBlocks } from '../dist/index.js'

const page = JSON.parse(await readFile(new URL('../../../examples/profile/page.json', import.meta.url), 'utf8'))
const blocks = page.root.slots.content

// Tiny components that only show what they received.
const components = {
  header: { props: ['name', 'tagline', 'avatar'], setup: (p) => () => h('h1', p.name) },
  text: { props: ['heading', 'body'], setup: (p) => () => h('section', p.heading) },
  links: { props: ['items'], setup: (p) => () => h('ul', p.items.map((item) => h('li', item.label))) },
  columns: {
    props: ['ratio'],
    setup: (p, { slots }) => () =>
      h('div', { 'data-ratio': p.ratio }, [h('div', slots.left?.()), h('div', slots.right?.())]),
  },
}

const render = (blocks, components) => renderToString(h(TesseraBlocks, { blocks, components }))
const text = (html) => html.replace(/<!--.*?-->/g, '') // drop Vue's markers between blocks

test('draws each block with its component, children inside their slots', async () => {
  assert.equal(
    text(await render(blocks, components)),
    '<h1>Aruzhan Bekova</h1>' +
      '<section>About</section>' +
      '<div data-ratio="2:1">' +
      '<div><section>Now</section></div>' +
      '<div><ul><li>Portfolio</li><li>GitHub</li><li>Email</li></ul></div>' +
      '</div>',
  )
})

test('skips a block type with no component and warns', async (t) => {
  const warn = t.mock.method(console, 'warn', () => {})
  const html = await render([{ id: 'a', type: 'video', props: {} }, ...blocks.slice(0, 1)], components)
  assert.equal(text(html), '<h1>Aruzhan Bekova</h1>')
  assert.match(warn.mock.calls[0].arguments[0], /no component for block type "video"/)
})

test('does not take Object methods for components', async (t) => {
  t.mock.method(console, 'warn', () => {})
  assert.equal(text(await render([{ id: 'a', type: 'constructor' }], components)), '')
})
