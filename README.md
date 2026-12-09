# ⚡ opencode-charger2.0

**Bypass rate limits do OpenCode trocando VPN automaticamente.**

Ferramenta **plug-and-play**: ativa VPN do VPNBOOK em um network namespace isolado, valida com "Olá" e abre o OpenCode (CLI ou Desktop). Ao sair, **desconecta e limpa tudo**.

---

## 🚀 Plug-and-Play

```bash
./ligar_opencode_charger
```

Isso já faz tudo:
1. **Lê próxima VPN não queimada** do pool configurado
2. **Conecta via OpenVPN** dentro do namespace isolado (precisa sudo)
3. **Valida conexão** — testa IP de dentro do namespace
4. **Envia "Olá" ao OpenCode** via VPN (timeout 15s) — prova que a VPN funciona
5. **Se não responder** (limite/bloqueio) → marca VPN como queimada e tenta a próxima
6. **Abre um shell isolado** com a VPN ativa (ou o **OpenCode Desktop** com `desktop`)
7. **Ao sair (`exit`/fechar a janela)** → desconecta a VPN e limpa tudo

---

## 📋 Comandos

| Comando | Descrição |
|---------|-----------|
| `./ligar_opencode_charger` | 🚀 **Principal**: VPN + OpenCode CLI em shell isolado |
| `./ligar_opencode_charger desktop` | 🖥️ VPN + **OpenCode Desktop** (app Electron) |
| `./ligar_opencode_charger vpn` | 🌐 Apenas conecta VPN (sem OpenCode, mantém ativa) |
| `./ligar_opencode_charger ip` | 🌍 Mostra IP (com e sem VPN) |
| `./ligar_opencode_charger list` | 📋 Lista VPNs disponíveis e status (queimada/usada/disponível) |
| `./ligar_opencode_charger reset` | 🔄 Reseta VPNs usadas e queimadas (nova sessão limpa) |
| `./ligar_opencode_charger status` | 📊 Status atual: namespace, VPN e OpenCode Desktop |
| `./ligar_opencode_charger setup` | ⚙️ Diagnóstico completo + instruções de configuração |
| `./ligar_opencode_charger help` | 📖 Ajuda |
| `./ligar_opencode_charger version` | 📦 Versão |

---

## 🖥️ Usar o OpenCode Desktop pelo terminal (com VPN)

O OpenCode Desktop é o app Electron instalado pelo pacote `opencode`
(binário `ai.opencode`, normalmente em `/opt/OpenCode/ai.opencode`).
O comando `desktop` roda **o app inteiro dentro do mesmo network namespace
da VPN**, então tanto a interface quanto o servidor embutido do OpenCode
usam o IP da VPN — e o resto do sistema continua na sua rede normal.

```bash
# Feche qualquer OpenCode Desktop já aberto primeiro
./ligar_opencode_charger desktop
```

O que acontece:

1. Conecta a próxima VPN do pool (dentro do namespace `opencharger`)
2. Valida o IP e envia `"Olá"` pelo OpenCode (igual ao comando principal)
3. Abre o **OpenCode Desktop** já dentro da VPN, com a janela normal
4. Mantém a VPN ativa enquanto o app estiver aberto
5. Ao **fechar a janela** → VPN desconectada automaticamente
6. `Ctrl+C` no terminal → encerra o app + VPN

### Por que precisa de um comando próprio?

Apps gráficos (Electron/Chromium) precisam de variáveis que o `sudo`
normalmente descarta (`DISPLAY`, `WAYLAND_DISPLAY`, `XAUTHORITY`,
`DBUS_SESSION_BUS_ADDRESS`, `XDG_RUNTIME_DIR`). O script repassa essas
variáveis explicitamente para dentro do namespace, senão o app nem abre
a janela. Por isso **não basta** rodar `sudo ip netns exec opencharger ai.opencode`
na mão.

### Instância única (importante)

O OpenCode Desktop usa **instância única**: se já existir uma janela aberta
(fora da VPN), abrir de novo só reaproveita a janela antiga e o processo novo
sai na hora — ou seja, você continuaria **fora** da VPN. O script detecta isso
e pede para fechar o app antes.

Se quiser rodar duas instâncias ao mesmo tempo (uma normal, uma na VPN), use
um perfil separado:

```bash
./ligar_opencode_charger desktop \
  --user-data-dir="$HOME/.config/ai.opencode.desktop-vpn"
```

> O perfil separado tem configurações/login próprios. Para uso normal,
> prefira fechar o app e usar o perfil padrão.

### Alternativa manual (sem o comando `desktop`)

Dá para abrir um shell já dentro da VPN e iniciar o app de lá:

```bash
./ligar_opencode_charger vpn
# dentro do shell isolado:
ai.opencode
```

O shell recebe as mesmas variáveis gráficas, então a janela abre normalmente.
Ao sair do shell (`exit`), a VPN é desconectada.

