import {
  apply,
  blockAt,
  pathOf,
  createValidator,
  type Issue,
  type Operation,
  type Page,
  type Schema,
  type Validator,
} from '@thetessera/core'
import { computed, readonly, ref, shallowRef, watch, type ComputedRef, type Ref } from 'vue'

/**
 * The state of one editing session, shared by the editor panels:
 *
 *   const editor = useEditor({ schema, page })
 *   <TesseraOutline :editor="editor" />          the blocks: add, move, remove, select
 *   <TesseraFields :editor="editor" />           the fields of the selected block
 *   <TesseraBlocks :blocks="editor.lastValid.value.root.slots.content" ... />  the preview
 *
 * Panels only show this state and send it operations, so undo covers every change,
 * wherever it was made.
 */
export interface Editor {
  schema: Schema
  /** The page as it is now. Change it with change(), not directly. */
  page: Readonly<Ref<Page>>
  /** The id of the block being edited. */
  selected: Ref<string | undefined>
  /** The last version of the page without problems; undefined until the first check. */
  lastValid: Readonly<Ref<Page | undefined>>
  /** Every problem of the current page; empty until the validator has loaded. */
  issues: ComputedRef<Issue[]>
  /** The validator has loaded and the page has no problems: safe to save. */
  valid: ComputedRef<boolean>
  /** The validator could not load: the message, or "" while all is well. */
  loadError: Readonly<Ref<string>>
  canUndo: ComputedRef<boolean>
  change(operation: Operation): void
  undo(): void
  /** The problems of one block, not counting those of blocks inside it. */
  issuesOfBlock(id: string): Issue[]
  /** The problems at a path or inside it: "root.slots.content[0].props.avatar". */
  issuesAt(path: string): Issue[]
}

export function useEditor(options: { schema: Schema; page: Page }): Editor {
  const { schema } = options
  const page = shallowRef(options.page)
  const selected = ref<string>()
  const lastValid = shallowRef<Page>()
  const loadError = ref('')

  const validator = shallowRef<Validator>()
  createValidator()
    .then((loaded) => (validator.value = loaded))
    .catch((error: Error) => (loadError.value = error.message))

  const issues = computed(() => validator.value?.validate(schema, page.value) ?? [])
  const valid = computed(() => validator.value !== undefined && issues.value.length === 0)
  watch(valid, (isValid) => isValid && (lastValid.value = page.value), { immediate: true })
  watch(page, () => valid.value && (lastValid.value = page.value))

  const byBlock = computed(() => {
    const map = new Map<string, Issue[]>()
    for (const issue of issues.value) {
      const id = blockAt(page.value, issue.path)?.id ?? ''
      map.set(id, [...(map.get(id) ?? []), issue])
    }
    return map
  })

  // Pages before each change, newest last. Typing into one field is one step, not one per key.
  const history = shallowRef<Page[]>([])
  let lastField = ''

  function change(operation: Operation) {
    const field = operation.op === 'update' ? `${operation.id}:${Object.keys(operation.props).join()}` : ''
    if (!field || field !== lastField) history.value = [...history.value, page.value]
    lastField = field
    page.value = apply(page.value, operation)

    if (operation.op === 'insert') selected.value = operation.block.id
    if (operation.op === 'remove' && selected.value && pathOf(page.value, selected.value) === undefined) selected.value = undefined
  }

  function undo() {
    const previous = history.value.at(-1)
    if (!previous) return
    history.value = history.value.slice(0, -1)
    lastField = ''
    page.value = previous
  }

  return {
    schema,
    page, // read-only by type: a Vue readonly() proxy would break structuredClone in apply()
    selected,
    lastValid,
    issues,
    valid,
    loadError: readonly(loadError),
    canUndo: computed(() => history.value.length > 0),
    change,
    undo,
    issuesOfBlock: (id) => byBlock.value.get(id) ?? [],
    issuesAt: (path) =>
      issues.value.filter(
        (issue) => issue.path === path || issue.path.startsWith(`${path}.`) || issue.path.startsWith(`${path}[`),
      ),
  }
}
