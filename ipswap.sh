#!/bin/bash
# =============================================================================
#  ipswap v2 - OpenCode Changer
#  Bypass rate limits do OpenCode trocando IP automaticamente
#  Plug-and-play: ativa proxy ao iniciar, limpa ao sair
# =============================================================================
set -eEuo pipefail
trap 'cleanup; echo >&2; echo "  ✗ Erro inesperado. Execute: ipswap setup" >&2' ERR

VERSION="2.4"

# Se executado via sudo, usa o home do usuário real (não /root)
if [[ -n "${SUDO_USER:-}" && "$SUDO_USER" != "root" ]]; then
  export HOME="$(getent passwd "$SUDO_USER" | cut -d: -f6 2>/dev/null || eval echo "~$SUDO_USER")"
fi

# ---- Cores ----
R="\033[31m" G="\033[32m" Y="\033[33m" C="\033[36m" B="\033[1m" N="\033[0m"

# ---- Diretórios ----
CACHE_DIR="${XDG_CACHE_HOME:-$HOME/.cache}/ipswap"
CONFIG_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/ipswap"
PROXY_CACHE="$CACHE_DIR/proxies.txt"
WORKING_LIST="$CACHE_DIR/working.txt"
PROXY_ENV_FILE="$CONFIG_DIR/proxy.env"
USED_FILE="$CACHE_DIR/used.txt"
mkdir -p "$CACHE_DIR" "$CONFIG_DIR"

# ---- Config ----
CACHE_TTL=300
TEST_TIMEOUT=5
MAX_PROXIES=200
BATCH_SIZE=80
MIN_WORKING=40
WATCHDOG_INTERVAL=25
AUTO_RESTART_DELAY=2
MAX_RESTARTS=8
OPENCODE_TEST_TIMEOUT=10
HELLO_MESSAGE="Olá"
POOL_SIZE=40

# =============================================================================
#  UTILITÁRIOS
# =============================================================================
log()    { printf "  ${G}✓${N} %s\n" "$1" >&2; }
warn()   { printf "  ${Y}ℹ${N} %s\n" "$1" >&2; }
err()    { printf "  ${R}✗${N} %s\n" "$1" >&2; }
step()   { printf "  ${C}[%d/%d]${N} %s\n" "$1" "$2" "$3" >&2; }
has()    { command -v "$1" &>/dev/null; }

banner() {
  printf "${C}  ╔═══════════════════════════════════════╗${N}\n"
  printf "${C}  ║    🔄 OpenCode Changer v%-11s      ║${N}\n" "$VERSION"
  printf "${C}  ║    Bypass rate limits trocando IP    ║${N}\n"
  printf "${C}  ╚═══════════════════════════════════════╝${N}\n"
  echo
}

get_ip() {
  curl -s --max-time 5 --noproxy '*' "https://api.ipify.org?format=text" ||
  curl -s --max-time 5 --noproxy '*' "https://ifconfig.me/ip" ||
  echo ""
}

cleanup() {
  local p
  [[ -f /tmp/ipswap-opencode.pid ]] && p=$(</tmp/ipswap-opencode.pid) && kill "$p" 2>/dev/null || true
  rm -f /tmp/ipswap-opencode.pid /tmp/ipswap-watchdog.pid
}

# =============================================================================
#  PROXY GLOBAL (entre terminais)
# =============================================================================
apply_global() {
  local url="$1"
  cat > "$PROXY_ENV_FILE" <<-EOF
# ipswap v$VERSION — $(date)
export HTTP_PROXY="$url"
export HTTPS_PROXY="$url"
export NO_PROXY="localhost,127.0.0.1,::1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16"
EOF

  export HTTP_PROXY="$url"
  export HTTPS_PROXY="$url"
  export NO_PROXY="localhost,127.0.0.1,::1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16"

  # Atualiza o ambiente da sessão atual (equivale a rodar: source ~/.bashrc)
  source "$HOME/.bashrc" 2>/dev/null || true

  # systemd --user
  has systemctl && systemctl --user daemon-reload &>/dev/null 2>&1 &&
    systemctl --user set-environment HTTP_PROXY="$url" HTTPS_PROXY="$url" NO_PROXY="localhost,127.0.0.1,::1" 2>/dev/null || true

  # .bashrc (só adiciona se não existir o marker)
  local bashrc="$HOME/.bashrc"
  if ! grep -q "^# ipswap" "$bashrc" 2>/dev/null; then
    cat >> "$bashrc" <<-EOF

# ipswap — carrega proxy global se existir
if [[ -f "$PROXY_ENV_FILE" ]]; then
  source "$PROXY_ENV_FILE"
fi
EOF
  fi
}

