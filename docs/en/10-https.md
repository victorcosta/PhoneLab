# 10. Home HTTPS

With HTTPS on, the home addresses also open with `https://` (padlock in the browser). It is required for:

- **Vaultwarden** (password vault): browsers and the Bitwarden app refuse a vault without HTTPS;
- **ntfy on iPhone** and the panel installed as a **full app on Android** (Chrome only installs a full app over HTTPS).

The `http://` addresses keep working. Nothing breaks for those who haven't installed the certificate yet.

## 10.1 Turn it on

In the panel: **Settings → Home HTTPS →** turn on the switch.

Caddy creates a **home certificate authority** (a root certificate that only exists on your server) and, with it, a certificate for each address. The root certificate lasts 10 years; the address certificates renew by themselves.

Since this authority is yours alone, devices don't trust it out of the box. Install the root certificate **once on each device**: from **Settings → Home HTTPS → Download the home certificate**.

> 🔒 The downloaded file is only the **public** part of the certificate; it can stay in Downloads. The private key never leaves the server.

## 10.2 iPhone and iPad

1. Open the panel in **Safari** (other browsers don't install profiles) and tap **Download the home certificate** → **Allow**.
2. **Settings → Profile Downloaded** (shows up at the top) → **Install** → enter the device passcode → **Install**.
3. **Settings → General → About → Certificate Trust Settings** → turn on the PhoneLab certificate → **Continue**.

Step 3 is the one people forget the most: without it, the profile is installed but Safari keeps warning.

## 10.3 Android

1. Download the certificate in Chrome.
2. **Settings → Security and privacy → More security settings → Encryption and credentials → Install a certificate → CA certificate** → **Install anyway** → choose the downloaded file.

Names vary a bit between makers; if you can't find it, search "certificate" in Settings.

- **Chrome** starts trusting it.
- **Firefox** uses its own list: **Settings → About Firefox**, tap the logo 5 times, go back and turn on **Use third party CA certificates**.
- Other apps may not trust user-installed certificates (an Android limitation). The Bitwarden app does.

## 10.4 Mac

1. Download the certificate and double-click it: it opens in **Keychain Access** (choose the **System** or **login** keychain).
2. Double-click the PhoneLab certificate → **Trust** → **When using this certificate: Always Trust** → close and enter the Mac password.

Safari and Chrome start trusting it. Recent Firefox does too (it uses the system certificate); if not, see below.

## 10.5 Windows

1. Double-click the file → **Install Certificate** → **Local Machine** → **Place all certificates in the following store** → **Browse** → **Trusted Root Certification Authorities** → **Finish**.
2. Close and reopen the browser.

## 10.6 Firefox on the computer

If Firefox still warns: **Settings → Privacy & Security → Certificates → View Certificates → Authorities → Import** → choose the file → tick **Trust this CA to identify websites**.

## 10.7 Check

Open `https://YOUR-DOMAIN` (e.g. `https://nexus.lan`). The padlock should show up without a warning. If there is a warning:

- the certificate wasn't installed on this device, or (on iPhone) step 3 was missed;
- HTTPS was turned off and on again after **deleting Caddy's data**: the authority changed and you need to download and install the certificate again.

## 10.8 Turn it off

**Settings → Home HTTPS →** turn off the switch. The `https://` addresses stop opening; the `http://` ones keep working. Vaultwarden stops working until you turn it back on.

## 10.9 PWA and ntfy test (for PhoneLab testers)

A checklist to validate on a real device, after turning on HTTPS and installing the certificate:

- **Android (Chrome):** open `https://DOMAIN` → menu ⋮ → **Install app**. The panel should open full screen, with its own icon and without the browser bar.
- **iPhone (ntfy):** with the **ntfy** app installed on the server, in the ntfy iPhone app add the server `https://ntfy.DOMAIN` and subscribe to the topic shown on the app page. In **Settings → Phone alerts → Send test alert**, the notification should arrive.

---
← [9. Troubleshooting](09-troubleshooting.md) · [Guide index](README.md) · Next: [11. Remote access →](11-remote-access.md)
