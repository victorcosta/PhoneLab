# 3. Install Linux on the phone

> ⚠️ **Back up.** Flashing the system wipes everything on the phone.

The examples use the Nexus 5 (`lg-hammerhead`). For another device, change the maker and codename and check its page on the postmarketOS/Nura wiki, especially the "Installation" section, which may have its own steps.

## 3.1 Connect the phone

1. On Android, turn on **Developer options** (Settings → About → tap "Build number" 7 times).
2. In Developer options, turn on **USB debugging**.
3. Plug in the cable and, on the computer:

```sh
# on the computer
adb devices
```

The phone asks whether to allow debugging: check **"Always allow"** and tap OK. A number followed by `device` should show up.

> 🔌 **Nothing showed up?** Suspect number 1 is the **cable** (many only charge) or the USB-C adapter/hub. Test on a Mac with:
> `system_profiler SPUSBHostDataType | grep -i -A4 -E "google|lg|android"`
> If nothing shows up there, the problem is physical: swap the cable. See [Troubleshooting](09-troubleshooting.md#the-computer-doesnt-see-the-phone).

## 3.2 Enter the bootloader and unlock

```sh
# on the computer
adb reboot bootloader
fastboot devices
```

The phone shows the bootloader screen (on the Nexus 5, a robot lying down). Check whether it is already unlocked:

```sh
# on the computer
fastboot oem device-info
```

If it says `Device unlocked: false`:

```sh
# on the computer — WIPES EVERYTHING
fastboot oem unlock
```

Confirm on the phone screen with the volume and power buttons.

> Newer devices use `fastboot flashing unlock` and require turning on "OEM unlocking" in Developer options first.

## 3.3 Configure pmbootstrap

`pmbootstrap init` asks many questions and it's easy to press Enter and end up with the wrong default (`qemu`/`amd64`). Prefer setting **one value per command**:

```sh
# on the Linux machine
pmbootstrap init            # accept the default folders; you can cancel after pmaports downloads
pmbootstrap config device lg-hammerhead
pmbootstrap config ui console
pmbootstrap config extra_packages openssh
pmbootstrap config hostname phonelab
pmbootstrap config ssh_keys True
pmbootstrap config build_pkgs_on_install False
pmbootstrap config device          # should show lg-hammerhead
```

- **`ui console`**: no graphical interface, which saves memory (it's a server).
- **`ssh_keys True`**: copies your SSH key, so you log in without a password.
- **Channel (`edge` or stable)**: for *testing* devices, `edge` is usually the safest bet.

> On a Mac with OrbStack you may see a `binfmt`/`qemu-ppc64le` error when changing the configuration. That's pmbootstrap trying to remove an emulator that OrbStack controls. It doesn't stop the image build.

## 3.4 Build the image

```sh
# on the Linux machine
pmbootstrap install
```

It asks for the phone **user password** (`user`). Choose a decent password: SSH will be open on your network. At the end, a summary with "FLASHING INFORMATION" shows up.

Export the files and copy them to a Mac folder (`-L` copies the real file instead of the link):

```sh
# on the Linux machine (OrbStack)
pmbootstrap export
mkdir -p /Users/YOUR_MAC_USER/phonelab-image
cp -L /tmp/postmarketOS-export/* /Users/YOUR_MAC_USER/phonelab-image/ 2>/dev/null
ls -lh /Users/YOUR_MAC_USER/phonelab-image/
```

You will see `boot.img`, `lg-hammerhead.img` (the system) and, on some devices, `lk2nd.img`.

> On "real" Linux you can use `pmbootstrap flasher` directly. On Mac/Windows the VM can't see USB, which is why we flash with the computer's `fastboot`.

## 3.5 Flash the phone

### Devices with lk2nd (like the Nexus 5)

**lk2nd** is a helper bootloader. It goes first:

```sh
# on the computer, with the phone in the bootloader
cd ~/phonelab-image
fastboot flash boot lk2nd.img
fastboot reboot
```

Now the part that confuses people the most: to enter **lk2nd fastboot mode**, volume down has to be pressed **after** the screen lights up. If you press it too early, the original bootloader gets the key.

1. If it falls back to the lying-down robot, hold power for ~10 s to turn it off.
2. Turn it on with **power** only.
3. When the screen with `lk2nd-msm8974` at the bottom appears, **hold volume down**.
4. The lk2nd menu should appear.

```sh
# on the computer
fastboot devices     # if it's empty, unplug and replug the cable
fastboot flash boot boot.img
fastboot flash userdata lg-hammerhead.img
fastboot reboot
```

> ⚠️ Only run `flash boot boot.img` with **lk2nd** on the screen. On the original bootloader it would erase lk2nd.

`flash userdata` takes a few minutes (1.2 GB). The message *"Invalid sparse file format at header magic"* is not an error: it's just splitting the image into parts.

### Devices without lk2nd

Follow the "Installation" section on your device page: usually it's just `fastboot flash boot boot.img` and `fastboot flash userdata <device>.img`.

After the reboot, the postmarketOS/Nura logo shows up, followed by boot text.

---
← [2. Prepare the computer](02-prepare-the-computer.md) · Next: [4. First access →](04-first-access.md)
