# Rascunhos dos posts de lançamento

Rascunhos para revisar antes de publicar (fica fora do site da documentação). Escritos para a **v0.4.0**: se publicar antes dela, tire HTTPS, WireGuard e Vaultwarden.

Antes de postar:
- confira as regras de autopromoção de cada comunidade (r/selfhosted e r/homelab exigem participação além do próprio projeto; leia a regra do dia de divulgação);
- anexe 2 ou 3 imagens (`assets/screenshot-home.png`, `screenshot-dns.png`, `screenshot-mobile.png`) e, se tiver, o vídeo/GIF (T44);
- responda os comentários nas primeiras horas.

---

## r/selfhosted (inglês)

**Título:** PhoneLab: turn an old phone into a home server (ad blocking for the whole house, .lan names, one-click apps)

I had a Nexus 5 sitting in a drawer, so I put postmarketOS on it and built a small panel around it. It became PhoneLab:

- **AdGuard Home for the whole network**, set up automatically (no AdGuard wizard), with per-device stats, query log and one-click "block this device".
- **Names instead of IPs**: `notes.home.lan`, `files.home.lan`… via Caddy, created when you install an app.
- **App store**: File Browser, Syncthing, Memos, ntfy, Radicale, Navidrome, Forgejo, Vaultwarden, Netdata. Apps are plain JSON files in the repo, validated in CI; contributions welcome.
- **HTTPS with a home certificate** (Caddy's internal CA) and **remote access with WireGuard** (split tunnel, QR code for the phone, ad blocking keeps working on 4G/5G).
- **Made to stay plugged in 24/7**: charge limit by percentage (where the kernel allows it), screen off, battery temperature and alerts through ntfy.

The panel is a single Go binary (stdlib only) with a plain HTML/JS UI, about 8 MB. It runs fine on 2 GB of RAM on ARMv7. Installing is one command on the phone and a first-run wizard in the browser.

Honest limitations: it needs a phone supported by postmarketOS with systemd, the full guide is in Portuguese for now (English UI/docs are on the roadmap), and only the Nexus 5 is a "reference" device. The panel can now generate a device report, so if you have another phone I'd love a report.

Repo: https://github.com/victorcosta/PhoneLab

---

## r/homelab (inglês)

**Título:** My smallest homelab: a 2013 Nexus 5 running DNS ad blocking, a password vault and 6 other apps

Old phones are tiny, silent ARM servers with a built-in UPS (the battery). I turned a Nexus 5 (2 GB RAM, ARMv7) into the DNS server for my house and wrapped it in a panel so non-tech people can use it too.

What runs on it: AdGuard Home (whole-house ad blocking), Caddy (`.lan` names and HTTPS with a home CA), WireGuard for remote access, and a one-click app store (Vaultwarden, Syncthing, File Browser, Navidrome, Memos, ntfy, Radicale, Forgejo).

The "phone as server" problems I had to solve:
- the kernel resets charging and screen settings on boot and when the charger reconnects, so the panel re-applies them every 30 s;
- charge limit by pausing the charger at a set percentage, to keep an old battery healthy on 24/7 power;
- battery temperature estimated from the thermistor ADC when the kernel doesn't report it;
- `systemd-resolved` and NetworkManager fighting over port 53.

It is open source (MIT) and the device-specific parts are JSON profiles, so supporting another phone mostly means writing a profile. There is a built-in diagnostics button that drafts one.

Repo and guide: https://github.com/victorcosta/PhoneLab

---

## Fórum do postmarketOS (inglês)

**Título:** PhoneLab: a home-server panel for postmarketOS phones (feedback and device reports welcome)

Hi! I've been running postmarketOS (Nura, systemd) on a Nexus 5 (`lg-hammerhead`) as a 24/7 home server and built a web panel for it: PhoneLab.

The postmarketOS-specific parts:
- device profiles in JSON (`panel/devices/*.json`), matched by `/proc/device-tree/compatible`: charger paths, charge pause/voltage, input current, battery temperature (sysfs or VADC thermistor), thermal status;
- a generic mode when there is no profile (controls are hidden instead of guessed);
- `phonelab diagnose` (or a button in the panel) collects power_supply, IIO, thermal and backlight info and drafts a profile, never guessing values that could harm the battery (e.g. it never uses `constant_charge_voltage_max` as the full voltage);
- the panel re-applies charge and screen settings because the kernel resets them on boot and on charger reconnect.

I'd really appreciate reports from other devices, especially the ones with good mainline battery/charger support (OnePlus 6, Xiaomi, Samsung A5 2015…). Template: https://github.com/victorcosta/PhoneLab/issues/new?template=device-report.yml

Repo: https://github.com/victorcosta/PhoneLab

---

## Comunidades brasileiras (r/linuxbrasil, r/brdev, fórum Diolinux, grupos de Telegram)

**Título:** Transformei um celular velho num servidor de casa: bloqueio de anúncios na rede toda, nomes .lan e loja de apps (projeto aberto, em português)

Tinha um Nexus 5 parado na gaveta. Instalei o postmarketOS (Linux de verdade, não Android) e montei um painel em volta: o **PhoneLab**.

O que ele faz:
- **bloqueia anúncios e rastreadores na casa toda** (AdGuard Home), inclusive na TV e no celular da família, sem instalar nada neles;
- **endereços com nome**: `notas.casa.lan`, `arquivos.casa.lan` em vez de `192.168.0.42:8085`;
- **loja de apps com um clique**: Vaultwarden (senhas), Syncthing, File Browser, Navidrome (música), Memos, ntfy, Radicale, Forgejo;
- **HTTPS com certificado da casa** e **acesso de fora pelo WireGuard** (o bloqueio continua valendo no 4G);
- **cuida da bateria** para ficar na tomada 24 h: limite de carga, tela apagada, temperatura e alertas no celular.

A instalação é um comando no celular e o resto é feito no navegador (senha, nome, domínio e bloqueador). O guia completo, do desbloqueio do aparelho ao roteador, está em português, com os tropeços reais e como resolver. Tem até instruções para Deco, TP-Link e modem de operadora, e um aviso sobre CGNAT para quem quiser acessar de fora.

É código aberto (MIT), feito em Go sem dependências. Se você tem um celular antigo compatível com postmarketOS, o painel gera um relato do aparelho com um clique: ajuda muito a dar suporte a mais modelos.

https://github.com/victorcosta/PhoneLab
