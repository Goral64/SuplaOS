# Supla Device for Linux

[Po polsku](pl/sd4l.md)

The add-on runs [supla-device-linux](https://github.com/SUPLA/supla-device/tree/main/extras/examples/linux)
and lets you make your own Supla devices out of anything a command, a file,
MQTT or HTTP can read: the processor temperature, a ping to the router, the
disk usage, the weather from the internet, a value another program sends
over MQTT. Each device shows up in Supla on its own, with its channels.

## Installing

Add-ons, Supla Device for Linux, Install. The e-mail of the Supla account is
enough. With Supla on the same device the add-on connects to it by itself
(inside SuplaOS, without a certificate check, the traffic doesn't leave the
device). Without it the server of the account is needed too, e.g.
`svr12.supla.org`. With the Mosquitto add-on the MQTT broker is set by
itself as well.

Like any new Supla device, a new device of this add-on registers only when
registration of devices is on in Supla Cloud.

On the first start there is an example device with the processor
temperature and the load. It can be changed or removed.

## Devices

The Devices card on the add-on page shows all devices: name, file, number
of channels, GUID and the last few state entries, e.g. "Registered and
ready". A device is added by giving a file name (small letters, digits, `-`
and `_`), e.g. `garage`. It starts with one channel to change.

The editor has two tabs. The form is enough for most channels, YAML shows
the whole file as supla-device-linux reads it. Both change the same file
and its comments stay. Save and restart checks the file and restarts the
add-on, and all its devices with it.

The files are in `/srv/suplaos/stack/var/sd4l/devices`. They can be changed
over SSH too, but then the add-on has to be restarted by hand.

## A channel

A channel has a type (thermometer, humidity, general purpose measurement,
impulse counter, binary sensor, relay...), a source and a reading.

The source is where the text comes from:

- Command: the output of a shell command.
- File: what is in the file.
- MQTT: the last message of a topic.
- HTTP: the answer to a GET request to the address.

The reading says how to get a number out of the text:

- Number per line: the key is the number of the line, from 0. The number at
  the start of the line is taken, so `0.31 0.20 0.10` gives 0.31.
- JSON: the key is the name of a field, e.g. `temp`, or a JSON pointer to a
  field inside, e.g. `/current/temperature_2m`.

The multiplier scales the value, e.g. 0.001 turns thousandths of a degree
into degrees. The thermometer with humidity has two keys and two
multipliers.

Check by a channel runs the source as the device does and shows the value
it would read, with the output of the source below. It's worth using before
saving. The add-on has to run for it.

## Commands

Commands run in the container of the add-on, not on the system. It has
bash, curl, jq, ping and mosquitto_pub/mosquitto_sub. Own scripts go to
`/srv/suplaos/stack/var/sd4l/scripts` and are used in a command as
`/data/scripts/name.sh`. System values from `/proc` and `/sys`, e.g. the
load and the processor temperature, are seen from the container too.

## Variables

The device files may use variables the add-on fills in on start:
`${SUPLA_SERVER}`, `${SUPLA_EMAIL}`, `${SUPLA_SECURITY_LEVEL}`,
`${MQTT_HOST}`, `${MQTT_PORT}`, `${MQTT_USERNAME}`, `${MQTT_PASSWORD}`,
`${MQTT_USE_SSL}`, `${MQTT_VERIFY_CA}` and `${SUPLAOS_HOSTNAME}`. An MQTT
channel added in the form adds the `mqtt:` section with these variables by
itself. Other `$` signs, e.g. in commands, stay as they are.

## Channel numbers

Supla knows the channels of a device by their numbers. On the first change
the form gives each channel a `channel_number` and never changes it later.
A new channel gets the next free number.

Removing a channel of a registered device, or changing its type, is a
conflict for Supla, and the panel warns about it. After saving, the device
stops connecting and the channel gets a red conflict mark in Supla Cloud.
Remove that channel in the Cloud. Then the device connects again, and the
other channels keep their numbers and history. The history of the removed
channel is lost. A channel of another type may then take the freed number.

