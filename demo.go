package main

import "time"

// Demo fictícia e determinística: um quadro de portaria inventado, com
// referência fixa. Nenhum arquivo real é tocado e nenhuma chave de verdade
// existe aqui — são só etiquetas de papel com metadados plausíveis.
var referenciaDemo = time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)

func data(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}
func dataPtr(s string) *time.Time { t := data(s); return &t }

func relatorioDemo() Relatorio {
	entradas := []entrada{
		{nome: "id_ed25519", categoria: CatPrivada, tipo: "ed25519 (pelo nome)", modo: 0o600, modificado: data("2025-01-10"), tamanho: 411},
		{nome: "id_ed25519.pub", categoria: CatPublica, tipo: "ssh-ed25519", modo: 0o644, modificado: data("2025-01-10"), tamanho: 98, lido: true},
		{nome: "id_ed25519-cert.pub", categoria: CatCertSSH, tipo: "ssh-ed25519-cert-v01@openssh.com", modo: 0o644, modificado: data("2026-12-01"), tamanho: 720, lido: true, expira: dataPtr("2027-12-14")},
		{nome: "id_rsa", categoria: CatPrivada, tipo: "rsa (pelo nome)", modo: 0o644, modificado: data("2023-03-02"), tamanho: 3381},
		{nome: "id_rsa.pub", categoria: CatPublica, tipo: "ssh-rsa", modo: 0o644, modificado: data("2023-03-02"), tamanho: 738, lido: true},
		{nome: "id_ecdsa", categoria: CatPrivada, tipo: "ecdsa (pelo nome)", modo: 0o600, modificado: data("2026-11-20"), tamanho: 505},
		{nome: "servidor.crt", categoria: CatCertX509, tipo: "X.509", modo: 0o644, modificado: data("2026-06-01"), tamanho: 1420, lido: true, expira: dataPtr("2027-06-01")},
		{nome: "legado.crt", categoria: CatCertX509, tipo: "X.509", modo: 0o644, modificado: data("2025-11-01"), tamanho: 1310, lido: true, expira: dataPtr("2026-11-01")},
		{nome: "api.crt", categoria: CatCertX509, tipo: "X.509", modo: 0o644, modificado: data("2026-01-05"), tamanho: 1385, lido: true, expira: dataPtr("2027-01-05")},
		{nome: "deploy.pem", categoria: CatSegredo, tipo: "formato que pode guardar segredo (não aberto)", modo: 0o640, modificado: data("2024-08-15"), tamanho: 1679},
		{nome: "backup.p12", categoria: CatSegredo, tipo: "formato que pode guardar segredo (não aberto)", modo: 0o600, modificado: data("2026-02-10"), tamanho: 2890},
		{nome: "known_hosts", categoria: CatArquivoSSH, tipo: "arquivo de configuração SSH (não lido)", modo: 0o644, modificado: data("2026-12-10"), tamanho: 5210},
	}
	return analisar("demo fictícia (quadro inventado, nenhum arquivo real)", entradas, 0, nil, referenciaDemo)
}
