# Changes

[Po polsku](docs/pl/CHANGELOG.md)

## Unreleased

- Anonymous reports, off by default: once a day, after the setup wizard and
  when an operation on add-ons fails. Turned on in the wizard or in System,
  where the panel also shows exactly what is sent. See
  [anonymous reports](docs/reports.md).
- A backup of SuplaDroid can be restored in the setup wizard or on the
  Backups page: its Supla database is loaded, the rest stays. See
  [full backup](docs/backup.md).
- A backup of the Supla or SUPLA Scripts database right after the database
  started (e.g. an update of Supla just after an update of SuplaOS) failed
  with "Can't connect to local server". It now waits up to two minutes for
  the database to answer.

## 0.19.0

- Supla Device for Linux 26.12. MQTT in the device files now needs
  `use_ssl` in the `mqtt:` section, otherwise the device doesn't start.
  The form and the example in the guide already have `use_ssl: false`,
  but a file written by hand without it has to get this line.
- Supla Device for Linux: MQTT over TLS (usually port 8883) to a broker
  outside SuplaOS, set by MQTT encryption in the add-on settings. The
  device files get it through `${MQTT_USE_SSL}` and `${MQTT_VERIFY_CA}`.
  The form puts them in a new `mqtt:` section and replaces the one it
  wrote before (with `use_ssl: false`) on the next change of the device.
- Node-RED 5.0.10 with the Supla nodes 0.1.5. The `connectedCode` of the
  state from MQTT now has the names of the Cloud, e.g. `NOT_CONNECTED`
  instead of `DISCONNECTED`, check flows that compare it.

## 0.18.3

- Zigbee2MQTT: new coordinator type deconz-38400 for ConBee I, RaspBee and
  RaspBee II. Since version 2.14.3 Zigbee2MQTT talks to deconz at 115200,
  which works only with ConBee II and III, and the older sticks don't
  start with it. If you have one of them, switch the type to deconz-38400
  on the Zigbee2MQTT page.

## 0.18.2

- The panel starts right after the first install of the suplaos package,
  not only after a restart of the system.
- The suplaos package installed on another Debian system gives /srv/suplaos
  to the supla account, or to the first user in the docker or sudo group,
  so that the suplaos command works there without sudo.

## 0.18.1

- After an update of SuplaOS the panel remembers the last check for an
  update of Supla and for newer images of the add-ons, instead of showing
  them as not checked yet.

## 0.18.0

- New add-on Supla Device for Linux: own Supla devices, each one a YAML
  file of supla-device-linux, with channels fed by commands, files, MQTT
  or HTTP. With Supla and Mosquitto on the device it connects to them by
  itself. The devices are added, edited and removed on the add-on page, in
  a form or as YAML, and the page also shows the GUID and the last state
  of each one. Check by a channel runs its source in the add-on and shows
  the values the device would read. Each channel keeps its number, so
  removing one doesn't move the others. How to set it up: [Supla Device
  for Linux](docs/sd4l.md). The image is built by SuplaOS from the
  releases of supla-device.

## 0.17.0

- Forgotten password: on a Raspberry Pi an empty file `reset-password` on
  the boot partition of the card, on a PC or a virtual machine the boot
  menu entry "SuplaOS: reset the password" sets the password back to
  `supla`. The panel then asks for a new one, as on a fresh system. The
  boot menu of x86-64 shows for 3 seconds instead of 1. The login page
  says how to do it.

## 0.16.2

- A break in the network (cable out, no DHCP) no longer recreates Supla
  Cloud, supla-server and zigbee2supla, once when the address goes and
  once when it is back. The address of the device in the settings of the
  containers stays as it was until there is a network again.

## 0.16.1

- A new install of Supla starts with MariaDB 12.2.2, because a new
  database of supla-docker v26.11 (12.3.3) doesn't get through the
  migrations of Supla Cloud. Right after the install the database is now
  raised to the version of the release, the same way as an update, so the
  Updates page doesn't show a waiting update at once.
- Network without DHCP: the device takes an address 169.254.x.x and keeps
  asking DHCP. A computer connected straight with a cable opens the panel
  and the address is set by hand in System, Network. A screen connected to
  the device shows a hint after a minute without an address (`sudo nmtui`),
  and a device with Wi-Fi makes its own network then too.

## 0.16.0

- Login to the panel: wrong passwords are also counted from all addresses
  together. Until now the count by address could be avoided with a forged
  proxy header. After 20 wrong passwords logins wait, also with the right
  one; panels already logged in keep working.
