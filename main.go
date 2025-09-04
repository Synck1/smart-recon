package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"smart-recon/modules"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Scope     []string          `yaml:"scope"`
	OutputDir string            `yaml:"output_dir"`
	Templates []string          `yaml:"templates"`
	ApiKeys   map[string]string `yaml:"api_keys"`
	Tools     map[string]string `yaml:"tools"`
	Wordlists map[string]string `yaml:"wordlists"`
}

func loadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	config := &Config{}
	err = decoder.Decode(config)
	if err != nil {
		return nil, err
	}
	return config, nil
}

func displayBanner() {
	fmt.Println("███████╗██╗   ██╗███╗   ██╗ ██████╗██╗  ██╗")
	fmt.Println("██╔════╝╚██╗ ██╔╝████╗  ██║██╔════╝██║ ██╔╝")
	fmt.Println("███████╗ ╚████╔╝ ██╔██╗ ██║██║     █████╔╝ ")
	fmt.Println("╚════██║  ╚██╔╝  ██║╚██╗██║██║     ██╔═██╗ ")
	fmt.Println("███████║   ██║   ██║ ╚████║╚██████╗██║  ██╗")
	fmt.Println("╚══════╝   ╚═╝   ╚═╝  ╚═══╝ ╚═════╝╚═╝  ╚═╝")
	fmt.Println("                                           ")
}

func main() {
	displayBanner()

	// Perguntar arquivo de escopo
	fmt.Print("[?] Informe o arquivo .txt com o escopo: ")
	var scopeFile string
	fmt.Scanln(&scopeFile)

	file, err := os.Open(scopeFile)
	if err != nil {
		log.Fatalf("Erro ao abrir arquivo de escopo: %v", err)
	}
	defer file.Close()

	var scopeList []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		scopeList = append(scopeList, scanner.Text())
	}

	// Carregar config.yaml
	cfg, err := loadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Erro ao carregar config: %v", err)
	}

	// Criar pasta de saída
	outputPath := filepath.Join(cfg.OutputDir)
	os.MkdirAll(outputPath, os.ModePerm)

	fmt.Println("[*] SYNCK iniciado")
	fmt.Println("[*] Escopo carregado:", scopeList)
	fmt.Println("[*] Saída em:", outputPath)

	// Loop nos domínios
	for _, domain := range scopeList {
		fmt.Println("\n[+] Rodando recon para:", domain)
		domainOutput := filepath.Join(outputPath, "subs")
		os.MkdirAll(domainOutput, os.ModePerm)

		lastOutput := ""

		for _, tmplPath := range cfg.Templates {
			vars := map[string]string{
				"domain":     domain,
				"scope_file": scopeFile,
				"output_dir": domainOutput,
			}

			for k, v := range cfg.ApiKeys {
				vars["api_keys."+k] = v
			}

			for k, v := range cfg.Tools {
				vars["tools."+k] = v
			}
			for k, v := range cfg.Wordlists {
				vars["wordlists."+k] = v
			}
			if lastOutput != "" {
				vars["input"] = filepath.Join(domainOutput, lastOutput)
			}
			outFile, err := modules.RunTemplate(tmplPath, vars, domainOutput)
			if err != nil {
				log.Printf("[!] Erro no módulo %s: %v\n", tmplPath, err)
			}
			lastOutput = outFile
		}
	}

	fmt.Println("\n[*] Recon finalizado.")
}
