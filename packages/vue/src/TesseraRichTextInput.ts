import type { RichText } from '@thetessera/core'
import { defineComponent, h, onMounted, ref, watch, type PropType, type VNode } from 'vue'

import { readRichText, writeRichText, type Allowed } from './richtextDom.js'

const markButtons: Record<string, { text: string; label: string; command: string }> = {
  bold: { text: 'B', label: 'Bold', command: 'bold' },
  italic: { text: 'I', label: 'Italic', command: 'italic' },
}

/**
 * Edits rich text: <TesseraRichTextInput v-model="body" :marks="['bold', 'italic']" links />
 *
 * Only marks the schema allows get a button, and Cmd+B / Cmd+I work the same way.
 * Pasted text arrives without its formatting. Whatever the browser puts into the
 * editable area is read back through readRichText, so only paragraphs, marks and
 * links ever reach the page.
 */
export const TesseraRichTextInput = defineComponent({
  name: 'TesseraRichTextInput',
  props: {
    modelValue: { type: Array as PropType<RichText>, default: undefined },
    marks: { type: Array as PropType<string[]>, default: () => [] },
    links: { type: Boolean, default: false },
    /** id of the element that names this field, for screen readers. */
    labelledby: { type: String, default: undefined },
  },
  emits: {
    'update:modelValue': (_value: RichText | undefined) => true,
  },
  setup(props, { emit }) {
    const area = ref<HTMLElement>()
    const active = ref<string[]>([])
    const linkOpen = ref(false)
    const linkAddress = ref('')
    let savedRange: Range | undefined

    // What the area shows, as JSON: when the value changes from outside (undo),
    // the area is rewritten; when it changes because of typing, it is left alone
    // so the cursor stays where it is.
    let shown = ''
    const allowed = (): Allowed => ({ marks: props.marks.filter((mark) => mark in markButtons), links: props.links })

    function show(value: RichText | undefined) {
      if (!area.value) return
      writeRichText(area.value, value)
      shown = JSON.stringify(value ?? null)
    }

    function read() {
      if (!area.value) return
      const value = readRichText(area.value, allowed())
      const json = JSON.stringify(value ?? null)
      if (json === shown) return
      shown = json
      emit('update:modelValue', value)
    }

    onMounted(() => show(props.modelValue))
    watch(
      () => props.modelValue,
      (value) => JSON.stringify(value ?? null) !== shown && show(value),
    )

    function command(name: string, value?: string) {
      area.value?.focus()
      document.execCommand(name, false, value)
      read()
      updateActive()
    }

    function updateActive() {
      active.value = Object.keys(markButtons).filter((mark) => document.queryCommandState(markButtons[mark]!.command))
    }

    function openLink() {
      const selection = document.getSelection()
      if (!selection || selection.rangeCount === 0 || !area.value?.contains(selection.anchorNode)) return
      savedRange = selection.getRangeAt(0).cloneRange()
      linkAddress.value = 'https://'
      linkOpen.value = true
    }

    function applyLink(address: string | undefined) {
      linkOpen.value = false
      if (!savedRange) return
      area.value?.focus()
      const selection = document.getSelection()
      selection?.removeAllRanges()
      selection?.addRange(savedRange)
      savedRange = undefined
      command(address ? 'createLink' : 'unlink', address)
    }

    // Toolbar buttons must not take the focus, or the selection in the area is lost.
    const keepSelection = (event: Event) => event.preventDefault()

    return () =>
      h('div', { class: 'tessera-richtext' }, [
        h('div', { class: 'tessera-richtext__toolbar', role: 'toolbar', 'aria-label': 'Formatting' }, [
          ...allowed().marks.map((mark) => {
            const button = markButtons[mark]!
            return h(
              'button',
              {
                type: 'button',
                class: 'tessera-richtext__button',
                'aria-label': button.label,
                'aria-pressed': active.value.includes(mark),
                title: button.label,
                onMousedown: keepSelection,
                onClick: () => command(button.command),
              },
              button.text,
            )
          }),
          props.links
            ? h(
                'button',
                {
                  type: 'button',
                  class: 'tessera-richtext__button',
                  'aria-expanded': linkOpen.value,
                  onMousedown: keepSelection,
                  onClick: openLink,
                },
                'Link',
              )
            : null,
        ]),
        linkOpen.value
          ? h('div', { class: 'tessera-richtext__link' }, [
              h('input', {
                type: 'url',
                class: 'tessera-richtext__link-input',
                'aria-label': 'Link address',
                value: linkAddress.value,
                onInput: (event: Event) => (linkAddress.value = (event.target as HTMLInputElement).value),
                // preventDefault: otherwise the browser also runs Enter in the text area,
                // which has the focus again by then, and replaces the selected words with a line break.
                onKeydown: (event: KeyboardEvent) => {
                  if (event.key !== 'Enter' && event.key !== 'Escape') return
                  event.preventDefault()
                  applyLink(event.key === 'Enter' ? linkAddress.value.trim() : undefined)
                },
                onVnodeMounted: (vnode: VNode) => (vnode.el as HTMLInputElement).select(),
              }),
              h('button', { type: 'button', class: 'tessera-richtext__button', onClick: () => applyLink(linkAddress.value.trim()) }, 'Add link'),
              h('button', { type: 'button', class: 'tessera-richtext__button', onClick: () => applyLink('') }, 'Remove link'),
            ])
          : null,
        h('div', {
          ref: area,
          class: 'tessera-richtext__area',
          contenteditable: 'true',
          role: 'textbox',
          'aria-multiline': 'true',
          'aria-labelledby': props.labelledby,
          onFocus: () => document.execCommand('defaultParagraphSeparator', false, 'p'),
          onInput: read,
          onKeyup: updateActive,
          onMouseup: updateActive,
          // Pasted and dropped content loses its formatting: only the text goes in.
          onPaste: (event: ClipboardEvent) => {
            event.preventDefault()
            document.execCommand('insertText', false, event.clipboardData?.getData('text/plain') ?? '')
          },
          onDrop: (event: DragEvent) => event.preventDefault(),
        }),
      ])
  },
})
