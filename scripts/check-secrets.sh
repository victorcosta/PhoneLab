#!/bin/sh
# Barra segredos e dados pessoais antes de irem para o repositório (que é público).
#
#   sh scripts/check-secrets.sh --staged   o que está no commit (gancho pre-commit; ative com: make hooks)
#   sh scripts/check-secrets.sh --all      todos os arquivos versionados (make check e CI)
#
# Exemplo intencional que parece segredo: ponha "secrets:allow" na mesma linha e explique no PR.
# Dados de exemplo (mock, docs) nunca devem parecer reais: use textos como "(exemplo)".

set -u
MODE="${1:---all}"
SELF="scripts/check-secrets.sh"
FAIL=0

# arquivos que nunca entram (chaves, config real do painel, sessões, senhas de apps, estado do WireGuard)
FILES='(^|/)(\.env(\..*)?|[^/]*\.(pem|key|p12|pfx|jks|keystore|kdbx)|id_(rsa|dsa|ecdsa|ed25519)|config\.json|sessions\.json|wireguard\.json|wg0\.conf|[^/]*\.info|settings\.local\.json|CLAUDE\.local\.md)$'

# conteúdo com cara de segredo
PAT='-----BEGIN [A-Z ]*PRIVATE KEY-----'
PAT="$PAT|gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,}"   # GitHub
PAT="$PAT|AKIA[0-9A-Z]{16}"                                          # AWS
PAT="$PAT|xox[abprs]-[A-Za-z0-9-]{10,}"                              # Slack
PAT="$PAT|sk-ant-[A-Za-z0-9_-]{20,}|sk-[A-Za-z0-9]{32,}"            # Anthropic / OpenAI
PAT="$PAT|AIza[0-9A-Za-z_-]{35}"                                     # Google
PAT="$PAT|\"password_sha256\" *: *\"[0-9a-fA-F]{64}\""              # senha do painel
PAT="$PAT|\"(adguard_pass|password|passwd|secret|token|private_key|api_key)\" *: *\"[^\"\$%{(<]{6,}\""
PAT="$PAT|PrivateKey *= *[A-Za-z0-9+/]{42,43}="                      # WireGuard
PAT="$PAT|(Senha|Password|Passwd|Token|Secret): *[A-Za-z0-9!@#*_.-]{10,}"
PAT="$PAT|[a-z]+://[^/:@ \"']+:[^/@ \"']{4,}@"                       # usuário:senha@ em URL

bad() { printf '\033[31m✗\033[0m %s\n' "$*"; FAIL=1; }

case "$MODE" in
--staged)
	FILELIST=$(git diff --cached --name-only --diff-filter=ACMR)
	# linhas adicionadas, com o nome do arquivo na frente
	HITS=$(git diff --cached -U0 --no-color --diff-filter=ACMR -- . ":(exclude)$SELF" |
		awk '/^\+\+\+ b\//{f=substr($0,7); next} /^\+/ && !/^\+\+\+/{print f ": " substr($0,2)}' |
		grep -E -- "$PAT" | grep -v 'secrets:allow')
	EMAIL=$(git config user.email || true)
	case "$EMAIL" in
	*@users.noreply.github.com) ;;
	*) bad "e-mail do commit ($EMAIL) não é o anônimo do GitHub. Rode: git config user.email ID+usuario@users.noreply.github.com (veja em github.com/settings/emails)" ;;
	esac
	;;
--all)
	FILELIST=$(git ls-files)
	HITS=$(git grep -nIE -- "$PAT" -- . ":(exclude)$SELF" | grep -v 'secrets:allow')
	;;
*)
	echo "uso: sh $SELF --staged|--all"; exit 2 ;;
esac

FOUND=$(printf '%s\n' "$FILELIST" | grep -E -- "$FILES")
if [ -n "$FOUND" ]; then
	bad "arquivo que não pode ir para o repositório:"
	printf '%s\n' "$FOUND" | sed 's/^/    /'
fi
if [ -n "$HITS" ]; then
	bad "texto com cara de chave ou senha:"
	# mostra onde, sem repetir o segredo inteiro na tela
	printf '%s\n' "$HITS" | cut -c1-90 | sed 's/^/    /; s/$/…/'
fi

if [ "$FAIL" = 1 ]; then
	echo
	echo "Commit bloqueado. Tire o segredo (e troque a senha/chave se ela já vazou em algum lugar)."
	echo "Se for um exemplo de propósito, marque a linha com: secrets:allow"
	exit 1
fi
[ "$MODE" = --all ] && echo "ok: nenhum segredo nos arquivos versionados"
exit 0
