# 6. Router and home devices

So far only the server itself uses AdGuard. Now let's make **the whole network** use it.

The panel has a page with these steps and a **live test**: **Settings → Set up the router** (it opens by itself at the end of the first setup). The indicator turns green when the device you are on already uses the server as DNS.

## 6.1 On the router

There are two settings:

1. **IP reservation (DHCP)**: pin the server phone's IP so it doesn't change on reboot.
2. **Primary DNS**: set the server IP as the DHCP DNS. **Leave the secondary empty**: if there is a secondary (e.g. `1.1.1.1`), devices sometimes use it and ads get through.

Where it is on some routers:

| Router | Path |
|---|---|
| TP-Link Deco (app) | More → Advanced → DHCP Server → Primary DNS. Reservation: More → Advanced → Address Reservation |
| TP-Link (web) | Advanced → Network → DHCP Server |
| ISP routers | Usually under LAN → DHCP. Some don't let you change the DNS: in that case set the DNS device by device |

> The Deco only has a primary DNS field, which is even better.

> ⚠️ **Single point of failure:** if the server goes down, the whole house stops opening websites. If needed, set the router DNS back to automatic until it is back.

Devices pick up the new DNS when they reconnect: turn each one's Wi-Fi off and on.

## 6.2 Test

```sh
# on any computer on the network
dig phonelab.lan +short                       # → server IP
dig @SERVER_IP doubleclick.net +short         # → 0.0.0.0 (blocked)
dig @SERVER_IP google.com +short              # → a normal IP
```

In the browser, type it **with** `http://`: `http://phonelab.lan`. Without it, the browser thinks `.lan` is a search and sends it to Google.

## 6.3 Devices that "escape" the network DNS

Some features make the device use another DNS: blocking doesn't work and the `.lan` names don't open.

### iPhone
- **iCloud Private Relay**: Settings → [your name] → iCloud → Private Relay → off. Or just for your network: Settings → Wi-Fi → (i) → turn off **"Limit IP Address Tracking"**.

### Android
- **Private DNS**: Settings → Network & internet → Private DNS → **Off**.

### Browsers
- **Chrome**: Settings → Privacy and security → Use secure DNS → off (or "With your current service provider").
- **Opera / Firefox / Brave**: search "DNS" in the settings and turn off "DNS over HTTPS".

### Mac with a VPN
Corporate VPNs (Pritunl, OpenVPN, etc.) often force their own DNS: on the Mac a "Supplemental" resolver with `8.8.8.8` shows up in `scutil --dns`. With the VPN on, ads get through, but you can make the `.lan` names always work with a macOS rule:

```sh
# on the Mac
sudo mkdir -p /etc/resolver
echo "nameserver SERVER_IP" | sudo tee /etc/resolver/lan
```

(If your domain doesn't end in `.lan`, name the file after its ending.) The `dig` command ignores this rule; test with `ping phonelab.lan` or `dscacheutil -q host -a name phonelab.lan`.

### IPv6
If your network has IPv6, the router may advertise its own IPv6 DNS that phones prefer. If some device still escapes after all this, turn off IPv6 on the router.

## 6.4 Avoid `.local`

Don't use domains ending in `.local`: Mac and iPhone reserve that ending for Bonjour and the address may not open. `.lan` or `.home.arpa` work well.

---
← [5. Install PhoneLab](05-install-phonelab.md) · Next: [7. Using the panel →](07-using-the-panel.md)
