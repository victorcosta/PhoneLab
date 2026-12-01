# 3. Instalar o Linux no celular

> ⚠️ **Faça backup.** Gravar o sistema apaga tudo no celular.

Os exemplos usam o Nexus 5 (`lg-hammerhead`). Para outro aparelho, troque o fabricante e o codinome e confira a página dele na wiki do postmarketOS/Nura — principalmente a parte de "Installation", que pode ter passos próprios.

## 3.1 Conectar o celular

1. No Android, ative as **Opções do desenvolvedor** (Configurações → Sobre → toque 7× em "Número da versão").
2. Nas Opções do desenvolvedor, ative a **Depuração USB**.
3. Conecte o cabo e, no computador:

```sh
# no computador
adb devices
```

O celular pergunta se permite a depuração: marque **"Sempre permitir"** e toque em OK. Deve aparecer um número seguido de `device`.

> 🔌 **Não apareceu nada?** O suspeito nº 1 é o **cabo** (muitos só carregam) ou o adaptador/hub USB-C. Teste no Mac com:
> `system_profiler SPUSBHostDataType | grep -i -A4 -E "google|lg|android"`
> Se não aparece nada ali, o problema é físico — troque o cabo. Veja [Problemas comuns](09-problemas-comuns.md#o-computador-não-vê-o-celular).

## 3.2 Entrar no bootloader e desbloquear

```sh
# no computador
adb reboot bootloader
fastboot devices
```

O celular mostra a tela do bootloader (no Nexus 5, um robô deitado). Confira se já está desbloqueado:

```sh
# no computador
fastboot oem device-info
```

Se aparecer `Device unlocked: false`:

```sh
# no computador — APAGA TUDO
fastboot oem unlock
```

Confirme na tela do celular com os botões de volume e power.

> Aparelhos mais novos usam `fastboot flashing unlock` e exigem ativar "Desbloqueio de OEM" nas Opções do desenvolvedor antes.

## 3.3 Configurar o pmbootstrap

O `pmbootstrap init` faz várias perguntas e é fácil apertar Enter e ficar com o padrão errado (`qemu`/`amd64`). Prefira configurar **um valor por comando**:

```sh
# na máquina Linux
pmbootstrap init            # aceite o padrão das pastas; pode cancelar depois do pmaports baixar
pmbootstrap config device lg-hammerhead
pmbootstrap config ui console
pmbootstrap config extra_packages openssh
pmbootstrap config hostname phonelab
pmbootstrap config ssh_keys True
pmbootstrap config build_pkgs_on_install False
pmbootstrap config device          # deve mostrar lg-hammerhead
```

- **`ui console`**: sem interface gráfica — economiza memória (é um servidor).
- **`ssh_keys True`**: copia a sua chave SSH, para entrar sem senha.
- **Canal (`edge` ou estável)**: para aparelhos *testing* o `edge` costuma ser o mais garantido.

> No Mac com OrbStack pode aparecer um erro de `binfmt`/`qemu-ppc64le` ao trocar de configuração. É o pmbootstrap tentando remover um emulador que o OrbStack controla. Não impede a montagem da imagem.

## 3.4 Montar a imagem

```sh
# na máquina Linux
pmbootstrap install
```

Ele pede a **senha do usuário** do celular (`user`). Escolha uma senha decente: o SSH vai ficar aberto na sua rede. No fim aparece um resumo com "FLASHING INFORMATION".

Exporte os arquivos e copie para uma pasta do Mac (o `-L` copia o arquivo de verdade em vez do atalho):

```sh
# na máquina Linux (OrbStack)
pmbootstrap export
mkdir -p /Users/SEU_USUARIO_DO_MAC/phonelab-imagem
cp -L /tmp/postmarketOS-export/* /Users/SEU_USUARIO_DO_MAC/phonelab-imagem/ 2>/dev/null
ls -lh /Users/SEU_USUARIO_DO_MAC/phonelab-imagem/
```

Você vai ver `boot.img`, `lg-hammerhead.img` (o sistema) e, em alguns aparelhos, `lk2nd.img`.

> No Linux "de verdade" você pode usar `pmbootstrap flasher` direto. No Mac/Windows, a VM não enxerga o USB — por isso gravamos com o `fastboot` do computador.

## 3.5 Gravar no celular

### Aparelhos com lk2nd (como o Nexus 5)

O **lk2nd** é um bootloader auxiliar. Ele vai primeiro:

```sh
# no computador, com o celular no bootloader
cd ~/phonelab-imagem
fastboot flash boot lk2nd.img
fastboot reboot
```

Agora o detalhe que mais confunde: para entrar no **modo fastboot do lk2nd**, o volume baixo tem que ser apertado **depois** que a tela acende. Se apertar cedo, quem pega a tecla é o bootloader original.

1. Se ele cair no robô deitado de novo, segure o power ~10 s para desligar.
2. Ligue só com o **power**.
3. Quando aparecer a tela com `lk2nd-msm8974` embaixo, **segure o volume baixo**.
4. Deve aparecer o menu do lk2nd.

```sh
# no computador
fastboot devices     # se vier vazio, tire e recoloque o cabo
fastboot flash boot boot.img
fastboot flash userdata lg-hammerhead.img
fastboot reboot
```

> ⚠️ Só rode o `flash boot boot.img` com o **lk2nd** na tela. No bootloader original ele apagaria o lk2nd.

O `flash userdata` demora alguns minutos (1,2 GB). A mensagem *"Invalid sparse file format at header magic"* não é erro: ele só divide a imagem em partes.

### Aparelhos sem lk2nd

Siga a seção "Installation" da página do seu aparelho — normalmente é só `fastboot flash boot boot.img` e `fastboot flash userdata <aparelho>.img`.

Depois do reboot aparece o logo do postmarketOS/Nura e, em seguida, texto de inicialização.

---
← [2. Preparar o computador](02-preparar-computador.md) · Próximo: [4. Primeiro acesso →](04-primeiro-acesso.md)
