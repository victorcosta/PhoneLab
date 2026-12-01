# 4. First access

## 4.1 Log in over the USB cable

With the cable plugged in, postmarketOS creates a network over USB and the phone is at **`172.16.42.1`**.

```sh
# on the computer
ping -c 3 172.16.42.1
ssh user@172.16.42.1
```

The first time, answer `yes`. If you copied your SSH key (`ssh_keys True`), you log in without a password; otherwise, use the password you chose in `pmbootstrap install`.

You should see something like `Welcome to Nura! o/` and the prompt `phonelab:~$`.

## 4.2 Connect to Wi-Fi

```sh
# on the phone
nmcli device wifi list
sudo nmcli device wifi connect "NETWORK_NAME" password "WIFI_PASSWORD"
ip -4 addr show wlan0
```

Write down the IP (e.g. `192.168.68.71`). From now on you can log in **over Wi-Fi**, without the cable:

```sh
# on the computer
ssh user@192.168.68.71
```

Wi-Fi reconnects by itself after a reboot.

> The `172.16.42.1` address only exists with the cable **and** the USB network active. If `ssh` through it hangs (*Operation timed out*), use the Wi-Fi IP.

## 4.3 Check the basics

```sh
# on the phone
ping -c 2 1.1.1.1                       # internet by IP
cat /sys/class/power_supply/*/capacity  # battery (%)
free -m                                  # memory
```

If `ping 1.1.1.1` works but site names don't resolve (`bad address`), don't worry: the installer in the next chapter fixes the system DNS.

## 4.4 Careful with the power button

By default, **one tap on power shuts the system down**. The PhoneLab installer changes that (a quick tap does nothing). Until then, don't press it. To shut down on purpose: `sudo poweroff`.

---
← [3. Install Linux on the phone](03-install-linux.md) · Next: [5. Install PhoneLab →](05-install-phonelab.md)
