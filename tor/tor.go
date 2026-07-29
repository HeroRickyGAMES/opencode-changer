package tor

import (
	"bufio"
	"fmt"
	"net"
	"opencode-changer/utils"
	"os"
	"strings"
	"time"
)

const (
	TorSocksPort    = "9050"
	TorControlPort  = "9051"
	TorConfigFile   = "/etc/tor/torrc"
	TorServiceName  = "tor"
)

// TorConfig holds Tor configuration
type TorConfig struct {
	SocksAddr   string
	ControlAddr string
	Password    string
}

// DefaultConfig returns default Tor configuration
func DefaultConfig() *TorConfig {
	return &TorConfig{
		SocksAddr:   "127.0.0.1:" + TorSocksPort,
		ControlAddr: "127.0.0.1:" + TorControlPort,
		Password:    "",
	}
}

// CheckInstallation checks if Tor is installed and running
func CheckInstallation() (installed bool, running bool) {
	installed = utils.CheckCommand("tor")
	if !installed {
		installed = utils.CheckCommand("torsocks")
	}

	// Check if Tor is running by trying to connect to SOCKS port
	conn, err := net.DialTimeout("tcp", "127.0.0.1:"+TorSocksPort, 2*time.Second)
	if err == nil {
		conn.Close()
		running = true
	}

	return installed, running
}

// InstallTor installs Tor via apt
func InstallTor() error {
	utils.PrintInfo("Instalando Tor via apt...")

	// Update package list
	_, err := utils.RunCommandAsRoot("apt-get", "update", "-qq")
	if err != nil {
		return fmt.Errorf("erro ao atualizar pacotes: %v", err)
	}

	// Install Tor
	_, err = utils.RunCommandAsRoot("apt-get", "install", "-y", "-qq", "tor", "torsocks")
	if err != nil {
		return fmt.Errorf("erro ao instalar Tor: %v", err)
	}

	utils.PrintSuccess("Tor instalado com sucesso!")
	return nil
}

// ConfigureTor sets up Tor with control port enabled for IP rotation
func ConfigureTor() error {
	utils.PrintInfo("Configurando Tor para permitir rotação de IP...")

	// Check if UNCOMMENTED ControlPort 9051 already exists
	// (the default torrc has #ControlPort 9051 commented out - we need the active one!)
	needsConfig := true
	if data, err := os.ReadFile(TorConfigFile); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(line)
			// Skip comments and empty lines
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			// Check for active ControlPort directive
			if strings.Contains(trimmed, "ControlPort") && strings.Contains(trimmed, "9051") {
				needsConfig = false
				utils.PrintInfo("ControlPort 9051 já está ativo no torrc")
				break
			}
		}
	}

	if needsConfig {
		// Add configuration using temp file to avoid shell escaping issues
		configBlock := "\n# OpenCode Changer - Configuração para rotação de IP\nControlPort 9051\nCookieAuthentication 0\n"

		tmpFile := "/tmp/torrc-opencode-changer"
		if err := os.WriteFile(tmpFile, []byte(configBlock), 0644); err != nil {
			return fmt.Errorf("erro ao criar arquivo temporário: %v", err)
		}
		defer os.Remove(tmpFile)

		_, err := utils.RunCommandAsRoot("bash", "-c", fmt.Sprintf("cat %s >> %s", tmpFile, TorConfigFile))
		if err != nil {
			return fmt.Errorf("erro ao adicionar config ao torrc: %v. Tente manualmente: sudo tee -a %s", err, TorConfigFile)
		}

		utils.PrintSuccess("ControlPort 9051 adicionado ao torrc!")
	} else {
		// Even if config exists, Tor might have been started before config was applied.
		// We'll restart to make sure it picks up the config.
		utils.PrintInfo("Reiniciando Tor para aplicar configuração...")
	}

	return nil
}

// StartTor starts or restarts the Tor service and waits for ControlPort to be ready
func StartTor() error {
	utils.PrintInfo("(Re)iniciando serviço Tor...")

	// Try systemctl first
	utils.RunCommandAsRoot("systemctl", "enable", TorServiceName)
	_, err := utils.RunCommandAsRoot("systemctl", "restart", TorServiceName)
	if err != nil {
		// Try service command
		_, err = utils.RunCommandAsRoot("service", TorServiceName, "restart")
		if err != nil {
			return fmt.Errorf("erro ao iniciar Tor: %v", err)
		}
	}

	// Wait for Tor ControlPort to be ready (needed for IP rotation via NEWNYM)
	utils.PrintInfo("Aguardando Tor iniciar (ControlPort)...")
	for i := 0; i < 15; i++ {
		conn, err := net.DialTimeout("tcp", "127.0.0.1:"+TorControlPort, 2*time.Second)
		if err == nil {
			conn.Close()
			utils.PrintSuccess("Tor está rodando com ControlPort!")
			time.Sleep(1 * time.Second) // Give it one more second to stabilize
			return nil
		}
		time.Sleep(2 * time.Second)
	}

	return fmt.Errorf("Tor não iniciou ControlPort 9051 após 30 segundos. Verifique: sudo systemctl status tor")
}

