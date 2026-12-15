import { createCommentVNode, defineComponent, h, type Component, type PropType, type VNode } from 'vue'
import type { Block } from '@thetessera/core'

/** Which Vue component draws each block type: { header: ProfileHeader, ... }. */
export type BlockComponents = Record<string, Component>

/** Extra attributes for the root element of each block's component, such as data-* marks. */
export type BlockAttrs = (block: Block) => Record<string, unknown>

/**
 * Draws a list of blocks with the components you give it:
 *
 *   <TesseraBlocks :blocks="page.root.slots.content" :components="{ header: ProfileHeader }" />
 *
 * Each component gets the block's props as its own props. Child blocks arrive
 * as Vue slots with the same names: a columns block with slots "left" and "right"
 * draws them with <slot name="left" /> and <slot name="right" />.
 *
 * It does not validate: pass only pages that passed validation when they were saved.
 */
export const TesseraBlocks = defineComponent({
  name: 'TesseraBlocks',
  props: {
    blocks: { type: Array as PropType<Block[]>, required: true },
    components: { type: Object as PropType<BlockComponents>, required: true },
    blockAttrs: { type: Function as PropType<BlockAttrs>, default: undefined },
  },
  setup(props) {
    return () => renderBlocks(props.blocks, props.components, props.blockAttrs)
  },
})

function renderBlocks(blocks: Block[], components: BlockComponents, attrs?: BlockAttrs): VNode[] {
  return blocks.map((block) => renderBlock(block, components, attrs))
}

function renderBlock(block: Block, components: BlockComponents, attrs?: BlockAttrs): VNode {
  // Own properties only: a block type such as "constructor" must not find Object's methods.
  const component = Object.hasOwn(components, block.type) ? components[block.type] : undefined
  if (!component) {
    console.warn(`[tessera] no component for block type "${block.type}", block ${block.id} is skipped`)
    return createCommentVNode(`tessera: no component for "${block.type}"`)
  }

  const slots: Record<string, () => VNode[]> = {}
  for (const [name, children] of Object.entries(block.slots ?? {})) {
    slots[name] = () => renderBlocks(children, components, attrs)
  }

  // The key lets Vue keep a block's component when blocks are reordered, instead of rebuilding it.
  return h(component, { ...block.props, ...attrs?.(block), key: block.id }, slots)
}