- Wi-Fi of the device without a network: after the setup wizard it has a
  password of its own, made at random, instead of `suplaos-setup`. It's
  shown in System, Network and on a screen connected to the device, and
  the network can be turned off there.
- SSH keys card: SSH can let in only keys, without the password.

## 0.15.1

- Backups page: a fresh install no longer shows a failed automatic
  backup from year 1 before the first one ran.
- The first automatic backup to the device failed when no backup had
  been made there before (no backups directory yet).

## 0.15.0

- Getting started: a step-by-step guide from writing the image to the
  first device, also with the SUPLA app.
- System page, Report for asking for help: versions, hardware, the state
  of the add-ons and their containers and the last failed operation with
  the end of its log, ready to paste on the forum. Passwords, tokens,
  e-mail addresses and the domain are left out.
- Domain card, Port from the internet: when the router forwards another
  port than 443 (e.g. 9443), Use the domain sets the addresses of Supla
  Cloud and SUPLA Scripts with it. An address set by hand with a port
  before keeps it.
- Ending a move from Supla Cloud deletes its token in the local Cloud,
  unless SUPLA Scripts was moved with it and may still use it.

## 0.14.0

- The card of the move from Supla Cloud says which e-mail has to be in
  the devices: with another one a device registers apart from its entry
  with the history.
- A full backup uploaded in the panel no longer leaves the backup folder
  owned by root, where `suplaos backup` of the user then failed. The
  update gives such a folder back.
- A failed "Prepare the move" no longer leaves a personal access token
  in the local Cloud.
- The move copies the temperature column of the history of humidity
  channels too, before it was 0.
- Node-RED 5.0.10 with the Supla nodes 0.1.3.
- A move from Supla Cloud ended too early can be resumed: read the
  account again and the card offers it for the devices that are here with
  their ID and GUID. Devices connected here already keep their settings
  unless ticked, nothing else is made twice.
- Supla page, card Own variables and compose: own `.env` variables and an
  own compose file for supla-docker, kept through updates and in a full
  backup. The update card lists the changes of `.env.default`.
- Error messages are shown in Polish in the Polish panel. Those that come
  from Docker or Supla Cloud stay as they are, and so do the logs of jobs.

## 0.13.0

- Supla is updated on releases of supla-docker, no longer with SuplaOS: a
  card on the Updates and Supla pages shows the release with the versions
  from its notes and updates all of Supla as `supla.sh upgrade` does. If
  it doesn't work afterwards, all of it goes back, with the database from
  the backup (measurements of those few minutes are lost). In a terminal:
  `suplaos supla check` and `suplaos supla upgrade`.
- An update of SuplaOS doesn't change the versions of Supla. The first
  one to 0.13.0 creates its containers again, with the same images.
- The database is updated with Supla, when `.env.default` of the release
  has a higher version (12.3.3 in v26.11). Its directory is copied first,
  with Supla stopped, and put back if the update fails. It needs as much
  free space as the database takes.
- A new install of Supla starts from the newest release, with MariaDB
  12.2.2, as a new one fails on 12.3.3. The newer database is then an
  update.
- Updating SUPLA Scripts can no longer replace the database of Supla,
  which uses the same image tag.

## 0.12.2

- Supla is updated as a whole, with SuplaOS: Supla Cloud and supla-server
  come as a set tested together, no longer each as the newest image. This
  update brings Supla 26.11.01, with a backup of the database first. A
  Supla that is newer already is not moved back.
- The panel shows when supla-server does not work though its container
  runs, and installing, updating or restoring Supla fails then, instead of
  ending as done.

## 0.12.1

- Move from Supla Cloud: "Copy the newer history" skipped what the source
  logged before a device was switched, when the device had logged here
  already. If your move has not ended yet, click it once more and the
  missing items are added.
- Ending the move warns about devices not moved yet and about history that
  is not complete. A failed copy of the history is no longer shown as a
  success.
- An account from an own server, where the location and access ID often
  have ID 1, can be moved to a fresh Supla. It used to be refused, as a new
  account here gets the same IDs.

## 0.12.0

- Limits of the Supla Cloud accounts (devices, locations, scenes and so
  on) can be raised on the Supla add-on page with one click, without the
  console: Default (as a new account gets), Big (twice that), Large (five
  times) and Maximum (ten times, as far as the Cloud allows). The card also
  shows how much of each limit an account uses.

## 0.11.2

