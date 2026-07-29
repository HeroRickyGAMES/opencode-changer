package cmd

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"opencode-changer/network"
	"opencode-changer/proxy"
	"opencode-changer/utils"
	"opencode-changer/vpn"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Run executes the main CLI logic
func Run(args []string) int {
	utils.PrintBanner()

	// Plug-and-play: sem argumentos = proxy + OpenCode!
	if len(args) == 0 {
		return runGo()
	}

	command := args[0]

	switch command {
	case "auto", "a":
		return runAuto()
	case "vpn", "v":
		return runVPN()
	case "proxy", "p":
		return runProxy()
	case "network", "net", "n":
		return runNetwork()
	case "ip", "i":
		return runIP()
	case "setup", "install", "s":
		return runSetup()
	case "go", "g", "run", "r":
		return runGo()
	case "--help", "-h", "help":
		printHelp()
		return 0
	case "--version", "-v", "version":
		printVersion()
		return 0
	default:
		fmt.Printf("  Comando desconhecido: %s\n", command)
		fmt.Println()
		printHelp()
		return 1
	}
}

func runAuto() int {
	fmt.Println("  🤖 Modo Auto: Detectando melhor método...")
	fmt.Println()

	// Try VPN first
	if vpn.IsAvailable() && vpn.CheckSudoVPN() {
		utils.PrintInfo("VPN detectada! Usando VPN para trocar IP...")
		return runVPN()
	}

	// Try proxy rotation (rápido, sem instalação!)
	utils.PrintInfo("VPN não disponível. Tentando proxy rotativo...")
	return runGo()
}

func runGo() int {
	fmt.Println("  🚀 Modo Go: Buscando proxy + iniciando OpenCode...")
	fmt.Println()

	utils.PrintInfo("Buscando proxy que funcione com OpenCode...")
	proxyInfo, err := proxy.GetRandomProxy()
	if err != nil {
		utils.PrintError(fmt.Sprintf("FALHA CRÍTICA: Nenhum proxy disponível: %v", err))
		utils.PrintInfo("Verifique conexão com internet")
		utils.PrintInfo("Use: ipswap setup  para diagnóstico")
		fmt.Println()
		return 1
	}

	proxyURL := proxyInfo.URL
	utils.PrintSuccess(fmt.Sprintf("Proxy encontrado: %s (latência: %s)", proxyInfo.URL, proxyInfo.Latency))

	// Check opencode
	opencodeCmd, found := utils.CheckOpenCodeInstalled()
	if !found {
		utils.PrintError("OpenCode não encontrado! Instale com: npm install -g opencode")
		return 1
	}

	fmt.Println()
	utils.PrintSuccess("IP trocado! Iniciando OpenCode...")
	fmt.Println()

	// Launch opencode
	cmd := exec.Command(opencodeCmd)
	cmd.Env = append(os.Environ(),
		"HTTPS_PROXY="+proxyURL,
		"HTTP_PROXY="+proxyURL,
		"NO_PROXY=localhost,127.0.0.1",
	)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()

	fmt.Println()
	utils.PrintInfo("Sessão do OpenCode encerrada.")
	utils.PrintInfo("Para usar novamente: ipswap")

	return 0
}

func runProxy() int {
	fmt.Println("  🌐 Modo Proxy: Buscando proxy que funcione com OpenCode...")
	fmt.Println()

	best, err := proxy.GetRandomProxy()
	if err != nil {
		utils.PrintError(fmt.Sprintf("Erro ao buscar proxy: %v", err))
		return 1
	}

	fmt.Println()
	utils.PrintSuccess(fmt.Sprintf("Proxy: %s (latência: %s)", best.URL, best.Latency))
	utils.PrintIPInfo("IP pelo proxy", getProxyIP(best.URL))
	fmt.Println()

	utils.PrintInfo("Para usar com OpenCode, configure o proxy:")
	fmt.Printf("    %sexport HTTPS_PROXY=%s%s\n", utils.ColorGreen, best.URL, utils.ColorReset)
	fmt.Printf("    %sexport HTTP_PROXY=%s%s\n", utils.ColorGreen, best.URL, utils.ColorReset)
	fmt.Printf("    %sexport NO_PROXY=localhost,127.0.0.1%s\n", utils.ColorGreen, utils.ColorReset)
	fmt.Println()
	fmt.Println("    opencode")

	return 0
}

