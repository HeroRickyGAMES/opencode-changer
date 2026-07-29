# 🔄 ipswap v2

**Bypass rate limits do OpenCode trocando IP automaticamente.**

Ferramenta **plug-and-play**: ativa o proxy, abre o OpenCode, e **limpa tudo ao sair**. Proxy global entre terminais com watchdog automático.

---

## 🚀 Plug-and-Play

```bash
ipswap
```

Isso já faz tudo:
1. Busca proxy funcional contra opencode.ai (cache persiste 5min)
2. **Ativa proxy globalmente** (`.bashrc` + `systemctl --user`)
3. Abre o OpenCode
4. **Watchdog em background** testa o proxy a cada 25s
5. Se o proxy cair, troca automaticamente e reinicia o OpenCode
6. **Ao sair, remove o proxy global** — zero sujeira

---

## 📋 Comandos

| Comando | Atalho | Descrição |
|---------|--------|-----------|
| `ipswap` | — | 🚀 **Plug-and-play**: proxy → OpenCode → limpa ao sair |
| `ipswap go` | `g` | 🚀 Mesmo que `ipswap` (com suporte a `--no-watchdog` e `--no-global`) |
| `ipswap proxy` | `p` | 🌐 Ativar proxy globalmente (fica ativo) |
| `ipswap set <url>` | — | 🔧 Definir proxy manual |
| `ipswap unset` | — | 🔧 Remover proxy global |
| `ipswap ip` | `i` | 🌍 Mostrar IP (com e sem proxy) |
| `ipswap list` | `l` | 📋 Listar proxies em cache |
| `ipswap setup` | `s` | ⚙️ Diagnóstico completo |
| `ipswap install` | — | 🚀 **Configurar num PC novo** (instala deps, PATH, .bashrc) |
| `ipswap configure` | — | 🚀 Mesmo que install |
| `ipswap help` | — | 📖 Ajuda |
| `ipswap version` | — | 📦 Versão |

Flags do `ipswap go`:
- `--no-watchdog` — desativa auto-restart
- `--no-global` — não ativa proxy globalmente

---

## 🔧 Proxy Global entre Terminais

Quando você ativa o proxy (via `ipswap`, `ipswap proxy` ou `ipswap set`):

1. **`~/.config/ipswap/proxy.env`** é criado com as variáveis
2. **`~/.bashrc`** é configurado para source o arquivo automaticamente
3. **`systemctl --user set-environment`** propaga para serviços systemd do usuário
4. **Novos terminais** já pegam o proxy automaticamente

Para remover: `ipswap unset`

> No modo `go` (padrão), o proxy é **ativado ao iniciar e removido ao sair** — plug-and-play.

---

## 🧠 Fluxo completo

```
ipswap
├── Busca proxy do cache (se tiver, testa direto)
├── Cache vazio → busca de 10 fontes GitHub (200 proxies)
├── Testa contra opencode.ai (máx 80 concorrentes)
├── Para ao encontrar 10 proxies funcionais
├── Ordena por latência
├── Ativa proxy global (+ .bashrc + systemd)
├── Inicia watchdog (testa a cada 25s)
├── Abre OpenCode 🚀
├── [se proxy cair] → watchdog troca proxy + reinicia
└── [ao sair] → limpa proxy global
```

---

## 🆕 Novidades da v2

| Funcionalidade | v1 (Go) | v2 (shell) |
|----------------|---------|------------|
| Watchdog automático | ❌ | ✅ Testa proxy a cada 25s, troca se cair |
| Proxy global entre terminais | ❌ | ✅ `.bashrc` + `systemctl --user` |
| Auto-cleanup plug-and-play | ❌ | ✅ Remove proxy ao sair |
| Cache persistente (5min) | ⚠️ 2min | ✅ `~/.cache/ipswap/` |
| Proxy pool | ❌ | ✅ Mantém top 10 funcionais |
| Auto-restart se proxy cair | ❌ | ✅ Até 8 restarts |
| Fontes de proxy | 6 | 10 |
| Teste progressivo | ❌ | ✅ Para ao achar 10 proxies (mais rápido) |

---

## 🔧 Instalação

### No PC atual (já instalado)

```bash
ipswap
```

Backup do v1 em `~/.local/bin/ipswap-v1.bak`.

### Em outro PC novo

```bash
# 1️⃣ Baixar o script
mkdir -p ~/.local/bin
curl -sL https://raw.githubusercontent.com/heroricky/opencode-changer/main/ipswap.sh -o ~/.local/bin/ipswap
chmod +x ~/.local/bin/ipswap

# 2️⃣ Instalar dependências e configurar
ipswap install

# 3️⃣ Reiniciar o terminal (ou source ~/.bashrc)

# 4️⃣ Pronto!
ipswap
```

O comando `ipswap install` faz tudo automaticamente:
- Instala dependências (curl, etc.) via apt
- Instala o Tor como fallback (opcional)
- Configura `~/.bashrc` para carregar proxy global
- Adiciona `~/.local/bin` ao PATH se necessário
- Testa se está tudo funcionando

---

## 🛠️ Dependências

| Programa | Obrigatório? | Para quê? |
|----------|-------------|-----------|
| `curl` | ✅ Sim | Testar proxies e verificar IP |
| `bash` 4+ | ✅ Sim | Script shell |
| `systemctl` | ❌ Opcional | Propagar proxy para serviços systemd |
| `sudo` | ❌ Opcional | Operações de rede/VPN |

---

## 📁 Estrutura

```
opencode-changer/
├── ipswap.sh          # Script v2 (shell, ~30KB)
├── ipswap             # Link/cópia em ~/.local/bin/
├── main.go / cmd/     # 🗑️ Código Go da v1 (mantido p/ referência)
├── proxy/ tor/ vpn/   # 🗑️ Pacotes Go da v1
├── algo               # 🗑️ Binário compilado da v1
└── README.md
```

---

## 📝 Licença

Uso livre.
