<script setup>
import { createValidator } from '@tessera/core'
import { TesseraBlocks } from '@tessera/vue'
import { computed, ref, shallowRef, watch } from 'vue'

import schema from '../schema.json'
import validPage from '../page.json'
import ProfileColumns from './blocks/ProfileColumns.vue'
import ProfileHeader from './blocks/ProfileHeader.vue'
import ProfileLinks from './blocks/ProfileLinks.vue'
import ProfileText from './blocks/ProfileText.vue'

// Which of our components draws each block type of the schema.
const components = { header: ProfileHeader, text: ProfileText, links: ProfileLinks, columns: ProfileColumns }

const broken = import.meta.glob('../invalid/*.json', { eager: true, import: 'default' })
const pageFile = (name) => broken[`../invalid/${name}.json`]

// The pages to try, in words a visitor understands.
const examples = [
  { id: 'valid', title: 'A valid profile', page: validPage },
  ...[
    ['javascript-url', 'A link that runs code'],
    ['image-host-not-allowed', 'An avatar from another site'],
    ['string-too-long', 'A name that is too long'],
    ['missing-required-prop', 'A header without a name'],
    ['header-not-first', 'A header that is not first'],
    ['duplicate-header', 'Two headers'],
    ['duplicate-id', 'Two blocks with the same id'],
    ['nested-columns', 'Columns inside columns'],
    ['unknown-block', 'A block the schema does not know'],
    ['unknown-prop', 'A field the schema does not know'],
  ].map(([id, title]) => ({ id, title, page: pageFile(id) })),
]

// The address keeps the chosen page: /#javascript-url opens that example.
const fromHash = () => examples.find((example) => `#${example.id}` === location.hash) ?? examples[0]
// shallowRef: the page is only read, so Vue does not need to watch inside it.
const selected = shallowRef(fromHash())
watch(selected, (example) => history.replaceState(null, '', `#${example.id}`))
const validator = shallowRef()
const loadError = ref('')

createValidator()
  .then((loaded) => (validator.value = loaded))
  .catch((error) => (loadError.value = error.message))

// Every page is checked before it is drawn, the way a server checks it before saving.
const issues = computed(() => validator.value?.validate(schema, selected.value.page) ?? [])
</script>

<template>
  <div class="layout">
    <aside class="panel">
      <img class="wordmark" src="/tessera-wordmark.svg" alt="Tessera" width="132" />
      <p class="intro">
        Pick a page. Tessera checks it against the profile schema and draws it only if nothing is wrong.
      </p>
      <ul class="examples">
        <li v-for="example in examples" :key="example.id">
          <button
            type="button"
            :aria-pressed="example === selected"
            :class="{ selected: example === selected }"
            @click="selected = example"
          >
            {{ example.title }}
          </button>
        </li>
      </ul>
    </aside>

    <main class="stage">
      <p v-if="loadError" class="status">The validator did not load: {{ loadError }}</p>
      <p v-else-if="!validator" class="status">Loading the validator…</p>

      <article v-else-if="issues.length === 0" class="sheet">
        <TesseraBlocks :blocks="selected.page.root.slots.content" :components="components" />
      </article>

      <section v-else class="rejected" aria-live="polite">
        <h2>This page was not drawn</h2>
        <p>
          {{ issues.length === 1 ? 'One problem' : `${issues.length} problems` }} found. A server
          would refuse to save it, so nobody would ever see it.
        </p>
        <ol>
          <li v-for="issue in issues" :key="issue.path + issue.code">
            <p class="message">{{ issue.message }}</p>
            <code>{{ issue.path }}</code>
          </li>
        </ol>
      </section>
    </main>
  </div>
</template>