### Argumentos extras e troubleshooting

Tudo que vier depois de `desktop` é repassado para o app:

```bash
# Perfil separado
./ligar_opencode_charger desktop --user-data-dir="$HOME/.config/ai.opencode.desktop-vpn"

# Se o Chromium reclamar do sandbox no seu sistema
./ligar_opencode_charger desktop --no-sandbox

# Forçar outro binário do app
OPENCODE_DESKTOP_BIN=/caminho/ai.opencode ./ligar_opencode_charger desktop
```

| Problema | Causa provável / solução |
|----------|--------------------------|
| "Já existe uma instância..." | Feche o OpenCode Desktop ou use `--user-data-dir` com outro perfil |
| App abre e fecha na hora | Provável instância única ativa — veja acima |
| Janela não abre / erro de display | Rode a partir do terminal da sessão gráfica (com `DISPLAY`/Wayland válidos) |
| `ai.opencode: command not found` | Instale o pacote desktop ou use `OPENCODE_DESKTOP_BIN=...` |
| App sem internet | Confira o status com `./ligar_opencode_charger status` e o log em `~/.cache/opencode-charger/vpn.log` |

---

## 🔧 Configuração do Pool de VPNs (VPNBOOK)

### 1. Baixe as configurações OpenVPN do VPNBOOK

Acesse: **https://www.vpnbook.com/freevpn**

Baixe os arquivos `.ovpn` (OpenVPN). O VPNBOOK oferece vários servidores:
- Euro1, Euro2, US1, US2, CA1, etc.

### Outros protocolos do VPNBOOK (WireGuard, Outline, PPTP)

O pool aceita 4 tipos de config em `configs/`; o tipo vem da extensão e
todos entram na mesma rotação (conecta → testa IP → testa "Olá"):

| Extensão | Protocolo | Como entra no pool | Ferramenta |
|----------|-----------|--------------------|------------|
| `.ovpn` | OpenVPN | Baixe de https://www.vpnbook.com/freevpn | `openvpn` |
| `.conf` | WireGuard | **Manual**: gere em https://www.vpnbook.com/freevpn/wireguard-vpn (tem captcha; cada config vale 7 dias) | `wg` (`wireguard-tools`) |
| `.ss` | Outline (Shadowsocks) | **Automático**: o `setup` importa as chaves `ss://` | `tun2socks` (o `setup` baixa sozinho) |
| `.pptp` | PPTP | **Automático**: o `setup` importa os hosts (usa o mesmo usuário/senha do OpenVPN) | `pptp` + `pppd` (`pptp-linux`) |

Rode `./ligar_opencode_charger setup` de novo quando a senha do VPNBOOK mudar:
as chaves do Outline embutem a senha e são regeradas a cada setup.
Configs cujo programa não está instalado são puladas (aparecem como
"Falta ..." no `list`), sem serem queimadas.

### 2. Coloque no diretório de configuração

```bash
# O script cria automaticamente, mas você pode criar manualmente:
mkdir -p configs/

# Copie seus arquivos .ovpn para lá:
cp /path/to/VPNBook-*.ovpn configs/
```

Ou use o comando `setup` que mostra o caminho exato:

```bash
./ligar_opencode_charger setup
```

### 3. Configure sudo sem senha para openvpn (recomendado)

O OpenVPN precisa de root para criar a interface tun0:

```bash
echo "$USER ALL=(ALL) NOPASSWD: /usr/sbin/openvpn" | sudo tee /etc/sudoers.d/opencode-charger
```

> Sem isso, o script vai pedir senha sudo a cada conexão VPN.

---

## 🧠 Fluxo Completo

```
./ligar_opencode_charger [desktop]
├── Reset de VPNs usadas nesta sessão
├── Loop principal:
│   ├── Pega próxima VPN (não queimada, não usada)
│   ├── Conecta OpenVPN dentro do namespace (sudo, tun0)
│   ├── Testa IP via API de dentro do namespace
│   ├── Envia "Olá" ao OpenCode (timeout 15s)
│   │   ├── [Respondeu] → ✅ VPN válida!
│   │   └── [Limite/bloqueio] → 🔴 Marca queimada → próxima VPN
│   ├── Abre shell isolado (comando principal)
│   │   ou OpenCode Desktop (comando 'desktop')
│   └── [exit / fechar a janela / Ctrl+C] → Cleanup total
└── Fim
```

---

## 📁 Estrutura de Arquivos

```
opencode-changer/
├── configs/              # SUAS VPNs .ovpn (coloque aqui)
│   ├── VPNBook-Euro1.ovpn
│   ├── VPNBook-US1.ovpn
│   └── ...
├── ligar_opencode_charger
└── README.md

~/.cache/opencode-charger/
├── vpn-status.txt        # VPN ativa atual
├── current-ip.txt        # IP atual via VPN
├── used-vpns.txt         # VPNs usadas nesta sessão
├── burned-vpns.txt       # VPNs que falharam (persistente)
├── vpn.pid               # PID do OpenVPN
├── desktop.pid           # PID do OpenCode Desktop (quando aberto via 'desktop')
└── vpn.log               # Log do OpenVPN
```

