// Runs against the build in dist/: run `npm run build` first (`npm test` does it).

import { GlobalRegistrator } from '@happy-dom/global-registrator'
GlobalRegistrator.register() // a browser-like document for mount()

import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { after, test } from 'node:test'

const { mount, flushPromises } = await import('@vue/test-utils')
const { createValidator } = await import('@tessera/core')
const { TesseraEditor } = await import('../dist/index.js')

after(() => GlobalRegistrator.unregister())

const example = new URL('../../../examples/profile/', import.meta.url)
const read = async (name) => JSON.parse(await readFile(new URL(name, example), 'utf8'))
const schema = await read('schema.json')
const page = await read('page.json')
await createValidator() // load it once, so the editor has it right away

// Mounts the editor with v-model wired up, the way a parent component would.
async function editor() {
  const wrapper = mount(TesseraEditor, {
    props: {
      modelValue: page,
      schema,
      'onUpdate:modelValue': (next) => wrapper.setProps({ modelValue: next }),
    },
  })
  await flushPromises()
  return wrapper
}

const click = async (wrapper, label) => {
  await wrapper.get(`button[aria-label="${label}"]`).trigger('click')
  await flushPromises()
}
const status = (wrapper) => wrapper.get('.tessera-editor__status').text()
const saveDisabled = (wrapper) => wrapper.get('button[aria-label="Save the page"]').element.disabled
const rootTypes = (wrapper) => wrapper.props('modelValue').root.slots.content.map((block) => block.type)

test('shows the blocks of the page, children inside their block', async () => {
  const wrapper = await editor()
  const labels = wrapper.findAll('.tessera-editor__label').map((label) => label.text())
  assert.deepEqual(labels, ['Header', 'Text', 'Columns', 'Text', 'Links'])
  assert.equal(status(wrapper), 'No problems')
  assert.equal(saveDisabled(wrapper), false)
})

test('a change that breaks a rule shows the problem on the block and blocks saving', async () => {
  const wrapper = await editor()
  await click(wrapper, 'Move Header down')
  assert.deepEqual(rootTypes(wrapper), ['text', 'header', 'columns'])
  assert.equal(status(wrapper), '1 problem')
  assert.equal(saveDisabled(wrapper), true)
  assert.ok(wrapper.get('[data-id="k7f3m2q9"]').classes('tessera-editor__block--invalid'))
})

test('undo goes back one change', async () => {
  const wrapper = await editor()
  await click(wrapper, 'Remove Columns')
  await click(wrapper, 'Remove Text')
  assert.deepEqual(rootTypes(wrapper), ['header'])
  await click(wrapper, 'Undo the last change')
  assert.deepEqual(rootTypes(wrapper), ['header', 'text'])
  await click(wrapper, 'Undo the last change')
  assert.deepEqual(rootTypes(wrapper), ['header', 'text', 'columns'])
  assert.equal(wrapper.get('button[aria-label="Undo the last change"]').element.disabled, true)
})

test('adds a block the slot allows, with empty required props pointed out', async () => {
  const wrapper = await editor()
  assert.equal(wrapper.get('button[aria-label="Add Header"]').element.disabled, true) // at most one
  await click(wrapper, 'Add Links')
  assert.deepEqual(rootTypes(wrapper), ['header', 'text', 'columns', 'links'])
  assert.equal(status(wrapper), '1 problem') // its items are required
})

test('save sends the page only when it is valid', async () => {
  const wrapper = await editor()
  await click(wrapper, 'Save the page')
  assert.deepEqual(wrapper.emitted('save'), [[page]])
})

test('adds a block inside a slot of another block', async () => {
  const wrapper = await editor()
  await click(wrapper, 'Add Links to Columns, left')
  const left = wrapper.props('modelValue').root.slots.content[2].slots.left
  assert.deepEqual(left.map((block) => block.type), ['text', 'links'])
})
