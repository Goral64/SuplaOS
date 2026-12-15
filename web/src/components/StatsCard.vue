<script setup>
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '../api'
import { ask } from './dialog'

// Anonymous reports: off until the owner turns them on.
const { t, locale } = useI18n()
const stats = ref(null)
const shown = ref(false)
const error = ref('')
const busy = ref(false)
const help = computed(() => 'https://github.com/Goral64/SuplaOS/blob/main/docs/' +
  (locale.value === 'pl' ? 'pl/' : '') + 'reports.md')

onMounted(async () => {
  stats.value = await api('GET', '/stats')
})

async function save(body) {
  busy.value = true
  error.value = ''
  try {
    stats.value = await api('PUT', '/stats', body)
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}

async function newId() {
  if (await ask(t('stats.newIdConfirm'))) save({ on: stats.value.on, newId: true })
}
</script>

<template>
  <div v-if="stats" class="card">
    <h2>{{ $t('stats.title') }}</h2>
    <p>{{ $t('stats.intro') }} <a :href="help" target="_blank" rel="noopener">{{ $t('stats.more') }}</a></p>
    <div v-if="error" class="alert error">{{ error }}</div>
    <label class="check"><input type="checkbox" :checked="stats.on" :disabled="busy" @change="save({ on: $event.target.checked })"> {{ $t('stats.on') }}</label>
    <div class="row mt">
      <button @click="shown = !shown">{{ shown ? $t('stats.hide') : $t('stats.show') }}</button>
      <button :disabled="busy" @click="newId">{{ $t('stats.newId') }}</button>
    </div>
    <pre v-if="shown" class="log">{{ stats.preview }}</pre>
  </div>
</template>
