import {
  apply,
  blockAt,
  createValidator,
  newId,
  type Block,
  type BlockDef,
  type Issue,
  type Operation,
  type Page,
  type Schema,
  type SlotDef,
  type SlotRef,
  type Validator,
} from '@tessera/core'
import { computed, defineComponent, h, ref, shallowRef, type PropType, type VNode } from 'vue'

/**
 * Edits the structure of a page: add, move and remove blocks.
 *
 *   <TesseraEditor v-model="page" :schema="schema" @save="store" />
 *
 * Every change is checked right away. Save stays disabled while the page has problems,
 * and @save only ever gets a page that passed validation.
 *
 * It ships without styles: style the tessera-editor__* classes the way your app looks.
 */
export const TesseraEditor = defineComponent({
  name: 'TesseraEditor',
  props: {
    modelValue: { type: Object as PropType<Page>, required: true },
    schema: { type: Object as PropType<Schema>, required: true },
  },
  emits: {
    'update:modelValue': (_page: Page) => true,
    save: (_page: Page) => true,
  },
  setup(props, { emit }) {
    const validator = shallowRef<Validator>()
    const loadError = ref('')
    createValidator()
      .then((loaded) => (validator.value = loaded))
      .catch((error: Error) => (loadError.value = error.message))

    const issues = computed<Issue[]>(() => validator.value?.validate(props.schema, props.modelValue) ?? [])
    const issuesByBlock = computed(() => {
      const map = new Map<string, Issue[]>()
      for (const issue of issues.value) {
        const id = blockAt(props.modelValue, issue.path)?.id ?? ''
        map.set(id, [...(map.get(id) ?? []), issue])
      }
      return map
    })

    // Pages before each change, newest last: undo goes back one step.
    const history = shallowRef<Page[]>([])

    function change(operation: Operation) {
      history.value = [...history.value, props.modelValue]
      emit('update:modelValue', apply(props.modelValue, operation))
    }

    function undo() {
      const previous = history.value.at(-1)
      if (!previous) return
      history.value = history.value.slice(0, -1)
      emit('update:modelValue', previous)
    }

    const label = (type: string) => def(props.schema, type)?.label ?? type

    // place: "" for the page itself, " to Columns, left" for a slot of a block,
    // so that buttons with the same text still have different names for screen readers.
    function renderSlot(ref: SlotRef, slotDef: SlotDef, blocks: Block[], place = ''): VNode {
      return h('section', { class: 'tessera-editor__slot', 'data-slot': ref.slot }, [
        ref.parent !== undefined ? h('p', { class: 'tessera-editor__slot-name' }, ref.slot) : null,
        h(
          'ol',
          { class: 'tessera-editor__blocks' },
          blocks.map((block, index) => renderBlock(ref, block, index, blocks.length)),
        ),
        renderAdd(ref, slotDef, blocks, place),
      ])
    }

    function renderBlock(at: SlotRef, block: Block, index: number, count: number): VNode {
      const name = label(block.type)
      const blockIssues = issuesByBlock.value.get(block.id) ?? []
      const childSlots = Object.entries(def(props.schema, block.type)?.slots ?? {})
      return h(
        'li',
        {
          key: block.id,
          class: ['tessera-editor__block', { 'tessera-editor__block--invalid': blockIssues.length > 0 }],
          'data-id': block.id,
        },
        [
          h('div', { class: 'tessera-editor__row' }, [
            h('span', { class: 'tessera-editor__label' }, name),
            button('↑', `Move ${name} up`, index === 0, () =>
              change({ op: 'move', id: block.id, to: at, index: index - 1 }),
            ),
            button('↓', `Move ${name} down`, index === count - 1, () =>
              change({ op: 'move', id: block.id, to: at, index: index + 1 }),
            ),
            button('✕', `Remove ${name}`, false, () => change({ op: 'remove', id: block.id })),
          ]),
          blockIssues.length > 0
            ? h(
                'ul',
                { class: 'tessera-editor__issues' },
                blockIssues.map((issue) => h('li', { key: issue.path + issue.code }, issue.message)),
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
        { class: 'tessera-editor__add' },
        Object.entries(slotDef.allow).map(([type, rule]) => {
          const used = blocks.filter((block) => block.type === type).length
          const disabled = full || (rule.max !== undefined && used >= rule.max)
          return button(`+ ${label(type)}`, `Add ${label(type)}${place}`, disabled, () =>
            change({ op: 'insert', to, index: blocks.length, block: newBlock(props.schema, type) }),
          )
        }),
      )
    }

    return () => {
      const pageIssues = issuesByBlock.value.get('') ?? []
      const status = loadError.value
        ? `The validator did not load: ${loadError.value}`
        : !validator.value
          ? 'Checking…'
          : issues.value.length === 0
            ? 'No problems'
            : issues.value.length === 1
              ? '1 problem'
              : `${issues.value.length} problems`
      return h('div', { class: 'tessera-editor' }, [
        h('div', { class: 'tessera-editor__toolbar' }, [
          button('Undo', 'Undo the last change', history.value.length === 0, undo),
          h('span', { class: 'tessera-editor__status', role: 'status' }, status),
          button('Save', 'Save the page', !validator.value || issues.value.length > 0, () =>
            emit('save', props.modelValue),
          ),
        ]),
        pageIssues.length > 0
          ? h(
              'ul',
              { class: 'tessera-editor__issues' },
              pageIssues.map((issue) => h('li', { key: issue.path + issue.code }, issue.message)),
            )
          : null,
        ...Object.entries(props.schema.root.slots).map(([slot, slotDef]) =>
          renderSlot({ slot }, slotDef, props.modelValue.root.slots[slot] ?? []),
        ),
      ])
    }
  },
})

function button(text: string, label: string, disabled: boolean, onClick: () => void): VNode {
  return h('button', { type: 'button', class: 'tessera-editor__button', 'aria-label': label, title: label, disabled, onClick }, text)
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
