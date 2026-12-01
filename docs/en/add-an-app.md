# Add an app to the store

Each store app is a JSON file in [`panel/catalog/apps/`](../../panel/catalog/apps/). To propose a new app you **don't need to know Go**: write that file, check it with a command and open a pull request. Once the PR lands on the `main` branch, the app shows up in everyone's store, without updating the panel.

## Criteria for an app

- Runs on **ARMv7 or ARM64** without Docker (Alpine package, official binary, PHP/Python/Node).
- Uses little memory (ideally less than 100 MB): the home DNS shares the device with it.
- Has a web interface and works behind a proxy (Caddy) at `http://app.DOMAIN`.
- Doesn't ship with a default password: the install script generates one and writes it to `$APPS/<id>.info` (shown by the **Access** button).
- Installs and uninstalls cleanly.

## Step by step

1. Copy a similar app, for example [`memos.json`](../../panel/catalog/apps/memos.json), to `panel/catalog/apps/<id>.json`. The file name must match the `id`.
2. Fill in the fields (table below) and write the scripts.
3. Check and generate the index:
   ```sh
   make catalog   # validates and generates panel/catalog/index.json
   make check     # the same thing CI runs
   ```
   Errors name the file and the field, e.g. `porta 5230/tcp já usada por memos` (port already used by memos).
4. See the card in the store with `make dev` (http://localhost:8090, Apps page).
5. Test the real installation on a device (section [Testing on the device](#testing-on-the-device)).
6. Open the pull request with the checklist at the end of this page.

## Fields

| Field | Example | Notes |
|---|---|---|
| `id` | `memos` | Lowercase letters, numbers and hyphens. Same as the file name |
| `version` | `1` | Bump it on every change to the app: the panel uses the newest version |
| `name`, `category` | `Memos`, `Notas` | Shown in the store |
| `icon` | `note` | One of the `ICONS` in [`panel/web/app.js`](../../panel/web/app.js) |
| `desc` | text | One or two sentences, plain language. The store texts are in Portuguese for now |
| `tips` | text | Shown after installing. Can use `{domain}` and `{topic}` |
| `arch` | `["armv7", "arm64"]` | Only the architectures where the app runs. On others it shows up disabled |
| `ram_mb` | `30` | Estimate in MB, shown before installing |
| `port` | `5230` | Local port, from 1024 to 65535. Can't repeat between apps or use 3000, 8080, 8090 or 19999 |
| `host` | `notas` | The app opens at `http://notas.DOMAIN`. `adguard`, `board` and `www` are reserved |
| `service` | `memos` | Name of the systemd service that `install` creates |
| `extra_ports` | `["22000/tcp"]` | Optional: extra ports opened in the firewall |
| `min_phonelab` | `v0.2.0` | Optional: minimum PhoneLab version, if the app depends on something new in the panel |
| `install` | script lines | Installs and starts the app |
| `remove` | script lines | Stops the service and removes the program. **Keeps the data** |
| `purge` | script lines | Optional: deletes the data (only when the person ticks that option) |

Scripts are lists of lines of an `sh` script (busybox ash, no bashisms) and run as root with `set -e`. Quotes inside the lines need `\"` because of JSON.

## Functions and variables in scripts

- `gh_asset owner/repo 'regex'`: finds a GitHub Release file (returns the URL).
- `fetch_bin url name destination`: downloads a `.tar.gz` and installs the `name` binary at `destination`.
- `mkuser user folder`: creates the service user and its folder.
- `unit name user folder command`: creates, enables and starts the service. Put `UNIT_ENV="A=1 B=2"` before it for environment variables.
- `dropunit name`: stops and removes the service.
- `randpass`: generates a random password.
- Variables: `$ARCH` (`armv7` or `arm64`), `$APPS` (where to write `<id>.info`), `$DOMAIN`, `$PORT`, `$IFACE`, `$STATE_DIR`.

Use `$ARCH` to download the right binary for the device, e.g. `gh_asset owner/repo "linux_${ARCH}\.tar\.gz\$"`.

## Testing on the device

With PhoneLab installed on the device, copy the file there and run:

```sh
sudo phonelab app-test memos.json
```

The command uses the same code as the panel and shows a report per step: validation, compatibility, free port, installation, active service, port answering, address through Caddy and uninstall. At the end it **uninstalls and deletes the app's data** (use `-keep` to leave it installed). If the app is already installed, the test stops before touching anything.

Without `sudo` (or on the computer, with `cd panel && go run . app-test catalog/apps/memos.json`) it only validates the file.

## Pull request checklist

- [ ] One `panel/catalog/apps/<id>.json` file, with `index.json` and `index.json.sha256` regenerated (`make catalog`)
- [ ] `make check` passes
- [ ] `sudo phonelab app-test` passed on the device (paste the report in the PR and say which device and architecture)
- [ ] No default password: the generated password is in `$APPS/<id>.info`
- [ ] `remove` keeps the data and `purge` deletes only the app's data
