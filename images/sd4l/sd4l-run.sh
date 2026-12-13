#!/bin/bash
# One supla-device-linux is one Supla device. This starts one for every
# /data/devices/<name>.yaml, starts it again when it stops and prefixes its
# log lines with [<name>].
#
# The files may hold ${SUPLA_SERVER}, ${SUPLA_EMAIL}, ${SUPLA_SECURITY_LEVEL},
# ${MQTT_HOST}, ${MQTT_PORT}, ${MQTT_USERNAME}, ${MQTT_PASSWORD},
# ${MQTT_USE_SSL}, ${MQTT_VERIFY_CA} and ${SUPLAOS_HOSTNAME}, filled in from
# the environment. Other $ in them, e.g. in commands, stay as they are.
#
# MQTT_TLS gives use_ssl and verify_ca of the broker: off (plain), on (TLS,
# the certificate checked with the system CAs) or insecure (TLS without the
# check, e.g. for a self-signed certificate).
#
# A device keeps its GUID and AUTHKEY in /data/state/<name>: it runs there,
# with the default state_files_path. Don't set state_files_path in the file.
set -u

data=${SD4L_DATA:-/data}
vars='${SUPLA_SERVER} ${SUPLA_EMAIL} ${SUPLA_SECURITY_LEVEL} ${MQTT_HOST} ${MQTT_PORT} ${MQTT_USERNAME} ${MQTT_PASSWORD} ${MQTT_USE_SSL} ${MQTT_VERIFY_CA} ${SUPLAOS_HOSTNAME}'
run=/run/sd4l
export SUPLA_SECURITY_LEVEL=${SUPLA_SECURITY_LEVEL:-0}
case ${MQTT_TLS:-off} in
  on) export MQTT_USE_SSL=true MQTT_VERIFY_CA=true ;;
  insecure) export MQTT_USE_SSL=true MQTT_VERIFY_CA=false ;;
  *) export MQTT_USE_SSL=false MQTT_VERIFY_CA=false ;;
esac

mkdir -p "$data/devices" "$data/scripts"
# GUID, AUTHKEY and the filled in files only for root.
mkdir -p -m 700 "$data/state" "$run"
chmod 700 "$data/state"

# On the first start an example device, also as a pattern for own ones.
# Once removed it doesn't come back.
if [ ! -e "$data/state/.example" ]; then
  if ! compgen -G "$data/devices/*.yaml" >/dev/null; then
    cp /usr/share/sd4l/example.yaml "$data/devices/example.yaml"
  fi
  touch "$data/state/.example"
fi

device() {
  local name=$1 line
  mkdir -p -m 700 "$data/state/$name"
  while :; do
    (umask 077 && envsubst "$vars" < "$data/devices/$name.yaml" > "$run/$name.yaml")
    (cd "$data/state/$name" && exec supla-device-linux -c "$run/$name.yaml") 2>&1 |
      while IFS= read -r line; do printf '[%s] %s\n' "$name" "$line"; done
    printf '[%s] stopped, starting again in 10 s\n' "$name"
    sleep 10
  done
}

loops=()
for file in "$data/devices"/*.yaml; do
  [ -e "$file" ] || continue
  name=$(basename "$file" .yaml)
  echo "Device $name"
  device "$name" &
  loops+=($!)
done
[ ${#loops[@]} -gt 0 ] || echo "No devices in $data/devices"

# On stop: first the loops, so that they don't start the devices again,
# then the devices themselves, which save their state on SIGTERM.
stop() {
  [ ${#loops[@]} -eq 0 ] || kill "${loops[@]}" 2>/dev/null
  pkill -TERM -x supla-device-li
  for _ in $(seq 50); do
    pgrep -x supla-device-li >/dev/null || exit 0
    sleep 0.2
  done
  exit 1
}
trap stop TERM INT

sleep infinity &
wait
