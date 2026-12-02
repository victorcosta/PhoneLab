# 8. Bateria e energia

Um celular servidor fica **na tomada 24 h por dia**. Isso pede alguns cuidados.

## O risco: bateria estufada

Bateria de lítio mantida em 100% e quente envelhece rápido e pode **estufar** (a tampa levanta, a tela é empurrada). Se isso acontecer: desligue, desconecte da tomada e não use mais a bateria.

O PhoneLab reduz esse risco de três formas:

### 1. Limite de carga (Sistema → Bateria)
Escolha 60%, 70%, 80%, 90% ou sem limite. Com 80%, o painel **pausa a carga** em 80% e retoma em 75% — o celular continua funcionando pela tomada enquanto a carga está pausada.

Isso depende de o aparelho permitir pausar a carga (no Nexus 5, pelo campo `f_chg_config` do chip de carga). Se o kernel não permitir, o painel cai no **modo aproximado**: reduz a tensão máxima de carga. Aparece "(modo aproximado)" no card.

> **Por que não limitar só pela tensão?** Foi a primeira tentativa: 4,0 V costuma equivaler a ~80% numa bateria nova e em repouso. Numa bateria velha, a resistência interna faz a tensão subir antes durante a carga, e ela parava em ~60%. Pausar pela porcentagem é mais fiel.

### 2. Tela apagada (Ajustes → Tela do servidor)
A tela é o que mais gasta. Por padrão o PhoneLab mantém ela apagada; você pode acender e ajustar o brilho.

### 3. Corrente de entrada
Muitos kernels limitam a entrada a 500 mA (padrão USB), o que nem sempre dá conta do consumo. No Nexus 5 o PhoneLab sobe para 1,2 A — use um **carregador de tomada de 1 A ou mais**; a porta USB do computador limita por conta própria.

> Tudo isso é **reaplicado a cada 30 s**: no boot o kernel volta tudo ao padrão (antes dos drivers carregarem não adianta configurar), e reconectar o carregador também reseta os valores.

## Temperatura

O painel mostra a temperatura da CPU e, quando o perfil do aparelho permite, a **temperatura da bateria** e do interior do aparelho. No Nexus 5 a temperatura da bateria é **estimada** pelo termistor (±2–3 °C), porque o kernel não converte a leitura sozinho.

Alertas (com o ntfy): bateria acima de 45 °C, CPU acima de 65 °C, carregador acusando bateria quente.

Dicas: deixe o aparelho num lugar ventilado, fora do sol, longe do roteador (que esquenta) e sem capinha.

## Saúde da bateria

Funciona como no iPhone: o painel descobre **até onde a bateria consegue carregar**. Se, carregada até o fim (o carregador avisa que encheu), ela só chega a 82%, a saúde é **82%** e esses 82% passam a ser o **novo 100%** do painel.

- **Medir:** Sistema → Bateria → **Medir saúde da bateria**. Durante a medição o limite aparece em **Sem limite** e não pode ser trocado; quando a bateria encher (pode levar algumas horas), ele volta sozinho para o que você tinha escolhido. Sem limite de carga, o painel mede sozinho cada vez que a bateria enche.
- **Condição** (como no iPhone, com um degrau a mais por causa do inchaço):

  | Saúde | Condição |
  |---|---|
  | 80% ou mais | **Normal**: boa para ficar na tomada |
  | 70% a 79% | **Desgastada**: segura menos carga numa queda de energia; fique de olho no inchaço |
  | Abaixo de 70% | **Crítico**: mais risco de inchar; verifique a tampa e a tela e considere trocar |

  Com o ntfy instalado, o painel avisa uma vez quando a condição piora.
- **Escala nova:** a porcentagem do painel vira `leitura do kernel ÷ saúde × 100`. A leitura original continua aparecendo em letra pequena.
- **Limite de carga na escala nova:** com saúde de 82%, o limite de 80% pausa a carga quando o kernel lê 65,6% (80% de 82). O celular guarda menos carga para quando faltar energia, mas é o que a regra de três manda.
- **Precisão:** o painel usa a mediana das últimas 5 medições. Em aparelhos sem medidor de carga (como o Nexus 5) o kernel calcula a % pela tensão, então o número é uma **estimativa** e aparece marcado assim.
- **Trocou a bateria?** Use **Esquecer medições**.

Se o kernel informar a capacidade real (`charge_full` e `charge_full_design`, declarados no perfil em `battery_health`, veja [Perfis de aparelho](perfis-de-aparelho.md)), o painel usa esse dado e não estima.

## Desligar e reiniciar

Use **Ajustes → Energia** ou `sudo poweroff` / `sudo reboot`. Um toque no botão de power não faz nada (o instalador desativa isso); segurar o botão ainda desliga.

Enquanto o servidor reinicia (1–2 minutos), a casa fica sem DNS.

---
← [7. Usando o painel](07-usando-o-painel.md) · Próximo: [9. Problemas comuns →](09-problemas-comuns.md)
