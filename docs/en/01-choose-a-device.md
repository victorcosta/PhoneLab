# 1. Choose a device

PhoneLab runs on top of **postmarketOS** (now called **Nura**), a Linux distribution for phones based on Alpine Linux. So the question is: *does your phone run postmarketOS?*

## How to find out

1. Find the device **codename** (e.g. Nexus 5 = `hammerhead`, maker `lg` → `lg-hammerhead`). Searching for "<model> codename" usually does it.
2. Look for the device in the device list of the postmarketOS/Nura wiki.
3. Check the **category**:

| Category | What it means | Good for PhoneLab? |
|---|---|---|
| **main** | Almost everything works, ready-made images to download | ✅ Great |
| **community** | Usually usable, something may be missing | ✅ Good |
| **testing** | From "barely boots" to "almost everything works". **No ready-made image**: you build it with `pmbootstrap` | ⚠️ Works if Wi-Fi and USB are OK |
| **downstream** | Old vendor kernel | ❌ Avoid |

For a server you **don't** need the camera, calls, sound or touchscreen. You need:

- ✅ **Wi-Fi** working (essential)
- ✅ **USB** working (for installation and first access)
- ✅ **Battery charging** (essential: it will stay plugged in)
- ➕ Nice to have: battery reading, charge control, screen control

> The Nexus 5 is in the **testing** category, but Wi-Fi, USB, charging and sensors work well. It is PhoneLab's reference device.

## Processor: 32 or 64 bits

PhoneLab works on both (32-bit ARMv7 and ARM64). On 32 bits (like the Nexus 5), some store apps don't exist: the store only shows what runs on your device.

## How much memory

| RAM | What you can run |
|---|---|
| 1 GB | DNS + panel + 1 or 2 light apps |
| 2 GB (Nexus 5) | DNS + panel + 4 to 6 light apps |
| 3 GB or more | Room for heavier apps (e.g. Forgejo) |

Your home DNS will run on it: **don't overload the device**. The panel warns you when memory is high.

## Tested devices

See the table in the [main README](../../README.md#aparelhos-testados). Tested on a new device? Open a "Device report" issue: it helps the next person a lot. The panel has a button that writes the report for you (**Settings → Device diagnostics**).

---
Next: [2. Prepare the computer →](02-prepare-the-computer.md)
