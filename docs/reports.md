# Anonymous reports

[Po polsku](pl/reports.md)

SuplaOS can send me a short anonymous report. It's off until you turn it on:
in the setup wizard (step 2) or later in System, General, Anonymous reports.
There's also a button there that shows exactly what goes out, and one that
draws a new installation number.

I use the reports to see what hardware SuplaOS runs on, whether setting it up
goes through and which add-ons trip up, without asking everyone on the forum.

## When

- right after you turn them on, then once a day,
- when the setup wizard ends,
- when an operation on add-ons fails (install, settings, update, start or
  stop, restore of a full backup). Then the report also holds the name of the
  operation and the last 30 lines of its log.

## What's in it

- a random installation number, to tell devices apart, not people,
- the SuplaOS version, the processor architecture, the board or computer model
  (e.g. `Raspberry Pi 4 Model B Rev 1.4`), the kernel and Debian version,
- the number of CPUs, memory, disk size and free space, hours since start,
- the installed add-ons and whether their containers run,
- the supla-docker release and the number of devices, channels and client apps
  in the Supla database.

It never holds the e-mail, passwords, IP addresses, the name of the device, the
domain or names of devices and channels. Before the log goes out, the panel
cuts from it passwords of the add-ons, e-mails, the domain, the name of the
device, IP addresses and long strings that look like tokens or identifiers.

## Where it goes

To my server, `https://suplaos-reports.goral64.pl/reports`. The receiver keeps
only the fields above, doesn't store the senders' addresses, has no access log
and deletes reports older than a year. Its code is in
[`server/reports`](../server/reports).
