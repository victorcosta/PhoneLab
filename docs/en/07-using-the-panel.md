# 7. Using the panel

Open `http://phonelab.lan` (or `http://IP:8090`) and log in with the panel password.

> 📱 **As an app on your phone:** iPhone → Safari → Share → **Add to Home Screen**. Android → Chrome → ⋮ → **Add to Home screen**. It opens full screen and works on the home Wi-Fi.

> 🌐 **Language:** the panel follows the browser language (Portuguese or English). To change it: **Settings → Appearance → Language**.

## Home
Shortcuts to installed apps (including AdGuard and Netdata), CPU, memory, temperature, battery, an ad-blocking summary and service status.

Shortcuts adapt: if you opened the panel by **name** (`phonelab.lan`), they use names (`adguard.phonelab.lan`); if you opened it by **IP**, they use `IP:port`, which is handy when the device DNS isn't pointing at the server.

## System
1 h or 24 h charts (CPU, memory, CPU and battery temperature, battery level, network), storage, Wi-Fi (signal, link speed and a signal chart, good for finding the best spot for the device) and the **charge limit** (chapter 8).

The history is saved to disk and survives restarts.

## DNS
- **Overview**: protection on/off, queries per hour, most blocked, most visited and devices. On each site: 🚫 block, ✅ allow, 👁 forget.
- **Devices**: every device using the network, with name **and** IP. Name them ("Ana's iPhone") and **block/unblock** a device's internet with one click.
- **Queries**: the live log with search and a "Blocked" filter. *Did an app stop working?* Filter by Blocked, find the domain and allow it.
- **Rules and privacy**: your blocks/allows and the buttons to clear the log and reset statistics.

About **forget**: AdGuard can't delete a site from the statistics alone. The panel deletes its records, stops logging it and hides it from the panel lists. In AdGuard itself it may still show up in "most visited" for up to 24 h, unless you reset the statistics.

About **blocking a device**: AdGuard stops answering it. Without DNS, no website opens while it is on the home Wi-Fi. A device with its own DNS or on mobile data escapes the block.

## Apps
The store. Each app has a description, estimated memory use and an **Install** button that downloads the app, creates the service, gets the `app.phonelab.lan` address and opens the firewall, with the output showing live. **Access** shows the user and password generated during install. **Uninstall** undoes everything and asks whether you want to delete the data.

| App | What for | Approx. RAM |
|---|---|---|
| AdGuard Home | Ad blocking and the home DNS (set up automatically) | 40 MB |
| Netdata | Detailed server charts | 100 MB |
| File Browser | Files in the browser | 15 MB |
| Syncthing | Sync folders with the computer | 40 MB |
| Memos | Quick notes | 30 MB |
| ntfy | Notifications (PhoneLab alerts on your phone) | 15 MB |
| Radicale | Calendar and contacts (iPhone connects natively) | 25 MB |
| Navidrome | Your own "Spotify" with your music | 40 MB |
| Forgejo | Home GitHub | 110 MB |
| Vaultwarden | Password vault compatible with Bitwarden (needs Home HTTPS) | 30 MB |

Want another app? See [Add an app to the store](add-an-app.md).

## Services
Start, stop, restart and view logs. Stopping critical services (AdGuard, network, firewall) asks for confirmation and explains what happens.

## Caddy
Address list, **Add address** (name + port → `name.phonelab.lan`, with the port already opened in the firewall) and a Caddyfile editor that **validates before applying** and rolls back by itself if Caddy rejects it.

## Settings
- **Appearance**: automatic, light or dark theme, and the language.
- **Router**: step by step to make the server the home DNS, with a live test (chapter 6).
- **Remote access (WireGuard)**: use the panel away from home (chapter 11).
- **Device diagnostics**: generates a ready-to-paste device report, with a draft profile.
- **Home HTTPS**: `https://` addresses with the home certificate (chapter 10).
- **Updates** of the system (`apk upgrade`) with live output.
- **Update the panel**: checks GitHub by itself and updates with one click (or upload the `.tar.gz`). It has a button to go back to the previous version, and a daily check that notifies you through ntfy.
- **Phone alerts** (with ntfy installed): low or hot battery, hot CPU, full memory, AdGuard stopped, server restarted.
- **Panel password**.
- **Server screen**: keep it off or adjust the brightness.
- **Power**: restart and shut down (with confirmation).

---
← [6. Router and home devices](06-router-and-devices.md) · Next: [8. Battery and power →](08-battery-and-power.md)
