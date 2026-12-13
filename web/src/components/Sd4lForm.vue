<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { isMap, isSeq, parseDocument } from 'yaml'
import { api } from '../api'
import { localError } from '../errors'
import { ask } from './dialog'
import {
  channelTypes, commonFields, fieldValue, isOldMqttSection, keyValue, mqttSection, newChannel, otherKeys, parserTypes, sourceTypes,
} from './sd4l'

// A form over the YAML of one sd4l device. Every change is made in the
// parsed document, so comments and keys the form doesn't know stay.
const props = defineProps({ modelValue: { type: String, required: true }, registered: Boolean, device: { type: String, default: '' } })
const emit = defineEmits(['update:modelValue'])
const { t, te } = useI18n()
const addType = ref('ThermometerParsed')
// Channels with their rarely used settings shown; set ones show anyway.
const open = ref({})
const fields = (ch, more) =>
  [...commonFields, ...channelTypes[ch.type].fields.filter((f) => more || !f.more || ch[f.key] !== undefined)]

const parsed = computed(() => {
  const doc = parseDocument(props.modelValue)
  if (doc.errors.length) return { error: doc.errors[0].message }
  const js = doc.toJS() || {}
  return { js, channels: Array.isArray(js.channels) ? js.channels : [] }
})

// Supla knows channels by their numbers: each channel gets channel_number
// (its place in the list, as sd4l numbers it without one) before the
// first change, so removing a channel doesn't move the others.
function fixNumbers(doc) {
  const seq = doc.get('channels')
  if (!isSeq(seq)) return
  const used = new Set(seq.items.filter((m) => isMap(m) && m.has('channel_number')).map((m) => Number(m.get('channel_number'))))
  seq.items.forEach((m, i) => {
    if (!isMap(m) || m.has('channel_number')) return
    let n = i
    while (used.has(n)) n++
    used.add(n)
    const at = m.items.findIndex((p) => p.key?.value === 'type') + 1
    m.items.splice(at, 0, doc.createPair('channel_number', n))
  })
}

const nextNumber = (channels) => Math.max(-1, ...channels.map((c, i) => Number(c?.channel_number ?? i))) + 1

function change(fn) {
  const doc = parseDocument(props.modelValue)
  if (doc.errors.length) return
  fixNumbers(doc)
  fn(doc)
  // A channel reading MQTT needs the broker of the add-on.
  const channels = doc.toJS()?.channels || []
  if (!doc.has('mqtt') && channels.some((c) => c?.source?.type === 'MQTT')) {
    doc.set('mqtt', doc.createNode(mqttSection))
  } else if (isOldMqttSection(doc.toJS()?.mqtt)) {
    doc.set('mqtt', doc.createNode(mqttSection))
  }
  emit('update:modelValue', doc.toString({ lineWidth: 0 }))
}

function set(path, value) {
  change((doc) => (value === undefined ? doc.deleteIn(path) : doc.setIn(path, value)))
}

const label = (group, key) => (te(`sd4l.${group}.${key}`) ? t(`sd4l.${group}.${key}`) : key)

// source/parser of a channel: own (a map with type), shared (a name, or
// use: name) or none.
function part(ch, key) {
  const v = ch[key]
  if (v === undefined) return { kind: 'none' }
  if (typeof v === 'string') return { kind: 'shared', name: v }
  if (v && typeof v === 'object' && v.use) return { kind: 'shared', name: v.use }
  return { kind: 'own', value: v || {} }
}

function setSourceType(i, type) {
  change((doc) => {
    const old = doc.getIn(['channels', i, 'source'])
    const keep = isMap(old) ? old.toJSON() : {}
    const next = { type }
    for (const f of sourceTypes[type]) if (keep[f.key] !== undefined) next[f.key] = keep[f.key]
    for (const f of sourceTypes[type]) if (f.required && next[f.key] === undefined) next[f.key] = ''
    doc.setIn(['channels', i, 'source'], doc.createNode(next))
  })
}

function setStateSource(i, on) {
  change((doc) => {
    if (on) {
      doc.setIn(['channels', i, 'state'], 0)
      doc.setIn(['channels', i, 'source'], doc.createNode({ type: 'Cmd', command: 'echo 0' }))
      doc.setIn(['channels', i, 'parser'], doc.createNode({ type: 'Simple' }))
    } else {
      for (const k of ['state', 'source', 'parser']) doc.deleteIn(['channels', i, k])
    }
  })
}

function addChannel() {
  change((doc) => {
    const seq = doc.get('channels')
    const ch = newChannel(addType.value, nextNumber(doc.toJS()?.channels || []))
    if (isSeq(seq)) seq.add(doc.createNode(ch))
    else doc.set('channels', doc.createNode([ch]))
  })
}

