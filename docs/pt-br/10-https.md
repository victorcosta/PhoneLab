# 10. HTTPS da casa

Com o HTTPS ligado, os endereços da casa também abrem com `https://` (cadeado no navegador). Ele é necessário para:

- o **Vaultwarden** (cofre de senhas): o navegador e o app Bitwarden recusam cofre sem HTTPS;
- o **ntfy no iPhone** e o painel instalado como **app no Android** (o Chrome só instala app completo com HTTPS).

Os endereços `http://` continuam funcionando. Nada quebra para quem ainda não instalou o certificado.

## 10.1 Ligar

No painel: **Ajustes → HTTPS da casa →** ligue a chave.

O Caddy cria uma **autoridade certificadora da casa** (um certificado raiz que só existe no seu servidor) e, com ela, um certificado para cada endereço. O certificado raiz vale por 10 anos; os dos endereços são renovados sozinhos.

Como essa autoridade é só sua, os aparelhos não confiam nela de fábrica. Instale o certificado raiz **uma vez em cada aparelho**: em **Ajustes → HTTPS da casa → Baixar certificado da casa**.

> 🔒 O arquivo baixado é só a parte **pública** do certificado; pode ficar no Downloads sem problema. A chave privada nunca sai do servidor.

## 10.2 iPhone e iPad

1. Abra o painel no **Safari** (outros navegadores não instalam perfis) e toque em **Baixar certificado da casa** → **Permitir**.
2. **Ajustes → Perfil Transferido** (aparece no topo) → **Instalar** → digite o código do aparelho → **Instalar**.
3. **Ajustes → Geral → Sobre → Ajustes de Confiança de Certificados** → ligue o certificado do PhoneLab → **Continuar**.

O passo 3 é o que mais esquecem: sem ele, o perfil fica instalado mas o Safari continua avisando.

## 10.3 Android

1. Baixe o certificado pelo Chrome.
2. **Configurações → Segurança e privacidade → Mais configurações de segurança → Criptografia e credenciais → Instalar um certificado → Certificado CA** → **Instalar assim mesmo** → escolha o arquivo baixado.

Os nomes mudam um pouco entre fabricantes; se não achar, procure "certificado" na busca das Configurações.

- O **Chrome** passa a confiar.
- O **Firefox** usa a lista dele: **Configurações → Sobre o Firefox**, toque 5 vezes no logo, volte e ligue **Usar certificados CA de terceiros**.
- Outros apps podem não confiar em certificados instalados pelo usuário (limitação do Android). O app do Bitwarden confia.

## 10.4 Mac

1. Baixe o certificado e dê dois cliques: ele abre no **Acesso às Chaves** (escolha o chaveiro **Sistema** ou **início de sessão**).
2. Dê dois cliques no certificado do PhoneLab → **Confiar** → **Ao usar este certificado: Confiar sempre** → feche e digite a senha do Mac.

Safari e Chrome passam a confiar. O Firefox recente também (ele usa o certificado do sistema); se não, veja abaixo.

## 10.5 Windows

1. Dê dois cliques no arquivo → **Instalar Certificado** → **Máquina Local** → **Colocar todos os certificados no repositório a seguir** → **Procurar** → **Autoridades de Certificação Raiz Confiáveis** → **Concluir**.
2. Feche e abra o navegador.

## 10.6 Firefox no computador

Se o Firefox ainda avisar: **Configurações → Privacidade e Segurança → Certificados → Ver certificados → Autoridades → Importar** → escolha o arquivo → marque **Confiar nesta CA para identificar sites**.

## 10.7 Conferir

Abra `https://SEU-DOMÍNIO` (ex.: `https://nexus.lan`). O cadeado deve aparecer sem aviso. Se aparecer aviso:

- o certificado não foi instalado neste aparelho, ou (no iPhone) faltou o passo 3;
- o HTTPS foi desligado e ligado de novo depois de **apagar os dados do Caddy**: aí a autoridade mudou e é preciso baixar e instalar o certificado de novo.

## 10.8 Desligar

**Ajustes → HTTPS da casa →** desligue a chave. Os endereços `https://` param de abrir; os `http://` continuam. O Vaultwarden deixa de funcionar até você ligar de novo.

## 10.9 Teste de PWA e ntfy (para quem testa o PhoneLab)

Roteiro para validar no aparelho real, depois de ligar o HTTPS e instalar o certificado:

- **Android (Chrome):** abra `https://DOMÍNIO` → menu ⋮ → **Instalar app**. O painel deve abrir em tela cheia, com ícone próprio e sem a barra do navegador.
- **iPhone (ntfy):** com o app **ntfy** instalado no servidor, no app ntfy do iPhone adicione o servidor `https://ntfy.DOMÍNIO` e assine o tópico mostrado na página do app. Em **Ajustes → Alertas → Enviar teste**, a notificação deve chegar.

---
← [9. Problemas comuns](09-problemas-comuns.md) · [Índice do guia](README.md) · Próximo: [11. Acesso de fora de casa →](11-acesso-remoto.md)
