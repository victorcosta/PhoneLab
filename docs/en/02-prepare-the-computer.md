# 2. Prepare the computer

You need two things on the computer:

1. **`adb` and `fastboot`**: to talk to the phone over the USB cable.
2. **`pmbootstrap`**: to build the Linux image. It **only runs on Linux**, so on Mac and Windows we use a Linux virtual machine.

> 💡 **Before installing anything, check what is already there.** Many people already have `adb` because of Android Studio.

```sh
# on the computer
which adb fastboot
```

## Mac

### adb and fastboot

If the `which` above showed nothing:

```sh
# on the Mac (needs Homebrew)
brew install --cask android-platform-tools
```

### Linux machine with OrbStack

OrbStack creates a lightweight Linux machine that talks to the Mac.

```sh
# on the Mac
brew install --cask orbstack
open -a OrbStack
```

In OrbStack, create a **Debian** machine (latest version, default architecture). Then, in Terminal:

```sh
# on the Mac
orb -m debian
```

The prompt changes to something like `you@debian`. From here on you are **inside Linux**.

> `setlocale: LC_CTYPE` warnings are harmless. To get rid of them: `echo 'export LC_ALL=C.UTF-8' >> ~/.bashrc`

> ⚠️ OrbStack opens in the Mac folder (e.g. `/Users/you/code`). Go to the Linux folder with `cd ~` before continuing: pmbootstrap works better on the Linux disk itself.

## Linux

```sh
# Debian/Ubuntu
sudo apt install adb fastboot
```

You are already on Linux: skip to "Install pmbootstrap".

## Windows

Use **WSL** (Windows Subsystem for Linux) with Ubuntu or Debian for `pmbootstrap`, and the Android **Platform Tools** (adb/fastboot) installed on Windows itself: WSL can't see USB without extra setup.

> The Windows path hasn't been tested end to end by the project yet. If you do it, tell us in an issue!

## Install pmbootstrap (inside Linux)

The version in distribution repositories is usually outdated; use the project's:

```sh
# on the Linux machine
cd ~
sudo apt update && sudo apt install -y git python3 openssl kpartx procps util-linux
git clone https://gitlab.postmarketos.org/postmarketOS/pmbootstrap.git
echo 'alias pmbootstrap=~/pmbootstrap/pmbootstrap.py' >> ~/.bashrc && . ~/.bashrc
pmbootstrap --version
```

> `git` may warn that it is redirecting to `gitlab.nura.eco`. That's normal: postmarketOS was renamed **Nura** in 2026 and the old addresses redirect to the new ones.

> Without `kpartx`, pmbootstrap stops with *"Can't find all programs required"*. It is already in the list above.

---
← [1. Choose a device](01-choose-a-device.md) · Next: [3. Install Linux on the phone →](03-install-linux.md)
