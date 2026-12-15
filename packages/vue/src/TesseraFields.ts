import { blockAt, pathOf, type PropDef, type RichText } from '@thetessera/core'
import { defineComponent, h, type PropType, type VNode } from 'vue'

import type { Editor } from './editor.js'
import { TesseraRichTextInput } from './TesseraRichTextInput.js'

/**
 * A form for the fields of the selected block, built from the schema:
 *
 *   <TesseraFields :editor="editor" />
 *
 * string and url give a text input, enum a select, richtext a text area, object a group
 * of fields and list a group you can add items to. Each field shows its own problems.
 * It ships without styles: style the tessera-fields__* classes the way your app looks.
 */
export const TesseraFields = defineComponent({
  name: 'TesseraFields',
  props: {
    editor: { type: Object as PropType<Editor>, required: true },
  },
  setup(props) {
    // One field and everything inside it. set() replaces this field's value; undefined removes it.
    function field(def: PropDef, label: string, value: unknown, path: string, set: (value: unknown) => void): VNode {
      const id = `tessera-field-${path.replace(/[^a-zA-Z0-9]+/g, '-')}`
      switch (def.type) {
        case 'object': {
          const object = isObject(value) ? value : {}
          return group(label, path, [
            ...Object.entries(def.fields ?? {}).map(([name, fieldDef]) =>
              field(fieldDef, fieldDef.label ?? name, object[name], `${path}.${name}`, (next) => {
                const updated = { ...object, [name]: next }
                if (next === undefined) delete updated[name]
                set(Object.keys(updated).length > 0 ? updated : undefined)
              }),
            ),
          ])
        }
        case 'list': {
          const items = Array.isArray(value) ? value : []
          const full = def.maxItems !== undefined && items.length >= def.maxItems
          return group(label, path, [
            ...items.map((item, index) =>
              h('div', { class: 'tessera-fields__item', key: index }, [
                field(def.of!, `${def.of?.label ?? 'Item'} ${index + 1}`, item, `${path}[${index}]`, (next) =>
                  set(items.map((old, i) => (i === index ? next : old))),
                ),
                h(
                  'button',
                  {
                    type: 'button',
                    class: 'tessera-fields__button',
                    onClick: () => set(items.filter((_, i) => i !== index)),
                  },
                  `Remove ${def.of?.label ?? 'item'} ${index + 1}`,
                ),
              ]),
            ),
            h(
              'button',
              {
                type: 'button',
                class: 'tessera-fields__button',
                disabled: full,
                onClick: () => set([...items, def.of?.type === 'object' ? {} : '']),
              },
              `Add ${(def.of?.label ?? 'item').toLowerCase()}`,
            ),
          ])
        }
        case 'enum':
          return input(label, id, path, def, [
            h(
              'select',
              {
                id,
                class: 'tessera-fields__input',
                value: typeof value === 'string' ? value : (def.default ?? ''),
                onChange: (event: Event) => set((event.target as HTMLSelectElement).value),
              },
              (def.options ?? []).map((option) => h('option', { value: option }, option)),
            ),
          ])
        case 'richtext':
          return input(label, id, path, def, [
            h(TesseraRichTextInput, {
              modelValue: isRichText(value) ? value : undefined,
              marks: def.marks ?? [],
              links: def.links !== undefined,
              labelledby: `${id}-label`,
              'onUpdate:modelValue': set,
            }),
          ])
        default: // string, url
          return input(label, id, path, def, [
            h('input', {
              id,
              class: 'tessera-fields__input',
              type: def.type === 'url' ? 'url' : 'text',
              value: typeof value === 'string' ? value : '',
              maxlength: def.maxLength,
              onInput: (event: Event) => {
                const next = (event.target as HTMLInputElement).value
                set(next === '' ? undefined : next)
              },
            }),
          ])
      }
    }

    // A labelled input with its problems under it.
    function input(label: string, id: string, path: string, def: PropDef, control: (VNode | null)[]): VNode {
      return h('div', { class: 'tessera-fields__field' }, [
        h(
          // A rich text area is not a form control, so it is named through aria-labelledby instead of for.
          def.type === 'richtext' ? 'p' : 'label',
          { class: 'tessera-fields__label', id: `${id}-label`, for: def.type === 'richtext' ? undefined : id },
          def.required ? `${label} (required)` : label,
        ),
        ...control,
        issues(props.editor.issuesAt(path)),
      ])
    }

    // A group of fields; it shows only its own problems, such as too few items.
    function group(label: string, path: string, children: VNode[]): VNode {
      return h('fieldset', { class: 'tessera-fields__group' }, [
        h('legend', { class: 'tessera-fields__label' }, label),
        ...children,
        issues(props.editor.issues.value.filter((issue) => issue.path === path)),
      ])
    }

    function issues(list: { path: string; code: string; message: string }[]): VNode | null {
      if (list.length === 0) return null
      return h(
        'ul',
        { class: 'tessera-fields__issues' },
        list.map((issue) => h('li', { key: issue.path + issue.code }, issue.message)),
      )
    }

    return () => {
      const { editor } = props
      const id = editor.selected.value
      const path = id === undefined ? undefined : pathOf(editor.page.value, id)
      const block = path === undefined ? undefined : blockAt(editor.page.value, path)
      if (!block || path === undefined) {
        return h('p', { class: 'tessera-fields tessera-fields__empty' }, 'Select a block to edit its fields.')
      }
      const def = Object.hasOwn(editor.schema.blocks, block.type) ? editor.schema.blocks[block.type] : undefined
      const fields = Object.entries(def?.props ?? {})
      return h('div', { class: 'tessera-fields', key: block.id }, [
        h('h2', { class: 'tessera-fields__title' }, def?.label ?? block.type),
        fields.length === 0 ? h('p', { class: 'tessera-fields__empty' }, 'This block has no fields.') : null,
        ...fields.map(([name, propDef]) =>
          field(propDef, propDef.label ?? name, block.props?.[name], `${path}.props.${name}`, (value) =>
            editor.change({ op: 'update', id: block.id, props: { [name]: value } }),
          ),
        ),
      ])
    }
  },
})

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function isRichText(value: unknown): value is RichText {
  return Array.isArray(value) && value.every((node) => isObject(node) && Array.isArray(node.children))
}
