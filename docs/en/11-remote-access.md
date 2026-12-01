# 11. Remote access (WireGuard)

With WireGuard, your phone on 4G/5G (or on another Wi-Fi) opens the home panel and apps as if it were at home, and keeps ad blocking.

How it works, in one sentence: the phone creates an encrypted tunnel to the server. Only the server and DNS queries go through the tunnel; the rest of the phone's internet goes out directly, as always (it uses less battery and doesn't slow the internet down).

> 🔒 It's the only safe way to open your home to the outside: **never** forward the ports of the panel (8090), Caddy (80/443) or the apps on the router. WireGuard only answers those who have a registered key; to the rest of the internet, the port looks closed.

## 11.1 First: does your internet allow it?

The tunnel needs the home router to be reachable from the internet. Many ISPs use **CGNAT** (several customers sharing the same public IP), and then it doesn't work.

To check: compare the **WAN IP** shown on the router with the IP shown when you search "what is my ip" in the browser (on the home Wi-Fi).

- **The same:** go ahead.
- **Different** (or the WAN one starts with `100.64` to `100.127`, `10.` or `192.168.`): it's CGNAT. Ask your ISP for a **public IP** (some give it for free, others charge) or a public IPv6.

## 11.2 A name for your home (recommended)

The home's public IP usually changes. A **dynamic DNS** name follows the change:

- many routers have their own DDNS (TP-Link: *tplinkdns.com*; look for "DDNS" in the settings);
- or create a free name at [duckdns.org](https://www.duckdns.org) and set it up on the router.

Without DDNS you can use the public IP directly, but you'll need to update it when it changes.

## 11.3 Forward the port on the router

Create a **port forward** (sometimes "Port Forwarding", "Virtual servers" or "NAT"):

| Field | Value |
|---|---|
| Protocol | **UDP** (UDP only) |
| External port | 51820 |
| Internal IP | the server IP (the same as the home DNS) |
| Internal port | 51820 |

On a Deco: **More → Advanced → NAT Forwarding → Port Forwarding**.

## 11.4 Turn it on in the panel

**Settings → Remote access (WireGuard)**: type the DDNS name (or the public IP) and tap **Turn on**. The first time, the panel installs WireGuard (a few seconds).

## 11.5 Register a phone

1. Install the **WireGuard** app (App Store or Play Store; it's the official one, free).
2. In the panel, under **Devices**, give it a name (e.g. "Ana's phone") and tap **Add**.
3. In the WireGuard app: **+** → **Scan from QR code** → point at the screen → name the tunnel.

The QR code shows up **only once**: it carries the device key, which isn't stored on the server. Lost it? Remove the device and register it again.

For a computer, open **Show as text**, save it as `home.conf` and import it in the WireGuard app on the computer.

## 11.6 Test

1. Turn off the phone's Wi-Fi (stay on 4G/5G only).
2. Turn on the tunnel in the WireGuard app.
3. Open `http://DOMAIN` (e.g. `http://nexus.lan`): the panel should open. In **Settings**, the device shows up as "connected now".

If it doesn't open:
- check the port forward (UDP!) and CGNAT (11.1);
- check that the DDNS name points at the right IP;
- in the WireGuard app, see whether "Latest handshake" shows up: if nothing shows up, the tunnel didn't reach home.

## 11.7 Remove or turn off

- **Remove a device** (lost phone, for example): trash icon next to the name. It stops getting in right away.
- **Turn everything off**: **Turn off** button. Registered devices are kept for when you turn it back on. Remember to delete the port forward on the router if you won't use it anymore.

---
← [10. Home HTTPS](10-https.md) · [Guide index](README.md)
