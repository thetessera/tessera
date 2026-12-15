// Converts rich text between page JSON and the DOM of an editable element.
//
// Reading goes one way only: whatever the browser put into the element (typing,
// Cmd+B, a pasted page), only paragraphs, allowed marks and links come out.
// Everything else is dropped, so no HTML from outside ever reaches the page.

import type { Paragraph, RichText, TextRun } from '@thetessera/core'

/** Which HTML tag draws each mark. */
export const markTags: Record<string, string> = { bold: 'strong', italic: 'em' }

// Tags browsers produce for each mark: Cmd+B gives <b> in Chrome, <strong> elsewhere.
const tagMarks: Record<string, string> = { b: 'bold', strong: 'bold', i: 'italic', em: 'italic' }

// Elements whose content is not text a person wrote.
const skipped = new Set(['script', 'style', 'template', 'noscript', 'iframe', 'object', 'svg', 'math'])

export interface Allowed {
  /** Marks the schema allows, in the order they are stored. */
  marks: string[]
  links: boolean
}

/** Reads the element's content as rich text. undefined when there is no text at all. */
export function readRichText(root: Node, allowed: Allowed): RichText | undefined {
  const paragraphs: Paragraph[] = []
  let runs: TextRun[] = []

  const endParagraph = () => {
    const children = merge(runs)
    if (children.length > 0) paragraphs.push({ type: 'paragraph', children })
    runs = []
  }

  const walk = (node: Node, marks: string[], href: string | undefined) => {
    if (node.nodeType === Node.TEXT_NODE) {
      // Editable elements use no-break spaces to keep spaces visible; store plain ones.
      const text = (node.textContent ?? '').replace(/ /g, ' ')
      if (text) runs.push(run(text, marks, href))
      return
    }
    if (node.nodeType !== Node.ELEMENT_NODE) return
    const tag = (node as Element).tagName.toLowerCase()
    if (tag === 'br') return endParagraph()
    if (skipped.has(tag)) return

    const block = tag === 'p' || tag === 'div'
    if (block) endParagraph()
    const mark = Object.hasOwn(tagMarks, tag) ? tagMarks[tag] : undefined
    const inner =
      mark && allowed.marks.includes(mark) && !marks.includes(mark)
        ? allowed.marks.filter((m) => m === mark || marks.includes(m)) // keep the schema's order
        : marks
    const link = tag === 'a' && allowed.links ? ((node as Element).getAttribute('href') ?? undefined) : href
    for (const child of Array.from(node.childNodes)) walk(child, inner, link)
    if (block) endParagraph()
  }

  for (const child of Array.from(root.childNodes)) walk(child, [], undefined)
  endParagraph()
  return paragraphs.length > 0 ? paragraphs : undefined
}

/** Replaces the element's content with the rich text, built node by node (never from an HTML string). */
export function writeRichText(root: Element, value: RichText | undefined): void {
  const document = root.ownerDocument
  const paragraphs = (value ?? []).map((paragraph) => {
    const p = document.createElement('p')
    for (const item of paragraph.children) {
      let node: Node = document.createTextNode(item.text)
      for (const mark of item.marks ?? []) {
        if (!Object.hasOwn(markTags, mark)) continue
        const element = document.createElement(markTags[mark]!)
        element.append(node)
        node = element
      }
      if (item.href) {
        const a = document.createElement('a')
        a.setAttribute('href', item.href)
        a.append(node)
        node = a
      }
      p.append(node)
    }
    return p
  })
  // An empty editable element still needs a paragraph to put the cursor in.
  if (paragraphs.length === 0) {
    const p = document.createElement('p')
    p.append(document.createElement('br'))
    paragraphs.push(p)
  }
  root.replaceChildren(...paragraphs)
}

function run(text: string, marks: string[], href: string | undefined): TextRun {
  const result: TextRun = { text }
  if (marks.length > 0) result.marks = marks
  if (href !== undefined) result.href = href
  return result
}

// Joins neighbouring runs with the same marks and link: "ei" + "ght" is one run "eight".
function merge(runs: TextRun[]): TextRun[] {
  const merged: TextRun[] = []
  for (const item of runs) {
    const last = merged.at(-1)
    if (last && last.href === item.href && String(last.marks ?? []) === String(item.marks ?? [])) {
      last.text += item.text
    } else {
      merged.push({ ...item })
    }
  }
  return merged
}
