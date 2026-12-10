import { defineComponent, h, type PropType, type VNodeChild } from 'vue'
import type { RichText, TextRun } from '@tessera/core'

// Which HTML tag draws each mark. Marks not listed here are drawn as plain text.
const markTags: Record<string, string> = { bold: 'strong', italic: 'em' }

/**
 * Draws a richtext prop: <TesseraRichText :value="body" />
 *
 * It builds elements one by one and never uses v-html, so text from the page
 * is always shown as text: "<script>" appears on screen instead of running.
 */
export const TesseraRichText = defineComponent({
  name: 'TesseraRichText',
  props: {
    value: { type: Array as PropType<RichText>, required: true },
  },
  setup(props) {
    return () => props.value.map((paragraph) => h('p', paragraph.children.map(renderRun)))
  },
})

function renderRun(run: TextRun): VNodeChild {
  let node: VNodeChild = run.text
  for (const mark of run.marks ?? []) {
    const tag = Object.hasOwn(markTags, mark) ? markTags[mark] : undefined
    if (tag) node = h(tag, node)
  }
  // Links come from users: "ugc nofollow" tells search engines not to vouch for them.
  if (run.href) node = h('a', { href: run.href, rel: 'ugc nofollow noopener' }, node)
  return node
}
