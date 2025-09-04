package modules

import (
	"bufio"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Template struct {
	ID          string   `yaml:"id"`
	Name        string   `yaml:"name"`
	Output      string   `yaml:"output"`
	Input       string   `yaml:"input"`
	Commands    []string `yaml:"commands"`
	PostProcess []struct {
		Type   string `yaml:"type"`
		Input  string `yaml:"input"`
		Output string `yaml:"output"`
	} `yaml:"post_process"`
}

func RunTemplate(templatePath string, vars map[string]string, outputDir string) (string, error) {
	// Ler template YAML
	data, err := ioutil.ReadFile(templatePath)
	if err != nil {
		return "", err
	}

	var tmpl Template
	if err := yaml.Unmarshal(data, &tmpl); err != nil {
		return "", err
	}

	fmt.Printf("\n[+] Executando módulo: %s\n", tmpl.Name)

	// Executar comandos
	for _, cmd := range tmpl.Commands {
		// Substituir variáveis {{var}}
		for k, v := range vars {
			cmd = strings.ReplaceAll(cmd, "{{"+k+"}}", v)
		}

		// Nome amigável do comando
		var tool string
		switch {
		case strings.Contains(cmd, "subfinder"):
			tool = "Subfinder"
		case strings.Contains(cmd, "crtsh") || strings.Contains(cmd, "crt.sh"):
			tool = "crt.sh"
		case strings.Contains(cmd, "github-subdomains"):
			tool = "GitHub Subdomains"
		case strings.Contains(cmd, "dnsgen"):
			tool = "DNSGen"
		case strings.Contains(cmd, "puredns"):
			tool = "PureDNS"
		case strings.Contains(cmd, "dnsx"):
			tool = "DNSX"
		default:
			tool = "Comando"
		}

		fmt.Printf("  [>] Rodando %s...\n", tool)
		c := exec.Command("bash", "-c", cmd)
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			fmt.Printf("  [!] Erro ao rodar %s: %v\n", tool, err)
		}
	}

	// Pós-processamento
	for _, p := range tmpl.PostProcess {
		switch p.Type {
		case "deduplicate":
			inPath := filepath.Join(outputDir, p.Input)
			outPath := filepath.Join(outputDir, p.Output)

			file, err := os.Open(inPath)
			if err != nil {
				fmt.Printf("  [!] Erro ao abrir %s: %v\n", inPath, err)
				continue
			}
			defer file.Close()

			uniq := make(map[string]bool)
			var final []string
			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if line != "" && !uniq[line] {
					uniq[line] = true
					final = append(final, line)
				}
			}
			ioutil.WriteFile(outPath, []byte(strings.Join(final, "\n")), 0644)
			fmt.Println("  [+] Deduplicado:", outPath)
		}
	}

	return tmpl.Output, nil
}
