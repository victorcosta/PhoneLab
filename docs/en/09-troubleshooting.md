# 9. Troubleshooting

Each item: **symptom → cause → fix**. Almost all of them really happened during the project's first installation.

## Installation

### The computer doesn't see the phone
`adb devices` and `fastboot devices` come back empty, even with USB debugging on.

**Cause:** almost always physical: a charge-only cable, a USB-C adapter/hub that only passes power, or dirt in the micro-USB port.
**Fix:** swap the cable (use one you know transfers files), plug in directly without a hub, clean the port with a wooden toothpick. On a Mac, check whether the phone shows up on USB:
```sh
system_profiler SPUSBHostDataType | grep -i -A4 -E "google|lg|android|nexus"
```
If nothing shows up here, no Android setting will fix it.

### "Select USB configuration": what to choose?
**MTP** (or PTP). This is in Android's Developer options and isn't what makes `adb` work: what matters is USB debugging.

### I held volume down and landed on the original bootloader, not lk2nd
**Cause:** the original bootloader grabs the key if it's pressed too early.
**Fix:** turn it on with power only and press volume down **when the screen with `lk2nd` appears**.

### `fastboot devices` is empty with lk2nd on screen
**Cause:** lk2nd isn't in fastboot mode (just showing the logo) or the Mac didn't notice the USB device change.
**Fix:** enter lk2nd fastboot mode (item above) and unplug/replug the cable.

### "Invalid sparse file format at header magic"
Not an error. fastboot is splitting the image into parts. Wait.

### `pmbootstrap init` set up `qemu`/`amd64`
**Cause:** pressing Enter on every question accepts the default (a virtual machine).
**Fix:** use `pmbootstrap config device MAKER-CODENAME` and the other `pmbootstrap config` commands from [chapter 3](03-install-linux.md#33-configure-pmbootstrap).

### `Can't find all programs required to run pmbootstrap: kpartx`
`sudo apt install -y kpartx`

### `binfmt` / `qemu-ppc64le` error on OrbStack
pmbootstrap tried to remove an emulator that OrbStack controls. It doesn't stop `pmbootstrap install`.

### I ran the command on the wrong machine
Check the prompt before pasting: `you@debian` (Linux VM), `➜` (Mac) or `phonelab:~$` (phone). The PhoneLab installer on a Mac stops right at the start (it can't find `apk`). If something was copied to the Mac's `/usr/local/bin` or `/etc` by mistake, delete it.

### I pasted several commands and the last one didn't run
The last line had no Enter. Press Enter, or join the commands with `&&` on one line.

## DNS

### The server phone doesn't resolve names (`bad address`, `DNS: transient error`)
**Cause:** `systemd-resolved` hung or was turned off and `/etc/resolv.conf` still points at it (`127.0.0.53`), or NetworkManager rewrote the file.
**Fix:** the installer already handles it. Manually:
```sh
sudo systemctl mask --now systemd-resolved systemd-resolved-varlink.socket systemd-resolved-monitor.socket
printf '[main]\ndns=none\nrc-manager=unmanaged\n' | sudo tee /etc/NetworkManager/conf.d/phonelab-dns.conf
sudo rm -f /etc/resolv.conf
printf 'nameserver 1.1.1.1\nnameserver 9.9.9.9\n' | sudo tee /etc/resolv.conf
```
`mask` (not just `disable`) is needed: other services re-enable resolved.

### Port 53 is taken
`sudo ss -lntup | grep ':53 '` shows `systemd-resolve` → same case as the item above.

### `http://phonelab.lan` goes to a Google search
Type it with `http://`. After the first time the browser usually remembers.

### `phonelab.lan` doesn't open on a device (`ERR_NAME_NOT_RESOLVED`)
Test: `dig @SERVER_IP phonelab.lan +short` (asks AdGuard directly) and `dig phonelab.lan +short` (uses the DNS the device is using).
- The first one empty → the rewrite is missing in AdGuard (the panel creates it by itself; check Filters → DNS rewrites: `phonelab.lan` **and** `*.phonelab.lan`; the wildcard doesn't cover the "bare" domain).
- Only the second one empty → the device uses another DNS: see [devices that escape the DNS](06-router-and-devices.md#63-devices-that-escape-the-network-dns) (Private DNS, Private Relay, VPN, IPv6, manual DNS on the device).

### On a Mac, a "Supplemental" `8.8.8.8` shows up in `scutil --dns`
That's a VPN (e.g. Pritunl) forcing its DNS. Use the `/etc/resolver/lan` rule from [chapter 6](06-router-and-devices.md#mac-with-a-vpn).

### An app or site stopped working
Panel → DNS → Queries → **Blocked** filter → find the domain → ✅ allow.

## Panel

### The AdGuard/Netdata shortcut doesn't open
If you opened the panel by IP, shortcuts use `IP:port`. If you opened it by name, they use `adguard.DOMAIN`, which depends on the device DNS pointing at the server.

### A new address's port doesn't open by IP
Addresses added from the **Caddy** page open the port by themselves. If you edited the Caddyfile by hand over SSH, apply it from the panel once to sync the firewall.

### The updated panel doesn't open
Over SSH:
```sh
sudo mv /usr/local/bin/phonelab.bak /usr/local/bin/phonelab && sudo systemctl restart phonelab
```

### I forgot the panel password
Over SSH: `sudo phonelab reset-password`. The first-setup wizard comes back on the next visit; apps, data and settings stay.

## Power

### The screen turned on / the charge limit was gone after a reboot
The current version re-applies them every 30 s. If it keeps happening, check that the service is running: `systemctl status phonelab`. If the controls don't show up at all, run **Settings → Device diagnostics**: the panel may not have recognized your device profile.

### With an 80% limit it stopped charging at ~60%
That was the old (voltage) mode on a worn battery. The current version pauses by percentage. If the card shows "(approximate mode)", your device kernel doesn't allow pausing the charge: choose 90% to compensate.

### The battery drops even when plugged in
Input is limited (e.g. 500 mA) or the power supply is weak. Use a 1 A+ wall charger and keep the screen off. System → Battery shows the input current.

### I pressed power and the server shut down
The installer disables the quick tap. If it happened before that, turn it back on by holding power.

---
Didn't find your problem? Open an issue with: device, PhoneLab version (Settings), what you did, what you expected and the output of `journalctl -u phonelab -n 50`.

← [8. Battery and power](08-battery-and-power.md) · [Index](README.md) · Next: [10. Home HTTPS →](10-https.md)
