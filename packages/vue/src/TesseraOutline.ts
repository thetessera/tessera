import { newId, type Block, type BlockDef, type Schema, type SlotDef, type SlotRef } from '@thetessera/core'
import { defineComponent, h, type PropType, type VNode } from 'vue'

import type { Editor } from './editor.js'

/**
 * The blocks of the page being edited: select a block, move it, remove it, add new ones.
 *
 *   <TesseraOutline :editor="editor" />
 *
 * A block with problems gets tessera-outline__block--invalid and its problems under it.
 * It ships without styles: style the tessera-outline__* classes the way your app looks.
 */
export const TesseraOutline = defineComponent({
  name: 'TesseraOutline',
  props: {
    editor: { type: Object as PropType<Editor>, required: true },
  },
  setup(props) {
    const label = (type: string) => def(props.editor.schema, type)?.label ?? type

    // place: "" for the page itself, " to Columns, left" for a slot of a block,
    // so that buttons with the same text still have different names for screen readers.
    function renderSlot(ref: SlotRef, slotDef: SlotDef, blocks: Block[], place = ''): VNode {
      return h('section', { class: 'tessera-outline__slot', 'data-slot': ref.slot }, [
        ref.parent !== undefined ? h('p', { class: 'tessera-outline__slot-name' }, ref.slot) : null,
        h(
          'ol',
          { class: 'tessera-outline__blocks' },
          blocks.map((block, index) => renderBlock(ref, block, index, blocks.length)),
        ),
        renderAdd(ref, slotDef, blocks, place),
      ])
    }

    function renderBlock(at: SlotRef, block: Block, index: number, count: number): VNode {
      const { editor } = props
      const name = label(block.type)
      const issues = editor.issuesOfBlock(block.id)
      const selected = editor.selected.value === block.id
      const childSlots = Object.entries(def(editor.schema, block.type)?.slots ?? {})
      return h(
        'li',
        {
          key: block.id,
          class: [
            'tessera-outline__block',
            { 'tessera-outline__block--invalid': issues.length > 0, 'tessera-outline__block--selected': selected },
          ],
          'data-id': block.id,
        },
        [
          h('div', { class: 'tessera-outline__row' }, [
            h(
              'button',
              {
                type: 'button',
                class: 'tessera-outline__label',
                'aria-pressed': selected,
                onClick: () => (editor.selected.value = block.id),
              },
              name,
            ),
            button('↑', `Move ${name} up`, index === 0, () =>
              editor.change({ op: 'move', id: block.id, to: at, index: index - 1 }),
            ),
            button('↓', `Move ${name} down`, index === count - 1, () =>
              editor.change({ op: 'move', id: block.id, to: at, index: index + 1 }),
            ),
            button('✕', `Remove ${name}`, false, () => editor.change({ op: 'remove', id: block.id })),
          ]),
          issues.length > 0
            ? h(
                'ul',
                { class: 'tessera-outline__issues' },
                issues.map((issue) => h('li', { key: issue.path + issue.code }, issue.message)),
              )
            : null,
          ...childSlots.map(([slot, slotDef]) =>
            renderSlot({ parent: block.id, slot }, slotDef, block.slots?.[slot] ?? [], ` to ${name}, ${slot}`),
          ),
        ],
      )
    }

    // One button per block type the slot allows; a type that reached its maximum is disabled.
    function renderAdd(to: SlotRef, slotDef: SlotDef, blocks: Block[], place: string): VNode {
      const full = slotDef.max !== undefined && blocks.length >= slotDef.max
      return h(
        'div',
        { class: 'tessera-outline__add' },
        Object.entries(slotDef.allow).map(([type, rule]) => {
          const used = blocks.filter((block) => block.type === type).length
          const disabled = full || (rule.max !== undefined && used >= rule.max)
          return button(`+ ${label(type)}`, `Add ${label(type)}${place}`, disabled, () =>
            props.editor.change({ op: 'insert', to, index: blocks.length, block: newBlock(props.editor.schema, type) }),
          )
        }),
      )
    }

    return () => {
      const { editor } = props
      const pageIssues = editor.issuesOfBlock('')
      return h('div', { class: 'tessera-outline' }, [
        pageIssues.length > 0
          ? h(
              'ul',
              { class: 'tessera-outline__issues' },
              pageIssues.map((issue) => h('li', { key: issue.path + issue.code }, issue.message)),
            )
          : null,
        ...Object.entries(editor.schema.root.slots).map(([slot, slotDef]) =>
          renderSlot({ slot }, slotDef, editor.page.value.root.slots[slot] ?? []),
        ),
      ])
    }
  },
})

function button(text: string, label: string, disabled: boolean, onClick: () => void): VNode {
  return h('button', { type: 'button', class: 'tessera-outline__button', 'aria-label': label, title: label, disabled, onClick }, text)
}

function def(schema: Schema, type: string): BlockDef | undefined {
  return Object.hasOwn(schema.blocks, type) ? schema.blocks[type] : undefined
}

// A new block with the defaults the schema gives and empty slots. Required props stay
// empty: the validator points them out until the user fills them in.
function newBlock(schema: Schema, type: string): Block {
  const blockDef = def(schema, type)
  const props: Record<string, unknown> = {}
  for (const [name, prop] of Object.entries(blockDef?.props ?? {})) {
    if (prop.default !== undefined) props[name] = prop.default
  }
  const block: Block = { id: newId(), type, props }
  if (blockDef?.slots) block.slots = Object.fromEntries(Object.keys(blockDef.slots).map((slot) => [slot, []]))
  return block
}
