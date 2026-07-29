package network

import (
	"fmt"
	"opencode-changer/utils"
	"time"
)

// RestartViaNMCLI restarts the network interface using nmcli
func RestartViaNMCLI(iface string) error {
	utils.PrintInfo("Reiniciando interface via nmcli...")

	// Check if nmcli is available
	if !utils.CheckCommand("nmcli") {
		return fmt.Errorf("nmcli não está instalado")
	}

	// Get connection name for this interface
	output, err := utils.RunCommand("nmcli", "-t", "-f", "NAME,DEVICE", "con", "show", "--active")
	if err != nil {
		return fmt.Errorf("erro ao listar conexões: %v", err)
	}

	// Find the connection name for our interface
	connName := ""
	for _, line := range utils.SplitLines(output) {
		parts := utils.SplitByChar(line, ':')
		if len(parts) >= 2 && parts[1] == iface {
			connName = parts[0]
			break
		}
	}

	if connName == "" {
		return fmt.Errorf("conexão não encontrada para interface %s", iface)
	}

	// Bring connection down
	utils.PrintInfo("Desconectando interface...")
	_, err = utils.RunCommand("nmcli", "con", "down", connName)
	if err != nil {
		return fmt.Errorf("erro ao desconectar: %v", err)
	}

	time.Sleep(3 * time.Second)

	// Bring connection up
	utils.PrintInfo("Reconectando interface...")
	_, err = utils.RunCommand("nmcli", "con", "up", connName)
	if err != nil {
		return fmt.Errorf("erro ao reconectar: %v", err)
	}

	time.Sleep(2 * time.Second)
	return nil
}

// RestartViaIP restarts the network interface using ip command
func RestartViaIP(iface string) error {
	utils.PrintInfo("Reiniciando interface via ip/link...")

	// Bring interface down
	utils.PrintInfo("Desabilitando interface...")
	_, err := utils.RunCommandAsRoot("ip", "link", "set", iface, "down")
	if err != nil {
		return fmt.Errorf("erro ao desabilitar interface: %v", err)
	}

	time.Sleep(3 * time.Second)

	// Bring interface up
	utils.PrintInfo("Habilitando interface...")
	_, err = utils.RunCommandAsRoot("ip", "link", "set", iface, "up")
	if err != nil {
		// Try ifconfig fallback
		_, err = utils.RunCommandAsRoot("ifconfig", iface, "up")
		if err != nil {
			return fmt.Errorf("erro ao habilitar interface: %v", err)
		}
	}

	// Wait for DHCP to get new IP
	utils.PrintInfo("Aguardando novo IP do DHCP...")
	time.Sleep(5 * time.Second)

	return nil
}

// ReleaseRenewDHCP tries to release and renew DHCP lease
func ReleaseRenewDHCP(iface string) error {
	utils.PrintInfo("Tentando renovar lease DHCP...")

	if utils.CheckCommand("dhclient") {
		// Release
		utils.RunCommandAsRoot("dhclient", "-r", iface)
		time.Sleep(2 * time.Second)

		// Renew
		_, err := utils.RunCommandAsRoot("dhclient", "-v", iface)
		if err != nil {
			return fmt.Errorf("erro ao renovar DHCP: %v", err)
		}
		time.Sleep(3 * time.Second)
		return nil
	}

	// Try dhcpcd
	if utils.CheckCommand("dhcpcd") {
		_, err := utils.RunCommandAsRoot("dhcpcd", "-n", iface)
		if err != nil {
			return fmt.Errorf("erro ao renovar DHCP com dhcpcd: %v", err)
		}
		time.Sleep(3 * time.Second)
		return nil
	}

	return fmt.Errorf("dhclient/dhcpcd não encontrado")
}

// ChangeIP changes the IP by restarting the network interface
func ChangeIP() (string, error) {
	utils.PrintStep(1, 4, "Detectando interface de rede ativa...")

	iface, err := utils.GetActiveInterface()
	if err != nil {
		return "", fmt.Errorf("falha ao detectar interface: %v", err)
	}
	utils.PrintSuccess(fmt.Sprintf("Interface detectada: %s", iface))

	// Get current IP before change
	oldIP, _ := utils.GetPublicIP()
	if oldIP != "" {
		utils.PrintIPInfo("IP Atual", oldIP)
	}

	ipChanged := func() bool {
		newIP, err := utils.GetPublicIP()
		return err == nil && newIP != "" && newIP != oldIP
	}

	// --- TENTATIVA 1: DHCP Release/Renew ---
	utils.PrintStep(2, 4, "Tentando renovar lease DHCP...")
	err = ReleaseRenewDHCP(iface)
	if err != nil {
		utils.PrintInfo(fmt.Sprintf("DHCP falhou: %v", err))
	} else {
		time.Sleep(3 * time.Second)
		if ipChanged() {
			return checkAndPrintIP(oldIP, "DHCP")
		}
		utils.PrintInfo("DHCP renovou com o mesmo IP. Tentando restart de rede...")
	}

	// --- TENTATIVA 2: nmcli (NetworkManager) ---
	utils.PrintStep(3, 4, "Reiniciando interface via nmcli...")
	err = RestartViaNMCLI(iface)
	if err == nil {
		time.Sleep(3 * time.Second)
		if ipChanged() {
			return checkAndPrintIP(oldIP, "nmcli")
		}
		utils.PrintInfo("nmcli reiniciou mas IP não mudou. Tentando ip link...")
	} else {
		utils.PrintInfo(fmt.Sprintf("nmcli não disponível: %v", err))
	}

	// --- TENTATIVA 3: ip link (força restart total) ---
	utils.PrintInfo("Tentando restart via ip link (down/up)...")
	err = RestartViaIP(iface)
	if err != nil {
		return oldIP, fmt.Errorf("todas as tentativas falharam: %v", err)
	}

	// Aguarda o DHCP negociar novo IP
	utils.PrintStep(4, 4, "Verificando se o IP mudou...")
	for i := 0; i < 6; i++ {
		if ipChanged() {
			return checkAndPrintIP(oldIP, "ip link")
		}
		time.Sleep(3 * time.Second)
	}

	// --- Última verificação ---
	currentIP, _ := utils.GetPublicIP()
	if currentIP != "" {
		if currentIP != oldIP {
			utils.PrintSuccess("IP alterado com sucesso!")
			utils.PrintIPInfo("IP Anterior", oldIP)
			utils.PrintIPInfo("Novo IP", currentIP)
			return currentIP, nil
		}
	}

	return currentIP, fmt.Errorf("o IP não mudou após todas as tentativas")
}

// checkAndPrintIP verifies and prints the new IP
func checkAndPrintIP(oldIP, method string) (string, error) {
	newIP, _ := utils.GetPublicIP()
	if newIP == "" {
		return oldIP, fmt.Errorf("não foi possível detectar o novo IP")
	}
	utils.PrintSuccess("IP alterado com sucesso via " + method + "!")
	utils.PrintIPInfo("IP Anterior", oldIP)
	utils.PrintIPInfo("Novo IP", newIP)
	return newIP, nil
}