unset_global() {
  rm -f "$PROXY_ENV_FILE"
  unset HTTP_PROXY HTTPS_PROXY NO_PROXY

  # Recarrega o ambiente (proxy.env não existe mais → limpa tudo)
  source "$HOME/.bashrc" 2>/dev/null || true

  has systemctl && systemctl --user daemon-reload &>/dev/null 2>&1 &&
    systemctl --user unset-environment HTTP_PROXY HTTPS_PROXY NO_PROXY 2>/dev/null || true
}

# =============================================================================
#  FONTES DE PROXY
# =============================================================================
PROXY_SOURCES=(
  "https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/http.txt"
  "https://raw.githubusercontent.com/ShiftyTR/Proxy-List/master/http.txt"
  "https://raw.githubusercontent.com/UptimerBot/proxy-list/main/http.txt"
  "https://raw.githubusercontent.com/MuRongDeHei/ProxyNode/main/http.txt"
  "https://raw.githubusercontent.com/vakhov/fresh-proxy-list/master/http.txt"
  "https://raw.githubusercontent.com/mertguvencli/http-proxy-list/main/proxy-list.txt"
  "https://raw.githubusercontent.com/Anonym0usWork1221/Free-Proxies/main/proxy.txt"
  "https://raw.githubusercontent.com/jetkai/proxy-list/main/online-proxies.txt"
  "https://raw.githubusercontent.com/roosterkid/openproxylist/main/HTTPS_RAW.txt"
  "https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/socks5.txt"
)

# spys.one — proxys BR com portas ofuscadas via XOR no JS (precisa decoder próprio)
SPYS_URL="https://spys.one/free-proxy-list/BR/"