// RotateIP sends NEWNYM signal to Tor to get a new IP
func RotateIP() error {
	config := DefaultConfig()

	conn, err := net.DialTimeout("tcp", config.ControlAddr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("não foi possível conectar ao Tor ControlPort: %v\nCertifique-se de que Tor está rodando com ControlPort 9051", err)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)

	// Read protocol info
	line, _ := reader.ReadString('\n')
	if !strings.HasPrefix(line, "250") {
		return fmt.Errorf("protocolo Tor não reconhecido: %s", strings.TrimSpace(line))
	}

	// Try to authenticate (no password, cookie auth, or password auth)
	authCmds := []string{
		"AUTHENTICATE\r\n",
		"AUTHENTICATE \"\"\r\n",
	}
	
	authenticated := false
	for _, cmd := range authCmds {
		conn.Write([]byte(cmd))
		line, _ = reader.ReadString('\n')
		if strings.HasPrefix(line, "250") {
			authenticated = true
			break
		}
	}

	if !authenticated {
		return fmt.Errorf("não foi possível autenticar no Tor ControlPort. Verifique CookieAuthentication")
	}

	// Send NEWNYM signal to rotate IP
	utils.PrintInfo("Enviando sinal NEWNYM para rotacionar IP...")
	conn.Write([]byte("SIGNAL NEWNYM\r\n"))
	line, _ = reader.ReadString('\n')
	if !strings.HasPrefix(line, "250") {
		return fmt.Errorf("erro ao rotacionar IP: %s", strings.TrimSpace(line))
	}

	// Wait for new circuit to be established
	utils.PrintInfo("Aguardando novo circuito Tor...")
	time.Sleep(5 * time.Second)

	return nil
}

// SetupAndRotate does full Tor setup and IP rotation
func SetupAndRotate() (string, error) {
	utils.PrintStep(1, 5, "Verificando instalação do Tor...")

	installed, _ := CheckInstallation()

	if !installed {
		utils.PrintInfo("Tor não está instalado. Instalando...")
		err := InstallTor()
		if err != nil {
			return "", fmt.Errorf("falha ao instalar Tor: %v", err)
		}
	}

	// Step 2: Configure Tor (ControlPort) - always run even if Tor is already running
	// because Tor might be running without ControlPort enabled
	utils.PrintStep(2, 5, "Configurando Tor para rotação de IP...")
	err := ConfigureTor()
	if err != nil {
		utils.PrintInfo(fmt.Sprintf("Aviso na configuração: %v (continuando...)", err))
	}

	// Step 3: (Re)start Tor to pick up the new config
	utils.PrintStep(3, 5, "(Re)iniciando serviço Tor...")
	err = StartTor()
	if err != nil {
		return "", fmt.Errorf("falha ao iniciar Tor: %v", err)
	}

	// Get IP before rotation
	utils.PrintStep(4, 5, "Verificando IP atual via Tor...")
	oldIP := "desconhecido"
	if ip, err := GetTorIP(); err == nil {
		oldIP = ip
		utils.PrintIPInfo("IP Atual (Tor)", oldIP)
	} else {
		utils.PrintInfo("Não foi possível detectar IP via Tor (normal se acabou de iniciar)")
		// Get normal IP
		if ip, err := utils.GetPublicIP(); err == nil {
			oldIP = ip
			utils.PrintIPInfo("IP Atual (direto)", oldIP)
		}
	}

	utils.PrintStep(5, 5, "Rotacionando IP via Tor...")
	err = RotateIP()
	if err != nil {
		return "", fmt.Errorf("falha ao rotacionar IP: %v", err)
	}

	// Check new IP
	newIP := ""
	for i := 0; i < 6; i++ {
		if ip, err := GetTorIP(); err == nil && ip != "" && ip != oldIP {
			newIP = ip
			break
		}
		time.Sleep(2 * time.Second)
	}

	if newIP == "" {
		// Try one more time
		newIP, _ = GetTorIP()
		if newIP == "" {
			newIP = "desconhecido"
		}
	}

	utils.PrintSuccess("IP rotacionado com sucesso via Tor!")
	fmt.Println()
	utils.PrintIPInfo("IP Anterior", oldIP)
	utils.PrintIPInfo("Novo IP (Tor)", newIP)
	fmt.Println()

	// Show how to use with OpenCode
	proxyURL := "socks5://127.0.0.1:9050"
	utils.PrintInfo("Para usar o OpenCode com o novo IP, configure o proxy SOCKS5:")
	utils.ConfigureOpenCodeProxy(proxyURL)

	return newIP, nil
}

// GetTorIP gets the public IP as seen through Tor
func GetTorIP() (string, error) {
	// Use torsocks to run curl through Tor
	if utils.CheckCommand("torsocks") {
		output, err := utils.RunCommand("torsocks", "curl", "-s", "https://api.ipify.org?format=text")
		if err == nil && output != "" {
			return strings.TrimSpace(output), nil
		}
	}

	// Alternative: direct connection via SOCKS5
	output, err := utils.RunCommand(
		"curl", "-s", "--socks5-hostname", "127.0.0.1:9050",
		"https://api.ipify.org?format=text",
		"--max-time", "10",
	)
	if err == nil && output != "" {
		return strings.TrimSpace(output), nil
	}

	return "", fmt.Errorf("não foi possível obter IP via Tor")
}
