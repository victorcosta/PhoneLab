# Device profiles

Everything specific to a phone (where the charger is, how to pause charging, how to read the battery temperature) lives in a JSON file in [`panel/devices/`](../../panel/devices/).

**Without a profile, PhoneLab works** (DNS, apps, panel, basic battery): it detects the first battery and the first charger in `/sys/class/power_supply` by itself and hides the controls it can't use.

## How the profile is chosen

1. If the config has `"device": "some-id"`, it uses that one.
2. Otherwise, it compares `/proc/device-tree/compatible` with the `compatible` field of each profile.
3. Profiles in `/etc/phonelab/devices/*.json` take priority, which is handy for testing without recompiling.

The profile in use shows up in **Settings → Update the panel**.

## Format

Full example: [`lg-hammerhead.json`](../../panel/devices/lg-hammerhead.json). Every block after `charger_dir` is optional.

| Field | What it is |
|---|---|
| `id`, `name` | Identifier (`maker-codename`) and friendly name |
| `compatible` | Strings from `/proc/device-tree/compatible` that identify the device |
| `battery_dir` / `charger_dir` | Folders in `/sys/class/power_supply/` |
| `charge_pause` | Charger file that turns charging on/off (`on`/`off`); enables the percentage limit |
| `charge_voltage` | Charge voltage file, with `full` and `reduced` values (µV); used in approximate mode |
| `input_current` | Input current limit file and the desired value (µA) |
| `battery_temp` | `type: "sysfs"` (direct file, with `scale`) or `type: "vadc-ratio"` (thermistor on an IIO ADC: `channel`, `gnd`, `vdd` channels and NTC data) |
| `device_temp` | Name of the IIO sensor with the internal temperature (e.g. `bmp280`) |
| `thermal_status` | File with the charger thermal state and the meaning of each value |
| `battery_health` | Optional. Battery files with the current capacity (`full`), the factory capacity (`design`) and the cycles (`cycles`). Only declare it if the kernel reports real values. Without this field, the panel estimates health from the maximum the battery reaches when the charger reports "Full" |
| `hardware`, `summary` | For the README table: CPU/memory and a short note. After changing them, run `make devices` |

## Finding your device's data

The easiest way: in the panel, **Settings → Device diagnostics → Generate report**. Or, over SSH, `phonelab diagnose`. Both produce the text ready for the "Device report" issue, with a draft profile (check every value before using it: the draft only fills in what can be deduced safely; for example, it never uses the charger's maximum voltage as "full").

Without PhoneLab installed, run this on the phone and attach the output:

```sh
cat /proc/device-tree/compatible | tr '\0' '\n'
for d in /sys/class/power_supply/*; do echo "== $d ($(cat $d/type))"; ls $d; done
for d in /sys/bus/iio/devices/iio:device*; do echo "== $d $(cat $d/name)"; ls $d | grep -E 'label|input'; done
cat /sys/class/thermal/thermal_zone*/type
ls /sys/class/backlight/
```

Test the profile by copying it to `/etc/phonelab/devices/` and restarting the panel (`sudo systemctl restart phonelab`). It worked? Open a pull request with the file in `panel/devices/`.
