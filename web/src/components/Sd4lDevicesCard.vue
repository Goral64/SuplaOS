<script setup>
import { computed, defineAsyncComponent, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, ApiError } from '../api'
import { ask } from './dialog'
import { runJob } from './jobs'

// Devices of the sd4l add-on: one YAML file of supla-device-linux each.
// The form comes with the YAML parser, loaded only when needed.
const Sd4lForm = defineAsyncComponent(() => import('./Sd4lForm.vue'))
const emit = defineEmits(['saved'])
const { t, locale } = useI18n()
const guide = computed(() => 'https://github.com/Goral64/SuplaOS/blob/main/docs/' + (locale.value === 'pl' ? 'pl/' : '') + 'sd4l.md')
const devices = ref(null)
const template = ref('')
const error = ref('')
// The device in the editor: {name, yaml, create}.
const editing = ref(null)
const newName = ref('')
const busy = ref(false)
const mode = ref('form')
const vars = ['SUPLA_SERVER', 'SUPLA_EMAIL', 'SUPLA_SECURITY_LEVEL', 'MQTT_HOST', 'MQTT_PORT', 'MQTT_USERNAME', 'MQTT_PASSWORD', 'MQTT_USE_SSL', 'MQTT_VERIFY_CA', 'SUPLAOS_HOSTNAME']

async function load() {
  try {
    const view = await api('GET', '/sd4l/devices')
    devices.value = view.devices
    template.value = view.template
    error.value = ''
  } catch (e) {
    error.value = e.message
  }
}
onMounted(load)

async function edit(name) {
  error.value = ''
  try {
    const d = await api('GET', `/sd4l/devices/${name}`)
    editing.value = { name, yaml: d.yaml, create: false, registered: !!devices.value?.find((x) => x.name === name)?.guid }
  } catch (e) {
    error.value = e.message
  }
}

function add() {
  const name = newName.value.trim()
  if (!name) return
  editing.value = { name, yaml: template.value, create: true, registered: false }
  newName.value = ''
}

async function save(force = false) {
  const e = editing.value
  busy.value = true
  error.value = ''
  try {
    const job = await runJob('PUT', `/sd4l/devices/${e.name}`, { yaml: e.yaml, create: e.create, force })
    if (job?.state === 'failed') {
      error.value = job.error
    } else {
      editing.value = null
      emit('saved')
    }
    await load()
  } catch (err) {
    if (err instanceof ApiError && err.status === 409 && err.data?.channels && !force) {
      busy.value = false
      if (await ask(t('sd4l.channelsChanged', { error: err.message }), { ok: t('sd4l.saveAnyway'), danger: true })) {
        return save(true)
      }
      return
    }
    error.value = err.message
  } finally {
    busy.value = false
  }
}

async function remove(d) {
  if (!(await ask(t('sd4l.confirmRemove', { name: d.title || d.name }), { ok: t('sd4l.remove'), danger: true }))) return
  error.value = ''
  try {
    const job = await runJob('DELETE', `/sd4l/devices/${d.name}`)
    if (job?.state === 'failed') error.value = job.error
    if (editing.value?.name === d.name) editing.value = null
    await load()
  } catch (e) {
    error.value = e.message
  }
}
</script>

<template>
  <div class="card">
    <div class="row">
      <h2 style="margin: 0">{{ $t('sd4l.title') }}</h2>
      <span class="spacer"></span>
      <button type="button" class="link" @click="load">{{ $t('sd4l.refresh') }}</button>
    </div>
    <p class="muted">{{ $t('sd4l.intro') }} <a :href="guide" target="_blank" rel="noopener">{{ $t('sd4l.guide') }}</a></p>
    <div v-if="error" class="alert error">{{ error }}</div>

    <p v-if="devices && !devices.length" class="muted">{{ $t('sd4l.none') }}</p>
    <div v-for="d in devices" :key="d.name" class="device">
      <div class="row">
        <strong>{{ d.title || d.name }}</strong>
        <code class="small">{{ d.name }}.yaml</code>
        <span v-if="d.error" class="badge bad">{{ $t('sd4l.invalid') }}</span>
        <span v-else class="muted small">{{ $t('sd4l.channels', { n: d.channels }) }}</span>
        <span class="spacer"></span>
        <span class="actions">
          <button type="button" :disabled="busy" @click="edit(d.name)">{{ $t('sd4l.edit') }}</button>
          <button type="button" class="danger" :disabled="busy" @click="remove(d)">{{ $t('sd4l.remove') }}</button>
        </span>
      </div>
      <div v-if="d.error" class="small error-text">{{ d.error }}</div>
      <div v-if="d.guid" class="muted small">GUID <code>{{ d.guid }}</code></div>
      <ul v-if="d.state?.length" class="state small">
        <li v-for="(l, i) in d.state" :key="i">{{ l }}</li>
      </ul>
    </div>

    <form v-if="editing" class="mt" @submit.prevent="save()">
      <h3 class="file">{{ editing.create ? $t('sd4l.newFile', { name: editing.name }) : `${editing.name}.yaml` }}</h3>
      <nav class="tabs">
        <a href="#" :class="{ 'router-link-active': mode === 'form' }" @click.prevent="mode = 'form'">{{ $t('sd4l.form') }}</a>
        <a href="#" :class="{ 'router-link-active': mode === 'yaml' }" @click.prevent="mode = 'yaml'">YAML</a>
      </nav>
      <Sd4lForm v-if="mode === 'form'" v-model="editing.yaml" :registered="editing.registered" :device="editing.name" />
      <div v-else class="field">
        <textarea id="sd4l-yaml" v-model="editing.yaml" rows="22" spellcheck="false" aria-label="YAML"></textarea>
        <div class="help">
          {{ $t('sd4l.vars') }} <code v-for="v in vars" :key="v" class="var">{{ '${' + v + '}' }}</code><br>
          {{ $t('sd4l.help') }}
        </div>
      </div>
      <div class="row">
        <button class="primary" :disabled="busy">{{ $t('sd4l.save') }}</button>
        <button type="button" :disabled="busy" @click="editing = null">{{ $t('common.cancel') }}</button>
      </div>
    </form>

    <form v-else class="row mt" style="align-items: flex-end" @submit.prevent="add">
      <div class="field" style="flex: 1; min-width: 200px; margin: 0">
        <label for="sd4l-name">{{ $t('sd4l.newName') }}</label>
        <input id="sd4l-name" v-model="newName" pattern="[a-z0-9][a-z0-9_\-]{0,31}" required autocomplete="off" placeholder="garage">
      </div>
      <button class="primary">{{ $t('sd4l.add') }}</button>
    </form>
  </div>
</template>

<style scoped>
.device { padding: .6rem 0; border-bottom: 1px solid var(--border); }
.device code { word-break: break-all; }
.state { margin: .3rem 0 0; padding-left: 1.2rem; color: var(--muted); }
.error-text { color: var(--danger); }
.var { margin-right: .3rem; }
.file { margin: 0 0 .5rem; font-size: 1rem; }
.actions { display: flex; gap: .5rem; }
textarea { white-space: pre; word-break: normal; overflow-wrap: normal; overflow-x: auto; }
</style>