- The panel could refuse a computer in the home network with "Access from
  the internet is turned off", when it connected over IPv6 with a public
  address, e.g. at suplaos.local. The networks the router announces count
  as local now, also when the device got only a single address (DHCPv6),
  and so do connections to a private IPv6 address of the device. A refused
  address is written to the log of the panel.

## 0.11.1

- Supla devices on ESP8266 (e.g. Zamel with firmware 2.8.x) didn't connect
  to supla-server: they know only RSA and rejected its certificate signed
  with ECDSA. The certificate of port 2016 is now signed by a second CA of
  the device, with an RSA key. Devices with Custom CA need the new CA from
  the card on the Supla add-on page, the old one no longer fits. The CA for
  browsers stays the same.
- Files of the add-ons (e.g. that CA) could stay old in the browser for
  days after they changed.

## 0.11.0

- New add-on: Node-RED with the Supla nodes. The editor is served by the
  panel after logging in, a ready Supla connection takes the token and MQTT
  from the add-on, and Connect with Supla Cloud on the add-on page makes the
  token. See [Add-ons](README.md#add-ons).
- When the Cloud address has another port than the Cloud on the device
  (forwarded by the router, e.g. `:9443`), the device listens on it too.
  Node-RED and SUPLA Scripts reached nothing at that address before.

## 0.10.2

- Registration at cloud.supla.org: the check of the domain asks a public DNS
  over HTTPS. A router that answers DNS queries itself gave the local
  address of the domain, and the card wouldn't let the registration go on.

## 0.10.1

- Supla Cloud can be registered at cloud.supla.org from the panel (card on
  the Supla page), with a check of what the registration needs and the
  state of it. See [own domain](docs/domain.md#registration-at-cloudsuplaorg).
- The card of the CA certificate for devices gave the Cloud address with its
  port as the server, and a domain the certificate doesn't have. It gives
  the address of the device now, when the Cloud is at a domain.

## 0.10.0

- Own domain: the panel and the add-ons with a web interface (Zigbee2MQTT,
  SUPLA Scripts) get names of their own next to the domain, e.g.
  suplaos.example.com, and all of them answer on port 443, so from the
  internet one forwarded port is enough. The names can be changed on the
  domain card and the certificate has all of them. You log in once, in the
  panel. Port 443 is served by the panel now, it passes the connections for
  Supla Cloud on as they are. See [own domain](docs/domain.md).
- The panel and Zigbee2MQTT answer only in the local network until access
  from the internet is turned on for them in System, Access. If you use the
  panel from the internet through a forwarded port, turn it on there from
  home after the update.
- Wrong passwords to the panel are counted by address and after five the
  wait grows with each next one, up to an hour. Wrong passwords sent from
  the internet no longer keep you out.
- Own domain: a router that answers DNS queries in place of the servers of
  the DNS provider is also recognised when it marks its answers as
  authoritative (it still offers recursion, which those servers do not).

## 0.9.8

- Own domain: getting the certificate behind a router that answers DNS
  queries itself (also ones sent straight to the servers of the DNS
  provider) failed with "time limit exceeded", even with a good token. Now
  it waits for the record in one go and leaves the check to Let's Encrypt.
  This takes about 2 minutes (5 with OVH).

## 0.9.7

- The dialogs that end the move and forget the source account had Cancel on
  both buttons. The confirm button now says End the move or Forget.

## 0.9.6

- Reading the source account for the move first checks the scopes of the
  token and names the sections that lack Read. When the source Cloud still
  refuses something, the message shows its reason and the scopes it sees in
  the token.

## 0.9.5

- Zigbee2MQTT starts right away with the settings of the add-on, without
  its own first start page (which also redirected to localhost). The network
  key and IDs are generated on the first start.
- The type of a USB coordinator (zstack, ember, deconz...) is set in the
  add-on: Zigbee2MQTT cannot recognise it from its container. Installs from
  before keep the type chosen on the first start page.

## 0.9.4

- Without a network (no cable, no known Wi-Fi in range for 2 minutes) a
  device with Wi-Fi makes its own network, `SuplaOS-XXXX` with the password
  `suplaos-setup`. A phone connected to it opens the panel, where the Wi-Fi
  to join is picked. So the first start doesn't need a cable any more.
- Moving the newer measurement history skips channels deleted in the
  source meanwhile, instead of stopping at the first one.
- The Open button of a stopped or not working add-on is greyed out.

## 0.9.2

- Moving from Supla Cloud can also move SUPLA Scripts: scenes, scene groups,
  thermostats and notifications go to SUPLA Scripts installed here, with
  their references to channels and to each other. SUPLA Scripts needs a
  token with Channels: execute actions; if the token of the move has only
  the read scopes, another one can be given in the card. A move started in
  0.9.0 or 0.9.1 can move SUPLA Scripts too.

## 0.9.1

- Moving from Supla Cloud raises the limits of the account here (number of
  devices, locations, access IDs, scenes, schedules and others) to fit the
  source with room to spare. In 0.9.0 an account with more than 100 devices
  was moved, but no device could be added afterwards.
- The time zone of the account comes from the source.
- The titles of the job windows are translated.

## 0.9.0

- Move from another Supla Cloud (Supla add-on page): an account on the
  public Supla Cloud or another own server moves here with its devices,
  channels, locations, access IDs, channel groups, scenes, schedules,
  reactions, direct links, icons and measurement history. Devices and
  channels keep their IDs, each device gets its settings when it is
  switched to this server. See [moving from Supla Cloud](docs/migration.md).
- supla-server has a certificate signed by the CA of the device, with its
  address. Devices can check it with Custom CA, the certificate to paste is
  on the Supla add-on page. Zigbee2Supla checks it the same way.
- The Wi-Fi card shows a new connection without reloading the page.

## 0.8.2

- Fan of Raspberry Pi cases (System, General): the Argon ONE gets its
  speed by the temperature and its power button restarts (double press)
  or shuts down (held) the system; a fan on a GPIO pin (official Pi 4
  case fan, Fan SHIM) is switched by the kernel. The Pi 5 Active Cooler
  needs nothing.
- SSH keys in the panel (System, Access): add a public key, delete one.
- Backups have their own page, System is split into General, Network and
  Access.

## 0.8.1

- Wi-Fi follows the rules of the country of the time zone, so 5 GHz
  networks work. Before, the Raspberry Pi showed no 5 GHz networks and its
  Wi-Fi driver filled the screen with "set chanspec ... fail" messages.
- The screen of the device shows only critical kernel messages, the rest
  is in the journal.
- Restoring a full backup waits up to 10 minutes for a new database
  instead of 2: on a Raspberry Pi it takes that long to start the first
  time.

## 0.8.0

- Full backup of the device (System, Full backup): all add-ons with their
  settings and data, the CA and the own domain in one file, encrypted with
  a password (age). Restore it on the same device or, in the setup wizard,
  on another one to move there. See [full backup](docs/backup.md).
- Automatic full backups every day or week, to the disk of the device or
  to an SMB or NFS share, keeping the newest few.
- `suplaos export` and `suplaos import` do the same over SSH.
- The images and the update bring cifs-utils and nfs-common; rpcbind,
  which comes with them, is turned off.

## 0.7.0

- Wi-Fi in the panel (System, Wi-Fi, and in the setup wizard): search for
  networks, connect, disconnect, saved networks with automatic connecting
  on or off. The device joins the network again after a restart, so the
  cable can be unplugged.
- The images come with wpa_supplicant, which Wi-Fi didn't work without, and
  the x86-64 one with the firmware of Intel and Atheros cards too. An update
  brings the same to an existing installation.

## 0.6.0

- Own domain with a Let's Encrypt certificate (System, Own domain): the
  certificate is got through the API of the DNS provider (DNS-01), so the
  device doesn't have to be reachable from the internet. 16 DNS providers,
  a domain at a registrar without an API works through a CNAME to DuckDNS or
  deSEC. The certificate is renewed on its own. See
  [own domain](docs/domain.md).
- With the domain set, Supla Cloud, SUPLA Scripts and the encrypted MQTT
  port use its certificate, the panel answers with it at the domain and with
  the certificate of the device at the .local name and the IP address. The
  addresses of Supla Cloud and SUPLA Scripts can be set to the domain with
  one button.

## 0.5.2

- A new certificate (e.g. after the address of the device changed) restarts
  only the services that use it: Supla Cloud, not the database and
  supla-server.
- Containers find the device by its name (<name>.local), e.g. SUPLA Scripts
  reaches the Cloud when its address is suplaos.local.
- After the address or the name of the device changes, the containers that
  use them get the new values on their own (e.g. the MQTT broker address in
  Supla Cloud).

## 0.5.1

- SUPLA Scripts can log in with Supla Cloud (OAuth) and gets changes of the
  channels from it. With Supla on the same device the panel makes the OAuth
  app itself (Connect with Supla Cloud on the add-on page).
- supla-server trusts the CA of the device, so its webhooks reach services
  on the device over HTTPS.
- Browsers no longer fill saved logins into password fields of add-on
  settings (e.g. Mosquitto), which could save wrong values with the form.

## 0.5.0

- New add-on: SUPLA Scripts (scenes, thermostats, voice commands,
  notifications), on port 8444, with its own database and backups.
- After an update the add-ons whose start scripts changed are restarted, so
  the new scripts are used right away.
- Two backups made in the same second no longer clash (e.g. a restore right
  after a backup).

## 0.4.2

- The CA of every device has its own name. The CAs of 0.4.0 and 0.4.1 all had
  the same one and browsers mixed them up, e.g. Firefox refused to open the
  panel of a second device. They are replaced after the update: install the
  CA certificate again (System page) and remove the old `SuplaOS suplaos`
  one. MQTT clients on port 8883 need the new CA too.
- Changing a setting of Supla no longer restarts its database.
- The first Supla account can be given right when installing Supla, also in
  the first run wizard.

## 0.4.1

- Backups can be restored: Restore on the Supla add-on page or
  `suplaos restore supla <file>`. The current data is backed up first.
- Upload backup puts a downloaded backup on the device, e.g. a new one.
- Backups of the Supla database now also have its procedures.
- What's new in SuplaOS can be read in the panel (Changes on the Updates
  page), also for a version waiting to be installed.
- Restart and Shut down open a page that waits for the device and opens the
  panel again once it's back.

## 0.4.0

- HTTPS only. The panel moved to `https://<name>.local:8443`, port 80 only
  redirects there. Supla Cloud stays on 443 and no longer listens on 8081.
  The Zigbee2MQTT interface is still on port 8080, but over HTTPS and only
  after logging in to the panel.
- The device has its own certificate authority. Install its certificate
  once (System page, [how](docs/certificate.md)) and the panel, Supla Cloud,
  Zigbee2MQTT and MQTT on port 8883 work without warnings. The certificates
  are renewed on their own when the name or the address of the device
  changes. The Cloud certificate no longer expires after a year.
- MQTT clients using the old `server.crt` of Mosquitto need the CA
  certificate instead (Mosquitto add-on page or System page).
- New add-on files brought by an update are applied on its own right after
  it (with a backup first), no need to click Apply.

After updating from an older version reload the panel page, it's now at the
new address and the browser warns about the certificate until the CA is
installed.

## 0.3.1

- The system update log opens in the same window as other operations, with
  its state and a Close button; Show the log opens it again later.
- Confirmations look like the rest of the panel instead of browser pop-ups.
- Cancel on the password change page.
- A new build of the same image version shows its build time instead of
  "26.05.01 → 26.05.01".
- New supla-docker versions are checked every day and become a pull
  request here after the tests pass with them.

## 0.3.0

- The panel checks every few hours whether add-ons have newer images. The
  add-on page shows the installed version, the new one and a link to the
  changes, and Update is only active when there is something to update.
  Add-ons with updates are marked on the dashboard, the add-on list and
  the Updates page.
- Start, Stop and Restart follow the state of the add-on.
- Updating an add-on no longer recreates the containers of other add-ons
  (updating Supla restarted zigbee2supla).
- Dashboard: uptime as days, hours and minutes, CPU count on its own line.

## 0.2.5

- `suplaos run supla sql` runs SQL in the Supla database: a script
  (`< file.sql`), a query (`-e "..."`) or the MariaDB client.
- The README shows how to run the Supla Cloud console commands, e.g. to
  change account limits.

## 0.2.4

- The first boot setup (new SSH keys, growing the partition) runs only on
  SuplaOS images, not after installing the package somewhere else.

## 0.2.3

- Polish documentation in `docs/pl`.

## 0.2.2

- The restart reminder shows up after every kernel update, also the
  automatic one, and on the dashboard too.
- Automatic Debian updates can be turned off on the Updates page.

## 0.2.1

- With the Polish system language the panel didn't see any updates.
- The update waits when apt is busy instead of failing.

## 0.2.0

- Updates of Debian, the Raspberry Pi kernel and SuplaOS itself from the
  panel (Updates) or with `sudo suplaos upgrade`. SuplaOS comes from its
  own apt repository.
- New versions of add-on files are applied on request, after a backup.
- qemu-guest-agent in the x86-64 image, notes on virtual machines.

## 0.1.0

- First images for Raspberry Pi 4/5 and x86-64, with the web panel and
  the Supla, Mosquitto, Zigbee2MQTT and zigbee2supla add-ons. No updates
  yet, install 0.2.0 or newer instead.
