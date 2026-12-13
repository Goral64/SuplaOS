// Channel types of supla-device-linux (v26.9.2) the form of the sd4l
// add-on knows. sd4l refuses keys it doesn't know, so the form sets only
// these; other keys stay as they are in the file and are edited in YAML.
//
// values: keys read from the parser (a line of Simple, a key of Json),
// fields: other settings. kind: number, text, select (choices); more: shown
// on request.

const mult = { key: 'multiplier', kind: 'number' }

const gp = [
  mult,
  { key: 'default_value_precision', kind: 'select', choices: ['0', '1', '2', '3', '4'] },
  { more: true, key: 'default_unit_before_value', kind: 'text' },
  { key: 'default_unit_after_value', kind: 'text' },
  { more: true, key: 'default_value_multiplier', kind: 'number' },
  { more: true, key: 'default_value_divider', kind: 'number' },
  { more: true, key: 'default_value_added', kind: 'number' },
]

const initialState = { key: 'initial_state', kind: 'select', choices: ['off', 'on', 'restore'] }

export const binaryFunctions = [
  'binary', 'opening_door', 'opening_window', 'opening_gate', 'opening_gateway', 'opening_garag_edoor',
  'opening_roller_shutter', 'opening_roof_window', 'motion', 'flood', 'no_liquid', 'mail', 'hotel_card',
  'alarm_armament', 'container_level',
]

export const counterFunctions = [
  'electricity_meter', 'energy_meter', 'gas_meter', 'water_meter', 'heat_meter', 'events', 'seconds',
]

export const channelTypes = {
  ThermometerParsed: { parsed: true, values: ['temperature'], fields: [mult] },
  ThermHygroMeterParsed: {
    parsed: true,
    values: ['temperature', 'humidity'],
    fields: [{ key: 'multiplier_temp', kind: 'number' }, { key: 'multiplier_humi', kind: 'number' }],
  },
  HumidityParsed: { parsed: true, values: ['humidity'], fields: [mult] },
  PressureParsed: { parsed: true, values: ['pressure'], fields: [mult] },
  WindParsed: { parsed: true, values: ['wind'], fields: [mult] },
  RainParsed: { parsed: true, values: ['rain'], fields: [mult] },
  WeightParsed: { parsed: true, values: ['weight'], fields: [mult] },
  DistanceParsed: { parsed: true, values: ['distance'], fields: [mult] },
  ContainerParsed: { parsed: true, values: ['level'], fields: [mult] },
  GeneralPurposeMeasurementParsed: { parsed: true, values: ['value'], fields: gp },
  GeneralPurposeMeterParsed: { parsed: true, values: ['value'], fields: gp },
  ImpulseCounterParsed: {
    parsed: true,
    values: ['counter'],
    fields: [
      mult,
      { key: 'default_impulses_per_unit', kind: 'number' },
      { key: 'default_function', kind: 'select', choices: counterFunctions, labels: 'counterFunction' },
    ],
  },
  BinaryParsed: {
    parsed: true,
    values: ['state'],
    fields: [
      { key: 'default_function', kind: 'select', choices: binaryFunctions, labels: 'binaryFunction' },
      { key: 'timeout_s', kind: 'number' },
    ],
  },
  VirtualRelay: { parsed: false, values: [], fields: [initialState] },
  // The state of CmdRelay may come from a source, as for BinaryParsed.
  CmdRelay: {
    parsed: 'optional',
    values: ['state'],
    fields: [{ key: 'cmd_on', kind: 'text' }, { key: 'cmd_off', kind: 'text' }, initialState],
  },
}

// Keys every channel may have.
export const commonFields = [{ key: 'initial_caption', kind: 'text' }]
const commonKeys = ['type', 'name', 'source', 'parser', 'initial_caption', 'channel_number', 'icon_id']

export const sourceTypes = {
  Cmd: [{ key: 'command', kind: 'text', required: true }],
  File: [{ key: 'file', kind: 'text', required: true }, { key: 'expiration_time_sec', kind: 'number' }],
  MQTT: [{ key: 'state_topic', kind: 'text', required: true }, { key: 'expiration_time_sec', kind: 'number' }],
  HTTP: [
    { key: 'url', kind: 'text', required: true },
    { key: 'refresh_time_ms', kind: 'number' },
    { key: 'timeout_ms', kind: 'number' },
    { key: 'expiration_time_sec', kind: 'number' },
  ],
}

export const parserTypes = ['Simple', 'Json']

// newChannel is what a channel of the type starts with, under a number
// no channel had: a removed one may still be in Supla Cloud.
export function newChannel(type, number) {
  const t = channelTypes[type]
  const ch = { type, channel_number: number }
  if (t.parsed === true) {
    t.values.forEach((v, i) => { ch[v] = i })
    ch.source = { type: 'Cmd', command: 'echo 0' }
    ch.parser = { type: 'Simple' }
  } else if (type === 'CmdRelay') {
    ch.cmd_on = 'echo on'
    ch.cmd_off = 'echo off'
  }
  return ch
}

// otherKeys are the keys of a channel the form doesn't show.
export function otherKeys(ch) {
  const t = channelTypes[ch.type]
  if (!t) return []
  const known = new Set([...commonKeys, ...t.values, ...t.fields.map((f) => f.key)])
  return Object.keys(ch).filter((k) => !known.has(k))
}

// keyValue is what a value key in the form becomes in YAML: a line number
// for Simple, a key or a JSON pointer for Json.
export function keyValue(text) {
  const s = String(text).trim()
  return /^\d+$/.test(s) ? Number(s) : s
}

export function fieldValue(field, text) {
  const s = String(text ?? '').trim()
  if (s === '') return undefined
  if (field.kind === 'number' || (field.kind === 'select' && /^\d+$/.test(s) && field.choices?.every((c) => /^\d+$/.test(c)))) {
    const n = Number(s)
    return Number.isNaN(n) ? s : n
  }
  return s
}

// The MQTT broker of the add-on, added when a channel reads MQTT.
export const mqttSection = {
  host: '${MQTT_HOST}',
  port: '${MQTT_PORT}',
  username: '${MQTT_USERNAME}',
  password: '${MQTT_PASSWORD}',
  use_ssl: '${MQTT_USE_SSL}',
  verify_ca: '${MQTT_VERIFY_CA}',
}

// The section the form added before the add-on had MQTT encryption: it
// gets the new one.
export const isOldMqttSection = (m) =>
  JSON.stringify(m) === JSON.stringify({ ...mqttSection, use_ssl: false, verify_ca: undefined })