Adding new channels is not a conflict.

## Examples

The processor temperature from a file, in thousandths of a degree:

```yaml
  - type: ThermometerParsed
    channel_number: 0
    temperature: 0
    multiplier: 0.001
    source:
      type: File
      file: /sys/class/thermal/thermal_zone0/temp
      expiration_time_sec: 0
    parser:
      type: Simple
```

Whether the router answers a ping, as a binary sensor (1 or 0), every
minute:

```yaml
  - type: BinaryParsed
    channel_number: 1
    state: 0
    source:
      type: Cmd
      command: "ping -c 1 -W 2 192.168.1.1 > /dev/null && echo 1 || echo 0"
    parser:
      type: Simple
      refresh_time_ms: 60000
```

The disk usage in percent, as a general purpose measurement:

```yaml
  - type: GeneralPurposeMeasurementParsed
    channel_number: 2
    value: 0
    default_unit_after_value: "%"
    source:
      type: Cmd
      command: "df --output=pcent /data | tail -n 1 | tr -dc 0-9"
    parser:
      type: Simple
```

The weather from [Open-Meteo](https://open-meteo.com) (no key needed, put
in your own coordinates), every 10 minutes:

```yaml
  - type: ThermHygroMeterParsed
    channel_number: 3
    temperature: /current/temperature_2m
    humidity: /current/relative_humidity_2m
    source:
      type: HTTP
      url: "https://api.open-meteo.com/v1/forecast?latitude=52.23&longitude=21.01&current=temperature_2m,relative_humidity_2m"
      refresh_time_ms: 600000
      expiration_time_sec: 3600
    parser:
      type: Json
```

A value from MQTT, e.g. the message `{"t": 22.7}` in the topic
`home/living-room`:

```yaml
  - type: GeneralPurposeMeasurementParsed
    channel_number: 4
    value: t
    source:
      type: MQTT
      state_topic: home/living-room
    parser:
      type: Json
```

In YAML it needs the section of the broker as well (the form adds it by
itself):

```yaml
mqtt:
  host: ${MQTT_HOST}
  port: ${MQTT_PORT}
  username: ${MQTT_USERNAME}
  password: ${MQTT_PASSWORD}
  use_ssl: ${MQTT_USE_SSL}
  verify_ca: ${MQTT_VERIFY_CA}
```

`use_ssl` and `verify_ca` come from the MQTT encryption setting of the
add-on (only there for a broker outside SuplaOS, the Mosquitto of SuplaOS
is connected without encryption). With TLS the port is usually 8883. TLS
without checking the certificate is for a broker with a self-signed
certificate.

Check by an MQTT channel waits for one message: a retained one, or the
first that comes within 10 seconds. With TLS without checking the
certificate Check doesn't work, the channel in the device does.

## State of a device

The last state entries in the card say what goes on:

- "Registered and ready": the device works.
- "Registration disabled!": registration of devices is off in Supla Cloud.
  Turn it on, the device tries again by itself.
- "Channel conflict!": a channel was removed or got another type, see
  Channel numbers.
- "Not connected to Supla server": no connection to the server.

More is in the logs of the add-on, each line with the name of the device in
brackets, e.g. `[garage]`. Don't mind the `TEST failed: ...` lines,
supla-device-linux always writes them.

## Backups and removing

The GUID of each device is in `/srv/suplaos/stack/var/sd4l/state` and goes
into the [full backup](backup.md). Remove in the card deletes the file of
the device and its GUID. The device in Supla Cloud stays and has to be
removed there by hand. A file added later under the same name is a new
device for Supla.

All channel types and settings are in the
[documentation of supla-device-linux](https://github.com/SUPLA/supla-device/blob/main/extras/examples/linux/README.md).
Types the form doesn't know (e.g. the electricity meter, inverters) are
edited in YAML.
