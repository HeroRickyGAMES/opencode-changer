# ⚡ opencode-charger2.0

**Bypass rate limits do OpenCode trocando VPN automaticamente.**

Ferramenta **plug-and-play**: ativa VPN do VPNBOOK, abre o OpenCode, valida com "Olá", e **limpa tudo ao sair**. Rotação automática de VPN com watchdog.

---

## 🚀 Plug-and-Play

```bash
./ligar_opencode_charger
```

Isso já faz tudo:
1. **Lê próxima VPN não queimada** do pool configurado
2. **Conecta via OpenVPN** (precisa sudo)
3. **Valida conexão** - testa IP e rota tun0
4. **Envia "Olá" ao OpenCode** via VPN (timeout 15s) — prova que a VPN funciona
5. **Se não responder** → marca VPN como queimada e tenta a próxima
6. **Inicia OpenCode** com a VPN ativa
7. **Watchdog em background** testa VPN a cada 30s
8. **Se VPN cair** → troca automaticamente para próxima e reinicia OpenCode
9. **Ao sair (Ctrl+C)** → desconecta VPN, mata OpenCode, limpa tudo — zero sujeira

---

## 📋 Comandos

| Comando | Descrição |
|---------|-----------|
| `./ligar_opencode_charger` | 🚀 **Principal**: VPN + OpenCode + Watchdog + Auto-rotação |
| `./ligar_opencode_charger vpn` | 🌐 Apenas conecta VPN (sem OpenCode, mantém ativa) |
| `./ligar_opencode_charger ip` | 🌍 Mostra IP (com e sem VPN) |
| `./ligar_opencode_charger list` | 📋 Lista VPNs disponíveis e status (queimada/usada/disponível) |
| `./ligar_opencode_charger reset` | 🔄 Reseta VPNs usadas e queimadas (nova sessão limpa) |
| `./ligar_opencode_charger status` | 📊 Status atual: VPN, OpenCode, Watchdog |
| `./ligar_opencode_charger setup` | ⚙️ Diagnóstico completo + instruções de configuração |
| `./ligar_opencode_charger help` | 📖 Ajuda |
| `./ligar_opencode_charger version` | 📦 Versão |

---

## 🔧 Configuração do Pool de VPNs (VPNBOOK)

### 1. Baixe as configurações OpenVPN do VPNBOOK

Acesse: **https://www.vpnbook.com/freevpn**

Baixe os arquivos `.ovpn` (OpenVPN). O VPNBOOK oferece vários servidores:
- Euro1, Euro2, US1, US2, CA1, etc.

### 2. Coloque no diretório de configuração

```bash
# O script cria automaticamente, mas você pode criar manualmente:
mkdir -p ~/.config/opencode-charger/vpn-configs/

# Copie seus arquivos .ovpn para lá:
cp /path/to/VPNBook-*.ovpn ~/.config/opencode-charger/vpn-configs/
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
./ligar_opencode_charger
├── Reset de VPNs usadas nesta sessão
├── Loop principal:
│   ├── Pega próxima VPN (não queimada, não usada)
│   ├── Conecta OpenVPN (sudo, daemon, tun0)
│   ├── Testa IP via API (ipify.org)
│   ├── Envia "Olá" ao OpenCode (timeout 15s)
│   │   ├── [Respondeu] → ✅ VPN válida!
│   │   └── [Não respondeu] → 🔴 Marca queimada → próxima VPN
│   ├── Inicia OpenCode
│   ├── Watchdog (30s):
│   │   ├── Verifica tun0 ativo
│   │   ├── Verifica OpenCode vivo
│   │   └── [Se caiu] → Próxima VPN + restart OpenCode (máx 5x)
│   └── [Ctrl+C] → Cleanup total
└── Fim
```

---

## 📁 Estrutura de Arquivos

```
~/.config/opencode-charger/
├── vpn-configs/          # SUAS VPNs .ovpn (configure aqui)
│   ├── VPNBook-Euro1.ovpn
│   ├── VPNBook-US1.ovpn
│   └── ...

~/.cache/opencode-charger/
├── vpn-status.txt        # VPN ativa atual
├── current-ip.txt        # IP atual via VPN
├── used-vpns.txt         # VPNs usadas nesta sessão
└── burned-vpns.txt       # VPNs que falharam (persistente)

/tmp/
├── opencode-charger-vpn.pid       # PID do OpenVPN
├── opencode-charger-opencode.pid  # PID do OpenCode
├── opencode-charger-watchdog.pid  # PID do watchdog
├── opencode-charger-vpn.log       # Log do OpenVPN
└── opencode-charger-opencode.log  # Log do OpenCode
```

---

## 🛠️ Dependências

| Programa | Obrigatório? | Para quê? |
|----------|-------------|-----------|
| `opencode` | ✅ Sim | O programa protegido |
| `openvpn` | ✅ Sim | Conectar VPNs |
| `curl` | ✅ Sim | Testar IP e conectividade |
| `bash` 4+ | ✅ Sim | Script shell |
| `sudo` | ✅ Sim | OpenVPN precisa root |

### Instalação rápida (Ubuntu/Debian)

```bash
sudo apt update && sudo apt install -y openvpn curl
curl -fsSL https://opencode.ai/install | bash
```

---

## 🔄 Como funciona a rotação de VPNs

### Pool de VPNs
- Você coloca quantos `.ovpn` quiser em `~/.config/opencode-charger/vpn-configs/`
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
#    ~/.config/opencode-charger/vpn-configs/

# 3. Rode!
./ligar_opencode_charger
# → Conecta VPN, testa "Olá" no OpenCode, abre OpenCode, watchdog ativo

# 4. Use o OpenCode normalmente
#    Se der rate limit ou VPN cair → troca automática

# 5. Ctrl+C para sair
#    → VPN desconectada, OpenCode fechado, tudo limpo

# 6. Próxima vez: só roda de novo
./ligar_opencode_charger
# → Pega próxima VPN do pool (não queimada)
```

---

## ⚠️ Notas Importantes

1. **VPNBOOK muda senhas periodicamente** — os `.ovpn` podem expirar. Baixe novos quando pararem de funcionar.

2. **OpenVPN cria interface tun0** — precisa de root (sudo). Configure NOPASSWD para não digitar senha.

3. **DNS vazamento** — o script faz backup/restaura `/etc/resolv.conf`, mas verifique com `dnsleaktest.com` se necessário.

4. **Múltiplas execuções** — só rode uma instância por vez. O script usa arquivos de lock em `/tmp/`.

5. **Logs** — veja `/tmp/opencode-charger-*.log` se algo der errado.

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