func getProxyIP(proxyURL string) string {
	pURI, err := url.Parse(proxyURL)
	if err != nil {
		return "desconhecido"
	}
	client := &http.Client{
		Transport: &http.Transport{Proxy: http.ProxyURL(pURI)},
		Timeout:   5 * time.Second,
	}
	resp, err := client.Get("https://api.ipify.org?format=text")
	if err != nil {
		return "desconhecido"
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return strings.TrimSpace(string(body))
}

func runVPN() int {
	fmt.Println("  🔐 Modo VPN: Reiniciando serviço VPN para trocar IP...")
	fmt.Println()

	if !vpn.CheckSudoVPN() {
		utils.PrintError("VPN precisa de sudo. Configure sudo sem senha ou use: sudo ipswap vpn")
		return 1
	}

	newIP, err := vpn.ChangeIPViaVPN()
	if err != nil {
		utils.PrintError(fmt.Sprintf("Erro no modo VPN: %v", err))
		return 1
	}

	_ = newIP
	fmt.Println()
	utils.PrintSuccess("VPN reiniciada! IP trocado com sucesso.")
	fmt.Println()
	utils.PrintInfo("Agora execute o OpenCode (sem proxy, conexão direta):")
	fmt.Println("    opencode")

	return 0
}

func runNetwork() int {
	fmt.Println("  🌐 Modo Rede: Reiniciando interface de rede...")
	fmt.Println()

	if utils.CheckCommand("sudo") {
		_, err := utils.RunCommand("sudo", "-n", "true")
		if err != nil {
			utils.PrintError("Este modo precisa de sudo sem senha ou senha interativa.")
			fmt.Println()
			return 1
		}
	} else {
		utils.PrintError("sudo não está disponível neste sistema.")
		return 1
	}

	newIP, err := network.ChangeIP()
	if err != nil {
		utils.PrintError(fmt.Sprintf("Erro no modo rede: %v", err))
		return 1
	}

	_ = newIP
	fmt.Println()
	utils.PrintSuccess("Rede reiniciada com sucesso!")
	fmt.Println()
	utils.PrintInfo("Agora execute o OpenCode novamente com o novo IP:")
	fmt.Println("    opencode")

	return 0
}

func runIP() int {
	fmt.Println("  🌍 Verificando IP atual...")
	fmt.Println()

	ip, err := utils.GetPublicIP()
	if err != nil {
		output, err2 := utils.RunCommand("curl", "-s", "https://ifconfig.me/ip")
		if err2 != nil {
			utils.PrintError(fmt.Sprintf("Erro ao obter IP: %v", err))
			return 1
		}
		ip = strings.TrimSpace(output)
	}

	if ip != "" {
		utils.PrintIPInfo("IP Público", ip)
	} else {
		utils.PrintError("Não foi possível detectar o IP")
		return 1
	}

	if iface, err := utils.GetActiveInterface(); err == nil {
		fmt.Printf("  %sInterface:%s %s\n", utils.ColorCyan, utils.ColorReset, iface)
	}

	fmt.Println()
	utils.PrintInfo("Comandos disponíveis:")
	fmt.Println("    ipswap proxy  - Buscar proxy gratuito")
	fmt.Println("    ipswap net    - Reiniciar rede")
	fmt.Println("    ipswap vpn    - Reiniciar VPN")

	return 0
}

func runSetup() int {
	fmt.Println("  ⚙️  Configuração do OpenCode Changer")
	fmt.Println()

	fmt.Println("  📦 Verificando dependências...")
	fmt.Println()

	checks := []struct {
		name string
		tool string
		pkg  string
	}{
		{"nmcli (NetworkManager)", "nmcli", "network-manager"},
		{"dhclient", "dhclient", "isc-dhcp-client"},
		{"curl", "curl", "curl"},
		{"ip", "ip", "iproute2"},
	}

	for _, c := range checks {
		if utils.CheckCommand(c.tool) {
			utils.PrintSuccess(fmt.Sprintf("%s disponível", c.name))
		} else {
			utils.PrintInfo(fmt.Sprintf("%s não disponível (apt install %s)", c.name, c.pkg))
		}
	}

	// Check VPN
	vpnAvailable := vpn.IsAvailable()
	vpnSudo := vpn.CheckSudoVPN()
	if vpnAvailable {
		utils.PrintSuccess("VPN detectada (interface tun/tap ativa)")
		if vpnSudo {
			utils.PrintSuccess("sudo disponível para reiniciar VPN")
		} else {
			utils.PrintInfo("sudo requer senha para reiniciar VPN")
		}
	} else {
		utils.PrintInfo("Nenhuma VPN (tun/tap) detectada")
	}

	if cmd, ok := utils.CheckOpenCodeInstalled(); ok {
		utils.PrintSuccess(fmt.Sprintf("OpenCode detectado: %s", cmd))
	} else {
		utils.PrintInfo("OpenCode não detectado (instale com: npm install -g opencode)")
	}

	if utils.CheckCommand("sudo") {
		_, err := utils.RunCommand("sudo", "-n", "true")
		if err == nil {
			utils.PrintSuccess("Acesso sudo sem senha disponível")
		} else {
			utils.PrintInfo("Acesso sudo requer senha")
		}
	}

	fmt.Println()
	fmt.Println("  ✅ Diagnóstico concluído!")
	fmt.Println()
	utils.PrintInfo("Comandos disponíveis:")
	fmt.Println("    ipswap          - 🚀 Proxy → OpenCode!")
	fmt.Println("    ipswap proxy    - 🌐 Buscar proxy que funcione com OpenCode")
	fmt.Println("    ipswap vpn      - 🔐 Reiniciar VPN FTEC")
	fmt.Println("    ipswap net      - 🌐 Restart de rede")

	return 0
}

func printHelp() {
	fmt.Println("  Uso: ipswap <comando>")
	fmt.Println()
	fmt.Println("  Comandos:")
	fmt.Println("    (sem args) 🚀  Proxy fresco → OpenCode! (recomendado)")
	fmt.Println("    go   (g)   🚀  Mesmo que ipswap (padrão)")
	fmt.Println("    proxy (p)  🌐  Buscar proxy que funcione com OpenCode")
	fmt.Println("    vpn   (v)  🔐  Reiniciar VPN FTEC")
	fmt.Println("    net   (n)  🌐  Reiniciar interface de rede")
	fmt.Println("    auto  (a)  🤖  Detectar melhor método")
	fmt.Println("    ip    (i)  🌍  Mostrar IP atual")
	fmt.Println("    setup (s)  ⚙️  Diagnóstico do sistema")
	fmt.Println("    help       📖  Mostrar esta ajuda")
	fmt.Println()
	fmt.Println("  ╔══════════════════════════════════════════════════╗")
	fmt.Println("  ║  🚀  ipswap: proxy grátis → OpenCode!          ║")
	fmt.Println("  ║  Sempre busca proxies FRESCOS contra OpenCode  ║")
	fmt.Println("  ╚══════════════════════════════════════════════════╝")
}

func printVersion() {
	fmt.Println("OpenCode Changer v1.0")
	fmt.Println("Bypass rate limits do OpenCode trocando IP")
	fmt.Println()
	fmt.Println("Plataforma: Linux")
	fmt.Println("Linguagem: Go 1.22")
}
