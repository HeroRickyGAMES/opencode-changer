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
2. **Valida o proxy enviando um "Olá" ao OpenCode** (`timeout` de 10s)
3. Se o OpenCode não responder, **descarta o proxy e tenta o próximo**
4. **Se nenhum responder, busca mais proxies e continua tentando** até conseguir o "Olá" (não desiste)
5. **Ativa proxy globalmente** (`.bashrc` + `systemctl --user`)
6. Abre o OpenCode
7. **Watchdog em background** testa o proxy a cada 25s
8. Se o proxy cair, troca automaticamente e reinicia o OpenCode
9. **Ao sair, remove o proxy global** — zero sujeira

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
| `ipswap install` | — | 🚀 **Configurar num PC novo** (instala deps, PATH, .bashrc; suporta `--no-opencode`) |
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
├── Cache vazio → busca de 10 fontes GitHub + spys.one BR (200 proxies)
├── Testa contra opencode.ai (máx 80 concorrentes)
├── Para ao encontrar 40 proxies funcionais
├── Ordena por latência
├── Envia "Olá" ao OpenCode via proxy (timeout 10s)
├── [não responde] → descarta proxy e tenta o próximo
├── [lista esgotou] → busca mais proxies e continua (loop até dar OK)
├── Ativa proxy global (+ .bashrc + systemd)
├── Inicia watchdog (testa a cada 25s)
├── Abre OpenCode 🚀
├── [se proxy cair] → watchdog valida e troca proxy + reinicia
└── [ao sair] → limpa proxy global
```

---

## 🆕 Novidades da v2

| Funcionalidade | Antes | Agora |
|----------------|---------|------------|
| Validação "Olá" no OpenCode | ❌ | ✅ Envia mensagem antes de abrir; descarta proxy que não responde (10s) |
| Busca infinita até o OK | ❌ | ✅ Se nenhum responder, busca mais proxies e continua tentando |
| Validação no comando `proxy` | ❌ | ✅ `ipswap proxy` também valida com "Olá" antes de ativar |
| Watchdog automático | ❌ | ✅ Testa proxy a cada 25s, troca se cair |
| Proxy global entre terminais | ❌ | ✅ `.bashrc` + `systemctl --user` |
| Auto-cleanup plug-and-play | ❌ | ✅ Remove proxy ao sair |
| Cache persistente (5min) | ⚠️ 2min | ✅ `~/.cache/ipswap/` |
| Proxy pool | ❌ | ✅ Mantém top 10 funcionais |
| Auto-restart se proxy cair | ❌ | ✅ Até 8 restarts |
| Fontes de proxy | 6 | 10 + spys.one BR |
| Teste progressivo | ❌ | ✅ Para ao achar 10 proxies (mais rápido) |

---

## 🌐 Fonte extra: spys.one (BR)

Além das 10 fontes GitHub, o ipswap inclui a lista **brasileira** do
[spys.one/free-proxy-list/BR](https://spys.one/free-proxy-list/BR/) em **todo o check**:

- Busca até 500 proxies BR (HTTP) com as portas **ofuscadas em XOR no JS** — decodificadas
  automaticamente pelo próprio script (sem depender de Node/Python)
- Se o site limitar a resposta, usa as ~30 primeiras da página
- Entra no mesmo pool testado contra `opencode.ai` e validado com o "Olá"

---

## 🔧 Instalação

### No PC atual (já instalado)

```bash
ipswap
```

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
- Pergunta se quer instalar o OpenCode (não é pacote apt) — ou use `--no-opencode` para pular
- Instala o Tor como fallback (opcional)
- Configura `~/.bashrc` para carregar proxy global
- Adiciona `~/.local/bin` ao PATH se necessário
- Testa se está tudo funcionando

> Se o OpenCode não estiver instalado, o `ipswap install` pergunta antes de baixar
> (`curl -fsSL https://opencode.ai/install | bash`). Para pular a pergunta:
> `ipswap install --no-opencode`.

---

## 🚀 Instalar o OpenCode

O OpenCode é o programa que o ipswap protege contra rate limits. Ele **não é pacote apt** — instale de uma destas formas:

```bash
# Instalador oficial (Linux/macOS/Windows)
curl -fsSL https://opencode.ai/install | bash

# Ou via npm (se preferir)
npm install -g opencode-ai
```

### Pular o OpenCode no install

Se você já tem o OpenCode instalado, ou quer instalar depois:

```bash
ipswap install --no-opencode
```

O ipswap também **pergunta antes de baixar** o OpenCode quando ele não está
instalado — responder `n` (ou dar Enter) pula a instalação.

---

## 🛠️ Dependências

| Programa | Obrigatório? | Para quê? |
|----------|-------------|-----------|
| `opencode` | ✅ Sim | O programa protegido (instale via [instalador oficial](https://opencode.ai)) |
| `curl` | ✅ Sim | Testar proxies e verificar IP |
| `bash` 4+ | ✅ Sim | Script shell |
| `systemctl` | ❌ Opcional | Propagar proxy para serviços systemd |
| `sudo` | ❌ Opcional | Operações de rede/VPN |

---

## 📁 Estrutura

```
opencode-changer/
├── ipswap.sh          # Script principal (shell)
├── ipswap             # Link/cópia em ~/.local/bin/
└── README.md
```

---

## 📝 Licença

Uso livre.