fetch_spys() {
  # Erros aqui não devem disparar o trap global (curl/site podem falhar parcialmente)
  set +e
  local html packed array chars i n ch
  html=$(curl -sL --max-time 12 --noproxy '*' \
    -A "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36" \
    -d "xx00=&xpp=5&xf1=0&xf2=0&xf4=0&xf5=1&xf3=0" \
    "$SPYS_URL" 2>/dev/null)
  if [[ -z "$html" || "$html" != *"eval(function"* ]]; then set -e; return 1; fi

  # Extrai o código empacotado e o array do ofuscador
  packed=$(printf '%s' "$html" | sed -n "s/.*}('\([^']*\)',60,60,'.*/\1/p")
  array=$(printf '%s' "$html" | sed -n "s/.*,60,60,'\(.*\)'\.split.*/\1/p")
  if [[ -z "$packed" || -z "$array" ]]; then set -e; return 1; fi

  IFS='^' read -ra arr <<< "$array"
  chars="0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
  declare -A s
  n=$((${#arr[@]} - 1))
  for ((i=n; i>=0; i--)); do
    ch="${chars:$i:1}"
    [[ -n "${arr[$i]}" ]] && s[$ch]="${arr[$i]}"
  done

  # Avalia os assigns sequenciais p/ montar nome→valor (os pares XOR viram dígito)
  declare -A env
  IFS=';' read -ra assigns <<< "$packed"
  local a name rhs t1 t2
  for a in "${assigns[@]}"; do
    [[ -z "$a" ]] && continue
    name="${a%%=*}"; rhs="${a#*=}"
    [[ -n "${s[$name]:-}" ]] && name="${s[$name]}"
    if [[ "$rhs" == *^* ]]; then
      t1="${rhs%%^*}"; t2="${rhs#*^}"
      [[ -n "${s[$t1]:-}" ]] && t1="${s[$t1]}"
      [[ -n "${s[$t2]:-}" ]] && t2="${s[$t2]}"
      [[ "$t1" =~ ^[0-9]+$ ]] || t1="${env[$t1]}"
      [[ "$t2" =~ ^[0-9]+$ ]] || t2="${env[$t2]}"
      env[$name]=$(( t1 ^ t2 ))
    else
      [[ -n "${s[$rhs]:-}" ]] && rhs="${s[$rhs]}"
      [[ "$rhs" =~ ^[0-9]+$ ]] || rhs="${env[$rhs]}"
      env[$name]=$rhs
    fi
  done

  # Cada linha <tr> tem: IP + document.write com o port em pares (A^B)=dígito
  local row ip script pair port
  printf '%s' "$html" | sed 's/<\/tr>/<\/tr>\n/g' | while IFS= read -r row; do
    [[ "$row" == *onmouseover* ]] || continue
    ip=$(printf '%s' "$row" | grep -oE '[0-9]{1,3}(\.[0-9]{1,3}){3}' | head -1)
    script=$(printf '%s' "$row" | sed -n 's/.*<script>\([^<]*\)<\/script>.*/\1/p')
    [[ -n "$ip" && -n "$script" ]] || continue
    port=""
    while IFS= read -r pair; do
      port+=$(( ${env[${pair%%^*}]} ^ ${env[${pair#*^}]} ))
    done < <(printf '%s' "$script" | grep -oE '[A-Za-z][A-Za-z0-9]*\^[A-Za-z][A-Za-z0-9]*')
    [[ -n "$port" ]] && echo "$ip:$port"
  done
  set -e
}

fetch_one() {
  # Baixa UMA fonte (GitHub ou spys.one). Erros não matam o worker.
  local src="$1"
  if [[ "$src" == "$SPYS_URL" ]]; then
    fetch_spys 2>/dev/null || true
  else
    curl -sL --max-time 8 --noproxy '*' "$src" 2>/dev/null || true
  fi
}

fetch_proxies() {
  local -a all=()
  local jobs src line
  jobs=$(mktemp)

  for src in "${PROXY_SOURCES[@]}" "$SPYS_URL"; do
    printf '%s\n' "$src" >> "$jobs"
  done

  # Baixa todas as fontes em paralelo (antes: sequencial, ~100s parado)
  export SPYS_URL
  export -f fetch_one fetch_spys

  while IFS= read -r line; do
    line="${line//[[:space:]]/}"
    [[ -z "$line" || "$line" == "#"* ]] && continue
    if [[ "$line" =~ ^https?:// ]]; then
      all+=("$line")
    elif [[ "$line" =~ ^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+:[0-9]+$ ]]; then
      all+=("http://$line")
    fi
  done < <(xargs -a "$jobs" -P 11 -n1 -I{} bash -c 'fetch_one "$1"' _ {} | sort -u | shuf)

  rm -f "$jobs"
  [[ ${#all[@]} -eq 0 ]] && return 1

  # Amostra aleatória de até MAX_PROXIES (sem head → sem SIGPIPE)
  if [[ ${#all[@]} -gt "$MAX_PROXIES" ]]; then
    all=("${all[@]:0:$MAX_PROXIES}")
  fi
  printf "%s\n" "${all[@]}"
}

# =============================================================================
#  TESTE DE PROXY
# =============================================================================
test_proxy() {
  # Valida o proxy DE VERDADE: conecta em opencode.ai ATRAVÉS do proxy.
  # (antes usava --noproxy '*', que anula o --proxy e testava a conexão direta)
  local url="$1" tmp code t0 t1 ms

  tmp=$(mktemp)
  t0=$(date +%s%N)
  code=$(curl -s -o "$tmp" -w "%{http_code}" --max-time "$TEST_TIMEOUT" \
    --proxy "$url" "https://opencode.ai" 2>/dev/null || echo "000")
  t1=$(date +%s%N)
  ms=$(( (t1 - t0) / 1000000 ))

  # "000" = falhou; body vazio = proxy respondeu mas não entregou a página
  if [[ "$code" != "200" || ! -s "$tmp" ]]; then
    rm -f "$tmp"
    return 1
  fi
  rm -f "$tmp"

  echo "$ms"
}

test_proxies_batch() {
  # Testa todos os proxies EM PARALELO, mostrando cada um que está sendo testado.
  # (antes era sequencial: até ~26min parado e sem feedback)
  local -a proxies=("$@")
  local total=${#proxies[@]}
  [[ "$total" -eq 0 ]] && return 0

  export TEST_TIMEOUT
  export -f test_proxy
  printf "%s\n" "${proxies[@]}" \
    | xargs -P "$BATCH_SIZE" -n1 bash -c \
        'echo "    Testando $1..." >&2; r=$(test_proxy "$1" 2>/dev/null); [[ -n "$r" ]] && printf "%s|%s\n" "$r" "$1"; exit 0' _
}

# =============================================================================
#  CACHE PERSISTENTE
# =============================================================================
save_cache() {
  local ts
  ts=$(date +%s)
  > "$PROXY_CACHE"
  for p in "$@"; do
    echo "$ts|$p" >> "$PROXY_CACHE"
  done
}

load_cache() {
  [[ -s "$PROXY_CACHE" ]] || return 1
  local now
  now=$(date +%s)
  while IFS='|' read -r ts url; do
    [[ -z "$url" ]] && continue
    (( now - ts < CACHE_TTL )) && echo "$url"
  done < "$PROXY_CACHE"
}

# =============================================================================
#  ROTAÇÃO ENTRE EXECUÇÕES
# =============================================================================
mark_used() {
  local url="$1"
  [[ -z "$url" ]] && return 1
  grep -qxF "$url" "$USED_FILE" 2>/dev/null || echo "$url" >> "$USED_FILE"
}

unused_lines() {
  local used line url
  used="$(cat "$USED_FILE" 2>/dev/null || true)"
  while IFS= read -r line; do
    url="${line#*|}"
    grep -qxF "$url" <<<"$used" 2>/dev/null && continue
    echo "$line"
  done < "$WORKING_LIST"
}

# =============================================================================
#  BUSCAR MELHOR PROXY
# =============================================================================
best_proxy() {
  local -a working=()
  local p line url now

  # 1) Tenta cache primeiro (já testados, devem funcionar)
  local -a cached=()
  while IFS= read -r p; do [[ -n "$p" ]] && cached+=("$p"); done < <(load_cache 2>/dev/null || echo "")
  if [[ ${#cached[@]} -gt 0 ]]; then
    warn "Revalidando ${#cached[@]} proxies do cache (paralelo)..."
    while IFS= read -r line; do [[ -n "$line" ]] && working+=("$line"); done < <(test_proxies_batch "${cached[@]}" || true)
    if [[ ${#working[@]} -ge $POOL_SIZE ]]; then
      warn "Cache tem proxies funcionais!"
    fi
  fi

  # 2) Cache insuficiente — busca proxies novos
  if [[ ${#working[@]} -lt $POOL_SIZE ]]; then
    local -a fresh=()
    warn "Baixando listas de proxies (${#PROXY_SOURCES[@]} fontes + spys.one em paralelo)..."
    while IFS= read -r p; do [[ -n "$p" ]] && fresh+=("$p"); done < <(fetch_proxies 2>/dev/null || echo "")
    [[ ${#fresh[@]} -eq 0 ]] && { err "Nenhum proxy encontrado nas fontes."; return 1; }
    warn "Obtidos ${#fresh[@]} proxies. Testando contra opencode.ai (${BATCH_SIZE} em paralelo)..."
    while IFS= read -r line; do [[ -n "$line" ]] && working+=("$line"); done < <(test_proxies_batch "${fresh[@]}" || true)
  fi

  [[ ${#working[@]} -eq 0 ]] && { err "Nenhum proxy funcionando."; return 1; }

  # Ordena por latência
  printf "%s\n" "${working[@]}" | sort -t'|' -k1 -n > "$WORKING_LIST"

  # Persiste apenas os proxies VALIDADOS (não salva lista crua no cache)
  now=$(date +%s)
  > "$PROXY_CACHE"
  while IFS='|' read -r _lat url; do
    [[ -n "$url" ]] && echo "$now|$url" >> "$PROXY_CACHE"
  done < "$WORKING_LIST"

  # Rotação: pega o melhor proxy ainda não usado nesta rodada
  local best
  best=$(unused_lines | head -1)
  if [[ -z "$best" ]]; then
    rm -f "$USED_FILE"
    warn "Todos os proxies já foram usados. Reiniciando ciclo."
    best=$(head -1 "$WORKING_LIST")
  fi
  best=$(echo "$best" | cut -d'|' -f2)
  mark_used "$best"
  echo "$best"
}

next_proxy() {
  [[ -s "$WORKING_LIST" ]] || return 1
  # Pega um aleatório entre os ainda não usados
  local line
  line=$(unused_lines | shuf -n 1)
  [[ -z "$line" ]] && return 1
  line=$(echo "$line" | cut -d'|' -f2)
  mark_used "$line"
  echo "$line"
}

# =============================================================================
#  VALIDAÇÃO DO OPENCODE PELO PROXY (envia "Olá")
# =============================================================================
discard_proxy() {
  local url="$1" tmp lat cur
  [[ -z "$url" ]] && return 1
  mark_used "$url"

  # Remove do WORKING_LIST
  if [[ -f "$WORKING_LIST" ]]; then
    tmp=$(mktemp)
    while IFS='|' read -r lat cur; do
      [[ -n "$cur" && "$cur" != "$url" ]] && echo "$lat|$cur" >> "$tmp"
    done < "$WORKING_LIST"
    mv "$tmp" "$WORKING_LIST"
  fi

  # Remove também do cache persistente
  if [[ -f "$PROXY_CACHE" ]]; then
    tmp=$(mktemp)
    while IFS='|' read -r lat cur; do
      [[ -n "$cur" && "$cur" != "$url" ]] && echo "$lat|$cur" >> "$tmp"
    done < "$PROXY_CACHE"
    mv "$tmp" "$PROXY_CACHE"
  fi
}

test_opencode() {
  local url="$1"
  HTTP_PROXY="$url" HTTPS_PROXY="$url" \
    NO_PROXY="localhost,127.0.0.1,::1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16" \
    timeout "$OPENCODE_TEST_TIMEOUT" opencode run "$HELLO_MESSAGE" &>/dev/null
}

find_opencode_proxy() {
  # Testa proxies até achar um pelo qual o OpenCode responda.
  # Se a lista atual esgotar, busca mais proxies e continua — até o "Olá" ter resposta.
  local proxy tries=0 round=0 start elapsed fast=0 hinted=false
  while true; do
    ((round++)) || true
    proxy=$(next_proxy || best_proxy) || {
      warn "Nenhum proxy funcional na rodada #$round. Buscando mais proxies... (Ctrl+C para cancelar)"
      sleep 5
      continue
    }
    ((tries++)) || true
    start=$(date +%s)
    warn "[tentativa $tries] Validando OpenCode via $proxy (timeout ${OPENCODE_TEST_TIMEOUT}s)..."
    if test_opencode "$proxy"; then
      echo "$proxy"
      return 0
    fi
    elapsed=$(( $(date +%s) - start ))
    warn "OpenCode não respondeu em ${elapsed}s via $proxy — descartando (total: $tries)."
    discard_proxy "$proxy"
    if (( elapsed < 3 )); then
      ((fast++)) || true
      if ! $hinted && (( fast >= 8 )); then
        hinted=true
        warn "Muitas falhas rápidas seguidas — confira se o OpenCode está autenticado (opencode providers) e sem rate limit geral."
      fi
    else
      fast=0
    fi
  done
}

# =============================================================================
#  COMANDO: GO (principal)
# =============================================================================
cmd_go() {
  local nowatch=false noglobal=false
  local args=()

  while [[ $# -gt 0 ]]; do
    case "$1" in --no-watchdog) nowatch=true ;; --no-global) noglobal=true ;; *) args+=("$1") ;; esac
    shift
  done

  banner
  echo "  🚀 Modo Go: Proxy + OpenCode (plug-and-play)"
  echo

  step 1 3 "Buscando proxy funcional..."
  step 2 3 "Validando OpenCode pelo proxy (envia \"${HELLO_MESSAGE}\", timeout ${OPENCODE_TEST_TIMEOUT}s)..."
  local proxy
  proxy=$(find_opencode_proxy) || { err "Nenhum proxy respondeu ao OpenCode."; return 1; }
  log "Proxy OK: $proxy"

  step 3 3 "Iniciando OpenCode..."
  echo

  $noglobal || apply_global "$proxy"

  local restarts=0
  while true; do
    # Inicia watchdog em bg
    if ! $nowatch; then
      (
        local cur="$proxy"
        while true; do
          sleep "$WATCHDOG_INTERVAL"
          kill -0 "${opencode_pid:-0}" 2>/dev/null || exit 0
          test_proxy "$cur" &>/dev/null && continue

          warn "Proxy caiu! Buscando substituto..."
          local next
          next=$(find_opencode_proxy) || { err "Sem proxies."; kill "${opencode_pid:-0}" 2>/dev/null; exit 1; }
          [[ -z "$next" || "$next" == "$cur" ]] && { sleep 5; continue; }

          cur="$next"
          $noglobal || apply_global "$cur"
          log "Auto-switch: $cur"
          kill "${opencode_pid:-0}" 2>/dev/null
          exit 0
        done
      ) &
      echo $! > /tmp/ipswap-watchdog.pid
    fi

    # Executa opencode
    HTTP_PROXY="$proxy" HTTPS_PROXY="$proxy" \
      NO_PROXY="localhost,127.0.0.1,::1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16" \
      opencode "${args[@]}"
    local ec=$?

    # Mata watchdog
    [[ -f /tmp/ipswap-watchdog.pid ]] && kill $(</tmp/ipswap-watchdog.pid) 2>/dev/null || true

    # Se morreu por sinal (watchdog) — reinicia
    if (( ec > 128 )); then
      ((restarts++)) || true
      if (( restarts > MAX_RESTARTS )); then
        err "Muitos restarts ($MAX_RESTARTS). Desistindo."
        break
      fi
      warn "Reiniciando (#$restarts) com novo proxy..."
      sleep "$AUTO_RESTART_DELAY"
      proxy=$(find_opencode_proxy) || { err "Sem proxies."; break; }
      $noglobal || apply_global "$proxy"
      continue
    fi

    # Saída normal do usuário
    break
  done

  $noglobal || { unset_global; log "Proxy global removido (plug-and-play)"; }
  echo
  log "Sessão encerrada."
}

# =============================================================================
#  COMANDO: PROXY
# =============================================================================
cmd_proxy() {
  banner
  echo "  🌐 Buscando proxy funcional e validando com OpenCode..."
  echo

  local proxy
  proxy=$(find_opencode_proxy 2>/dev/null) || { err "Nenhum proxy respondeu ao OpenCode."; return 1; }

  echo
  log "Proxy: $proxy"
  local ip
  ip=$(HTTP_PROXY="$proxy" curl -s --max-time 5 --noproxy '*' "https://api.ipify.org?format=text" 2>/dev/null || echo "?")
  printf "  ${B}IP pelo proxy:${N} ${G}%s${N}\n" "$ip"
  echo

  apply_global "$proxy"
  log "Proxy ativado globalmente!"
  echo
  warn "Agora abra o OpenCode em qualquer terminal: opencode"
  warn "Para remover depois: ipswap unset"
}

# =============================================================================
#  COMANDOS: SET / UNSET / IP / LIST / SETUP
# =============================================================================
cmd_set() {
  local url="$1"
  [[ -z "$url" ]] && { err "Uso: ipswap set http://ip:porta"; return 1; }
  banner
  apply_global "$url"
  mark_used "$url"
  log "Proxy manual: $url"
  local ip
  ip=$(HTTP_PROXY="$url" HTTPS_PROXY="$url" curl -s --max-time 5 --noproxy '*' "https://api.ipify.org?format=text" 2>/dev/null || echo "?")
  printf "  ${B}IP pelo proxy:${N} ${G}%s${N}\n" "$ip"
}

cmd_unset() { banner; unset_global; log "Proxy global removido"; }

cmd_ip() {
  banner
  echo "  🌍 IPs ativos:"
  echo
  local ip_direct ip_proxy
  ip_direct=$(get_ip 2>/dev/null || echo "falhou")
  printf "  ${B}Direto:${N}     ${G}%s${N}\n" "$ip_direct"

  local pu="${HTTP_PROXY:-}"
  [[ -z "$pu" && -f "$PROXY_ENV_FILE" ]] && pu=$(grep -oP 'export HTTP_PROXY="\K[^"]+' "$PROXY_ENV_FILE" 2>/dev/null || true)
  if [[ -n "$pu" ]]; then
    ip_proxy=$(HTTP_PROXY="$pu" curl -s --max-time 5 --noproxy '*' "https://api.ipify.org?format=text" 2>/dev/null || echo "falhou")
    printf "  ${B}Via proxy:${N}  ${Y}%s${N} → ${G}%s${N}\n" "$pu" "$ip_proxy"
  fi

  local iface
  iface=$(ip route show default 2>/dev/null | sed 's/.*dev \([^ ]*\).*/\1/')
  [[ -n "$iface" ]] && printf "\n  Interface: ${C}%s${N}\n" "$iface"
  echo
}

cmd_list() {
  banner
  echo "  📋 Proxies em cache:"
  echo
  if [[ -s "$WORKING_LIST" ]]; then
    local n i=0 line url lat
    n=$(wc -l < "$WORKING_LIST")
    log "$n proxies funcionais conhecidos"
    echo
    while IFS= read -r line; do
      ((i++)) || true
      lat="${line%%|*}"
      url="${line#*|}"
      if grep -qxF "$url" "$USED_FILE" 2>/dev/null; then
        printf "  %2d. ${G}%s${N}  (${C}%sms${N}) ${Y}(já usado)${N}\n" "$i" "$url" "$lat"
      else
        printf "  %2d. ${G}%s${N}  (${C}%sms${N})\n" "$i" "$url" "$lat"
      fi
      (( i >= 20 )) && { warn "Mostrando 20 de $n"; break; }
    done < "$WORKING_LIST"
  else
    warn "Nenhum proxy em cache. Execute: ipswap proxy"
  fi
  echo
}

cmd_setup() {
  local install_mode=false skip_opencode=false
  local a
  for a in "$@"; do
    case "$a" in
      --install) install_mode=true ;;
      --no-opencode) skip_opencode=true ;;
    esac
  done

  banner
  if $install_mode; then
    echo "  🚀 Instalação do ipswap v$VERSION"
    echo
  else
    echo "  ⚙️  Diagnóstico do sistema"
  fi
  echo

  # Dependências (opencode não tem pacote apt — tratado à parte)
  local deps=(curl nmcli ip opencode sudo systemctl)
  local pkgs=("curl" "network-manager" "iproute2" "" "sudo" "systemd")
  local labels=("curl" "NetworkManager" "iproute2" "OpenCode" "sudo" "systemd")
  local needs_install=()
  local i

  for i in "${!deps[@]}"; do
    if has "${deps[$i]}"; then
      log "${labels[$i]} disponível"
    else
      warn "${labels[$i]} não encontrado"
      [[ -n "${pkgs[$i]}" ]] && needs_install+=("${pkgs[$i]}")
    fi
  done

  # Instala dependências faltando (modo install)
  if $install_mode && [[ ${#needs_install[@]} -gt 0 ]]; then
    echo
    warn "Instalando dependências faltando..."
    if has apt-get; then
      sudo apt-get update -qq && sudo apt-get install -y -qq "${needs_install[@]}" 2>&1 || {
        err "Falha ao instalar dependências. Tente manualmente: sudo apt install ${needs_install[*]}"
      }
    else
      warn "Apenas apt-get suportado. Instale manualmente: ${needs_install[*]}"
    fi
  fi

  # OpenCode não é pacote apt — pergunta se instala (ou pula com --no-opencode)
  if $install_mode && ! has opencode; then
    echo
    if ! $skip_opencode && read -r -p "  Instalar OpenCode agora? [s/N] " resp; then
      case "${resp,,}" in
        s|sim|y|yes)
          warn "Baixando via instalador oficial..."
          local install_cmd='curl -fsSL https://opencode.ai/install | bash'
          if [[ -n "${SUDO_USER:-}" && "$SUDO_USER" != "root" ]]; then
            sudo -u "$SUDO_USER" bash -c "$install_cmd" 2>&1 || err "Falha ao instalar OpenCode."
          else
            bash -c "$install_cmd" 2>&1 || err "Falha ao instalar OpenCode."
          fi
          ;;
        *)
          warn "Pulando instalação do OpenCode. Instale depois com:"
          warn "  curl -fsSL https://opencode.ai/install | bash"
          ;;
      esac
    else
      warn "OpenCode não instalado. Instale depois com:"
      warn "  curl -fsSL https://opencode.ai/install | bash"
    fi
  fi

  echo
  has sudo && { sudo -n true 2>/dev/null && log "sudo sem senha" || warn "sudo requer senha"; }

  # Tor
  if has tor; then
    log "Tor instalado"
    nc -z 127.0.0.1 9050 2>/dev/null && log "Tor rodando (porta 9050)" || warn "Tor não rodando"
  else
    warn "Tor não instalado"
    if $install_mode; then
      echo
      warn "Deseja instalar o Tor? (fallback se proxy falhar)"
      warn "  sudo apt install tor -y"
    fi
  fi

  # Self-install: copia script para ~/.local/bin/
  if $install_mode; then
    local target="$HOME/.local/bin/ipswap"
    mkdir -p "$HOME/.local/bin"
    if [[ "$0" != "$target" ]]; then
      cp "$0" "$target" && chmod +x "$target" && log "Script instalado em $target"
      # Garante que está no PATH
      local bashrc="$HOME/.bashrc"
      if ! grep -q 'PATH.*\.local/bin' "$bashrc" 2>/dev/null; then
        echo "export PATH=\"\$HOME/.local/bin:\$PATH\"" >> "$bashrc"
        log "~/.local/bin adicionado ao PATH no .bashrc"
      fi
    else
      log "Script já está no local correto"
    fi

    # Configura .bashrc para proxy global
    if ! grep -q "^# ipswap" "$bashrc" 2>/dev/null; then
      cat >> "$bashrc" <<-EOF

# ipswap — carrega proxy global se existir
if [[ -f "$PROXY_ENV_FILE" ]]; then
  source "$PROXY_ENV_FILE"
fi
EOF
      log "Proxy global configurado no .bashrc"
    fi

    # Se rodou via sudo, arquivos criados pertencem ao usuário real
    if [[ -n "${SUDO_USER:-}" && "$SUDO_USER" != "root" ]]; then
      chown -R "$SUDO_USER" "$HOME/.local/bin" "$CACHE_DIR" "$CONFIG_DIR" 2>/dev/null || true
      log "Arquivos transferidos para $SUDO_USER"
    fi

    echo
    log "Instalação concluída!"
    warn "Reinicie o terminal ou execute: source ~/.bashrc"
    echo
  fi

  # Proxy ativo
  local pu="${HTTP_PROXY:-}"
  [[ -z "$pu" && -f "$PROXY_ENV_FILE" ]] && pu=$(grep -oP 'export HTTP_PROXY="\K[^"]+' "$PROXY_ENV_FILE" 2>/dev/null || true)
  if [[ -n "$pu" ]]; then
    local ip
    ip=$(HTTP_PROXY="$pu" curl -s --max-time 5 --noproxy '*' "https://api.ipify.org?format=text" 2>/dev/null || echo "?")
    printf "\n  Proxy ativo: ${G}%s${N}  (IP: ${C}%s${N})\n" "$pu" "$ip"
  else
    warn "Nenhum proxy ativo"
  fi
  echo
  log "Diagnóstico concluído!"
}

cmd_help() {
  banner
  cat <<-EOF
  Uso: ipswap <comando>

  Plug-and-Play:
    (sem args)  🚀  Ativa proxy → valida com OpenCode → abre → limpa ao sair
    go          🚀  (o mesmo que acima)
    proxy  (p)  🌐  Valida com OpenCode e ativa proxy globalmente (fica até usar unset)

  Gerenciar proxy global:
    set   <url> 🔧  Definir proxy manual
    unset       🔧  Remover proxy global

  Info:
    ip     (i)  🌍  Mostrar IP atual (com e sem proxy)
    list   (l)  📋  Listar proxies funcionais em cache
    setup  (s)  ⚙️  Diagnóstico do sistema
    install     🚀  Instalar/configurar num PC novo
    help        📖  Mostrar esta ajuda
    version     📦  Versão

  Flags do comando go:
    --no-watchdog  Desativa auto-restart em caso de queda
    --no-global    Não ativa proxy globalmente

  Flags do comando install:
    --no-opencode  Pula instalação/prompt do OpenCode

  Exemplos:
    ipswap                    # Plug-and-play: proxy + opencode
    ipswap proxy              # Só ativa proxy global
    ipswap unset              # Remove proxy global
    ipswap set http://x:8080  # Proxy manual
    ipswap ip                 # Ver IP atual
EOF
}

# =============================================================================
#  MAIN
# =============================================================================
main() {
  local cmd="${1:-}"
  shift 2>/dev/null || true

  case "$cmd" in
    ""|go|g|run|r)          cmd_go "$@" ;;
    proxy|p)                cmd_proxy "$@" ;;
    set)                    cmd_set "$@" ;;
    unset)                  cmd_unset "$@" ;;
    ip|i)                   cmd_ip "$@" ;;
    list|l)                 cmd_list "$@" ;;
    setup|s)                cmd_setup "$@" ;;
    install|configure)      cmd_setup --install "$@" ;;
    --help|-h|help)         cmd_help ;;
    --version|-v|version)   echo "ipswap v$VERSION — OpenCode Changer" ;;
    *)
      banner
      err "Comando desconhecido: $cmd"
      echo
      cmd_help
      return 1
      ;;
  esac
}

main "$@"
