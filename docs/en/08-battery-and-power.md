# 8. Battery and power

A server phone stays **plugged in 24 hours a day**. That calls for some care.

## The risk: a swollen battery

A lithium battery kept at 100% and warm ages fast and can **swell** (the back lifts, the screen gets pushed). If that happens: turn it off, unplug it and stop using the battery.

PhoneLab reduces that risk in three ways:

### 1. Charge limit (System → Battery)
Choose 60%, 70%, 80%, 90% or no limit. At 80%, the panel **pauses charging** at 80% and resumes at 75%; the phone keeps running from the charger while charging is paused.

This depends on the device allowing charging to be paused (on the Nexus 5, through the `f_chg_config` field of the charger chip). If the kernel doesn't allow it, the panel falls back to **approximate mode**: it lowers the maximum charge voltage. "(approximate mode)" shows up on the card.

> **Why not limit by voltage alone?** That was the first attempt: 4.0 V is usually ~80% on a new battery at rest. On an old battery, internal resistance makes the voltage rise sooner while charging, and it stopped at ~60%. Pausing by percentage is more accurate.

### 2. Screen off (Settings → Server screen)
The screen is what uses the most. By default PhoneLab keeps it off; you can turn it on and adjust the brightness.

### 3. Input current
Many kernels limit input to 500 mA (the USB default), which isn't always enough. On the Nexus 5 PhoneLab raises it to 1.2 A: use a **wall charger of 1 A or more**; a computer USB port limits it on its own.

> All of this is **re-applied every 30 s**: at boot the kernel resets everything to defaults (setting it before the drivers load doesn't help), and reconnecting the charger also resets the values.

## Temperature

The panel shows the CPU temperature and, when the device profile allows it, the **battery temperature** and the inside of the device. On the Nexus 5 the battery temperature is **estimated** from the thermistor (±2–3 °C), because the kernel doesn't convert the reading itself.

Alerts (with ntfy): battery above 45 °C, CPU above 65 °C, charger reporting a hot battery.

Tips: keep the device in a ventilated spot, out of the sun, away from the router (which gets warm) and without a case.

## Battery health

The panel only shows "battery health" (current capacity versus factory capacity, and cycles) when the kernel reports real values and the device profile declares them (`battery_health`, see [Device profiles](device-profiles.md)). It never shows an estimated number. On the Nexus 5 it doesn't show up: the kernel doesn't report the original capacity or the cycles.

## Shutting down and restarting

Use **Settings → Power** or `sudo poweroff` / `sudo reboot`. A tap on the power button does nothing (the installer disables it); holding the button still shuts down.

While the server restarts (1–2 minutes), the house has no DNS.

---
← [7. Using the panel](07-using-the-panel.md) · Next: [9. Troubleshooting →](09-troubleshooting.md)
