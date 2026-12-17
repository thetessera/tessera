// Changes to a page, written as data:
//
//   page = apply(page, { op: 'move', id: 'p2x8v5n1', to: { slot: 'content' }, index: 0 })
//
// The editor, AI and undo all speak this one language. An operation only changes
// the page's shape; whether the result is allowed is the validator's job.

import type { Block, Page } from './page.js'

/** A list of blocks: a slot of the page root, or a slot of a block when parent is its id. */
export interface SlotRef {
  parent?: string
  slot: string
}

export type Operation =
  /** Put a new block into a slot at a position. */
  | { op: 'insert'; to: SlotRef; index: number; block: Block }
  /** Take a block out, with everything inside it. */
  | { op: 'remove'; id: string }
  /** Put an existing block somewhere else. index counts after the block is taken out. */
  | { op: 'move'; id: string; to: SlotRef; index: number }
  /** Change some props of a block. A prop set to null or undefined is removed (JSON has no undefined). */
  | { op: 'update'; id: string; props: Record<string, unknown> }

/** The operation does not fit the page: an id that is not there, a position out of range. */
export class OperationError extends Error {
  override name = 'OperationError'
}

/** Returns a new page with the operation applied. The page passed in is not changed. */
export function apply(page: Page, operation: Operation): Page {
  const next = structuredClone(page)
  switch (operation.op) {
    case 'insert': {
      if (find(next, operation.block.id)) throw new OperationError(`block ${operation.block.id} already exists`)
      insertAt(slotList(next, operation.to), operation.index, structuredClone(operation.block))
      break
    }
    case 'remove': {
      const { list, index } = located(next, operation.id)
      list.splice(index, 1)
      break
    }
    case 'move': {
      const { list, index } = located(next, operation.id)
      const [block] = list.splice(index, 1) as [Block]
      if (operation.to.parent !== undefined && (operation.to.parent === block.id || find(block, operation.to.parent))) {
        throw new OperationError(`block ${block.id} cannot move inside itself`)
      }
      insertAt(slotList(next, operation.to), operation.index, block)
      break
    }
    case 'update': {
      const { list, index } = located(next, operation.id)
      const block = list[index]!
      const props = { ...block.props }
      for (const [name, value] of Object.entries(operation.props)) {
        if (value === undefined || value === null) delete props[name]
        else props[name] = structuredClone(value)
      }
      block.props = props
      break
    }
  }
  return next
}

/** A fresh block id: 8 random letters and digits, like the ids in the examples. */
export function newId(): string {
  const alphabet = 'abcdefghijklmnopqrstuvwxyz0123456789'
  const bytes = crypto.getRandomValues(new Uint8Array(8))
  return Array.from(bytes, (byte) => alphabet[byte % alphabet.length]).join('')
}

// Where a block is: the list that holds it and its position there.
interface Location {
  list: Block[]
  index: number
}

// Searches every slot, at every depth. `from` is the page or a block.
function find(from: Page | Block, id: string): Location | undefined {
  const slots = 'root' in from ? from.root.slots : (from.slots ?? {})
  for (const list of Object.values(slots)) {
    for (const [index, block] of list.entries()) {
      if (block.id === id) return { list, index }
      const inside = find(block, id)
      if (inside) return inside
    }
  }
  return undefined
}

function located(page: Page, id: string): Location {
  const location = find(page, id)
  if (!location) throw new OperationError(`no block ${id}`)
  return location
}

// The list behind a SlotRef. A slot that is still empty is created.
function slotList(page: Page, ref: SlotRef): Block[] {
  let slots: Record<string, Block[]>
  if (ref.parent === undefined) {
    slots = page.root.slots
  } else {
    const { list, index } = located(page, ref.parent)
    const parent = list[index]!
    slots = parent.slots ??= {}
  }
  if (!Object.hasOwn(slots, ref.slot)) slots[ref.slot] = []
  return slots[ref.slot]!
}

function insertAt(list: Block[], index: number, block: Block): void {
  if (!Number.isInteger(index) || index < 0 || index > list.length) {
    throw new OperationError(`position ${index} is outside 0..${list.length}`)
  }
  list.splice(index, 0, block)
}
