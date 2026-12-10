// The shape of page JSON, the same as in core/page.go.
// These types describe a page that passed validation; they do not check anything themselves.

export interface Page {
  tessera: 1
  /** Name of the schema the page follows: "profile". */
  schema: string
  schemaVersion: number
  root: { slots: Record<string, Block[]> }
}

/** One block of a page. Called Node in core/page.go. */
export interface Block {
  /** Stable id: stays the same when the block moves or changes. */
  id: string
  /** Block type from the schema: "header". */
  type: string
  props?: Record<string, unknown>
  /** Named lists of child blocks, for blocks such as columns. */
  slots?: Record<string, Block[]>
}

/** Formatted text, stored as structure, never as HTML. See core/richtext.go. */
export type RichText = Paragraph[]

export interface Paragraph {
  type: 'paragraph'
  children: TextRun[]
}

/** A piece of text with optional marks ("bold", "italic") and an optional link. */
export interface TextRun {
  text: string
  marks?: string[]
  href?: string
}

/**
 * The block an issue path points into, or undefined for the page itself:
 * "root.slots.content[2].slots.left[0].props.heading" gives the block h8j1r4z7.
 */
export function blockAt(page: Page, path: string): Block | undefined {
  let slots: Record<string, Block[]> | undefined = page.root.slots
  let found: Block | undefined
  for (const [, slot, index] of path.matchAll(/\.slots\.([^.[\]]+)\[(\d+)\]/g)) {
    const block: Block | undefined = slots && Object.hasOwn(slots, slot!) ? slots[slot!]![Number(index)] : undefined
    if (!block) break
    found = block
    slots = block.slots
  }
  return found
}

/** The path of a block, in the form issue paths use: "root.slots.content[2].slots.left[0]". */
export function pathOf(page: Page, id: string): string | undefined {
  const search = (slots: Record<string, Block[]> | undefined, path: string): string | undefined => {
    for (const [slot, list] of Object.entries(slots ?? {})) {
      for (const [index, block] of list.entries()) {
        const here = `${path}.slots.${slot}[${index}]`
        if (block.id === id) return here
        const inside = search(block.slots, here)
        if (inside) return inside
      }
    }
    return undefined
  }
  return search(page.root.slots, 'root')
}
