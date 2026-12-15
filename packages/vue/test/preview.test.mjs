// Runs against the build in dist/: run `npm run build` first (`npm test` does it).

import { GlobalRegistrator } from '@happy-dom/global-registrator'
GlobalRegistrator.register()

import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { after, test } from 'node:test'

const { mount, flushPromises } = await import('@vue/test-utils')
const { h } = await import('vue')
const { createValidator } = await import('@thetessera/core')
const { TesseraPreview, useEditor } = await import('../dist/index.js')

after(() => GlobalRegistrator.unregister())

const example = new URL('../../../examples/profile/', import.meta.url)
const read = async (name) => JSON.parse(await readFile(new URL(name, example), 'utf8'))
const schema = await read('schema.json')
const page = await read('page.json')
await createValidator()

// Simple stand-ins for the host's components: one root element each, columns with two slots.
const box = (name) => ({ setup: (_, { slots }) => () => h('section', { class: name }, slots.default?.()) })
const components = {
  header: box('header'),
  text: { setup: () => () => h('p', [h('a', { href: 'https://example.com' }, 'link')]) },
  links: box('links'),
  columns: { setup: (_, { slots }) => () => h('div', { class: 'columns' }, [slots.left?.(), slots.right?.()]) },
}

async function preview() {
  let state
  const wrapper = mount({
    setup() {
      state = useEditor({ schema, page })
      return () => h(TesseraPreview, { editor: state, components })
    },
  })
  await flushPromises()
  return { wrapper, state }
}

const ids = (blocks) => blocks.flatMap((b) => [b.id, ...Object.values(b.slots ?? {}).flatMap(ids)])

test('every block is marked with its id', async () => {
  const { wrapper } = await preview()
  const marked = wrapper.findAll('[data-tessera-block]').map((el) => el.attributes('data-tessera-block'))
  assert.deepEqual(marked.sort(), ids(page.root.slots.content).sort())
})

test('a click selects the block, the innermost one inside columns', async () => {
  const { wrapper, state } = await preview()
  const [column] = page.root.slots.content.filter((b) => b.type === 'columns')
  const inner = Object.values(column.slots).flat()[0]

  await wrapper.get(`[data-tessera-block="${inner.id}"]`).trigger('click')
  assert.equal(state.selected.value, inner.id)
  assert.equal(wrapper.findAll('[data-tessera-selected]').length, 1)
  assert.equal(wrapper.get('[data-tessera-selected]').attributes('data-tessera-block'), inner.id)

  await wrapper.get('.columns').trigger('click')
  assert.equal(state.selected.value, column.id)
})

test('a link in the preview selects its block instead of opening', async () => {
  const { wrapper, state } = await preview()
  const event = new MouseEvent('click', { bubbles: true, cancelable: true })
  const link = wrapper.get('a').element
  link.dispatchEvent(event)
  assert.equal(event.defaultPrevented, true)
  assert.equal(state.selected.value, link.closest('[data-tessera-block]').dataset.tesseraBlock)
})

test('a page with problems is not drawn: the preview keeps the last valid one', async () => {
  const { wrapper, state } = await preview()
  const before = wrapper.findAll('[data-tessera-block]').length
  const header = page.root.slots.content[0]
  state.change({ op: 'move', id: header.id, to: { slot: 'content' }, index: 1 })
  await flushPromises()
  assert.equal(state.valid.value, false)
  assert.equal(wrapper.findAll('[data-tessera-block]').length, before)
  assert.equal(wrapper.get('[data-tessera-block]').attributes('data-tessera-block'), header.id)
})
