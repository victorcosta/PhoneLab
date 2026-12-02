# Perfis de aparelho

Tudo o que é específico de um celular — onde fica o carregador, como pausar a carga, como ler a temperatura da bateria — fica num arquivo JSON em [`panel/devices/`](../../panel/devices/).

**Sem perfil, o PhoneLab funciona** (DNS, apps, painel, bateria básica): ele detecta sozinho a primeira bateria e o primeiro carregador em `/sys/class/power_supply` e esconde os controles que não consegue usar.

## Como o perfil é escolhido

1. Se a config tem `"device": "algum-id"`, usa esse.
2. Senão, compara `/proc/device-tree/compatible` com o campo `compatible` de cada perfil.
3. Perfis em `/etc/phonelab/devices/*.json` têm prioridade — útil para testar sem recompilar.

O perfil em uso aparece em **Ajustes → Atualizar o painel**.

## Formato

Exemplo completo: [`lg-hammerhead.json`](../../panel/devices/lg-hammerhead.json). Todos os blocos depois de `charger_dir` são opcionais.

| Campo | O que é |
|---|---|
| `id`, `name` | Identificador (`fabricante-codinome`) e nome amigável |
| `compatible` | Strings de `/proc/device-tree/compatible` que identificam o aparelho |
| `battery_dir` / `charger_dir` | Pastas em `/sys/class/power_supply/` |
| `charge_pause` | Arquivo do carregador que liga/desliga a carga (`on`/`off`) — habilita o limite por porcentagem |
| `charge_voltage` | Arquivo da tensão de carga, com valores `full` e `reduced` (µV) — usado no modo aproximado |
| `input_current` | Arquivo do limite de corrente de entrada e o valor desejado (µA) |
| `battery_temp` | `type: "sysfs"` (arquivo direto, com `scale`) ou `type: "vadc-ratio"` (termistor num ADC IIO: canais `channel`, `gnd`, `vdd` e dados do NTC) |
| `device_temp` | Nome do sensor IIO com temperatura interna (ex.: `bmp280`) |
| `thermal_status` | Arquivo com o estado térmico do carregador e o significado de cada valor |
| `battery_health` | Opcional. Arquivos da bateria com a capacidade atual (`full`), a de fábrica (`design`) e os ciclos (`cycles`). Só declare se o kernel informa valores reais. Sem esse campo, o painel estima a saúde pelo máximo que a bateria alcança quando o carregador declara "Full" |
| `hardware`, `summary` | Para a tabela do README: processador/memória e uma observação curta. Depois de mexer, rode `make devices` |

## Descobrindo os dados do seu aparelho

O jeito mais fácil: no painel, **Ajustes → Diagnóstico do aparelho → Gerar relato**. Ou, pelo SSH, `phonelab diagnose`. Os dois geram o texto pronto para a issue "Relato de aparelho", com um rascunho de perfil (confira cada valor antes de usar: o rascunho só preenche o que dá para deduzir com segurança).

Sem o PhoneLab instalado, rode no celular e anexe a saída:

```sh
cat /proc/device-tree/compatible | tr '\0' '\n'
for d in /sys/class/power_supply/*; do echo "== $d ($(cat $d/type))"; ls $d; done
for d in /sys/bus/iio/devices/iio:device*; do echo "== $d $(cat $d/name)"; ls $d | grep -E 'label|input'; done
cat /sys/class/thermal/thermal_zone*/type
ls /sys/class/backlight/
```

Teste o perfil copiando para `/etc/phonelab/devices/` e reiniciando o painel (`sudo systemctl restart phonelab`). Funcionou? Abra um pull request com o arquivo em `panel/devices/`.