async function removeChannel(i, n) {
  const text = t('sd4l.removeChannel', { n }) + (props.registered ? ' ' + t('sd4l.removeRegistered', { n }) : '')
  if (!(await ask(text, { ok: t('sd4l.remove'), danger: true }))) return
  results.value = {}
  change((doc) => doc.deleteIn(['channels', i]))
}

const numberOf = (ch, i) => ch?.channel_number ?? i

const scalar = (v) => v ?? ''

// Check of a channel: its source runs in the container of the add-on and
// the values are read as the device reads them.
const results = ref({})
const multiplierKey = { temperature: 'multiplier_temp', humidity: 'multiplier_humi' }

async function check(i, ch) {
  const t = channelTypes[ch.type]
  const keys = t.values.filter((v) => ch[v] !== undefined).map((v) => {
    const m = Number(ch[ch.type === 'ThermHygroMeterParsed' ? multiplierKey[v] : 'multiplier'])
    return { name: v, key: ch[v], multiplier: ch.type !== 'CmdRelay' && Number.isFinite(m) && m !== 0 ? m : null }
  })
  results.value[i] = { busy: true }
  try {
    const res = await api('POST', '/sd4l/check', { device: props.device, source: ch.source, parser: ch.parser, keys })
    results.value[i] = { ...res, error: res.error && localError(res.error) }
  } catch (e) {
    results.value[i] = { error: e.message }
  }
}

const number = (v) => String(Number(v.toPrecision(10)))
</script>

