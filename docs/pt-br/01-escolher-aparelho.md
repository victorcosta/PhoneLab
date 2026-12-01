# 1. Escolher o aparelho

O PhoneLab roda em cima do **postmarketOS** — agora chamado **Nura** — uma distribuição Linux para celulares baseada no Alpine Linux. Então a pergunta é: *o seu celular roda postmarketOS?*

## Como descobrir

1. Descubra o **codinome** do aparelho (ex.: Nexus 5 = `hammerhead`, fabricante `lg` → `lg-hammerhead`). Uma busca por "codinome do <modelo>" resolve.
2. Procure o aparelho na lista de dispositivos da wiki do postmarketOS/Nura.
3. Veja a **categoria**:

| Categoria | O que significa | Serve para o PhoneLab? |
|---|---|---|
| **main** | Quase tudo funciona, imagens prontas para baixar | ✅ Ótimo |
| **community** | Normalmente usável, pode faltar algo | ✅ Bom |
| **testing** | De "mal liga" a "quase tudo funciona" — **sem imagem pronta**, precisa montar com o `pmbootstrap` | ⚠️ Funciona se Wi-Fi e USB estiverem OK |
| **downstream** | Kernel antigo do fabricante | ❌ Evite |

Para um servidor, você **não** precisa de câmera, chamadas, som ou tela touch. Precisa de:

- ✅ **Wi-Fi** funcionando (essencial)
- ✅ **USB** funcionando (para a instalação e o primeiro acesso)
- ✅ **Carregar a bateria** (essencial — ele vai ficar na tomada)
- ➕ Desejável: leitura da bateria, controle de carga, controle da tela

> O Nexus 5 está na categoria **testing**, mas Wi-Fi, USB, carga e sensores funcionam bem — é o aparelho de referência do PhoneLab.

## Processador: 32 ou 64 bits

O PhoneLab funciona nos dois (ARMv7 de 32 bits e ARM64). Em 32 bits (como o Nexus 5), alguns apps da loja não existem — a loja só mostra o que roda no seu aparelho.

## Quanto de memória

| RAM | O que dá para rodar |
|---|---|
| 1 GB | DNS + painel + 1 ou 2 apps leves |
| 2 GB (Nexus 5) | DNS + painel + 4 a 6 apps leves |
| 3 GB ou mais | Folga para apps mais pesados (ex.: Forgejo) |

O DNS da casa vai rodar nele: **não sobrecarregue o aparelho**. O painel avisa quando a memória está alta.

## Aparelhos testados

Veja a tabela no [README principal](../../README.md#aparelhos-testados). Testou num aparelho novo? Abra uma issue "Relato de aparelho" — isso ajuda muito a próxima pessoa.

---
Próximo: [2. Preparar o computador →](02-preparar-computador.md)
