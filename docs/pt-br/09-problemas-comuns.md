# 9. Problemas comuns

Cada item: **sintoma → causa → solução**. Quase todos aconteceram de verdade durante a primeira instalação do projeto.

## Instalação

### O computador não vê o celular
`adb devices` e `fastboot devices` vêm vazios, mesmo com a depuração USB ligada.

**Causa:** quase sempre físico — cabo que só carrega, adaptador/hub USB-C que só passa energia, ou sujeira na porta micro-USB.
**Solução:** troque o cabo (use um que você sabe que passa arquivos), ligue direto sem hub, limpe a porta com um palito de madeira. No Mac, confira se o celular aparece no USB:
```sh
system_profiler SPUSBHostDataType | grep -i -A4 -E "google|lg|android|nexus"
```
Se não aparece nada aqui, nenhuma configuração no Android resolve.

### "Select USB configuration": o que escolher?
**MTP** (ou PTP). Isso fica nas Opções do desenvolvedor do Android e não é o que faz o `adb` funcionar — o que importa é a Depuração USB.

### Segurei volume baixo e caiu no bootloader original, não no lk2nd
**Causa:** o bootloader original pega a tecla se ela for apertada cedo.
**Solução:** ligue só com o power e aperte o volume baixo **quando a tela com `lk2nd` aparecer**.

### `fastboot devices` vazio com o lk2nd na tela
**Causa:** o lk2nd não está no modo fastboot (só mostrando o logo) ou o Mac não percebeu a troca de dispositivo USB.
**Solução:** entre no modo fastboot do lk2nd (item acima) e tire/recoloque o cabo.

### "Invalid sparse file format at header magic"
Não é erro. O fastboot está dividindo a imagem em partes. Espere.

### `pmbootstrap init` configurou `qemu`/`amd64`
**Causa:** apertar Enter em todas as perguntas aceita o padrão (uma máquina virtual).
**Solução:** use `pmbootstrap config device FABRICANTE-CODINOME` e os outros `pmbootstrap config` do [capítulo 3](03-instalar-linux.md#33-configurar-o-pmbootstrap).

### `Can't find all programs required to run pmbootstrap: kpartx`
`sudo apt install -y kpartx`

### Erro de `binfmt` / `qemu-ppc64le` no OrbStack
O pmbootstrap tentou remover um emulador que o OrbStack controla. Não impede o `pmbootstrap install`.

### Rodei o comando na máquina errada
Confira o prompt antes de colar: `voce@debian` (VM Linux), `➜` (Mac) ou `phonelab:~$` (celular). O instalador do PhoneLab no Mac para logo no início (não encontra o `apk`). Se algo foi copiado para `/usr/local/bin` ou `/etc` do Mac por engano, apague.

### Colei vários comandos e o último não rodou
A última linha ficou sem Enter. Aperte Enter, ou junte os comandos com `&&` numa linha só.

## DNS

### O celular servidor não resolve nomes (`bad address`, `DNS: transient error`)
**Causa:** o `systemd-resolved` travou ou foi desligado e o `/etc/resolv.conf` ainda aponta para ele (`127.0.0.53`), ou o NetworkManager reescreveu o arquivo.
**Solução:** o instalador já resolve. Manualmente:
```sh
sudo systemctl mask --now systemd-resolved systemd-resolved-varlink.socket systemd-resolved-monitor.socket
printf '[main]\ndns=none\nrc-manager=unmanaged\n' | sudo tee /etc/NetworkManager/conf.d/phonelab-dns.conf
sudo rm -f /etc/resolv.conf
printf 'nameserver 1.1.1.1\nnameserver 9.9.9.9\n' | sudo tee /etc/resolv.conf
```
`mask` (e não só `disable`) é necessário: outros serviços reativam o resolved.

### A porta 53 está ocupada
`sudo ss -lntup | grep ':53 '` mostra `systemd-resolve` → mesmo caso do item acima.

### `http://phonelab.lan` vai para uma pesquisa no Google
Digite com `http://`. Depois da primeira vez o navegador costuma lembrar.

### `phonelab.lan` não abre num aparelho (`ERR_NAME_NOT_RESOLVED`)
Teste: `dig @IP_DO_SERVIDOR phonelab.lan +short` (pergunta direto ao AdGuard) e `dig phonelab.lan +short` (usa o DNS que o aparelho está usando).
- O primeiro vazio → falta a reescrita no AdGuard (o painel cria sozinho; confira em Filtros → Reescritas de DNS: `phonelab.lan` **e** `*.phonelab.lan` — o coringa não cobre o domínio "pelado").
- Só o segundo vazio → o aparelho usa outro DNS: veja [aparelhos que fogem do DNS](06-roteador-e-aparelhos.md#63-aparelhos-que-fogem-do-dns-da-rede) (DNS privado, Retransmissão Privada, VPN, IPv6, DNS manual no aparelho).

### No Mac aparece um `8.8.8.8` "Supplemental" em `scutil --dns`
É uma VPN (ex.: Pritunl) impondo DNS. Use a regra `/etc/resolver/lan` do [capítulo 6](06-roteador-e-aparelhos.md#mac-com-vpn).

### Um app ou site parou de funcionar
Painel → DNS → Consultas → filtro **Bloqueadas** → procure o domínio → ✅ liberar.

## Painel

### Atalho do AdGuard/Netdata não abre
Se abriu o painel pelo IP, os atalhos usam `IP:porta`. Se abriu pelo nome, usam `adguard.DOMÍNIO` — que depende do DNS do aparelho apontar para o servidor.

### A porta de um endereço novo não abre pelo IP
Endereços adicionados pela página **Caddy** liberam a porta sozinhos. Se você editou o Caddyfile à mão pelo SSH, aplique pelo painel uma vez para sincronizar o firewall.

### O painel atualizado não abre
Pelo SSH:
```sh
sudo mv /usr/local/bin/phonelab.bak /usr/local/bin/phonelab && sudo systemctl restart phonelab
```

### Esqueci a senha do painel
Pelo SSH: `sudo phonelab reset-password`. O assistente de primeiro acesso volta no próximo acesso; apps, dados e configurações continuam.

## Energia

### A tela acendeu / o limite de carga sumiu depois de reiniciar
Na versão atual o painel reaplica a cada 30 s. Se continuar, confira se o serviço está rodando: `systemctl status phonelab`. Se os controles nem aparecem, rode **Ajustes → Diagnóstico do aparelho**: o painel pode não ter reconhecido o perfil do seu aparelho.

### Com limite de 80% parou de carregar em ~60%
Era o modo antigo (por tensão) numa bateria desgastada. A versão atual pausa pela porcentagem. Se o card mostra "(modo aproximado)", o kernel do seu aparelho não deixa pausar a carga — escolha 90% para compensar.

### A bateria cai mesmo na tomada
A entrada está limitada (ex.: 500 mA) ou a fonte é fraca. Use carregador de tomada de 1 A+ e mantenha a tela apagada. Em Sistema → Bateria aparece a corrente de entrada.

### Apertei o power e o servidor desligou
O instalador desativa o toque rápido. Se aconteceu antes disso, ligue de novo segurando o power.

---
Não achou o seu problema? Abra uma issue com: aparelho, versão do PhoneLab (Ajustes), o que fez, o que esperava e a saída de `journalctl -u phonelab -n 50`.

← [8. Bateria e energia](08-bateria-e-energia.md) · [Índice](README.md) · Próximo: [10. HTTPS da casa →](10-https.md)
