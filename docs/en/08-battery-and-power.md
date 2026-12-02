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

It works like on the iPhone: the panel finds out **how far the battery can charge**. If, charged to the end (the charger reports full), it only reaches 82%, health is **82%** and that 82% becomes the panel's **new 100%**.

- **Measure:** System → Battery → **Measure battery health**. During the measurement the limit shows **No limit** and can't be changed; when the battery is full (it may take a few hours), it goes back by itself to what you had chosen. With no charge limit, the panel measures by itself every time the battery fills up.
- **Condition** (like on the iPhone, with one extra step because of swelling):

  | Health | Condition |
  |---|---|
  | 80% or more | **Normal**: fine to stay plugged in |
  | 70% to 79% | **Worn**: holds less charge during a power outage; keep an eye out for swelling |
  | Below 70% | **Critical**: higher risk of swelling; check the back and the screen and consider replacing it |

  With ntfy installed, the panel notifies you once when the condition gets worse.
- **New scale:** the panel percentage becomes `kernel reading ÷ health × 100`. The original reading still shows in small print.
- **Charge limit on the new scale:** with 82% health, the 80% limit pauses charging when the kernel reads 65.6% (80% of 82). The phone keeps less charge for power outages, but that's what the rule of three says.
- **Accuracy:** the panel uses the median of the last 5 measurements. On devices without a fuel gauge (like the Nexus 5) the kernel calculates the % from voltage, so the number is an **estimate** and is labeled as such.
- **Replaced the battery?** Use **Forget measurements**.

If the kernel reports the real capacity (`charge_full` and `charge_full_design`, declared in the profile under `battery_health`, see [Device profiles](device-profiles.md)), the panel uses that and doesn't estimate.

## Shutting down and restarting

Use **Settings → Power** or `sudo poweroff` / `sudo reboot`. A tap on the power button does nothing (the installer disables it); holding the button still shuts down.

While the server restarts (1–2 minutes), the house has no DNS.

---
← [7. Using the panel](07-using-the-panel.md) · Next: [9. Troubleshooting →](09-troubleshooting.md)