---

## 🛠️ Dependências

| Programa | Obrigatório? | Para quê? |
|----------|-------------|-----------|
| `opencode` | ✅ Sim | O programa protegido (CLI) |
| `ai.opencode` | 🖥️ Opcional | OpenCode Desktop (só para o comando `desktop`) |
| `openvpn` | 🔌 Por protocolo | VPNs `.ovpn` |
| `wg` (`wireguard-tools`) | 🔌 Por protocolo | VPNs `.conf` (WireGuard) |
| `tun2socks` | 🔌 Por protocolo | VPNs `.ss` (Outline) — baixado pelo `setup` em `~/.local/share/opencode-charger/bin` |
| `pptp` + `pppd` (`pptp-linux`) | 🔌 Por protocolo | VPNs `.pptp` |
| `curl` | ✅ Sim | Testar IP e conectividade |
| `bash` 4+ | ✅ Sim | Script shell |
| `sudo` | ✅ Sim | OpenVPN precisa root |

### Instalação rápida (Ubuntu/Debian)

```bash
sudo apt update && sudo apt install -y openvpn wireguard-tools pptp-linux curl unzip
curl -fsSL https://opencode.ai/install | bash
```

---

## 🔄 Como funciona a rotação de VPNs

### Pool de VPNs
- Você coloca quantos `.ovpn` quiser em `configs/`
- O script usa **uma por vez**, em ordem alfabética

### VPNs "Queimadas" (burned)
- Se uma VPN falha no teste "Olá" → vai para `burned-vpns.txt`
- **Persiste entre sessões** — não tenta de novo até você fazer `reset`
- Útil para VPNs que o VPNBOOK desativou ou que o OpenCode bloqueou

### VPNs "Usadas" (used)
- VPNs testadas nesta sessão → `used-vpns.txt`
- **Reseta a cada execução** do comando principal
- Evita loop infinito na mesma sessão

### Reset
```bash
./ligar_opencode_charger reset
```
Limpa `used-vpns.txt` E `burned-vpns.txt` — volta ao estado inicial.

---

## 📝 Exemplo de Uso Completo

```bash
# 1. Primeira vez: configure
./ligar_opencode_charger setup
# → Mostra onde colocar .ovpn, verifica deps, testa sudo

# 2. Baixe VPNs do VPNBOOK e coloque na pasta indicada
#    configs/

# 3. Rode!
./ligar_opencode_charger
# → Conecta VPN, testa "Olá", abre o shell isolado para usar o OpenCode CLI

#    Ou, para abrir o app Desktop:
./ligar_opencode_charger desktop

# 4. Use o OpenCode normalmente (dentro do shell isolado ou do app Desktop)

# 5. Saia: 'exit' no shell / feche a janela do Desktop / Ctrl+C
#    → VPN desconectada, tudo limpo

# 6. Próxima vez: só roda de novo
./ligar_opencode_charger
# → Pega próxima VPN do pool (não queimada)
```

---

## ⚠️ Notas Importantes

1. **VPNBOOK muda senhas periodicamente** — os `.ovpn` podem expirar. Baixe novos quando pararem de funcionar.

2. **OpenVPN cria interface tun0** — precisa de root (sudo). Configure NOPASSWD para não digitar senha.

3. **DNS** — o namespace tem `resolv.conf` próprio (`/etc/netns/opencharger/resolv.conf`); o `/etc/resolv.conf` do host não é alterado.

4. **Múltiplas execuções** — só rode uma instância por vez. Os PIDs ficam em `~/.cache/opencode-charger/`. Para o Desktop, feche a instância normal antes (instância única).

5. **Logs** — veja `~/.cache/opencode-charger/vpn.log` se a VPN falhar.

---

## 📦 Instalação em Novo PC

```bash
# 1. Clone o repo
git clone https://github.com/heroricky/opencode-changer.git
cd opencode-changer

# 2. Torne executável
chmod +x ligar_opencode_charger

# 3. Setup (instala deps, mostra onde por VPNs)
./ligar_opencode_charger setup

# 4. Baixe VPNs do VPNBOOK para a pasta indicada

# 5. Configure sudo NOPASSWD (opcional mas recomendado)
echo "$USER ALL=(ALL) NOPASSWD: /usr/sbin/openvpn" | sudo tee /etc/sudoers.d/opencode-charger

# 6. Use!
./ligar_opencode_charger
```

---

## 📄 Licença

Uso livre. Baseado no projeto original ipswap (proxy rotation) adaptado para VPN.