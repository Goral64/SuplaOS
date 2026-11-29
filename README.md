# SuplaOS

[Po polsku](docs/pl/README.md)

An operating system for Raspberry Pi 4/5, x86-64 computers and virtual
machines ([Proxmox, VirtualBox, VMware, Hyper-V](docs/virtual-machines.md)), built around
[supla-docker](https://github.com/SUPLA/supla-docker), i.e. your own Supla
server at home. Write the image to an SD card or a disk, power the device on
and do the rest from a web browser. Besides Supla you can add extras: an MQTT
broker, Zigbee2MQTT, Zigbee2Supla, SUPLA Scripts, Node-RED, Supla Device for Linux.

The project is at an early stage. The Raspberry Pi image runs on a Pi 4
with an SSD and on a Pi 3B+ (Supla is fine there, but with 1 GB of RAM I
wouldn't add much more), it still needs testing on a Pi 5. The x86-64 image
runs on an HP T630 thin client. If you can help, see [testing](docs/testing.md).
Images are in [Releases](https://github.com/Goral64/SuplaOS/releases).

## First start

A step-by-step guide, from writing the image to the first device, is in
[getting started](docs/start.md).

Connect the device to your router with a cable, it gets its address by
DHCP. Open https://suplaos.local:8443 in a browser (http://suplaos.local
takes you there, the IP address is also shown on a screen connected to the
device) and log in with the password `supla`. The panel asks you to change it first, the new
one also works for SSH (`ssh supla@suplaos.local`, which asks for a new
password too if you log in there first). Then you pick the language, the
time zone and the name of the device (and Wi-Fi, if the device has it), and
you can install Supla right away. Wi-Fi can also be set up later in
System, Network, after that the cable isn't needed.

Without a cable it works too, if the device has Wi-Fi: when it finds no
network for 2 minutes, it makes its own, `SuplaOS-XXXX` with the password
`suplaos-setup`. Connect a phone to it, the panel opens on its own (or open
https://192.168.4.1:8443), and pick your Wi-Fi. The device then joins it
and the phone goes back to your network. The same happens later when the
device loses its network, e.g. after the Wi-Fi password is changed in the
router. After the setup wizard this network has a password of the device,
made at random: it's in System, Network (write it down) and on a screen
connected to the device. The network can be turned off there too.

A network without DHCP: the device then takes an address 169.254.x.x (and
keeps asking DHCP). A computer connected straight to it with a cable gets
such an address too and opens the panel, https://suplaos.local:8443 or the
address from the screen; the address is set by hand in System, Network.
Or log in on a screen connected to the device and run `sudo nmtui`, the
screen shows this after a minute without an address. A device with Wi-Fi
also makes its own network then, as above.

SSH keys are added in System, Access. With a key added, SSH can be set
there to let in only keys, without the password.

Forgot the password? On a Raspberry Pi put the card in a computer and make
an empty file `reset-password` on its boot partition (the one Windows
shows). On a PC or a virtual machine choose "SuplaOS: reset the password"
in the boot menu. After the start the password is `supla` again and the
panel asks for a new one, the same as on a fresh system. Add-ons, their
data and SSH keys stay as they were.

The browser warns about the certificate at first, because the device makes
its own. Accept it, or better install the CA certificate of the device once
(System, Access in the panel, [how](docs/certificate.md)). Plain HTTP isn't
used, also not in the local network.

With your own domain (or a free one from DuckDNS or deSEC) the device can
get a Let's Encrypt certificate instead, trusted without installing
anything, see [own domain](docs/domain.md).

## Add-ons

Add-ons are installed, configured and updated in the panel, under Add-ons.
After installing Supla, Supla Cloud is at `https://<device address>`. The
first account can be given already when installing Supla (also in the first
run wizard), or created later on the Supla add-on page. The Zigbee2MQTT
interface is at `https://<device address>:8080`, served by the panel after
logging in to it. With an [own domain](docs/domain.md) the panel and the
add-ons also get names of their own on port 443.

An account on the public Supla Cloud can be moved here with its devices,
scenes and measurement history, the devices and channels keep their IDs:
see [moving from Supla Cloud](docs/migration.md).

[SUPLA Scripts](https://github.com/fracz/supla-scripts) is at
`https://<device address>:8444`. You log in there with a personal access
token from Supla Cloud (Account, Security, Personal access tokens) with
access to the account, devices and channels, and then make a login and a
password for SUPLA Scripts itself. It works with the Cloud on this device and
with cloud.supla.org. The image is built by SuplaOS from the releases of
supla-scripts.

With Supla on the same device there is also Connect with Supla Cloud on the
SUPLA Scripts add-on page: the panel makes an OAuth app in the Cloud (with
the account you give, the password isn't saved) and from then on SUPLA
Scripts offers logging in with Supla Cloud and gets changes of the channels
right away. Without Supla on the device the settings of the add-on take an
OAuth app made by hand (Integrations, My OAuth apps, redirect address
`https://<device address>:8444/authorize`).

[Node-RED](https://nodered.org) is at `https://<device address>:1880`, also
served by the panel after logging in to it. It comes with the
[Supla nodes](https://github.com/Goral64/SuplaNodeRED) and a ready Supla
connection that takes its settings from the add-on. With Supla on the same
device, Connect with Supla Cloud on the Node-RED add-on page makes a personal
access token for it (the password isn't saved). For another Cloud, e.g.
cloud.supla.org, paste a token made there into the add-on settings. With the
Mosquitto add-on the Supla nodes read the state of the channels over MQTT
(when MQTT is on in the Supla add-on), and the MQTT nodes connect to server
`mosquitto`, port 1883, with `${MQTT_USERNAME}` and `${MQTT_PASSWORD}` as the
login.

Supla Device for Linux runs
[supla-device-linux](https://github.com/SUPLA/supla-device/tree/main/extras/examples/linux)
and lets you make your own Supla devices. Each device is one YAML file,
edited on the add-on page in a form (with a check of what a channel reads)
or as YAML (or in `/srv/suplaos/stack/var/sd4l/devices`), and its channels
take values from commands, files, MQTT or HTTP. On the first start there is
an example with the processor temperature and the load. In the files
`${SUPLA_SERVER}`, `${SUPLA_EMAIL}` and `${SUPLA_SECURITY_LEVEL}` come from
the settings of the add-on (with Supla on the device it connects to the
local server), `${MQTT_HOST}`, `${MQTT_PORT}`, `${MQTT_USERNAME}` and
`${MQTT_PASSWORD}` from the Mosquitto add-on or the settings. Saving on the
add-on page restarts it, after a change over SSH restart it yourself.
Commands run in the container, not on the system: it has bash, curl, jq,
ping and mosquitto_pub/sub, and own scripts go to `var/sd4l/scripts`
(`/data/scripts` in the container). Channels may only be added at the end of
the list; changing their order or type makes Supla refuse the device, and
the panel warns about it. The GUID of each device is in `var/sd4l/state`,
which goes into the [full backup](docs/backup.md).

The same can be done from SSH with `suplaos`:

    suplaos list
    suplaos info supla
    suplaos install supla
    suplaos run supla console supla:user:create

For ZigBee with a USB coordinator:

    suplaos install mosquitto
    suplaos install zigbee2mqtt ZIGBEE_ADAPTER=/dev/serial/by-id/usb-... ZIGBEE2MQTT_USB_ADAPTER=zstack
    suplaos install zigbee2supla Z2S_SUPLA_EMAIL=you@example.com

Settings can be changed later with `suplaos config <add-on> KEY=VALUE`.
Everything lives in `/srv/suplaos`: the generated compose project in
`stack/`, database dumps in `backups/`.

Supla Cloud instructions often use commands like
`docker compose exec -u www-data supla-cloud php bin/console ...`, for
example to change account limits (for those there is also a card on the
Supla add-on page in the panel). In SuplaOS the same goes through
`suplaos run supla console`:

    suplaos run supla console supla:user:change-limits you@example.com

`suplaos run supla console list` shows all console commands. SQL goes to
the database container with `suplaos run supla sql`, as a script or a
single query, and without arguments it opens the MariaDB client:

    suplaos run supla sql < script.sql
    suplaos run supla sql -e "select email from supla_user"

Other `docker compose` commands work as `suplaos compose ...` (e.g.
`suplaos compose ps`), in the SuplaOS compose project.

## Backups

A full backup on the Backups page holds all add-ons with their data and the
CA of the device, encrypted with a password. It can be made automatically
every day or week, also to a network share (SMB or NFS). To move to another
device or a fresh SD card, restore it in the setup wizard there. See
[full backup](docs/backup.md).

Backups of the Supla database alone are on the Supla add-on page, and the
panel makes one before every update of Supla. Restore loads one back: the
current data is backed up first, and if loading fails, it goes back in.

Over SSH:

    suplaos backup supla
    suplaos restore supla supla-20261024141039.sql.gz

## Updates

The panel shows available updates under Updates and installs them with one
button: Debian packages, the Raspberry Pi kernel and SuplaOS itself, which
comes from its own apt repository. Over SSH it's `sudo suplaos upgrade`.
Debian security and stable updates are also installed automatically every
day (it can be turned off on the same page); the panel reminds you to
restart the device when a new kernel is waiting.

When an update brings new versions of add-on files, the panel applies
them after the update, making a backup first, and the containers of those
add-ons are created again. Until 1.0 this happens without asking.

Supla is updated as a whole and on its own, when supla-docker has a new
release: SuplaOS takes the versions from its notes and does what
`supla.sh upgrade` does (a backup, pull of all images of Supla, the
containers created again). If Supla doesn't work afterwards, all of it
goes back, with the backup of the database from before. The button is on
the Updates page and on the Supla page, or over SSH:

    suplaos supla check
    suplaos supla upgrade

The database is a part of it: when `.env.default` of the release has a
higher version, the update raises it, after copying its directory with
Supla stopped. An update of SuplaOS doesn't change the versions of Supla.
A new install starts from the newest release with MariaDB 12.2.2 (a new
database on 12.3.3 doesn't get through the migrations of Supla Cloud) and
right after that raises it to the version of the release, like an update.

Before the update the card lists what changes in `.env.default`. Settings
of supla-docker that aren't among the options of the Supla page (e.g. a
step to do by hand from the notes of a release) go to the card Own
variables and compose: variables over `.env.default` and a compose file
added after those of supla-docker. They stay through updates and are in a
full backup. The images of Supla and the database stay those of the
installed release, only an update changes them.

Newer images of the other add-ons are downloaded with the Update button on
the add-on page. The panel checks every few hours.

What changed in each version is in [CHANGELOG.md](CHANGELOG.md).

The `suplaos` package from that repository is a part of the images. It
isn't meant for installing on an existing Debian system: the panel expects
the `supla` account and ports 80 and 8443, and the package brings Docker
from Debian.

## Building the image

You need Docker.

    tools/build.sh amd64
    tools/build.sh rpi

The image lands in `out/`. On an x86-64 machine the Raspberry Pi image is
built with qemu emulation, which takes a while. For a quick test in QEMU:

    tools/run-qemu.sh

SSH is then available on `localhost:2222`.

On Windows with WSL you can run the image in Hyper-V instead:

    tools/hyperv.sh

It converts the image to VHDX in `F:\Hyper-V\SuplaOS` (change it with
`SUPLAOS_HYPERV_DIR`), creates the `SuplaOS-dev` virtual machine (another
name: `SUPLAOS_HYPERV_VM`) on the first external switch and starts it.
Windows asks for admin rights. The VM gets its address from the router, so
`https://suplaos.local:8443` works like with a real device. Every run replaces the VM disk with a fresh image.

## License

GPL-3.0, see [LICENSE](LICENSE).
