# 5. Install PhoneLab

One command prepares the phone. Run it **on the phone** (over SSH):

```sh
# on the phone
wget -qO- https://raw.githubusercontent.com/victorcosta/PhoneLab/main/scripts/install.sh | sudo sh
```

> Prefer to read the script before running it? (Good practice!) Download, read and run:
> `wget https://raw.githubusercontent.com/victorcosta/PhoneLab/main/scripts/install.sh && less install.sh && sudo sh install.sh`

Useful option: `--version v0.2.0` (installs a specific panel version).

The installer asks no questions: the password, server name, domain and ad blocker are chosen afterwards, in the browser.

## What the installer does

| Step | Why |
|---|---|
| Turns off `systemd-resolved` and pins `/etc/resolv.conf` | resolved takes port 53 (which the ad blocker needs) and NetworkManager rewrites the system DNS. Without this, the phone can't resolve names. |
| Protects the power button | A tap no longer shuts the server down. |
| Installs Caddy | It makes the names work: `phonelab.lan` → panel, `notas.phonelab.lan` → notes app… |
| Opens ports 80 and 8090 in the firewall | postmarketOS blocks everything that isn't allowed. Each app opens its own ports when installed. |
| Installs the panel as a service | It also takes care of the screen, the battery and the apps' firewall. |

## First setup in the browser

At the end, the installer shows the address:

```
✅ PhoneLab instalado! Falta só o primeiro acesso.

    http://192.168.68.71:8090
```

Open that address on a computer or phone **connected to the home Wi-Fi** (for security, the first setup only works from inside the network). The wizard asks for:

1. **Panel password.**
2. **Server name** (e.g. `nexus`). It shows up in notifications and in the terminal.
3. **Home domain** (e.g. `nexus.lan`). Apps will open at `name.domain`, like `notas.nexus.lan`. Prefer ending in `.lan`; avoid `.local`.
4. **Ad blocker:** **AdGuard Home** (recommended) or none for now.

With AdGuard chosen, the panel installs and configures everything by itself, without the AdGuard wizard: interface on port 8080 (`http://adguard.DOMAIN`), DNS on port 53, a generated user (see **Apps → AdGuard Home → Access**) and the `DOMAIN` and `*.DOMAIN` names registered.

Then the panel opens the **Set up the router** page, which is the [next chapter](06-router-and-devices.md).

The wizard can't be reopened once finished. Forgot the password? Over SSH, run `sudo phonelab reset-password`: the password is erased and the wizard comes back on the next visit (apps, data and settings stay).

**Netdata** (detailed charts) is now an optional app in the **Store**: it uses quite a lot of memory.

> ⚠️ **Run the installer on the phone, not on the computer.** Check the prompt before pasting: it must be the phone's (`phonelab:~$`). If you run it on a Mac by mistake, it stops right at the start (it can't find `apk`), but check anyway.

## Running again / updating

The installer can be run again safely: it only redoes what's missing and keeps your configuration and apps. To update just the panel, use **Settings → Update the panel**.

If you installed with v0.1 you don't need to do anything: after updating, AdGuard Home and Netdata show up in the Store as installed apps, with everything as it was.

---
← [4. First access](04-first-access.md) · Next: [6. Router and home devices →](06-router-and-devices.md)
