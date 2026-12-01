# PhoneLab guide (English)

This guide takes you from a phone sitting in a drawer to a home server with ad blocking for the whole house, named addresses (`phonelab.lan`) and a panel to install apps with one click.

It was written from a real installation on a **Nexus 5**, including every stumble along the way. They are in the troubleshooting chapter, each one with the cause and the fix.

> The Portuguese guide ([docs/pt-br](../pt-br/README.md)) is the original. If something here looks out of date, check it there and open an issue.

## Chapters

| # | Chapter | What you do |
|---|---|---|
| 1 | [Choose a device](01-choose-a-device.md) | Find out whether your phone works and what to expect |
| 2 | [Prepare the computer](02-prepare-the-computer.md) | Install the tools on Mac, Linux or Windows |
| 3 | [Install Linux on the phone](03-install-linux.md) | Unlock, build the image and flash postmarketOS |
| 4 | [First access](04-first-access.md) | Log in over SSH and connect to Wi-Fi |
| 5 | [Install PhoneLab](05-install-phonelab.md) | Run the installer and finish the setup in the browser |
| 6 | [Router and home devices](06-router-and-devices.md) | Make the whole network use the server |
| 7 | [Using the panel](07-using-the-panel.md) | DNS, apps, services, Caddy and settings |
| 8 | [Battery and power](08-battery-and-power.md) | Keep the phone plugged in 24/7 safely |
| 9 | [Troubleshooting](09-troubleshooting.md) | Symptom → cause → fix |
| 10 | [Home HTTPS](10-https.md) | Turn on the padlock and install the certificate on your devices |
| 11 | [Remote access](11-remote-access.md) | Use the panel and ad blocking on 4G/5G with WireGuard |

Extras:
- [Device profiles](device-profiles.md): how to add support for your phone
- [Add an app to the store](add-an-app.md)

## Before you start

> ⚠️ **Read this.** Unlocking the phone **wipes everything** on it. Android goes away and Linux takes its place. You can go back, but that is not the goal of this guide. An old battery plugged in all the time can **swell**: chapter 8 shows how to reduce that risk, but keep an eye on the device.

You will need:
- a phone supported by postmarketOS (chapter 1);
- a **USB cable that carries data** (many cables only charge: this is mistake number 1);
- a computer (Mac, Linux, or Windows with WSL);
- access to your router settings;
- 1 to 3 hours, depending on the device and how comfortable you are with the terminal.

## Conventions in this guide

- Code blocks show **where** to run them: `# on the computer`, `# on the Linux machine (VM)` or `# on the phone`.
- When you paste several commands at once, **press Enter at the end**: if the last line has no Enter, it doesn't run (this happened many times while writing this guide).
- Don't paste the prompt (`nexus:~$`). Paste only the command.
- The panel can be shown in English: **Settings → Appearance → Language**. By default it follows the browser language.
