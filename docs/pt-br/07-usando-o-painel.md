# 7. Usando o painel

Abra `http://phonelab.lan` (ou `http://IP:8090`) e entre com a senha do painel.

> 📱 **Como app no celular:** iPhone → Safari → Compartilhar → **Adicionar à Tela de Início**. Android → Chrome → ⋮ → **Adicionar à tela inicial**. Abre em tela cheia e funciona no Wi-Fi de casa.

## Início
Atalhos dos apps instalados (inclusive AdGuard e Netdata), CPU, memória, temperatura, bateria, resumo do bloqueio de anúncios e status dos serviços.

Os atalhos se adaptam: se você abriu o painel pelo **nome** (`phonelab.lan`), eles usam nomes (`adguard.phonelab.lan`); se abriu pelo **IP**, usam `IP:porta` — útil quando o DNS do aparelho não está apontando para o servidor.

## Sistema
Gráficos de 1 h ou 24 h (CPU, memória, temperatura da CPU e da bateria, nível da bateria, rede), armazenamento, Wi-Fi (sinal, velocidade do link e um gráfico de sinal — bom para achar o melhor lugar para o aparelho) e o **limite de carga** (capítulo 8).

O histórico é salvo em disco e sobrevive a reinícios.

## DNS
- **Visão geral** — proteção liga/desliga, consultas por hora, mais bloqueados, mais acessados e aparelhos. Em cada site: 🚫 bloquear, ✅ liberar, 👁 esquecer.
- **Aparelhos** — todos os aparelhos que usam a rede, com nome **e** IP. Dê nomes ("iPhone da Ana") e **bloqueie/desbloqueie** a internet de um aparelho com um clique.
- **Consultas** — o registro em tempo real com busca e filtro "Bloqueadas". *Um app parou de funcionar?* Filtre por Bloqueadas, ache o domínio e libere.
- **Regras e privacidade** — seus bloqueios/liberações e os botões de limpar o registro e zerar estatísticas.

Sobre o **esquecer**: o AdGuard não permite apagar um site só das estatísticas. O painel apaga os registros dele, para de registrá-lo e o esconde das listas do painel. No próprio AdGuard ele ainda pode aparecer nos "mais acessados" por até 24 h, a menos que você zere as estatísticas.

Sobre **bloquear aparelho**: o AdGuard para de responder a ele — sem DNS, nenhum site abre enquanto estiver no Wi-Fi de casa. Um aparelho com DNS próprio ou nos dados móveis escapa do bloqueio.

## Apps
A loja. Cada app tem descrição, consumo de memória estimado e um botão **Instalar** que baixa o app, cria o serviço, ganha o endereço `app.phonelab.lan` e libera o firewall — com a saída aparecendo ao vivo. **Acesso** mostra usuário e senha gerados na instalação. **Desinstalar** desfaz tudo e pergunta se você quer apagar os dados.

| App | Para quê | RAM aprox. |
|---|---|---|
| File Browser | Arquivos pelo navegador | 15 MB |
| Syncthing | Sincronizar pastas com o computador | 40 MB |
| Memos | Notas rápidas | 30 MB |
| ntfy | Notificações (alertas do PhoneLab no celular) | 15 MB |
| Radicale | Calendário e contatos (o iPhone conecta nativamente) | 25 MB |
| Navidrome | Seu "Spotify" com as suas músicas | 40 MB |
| Forgejo | GitHub caseiro | 110 MB |

Quer outro app? Veja [Adicionar um app à loja](adicionar-app.md).

## Serviços
Iniciar, parar, reiniciar e ver logs. Parar serviços críticos (AdGuard, rede, firewall) pede confirmação, explicando o que acontece.

## Caddy
Lista de endereços, **Adicionar endereço** (nome + porta → `nome.phonelab.lan`, já com a porta liberada no firewall) e um editor do Caddyfile que **valida antes de aplicar** e volta sozinho para a versão anterior se o Caddy recusar.

## Ajustes
- **Aparência**: tema automático, claro ou escuro.
- **Atualizações** do sistema (`apk upgrade`) com a saída ao vivo.
- **Atualizar o painel**: envie o `.tar.gz` do Release; ele confere o arquivo, testa e troca. Tem botão de voltar para a versão anterior.
- **Alertas no celular** (com o ntfy instalado): bateria baixa ou quente, CPU quente, memória cheia, AdGuard parado, servidor reiniciado.
- **Senha do painel**.
- **Tela do servidor**: manter apagada ou ajustar o brilho.
- **Energia**: reiniciar e desligar (com confirmação).

---
← [6. Roteador e aparelhos da casa](06-roteador-e-aparelhos.md) · Próximo: [8. Bateria e energia →](08-bateria-e-energia.md)
