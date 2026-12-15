import { defineComponent, h, nextTick, ref, watch, type PropType } from 'vue'
import type { Block } from '@thetessera/core'
import type { Editor } from './editor.js'
import { TesseraBlocks, type BlockComponents } from './TesseraBlocks.js'

/**
 * The page as visitors will see it, where a click on a block selects it:
 *
 *   <TesseraPreview :editor="editor" :components="components" />
 *
 * It draws editor.lastValid, so a page with problems is never drawn. The root
 * element of each block's component gets data-tessera-block="<id>", and the
 * selected one also data-tessera-selected: style them yourself, for example
 *
 *   [data-tessera-block] { cursor: pointer }
 *   [data-tessera-selected] { outline: 2px solid }
 *
 * A component with several root elements gets no marks, so it cannot be clicked.
 * Links in the preview do not open, so a click on one selects its block instead.
 */
export const TesseraPreview = defineComponent({
  name: 'TesseraPreview',
  props: {
    editor: { type: Object as PropType<Editor>, required: true },
    components: { type: Object as PropType<BlockComponents>, required: true },
    /** The slot of the page root to draw. */
    rootSlot: { type: String, default: 'content' },
  },
  setup(props) {
    const element = ref<HTMLElement>()

    const blockAttrs = (block: Block) => ({
      'data-tessera-block': block.id,
      'data-tessera-selected': props.editor.selected.value === block.id ? '' : undefined,
    })

    function onClick(event: MouseEvent) {
      const target = event.target as Element | null
      if (target?.closest('a')) event.preventDefault()
      // closest() finds the innermost block, so a click inside a column selects the block in it.
      const block = target?.closest<HTMLElement>('[data-tessera-block]')
      if (block?.dataset.tesseraBlock) props.editor.selected.value = block.dataset.tesseraBlock
    }

    // A block selected in the outline scrolls into view in the preview.
    watch(props.editor.selected, async (id) => {
      if (!id) return
      await nextTick()
      const block = element.value?.querySelector(`[data-tessera-block="${CSS.escape(id)}"]`)
      block?.scrollIntoView?.({ block: 'nearest' })
    })

    return () => {
      const page = props.editor.lastValid.value
      const blocks = page?.root.slots?.[props.rootSlot] ?? []
      return h('div', { ref: element, class: 'tessera-preview', onClick }, [
        h(TesseraBlocks, { blocks, components: props.components, blockAttrs }),
      ])
    }
  },
})
