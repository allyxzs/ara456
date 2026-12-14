package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Regra de ouro do scan: arquivo que pode guardar segredo é apenas
// inspecionado com Lstat (nome, permissão, data, tamanho). Ele nunca é
// aberto — nem para "confirmar o tipo". Só três extensões públicas são
// abertas, com teto de tamanho: .pub, .crt e .cer/.cert.

const (
	tetoPublica = 64 * 1024
	tetoCert    = 256 * 1024
	profundMax  = 2
)

func expandirHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimPrefix(p, "~/"))
		}
	}
	return p
}

// tipoPeloNome infere o algoritmo pelo nome convencional, sem abrir nada.
func tipoPeloNome(nome string) string {
	base := strings.ToLower(filepath.Base(nome))
	switch {
	case strings.Contains(base, "ed25519"):
		return "ed25519 (pelo nome)"
	case strings.Contains(base, "ecdsa"):
		return "ecdsa (pelo nome)"
	case strings.Contains(base, "rsa"):
		return "rsa (pelo nome)"
	case strings.Contains(base, "dsa"):
		return "dsa (pelo nome)"
	}
	return "desconhecido (não aberto)"
}

// classificar decide a categoria só pelo nome. podeAbrir=true apenas para
// conteúdo público por convenção (.pub/.crt/.cer/.cert).
func classificar(nome string) (categoria string, podeAbrir bool) {
	base := strings.ToLower(filepath.Base(nome))
	switch {
	case strings.HasSuffix(base, "-cert.pub"):
		return CatCertSSH, true
	case strings.HasSuffix(base, ".pub"):
		return CatPublica, true
	case strings.HasSuffix(base, ".crt"), strings.HasSuffix(base, ".cer"), strings.HasSuffix(base, ".cert"):
		return CatCertX509, true
	case strings.HasSuffix(base, ".pem"), strings.HasSuffix(base, ".key"),
		strings.HasSuffix(base, ".p12"), strings.HasSuffix(base, ".pfx"),
		strings.HasSuffix(base, ".jks"), strings.HasSuffix(base, ".keystore"):
		return CatSegredo, false
	case base == "known_hosts" || base == "known_hosts.old" ||
		base == "authorized_keys" || base == "config" || base == "environment":
		return CatArquivoSSH, false
	case strings.HasPrefix(base, "id_") || strings.HasSuffix(base, "_rsa") ||
		strings.HasSuffix(base, "_ed25519") || strings.HasSuffix(base, "_ecdsa") ||
		strings.HasSuffix(base, "_dsa"):
		return CatPrivada, false
	}
	return "", false
}

// lerPublico abre um arquivo público com teto. Para certificado, lê primeiro
// só o cabeçalho: se for PEM e não for CERTIFICATE, para por aí — o resto
// do arquivo nem entra na memória.
func lerPublico(caminho, categoria string) ([]byte, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if categoria == CatCertX509 {
		inicio := make([]byte, 128)
		n, _ := io.ReadFull(f, inicio)
		if rotulo := cabecalhoPEM(inicio[:n]); rotulo != "" && rotulo != "CERTIFICATE" {
			return nil, fmt.Errorf("arquivo de certificado contém bloco PEM %q: tratado como segredo, resto não lido nem exibido", rotulo)
		}
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
		return io.ReadAll(io.LimitReader(f, tetoCert+1))
	}
	return io.ReadAll(io.LimitReader(f, tetoPublica+1))
}

// escanear inventaria a pasta (profundidade ≤ 2, sem seguir links).
func escanear(pasta string, ref time.Time) (Relatorio, error) {
	pasta = expandirHome(strings.TrimSpace(pasta))
	if pasta == "" {
		return Relatorio{}, errors.New("informe a pasta para escanear")
	}
	info, err := os.Stat(pasta)
	if err != nil {
		return Relatorio{}, fmt.Errorf("pasta não acessível: %s", pasta)
	}
	if !info.IsDir() {
		return Relatorio{}, fmt.Errorf("não é uma pasta: %s", pasta)
	}
	var entradas []entrada
	ignorados := 0
	var andar func(dir, rel string, prof int) error
	andar = func(dir, rel string, prof int) error {
		itens, err := os.ReadDir(dir)
		if err != nil {
			return fmt.Errorf("sem permissão para listar a pasta: %s", dir)
		}
		for _, it := range itens {
			nomeRel := it.Name()
			if rel != "" {
				nomeRel = rel + "/" + it.Name()
			}
			caminho := filepath.Join(dir, it.Name())
			fi, err := os.Lstat(caminho)
			if err != nil {
				ignorados++
				continue
			}
			if fi.IsDir() {
				if prof < profundMax && !strings.HasPrefix(it.Name(), ".") {
					if err := andar(caminho, nomeRel, prof+1); err != nil {
						return err
					}
				}
				continue
			}
			categoria, podeAbrir := classificar(it.Name())
			if categoria == "" {
				ignorados++
				continue
			}
			e := entrada{
				nome: nomeRel, categoria: categoria, tipo: tipoPeloNome(it.Name()),
				modo: uint32(fi.Mode().Perm()), modificado: fi.ModTime().UTC(),
				tamanho: fi.Size(), symlink: fi.Mode()&os.ModeSymlink != 0,
			}
			if categoria == CatArquivoSSH {
				e.tipo = "arquivo de configuração SSH (não lido)"
			}
			if categoria == CatSegredo {
				e.tipo = "formato que pode guardar segredo (não aberto)"
			}
			// Só conteúdo público, arquivo regular, sem link, com teto.
			if podeAbrir && !e.symlink && fi.Mode().IsRegular() {
				conteudo, err := lerPublico(caminho, categoria)
				teto := tetoPublica
				if categoria == CatCertX509 {
					teto = tetoCert
				}
				switch {
				case err != nil:
					// Ex.: .crt com bloco PRIVATE KEY: vira segredo potencial.
					e.categoria = CatSegredo
					e.tipo = "bloco não-certificado (não exibido)"
					e.problema = err.Error()
				case len(conteudo) > teto:
					e.problema = "arquivo público grande demais para o teto de leitura; só metadados"
				default:
					e.lido = true
					switch categoria {
					case CatPublica:
						tipo, perr := parsePublica(conteudo)
						if perr != nil {
							e.problema = "chave pública ilegível: " + perr.Error()
						} else {
							e.tipo = tipo
						}
					case CatCertSSH:
						tipo, expira, perr := parseCertSSH(conteudo)
						e.tipo = tipo
						e.expira = expira
						if perr != nil {
							e.problema = "validade do certificado SSH não lida: " + perr.Error()
						}
					case CatCertX509:
						expira, perr := parseCertX509(conteudo)
						e.tipo = "X.509"
						e.expira = expira
						if perr != nil {
							e.problema = perr.Error()
						}
					}
				}
				conteudo = nil // blob/comentário não sobrevivem ao parse
			}
			entradas = append(entradas, e)
		}
		return nil
	}
	if err := andar(pasta, "", 1); err != nil {
		return Relatorio{}, err
	}
	modo := uint32(info.Mode().Perm())
	return analisar(pasta, entradas, ignorados, &modo, ref), nil
}
