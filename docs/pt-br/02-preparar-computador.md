# 2. Preparar o computador

Você precisa de duas coisas no computador:

1. **`adb` e `fastboot`** — para falar com o celular pelo cabo USB.
2. **`pmbootstrap`** — para montar a imagem do Linux. Ele **só roda em Linux**, então no Mac e no Windows usamos uma máquina virtual Linux.

> 💡 **Antes de instalar qualquer coisa, confira o que já existe.** Muita gente já tem o `adb` por causa do Android Studio.

```sh
# no computador
which adb fastboot
```

## Mac

### adb e fastboot

Se o `which` acima não mostrou nada:

```sh
# no Mac (precisa do Homebrew)
brew install --cask android-platform-tools
```

### Máquina Linux com OrbStack

O OrbStack cria uma máquina Linux leve que conversa com o Mac.

```sh
# no Mac
brew install --cask orbstack
open -a OrbStack
```

No OrbStack, crie uma máquina **Debian** (versão mais recente, arquitetura padrão). Depois, no Terminal:

```sh
# no Mac
orb -m debian
```

O prompt muda para algo como `voce@debian`. A partir daqui você está **dentro do Linux**.

> Avisos de `setlocale: LC_CTYPE` são inofensivos. Para sumirem: `echo 'export LC_ALL=C.UTF-8' >> ~/.bashrc`

> ⚠️ O OrbStack abre na pasta do Mac (ex.: `/Users/voce/code`). Vá para a pasta do Linux com `cd ~` antes de continuar — o pmbootstrap funciona melhor no disco do próprio Linux.

## Linux

```sh
# Debian/Ubuntu
sudo apt install adb fastboot
```

Você já está no Linux: pule para "Instalar o pmbootstrap".

## Windows

Use o **WSL** (Subsistema do Windows para Linux) com Ubuntu ou Debian para o `pmbootstrap`, e as **Platform Tools** do Android (adb/fastboot) instaladas no próprio Windows — o WSL não enxerga USB sem configuração extra.

> O caminho do Windows ainda não foi testado do começo ao fim pelo projeto. Se você fizer, conte numa issue!

## Instalar o pmbootstrap (dentro do Linux)

A versão dos repositórios das distribuições costuma estar desatualizada; use a do projeto:

```sh
# na máquina Linux
cd ~
sudo apt update && sudo apt install -y git python3 openssl kpartx procps util-linux
git clone https://gitlab.postmarketos.org/postmarketOS/pmbootstrap.git
echo 'alias pmbootstrap=~/pmbootstrap/pmbootstrap.py' >> ~/.bashrc && . ~/.bashrc
pmbootstrap --version
```

> O `git` pode avisar que está redirecionando para `gitlab.nura.eco`. É normal: o postmarketOS mudou de nome para **Nura** em 2026 e os endereços antigos redirecionam para os novos.

> Sem o `kpartx` o pmbootstrap para com *"Can't find all programs required"*. Ele já está na lista acima.

---
← [1. Escolher o aparelho](01-escolher-aparelho.md) · Próximo: [3. Instalar o Linux no celular →](03-instalar-linux.md)