<template>
  <div v-if="parsed.error" class="alert error">{{ $t('sd4l.formYamlError', { error: parsed.error }) }}</div>
  <div v-else class="sd4l-form">
    <div class="field">
      <label for="sd4l-title">{{ $t('sd4l.deviceName') }}</label>
      <input id="sd4l-title" :value="scalar(parsed.js.name)" @change="set(['name'], fieldValue({ kind: 'text' }, $event.target.value))">
    </div>

    <div v-for="(ch, i) in parsed.channels" :key="i" class="channel">
      <div class="row">
        <strong>{{ $t('sd4l.channel', { n: numberOf(ch, i) }) }}: {{ label('type', ch?.type) }}</strong>
        <code class="small muted">{{ ch?.type }}</code>
        <span class="spacer"></span>
        <button type="button" class="link small danger" @click="removeChannel(i, numberOf(ch, i))">{{ $t('sd4l.remove') }}</button>
      </div>

      <p v-if="!channelTypes[ch?.type]" class="muted small">{{ $t('sd4l.yamlOnly') }}</p>
      <template v-else>
        <div class="grid">
          <div v-for="f in fields(ch, open[i])" :key="f.key" class="field">
            <label :for="`ch${i}-${f.key}`">{{ label('field', f.key) }}</label>
            <select v-if="f.kind === 'select'" :id="`ch${i}-${f.key}`" :value="scalar(ch[f.key]) === '' ? '' : String(ch[f.key])"
              @change="set(['channels', i, f.key], fieldValue(f, $event.target.value))">
              <option value="">{{ $t('sd4l.default') }}</option>
              <option v-for="c in f.choices" :key="c" :value="c">{{ f.labels ? label(f.labels, c) : c }}</option>
            </select>
            <input v-else :id="`ch${i}-${f.key}`" :value="scalar(ch[f.key])" :inputmode="f.kind === 'number' ? 'decimal' : undefined"
              @change="set(['channels', i, f.key], fieldValue(f, $event.target.value))">
          </div>
        </div>

        <button v-if="channelTypes[ch.type].fields.some((f) => f.more)" type="button" class="link small"
          @click="open[i] = !open[i]">{{ $t('sd4l.more') }} {{ open[i] ? '▴' : '▾' }}</button>

        <label v-if="channelTypes[ch.type].parsed === 'optional'" class="check">
          <input type="checkbox" :checked="ch.source !== undefined" @change="setStateSource(i, $event.target.checked)">
          {{ $t('sd4l.stateFromSource') }}
        </label>

        <template v-if="channelTypes[ch.type].parsed === true || ch.source !== undefined">
          <div class="sub">
            <h4>{{ $t('sd4l.source') }}</h4>
            <p v-if="part(ch, 'source').kind === 'shared'" class="muted small">{{ $t('sd4l.shared', { name: part(ch, 'source').name }) }}</p>
            <div v-else class="grid">
              <div class="field">
                <label :for="`ch${i}-src`">{{ $t('sd4l.sourceKind') }}</label>
                <select :id="`ch${i}-src`" :value="part(ch, 'source').value?.type" @change="setSourceType(i, $event.target.value)">
                  <option v-for="(_, st) in sourceTypes" :key="st" :value="st">{{ label('sourceType', st) }}</option>
                </select>
              </div>
              <div v-for="f in sourceTypes[part(ch, 'source').value?.type] || []" :key="f.key" class="field" :class="{ wide: f.kind === 'text' }">
                <label :for="`ch${i}-src-${f.key}`">{{ label('field', f.key) }}</label>
                <input :id="`ch${i}-src-${f.key}`" :value="scalar(part(ch, 'source').value[f.key])" :required="f.required" spellcheck="false"
                  :class="{ mono: f.kind === 'text' }" @change="set(['channels', i, 'source', f.key], fieldValue(f, $event.target.value))">
              </div>
            </div>
          </div>

          <div class="sub">
            <h4>{{ $t('sd4l.parser') }}</h4>
            <p v-if="part(ch, 'parser').kind === 'shared'" class="muted small">{{ $t('sd4l.shared', { name: part(ch, 'parser').name }) }}</p>
            <div v-else class="grid">
              <div class="field">
                <label :for="`ch${i}-prs`">{{ $t('sd4l.parserKind') }}</label>
                <select :id="`ch${i}-prs`" :value="part(ch, 'parser').value?.type" @change="set(['channels', i, 'parser', 'type'], $event.target.value)">
                  <option v-for="p in parserTypes" :key="p" :value="p">{{ label('parserType', p) }}</option>
                </select>
              </div>
              <div class="field">
                <label :for="`ch${i}-prs-refresh`">{{ label('field', 'refresh_time_ms') }}</label>
                <input :id="`ch${i}-prs-refresh`" :value="scalar(part(ch, 'parser').value?.refresh_time_ms)" inputmode="numeric"
                  @change="set(['channels', i, 'parser', 'refresh_time_ms'], fieldValue({ kind: 'number' }, $event.target.value))">
              </div>
            </div>
            <div class="grid">
              <div v-for="v in channelTypes[ch.type].values" :key="v" class="field">
                <label :for="`ch${i}-v-${v}`">{{ label('field', v) }}</label>
                <input :id="`ch${i}-v-${v}`" :value="scalar(ch[v])" class="mono" spellcheck="false"
                  @change="set(['channels', i, v], $event.target.value.trim() === '' ? undefined : keyValue($event.target.value))">
              </div>
            </div>
            <p class="muted small">{{ part(ch, 'parser').value?.type === 'Json' ? $t('sd4l.jsonKey') : $t('sd4l.simpleKey') }}</p>
            <template v-if="part(ch, 'source').kind === 'own' && part(ch, 'parser').kind === 'own'">
              <button type="button" :disabled="results[i]?.busy" @click="check(i, ch)">
                {{ results[i]?.busy ? $t('sd4l.checking') : $t('sd4l.check') }}
              </button>
              <div v-if="results[i] && !results[i].busy" class="result">
                <div v-if="results[i].error" class="alert error small">{{ results[i].error }}</div>
                <ul v-if="results[i].values?.length" class="values">
                  <li v-for="v in results[i].values" :key="v.name">
                    {{ label('field', v.name) }} <code>{{ v.key }}</code>:
                    <strong v-if="v.value !== undefined && v.value !== null">{{ number(v.value) }}</strong>
                    <span v-else class="bad">{{ localError(v.error) }}</span>
                  </li>
                </ul>
                <details v-if="results[i].output !== undefined">
                  <summary class="small muted">{{ $t('sd4l.output') }}</summary>
                  <pre class="log small">{{ (results[i].output || $t('sd4l.noOutput')) + (results[i].truncated ? '\n…' : '') }}</pre>
                </details>
              </div>
            </template>
          </div>
        </template>

        <p v-if="otherKeys(ch).length" class="muted small">{{ $t('sd4l.otherKeys', { keys: otherKeys(ch).join(', ') }) }}</p>
      </template>
    </div>

    <div class="row mt" style="align-items: flex-end">
      <div class="field" style="flex: 1; min-width: 200px; margin: 0">
        <label for="sd4l-add-type">{{ $t('sd4l.newChannel') }}</label>
        <select id="sd4l-add-type" v-model="addType">
          <option v-for="(_, type) in channelTypes" :key="type" :value="type">{{ label('type', type) }}</option>
        </select>
      </div>
      <button type="button" @click="addChannel">{{ $t('sd4l.addChannel') }}</button>
    </div>
    <p class="muted small">{{ $t('sd4l.appendOnly') }}</p>
  </div>
</template>

<style scoped>
.channel { border: 1px solid var(--border); border-radius: 8px; padding: .7rem .9rem; margin-bottom: .8rem; }
.grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(12rem, 1fr)); gap: 0 .8rem; }
.grid .wide { grid-column: 1 / -1; }
.sub { margin-top: .4rem; }
.sub h4 { margin: .4rem 0 .3rem; font-size: .9rem; }
.mono { font-family: monospace; }
.check { display: flex; gap: .4rem; align-items: center; margin: .3rem 0; }
.check input { width: auto; }
button.link.danger { color: var(--danger); }
.result { margin-top: .5rem; }
.values { margin: .3rem 0; padding-left: 1.2rem; }
.bad { color: var(--danger); }
.result pre { max-height: 14rem; overflow: auto; white-space: pre-wrap; }
</style>
