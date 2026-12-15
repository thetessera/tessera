// Runs against the build in dist/: run `npm run build` first (`npm test` does it).

import { GlobalRegistrator } from '@happy-dom/global-registrator'
GlobalRegistrator.register() // a browser-like document for mount()

import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { after, test } from 'node:test'

const { mount, flushPromises } = await import('@vue/test-utils')
const { h } = await import('vue')
const { createValidator } = await import('@thetessera/core')
const { TesseraFields, TesseraOutline, useEditor } = await import('../dist/index.js')

after(() => GlobalRegistrator.unregister())

const example = new URL('../../../examples/profile/', import.meta.url)
const read = async (name) => JSON.parse(await readFile(new URL(name, example), 'utf8'))
const schema = await read('schema.json')
const page = await read('page.json')
await createValidator() // load it once, so the editor has it right away

// Both panels on one editor, the way an app puts them side by side.
async function editor() {
  let state
  const wrapper = mount({
    setup() {
      state = useEditor({ schema, page })
      return () => h('div', [h(TesseraOutline, { editor: state }), h(TesseraFields, { editor: state })])
    },
  })
  await flushPromises()
  return { wrapper, state }
}

const click = async (wrapper, label) => {
  await wrapper.get(`button[aria-label="${label}"]`).trigger('click')
  await flushPromises()
}
const select = async (wrapper, id) => {
  await wrapper.get(`[data-id="${id}"] .tessera-outline__label`).trigger('click')
  await flushPromises()
}
const rootTypes = (state) => state.page.value.root.slots.content.map((block) => block.type)

test('the outline shows the blocks of the page, children inside their block', async () => {
  const { wrapper, state } = await editor()
  const labels = wrapper.findAll('.tessera-outline__label').map((label) => label.text())
  assert.deepEqual(labels, ['Header', 'Text', 'Columns', 'Text', 'Links'])
  assert.equal(state.valid.value, true)
})

test('a change that breaks a rule marks the block and makes the page invalid', async () => {
  const { wrapper, state } = await editor()
  await click(wrapper, 'Move Header down')
  assert.deepEqual(rootTypes(state), ['text', 'header', 'columns'])
  assert.equal(state.valid.value, false)
  assert.ok(wrapper.get('[data-id="k7f3m2q9"]').classes('tessera-outline__block--invalid'))
  assert.equal(state.lastValid.value, page) // the preview keeps the last valid version
})

test('undo goes back one change', async () => {
  const { wrapper, state } = await editor()
  await click(wrapper, 'Remove Columns')
  await click(wrapper, 'Remove Text')
  assert.deepEqual(rootTypes(state), ['header'])
  state.undo()
  assert.deepEqual(rootTypes(state), ['header', 'text'])
  state.undo()
  assert.deepEqual(rootTypes(state), ['header', 'text', 'columns'])
  assert.equal(state.canUndo.value, false)
})

test('adding a block selects it, and its empty required fields are pointed out', async () => {
  const { wrapper, state } = await editor()
  assert.equal(wrapper.get('button[aria-label="Add Header"]').element.disabled, true) // at most one
  await click(wrapper, 'Add Links to Columns, left')
  const added = state.page.value.root.slots.content[2].slots.left[1]
  assert.equal(added.type, 'links')
  assert.equal(state.selected.value, added.id)
  assert.equal(wrapper.get('.tessera-fields__title').text(), 'Links')
  assert.match(wrapper.get('.tessera-fields__issues').text(), /required/)
})

test('fields show the values of the selected block', async () => {
  const { wrapper } = await editor()
  assert.equal(wrapper.get('.tessera-fields__empty').text(), 'Select a block to edit its fields.')
  await select(wrapper, 'k7f3m2q9')
  const inputs = wrapper.findAll('.tessera-fields input').map((input) => input.element.value)
  assert.deepEqual(inputs, [
    'Aruzhan Bekova',
    'Product designer. I make internal tools people do not hate.',
    'https://cdn.example.com/avatars/aruzhan.jpg',
    'Portrait of Aruzhan Bekova',
  ])
})

test('typing changes the page, shows problems at the field, and is one undo step', async () => {
  const { wrapper, state } = await editor()
  await select(wrapper, 'k7f3m2q9')
  const name = wrapper.get('.tessera-fields input')
  await name.setValue('Aruzhan')
  await name.setValue('')
  await flushPromises()
  assert.equal('name' in state.page.value.root.slots.content[0].props, false)
  assert.match(wrapper.get('.tessera-fields__field .tessera-fields__issues').text(), /required/)
  state.undo()
  assert.equal(state.page.value.root.slots.content[0].props.name, 'Aruzhan Bekova')
})

test('lists add and remove items', async () => {
  const { wrapper, state } = await editor()
  await select(wrapper, 's5g2y9b6')
  const items = () => state.page.value.root.slots.content[2].slots.right[0].props.items
  await wrapper.get('.tessera-fields__group > .tessera-fields__button').trigger('click')
  assert.equal(items().length, 4)
  await wrapper.findAll('.tessera-fields__item .tessera-fields__button')[0].trigger('click')
  assert.deepEqual(items().map((item) => item.label), ['GitHub', 'Email', undefined])
})

test('rich text: the area shows the formatting, typing keeps it, undo rewrites the area', async () => {
  const { wrapper, state } = await editor()
  await select(wrapper, 'p2x8v5n1')
  const area = wrapper.get('.tessera-richtext__area')
  assert.equal(area.get('strong').text(), 'eight years')

  area.element.querySelector('p').append(' More.') // what typing does to the DOM
  await area.trigger('input')
  const body = () => state.page.value.root.slots.content[1].props.body
  assert.equal(body()[0].children.at(-1).text, ' designing dashboards, admin panels and the forms nobody wants to fill in. More.')
  assert.deepEqual(body()[0].children[1], { text: 'eight years', marks: ['bold'] })

  state.undo()
  await flushPromises()
  assert.equal(area.element.textContent.includes('More.'), false)
  assert.equal(area.get('strong').text(), 'eight years')
})

test('rich text offers only the marks the schema allows', async () => {
  const { wrapper } = await editor()
  await select(wrapper, 'p2x8v5n1')
  const buttons = wrapper.findAll('.tessera-richtext__toolbar button').map((button) => button.text())
  assert.deepEqual(buttons, ['B', 'I', 'Link'])
})
