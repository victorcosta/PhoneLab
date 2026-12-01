# 4. Primeiro acesso

## 4.1 Entrar pelo cabo USB

Com o cabo ligado, o postmarketOS cria uma rede pelo USB e o celular fica no endereço **`172.16.42.1`**.

```sh
# no computador
ping -c 3 172.16.42.1
ssh user@172.16.42.1
```

Na primeira vez, responda `yes`. Se você copiou a chave SSH (`ssh_keys True`), entra sem senha; senão, use a senha escolhida no `pmbootstrap install`.

Você deve ver algo como `Welcome to Nura! o/` e o prompt `phonelab:~$`.

## 4.2 Conectar no Wi-Fi

```sh
# no celular
nmcli device wifi list
sudo nmcli device wifi connect "NOME_DA_REDE" password "SENHA_DO_WIFI"
ip -4 addr show wlan0
```

Anote o IP (ex.: `192.168.68.71`). A partir de agora você pode entrar **pelo Wi-Fi**, sem cabo:

```sh
# no computador
ssh user@192.168.68.71
```

O Wi-Fi reconecta sozinho depois de reiniciar.

> O endereço `172.16.42.1` só existe com o cabo **e** a rede USB ativa. Se o `ssh` por ele travar (*Operation timed out*), use o IP do Wi-Fi.

## 4.3 Conferir o básico

```sh
# no celular
ping -c 2 1.1.1.1                       # internet por IP
cat /sys/class/power_supply/*/capacity  # bateria (%)
free -m                                  # memória
```

Se o `ping 1.1.1.1` funciona mas nomes de sites não resolvem (`bad address`), não se preocupe: o instalador do próximo capítulo arruma o DNS do sistema.

## 4.4 Cuidado com o botão de power

Por padrão, **um toque no power desliga o sistema**. O instalador do PhoneLab muda isso (toque rápido passa a não fazer nada). Até lá, não aperte. Para desligar de propósito: `sudo poweroff`.

---
← [3. Instalar o Linux no celular](03-instalar-linux.md) · Próximo: [5. Instalar o PhoneLab →](05-instalar-phonelab.md)
