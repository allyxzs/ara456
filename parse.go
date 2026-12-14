package main

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Este arquivo só recebe conteúdo PÚBLICO: linha de chave .pub e certificado
// .crt/.cer. Nada aqui é chamado com bytes de chave privada — o scan nem
// abre esses arquivos (ver scan.go).

var tiposPublicos = map[string]bool{
	"ssh-ed25519": true, "ssh-rsa": true, "ssh-dss": true,
	"ecdsa-sha2-nistp256": true, "ecdsa-sha2-nistp384": true, "ecdsa-sha2-nistp521": true,
	"sk-ssh-ed25519@openssh.com": true, "sk-ecdsa-sha2-nistp256@openssh.com": true,
}

// parsePublica lê SÓ o primeiro campo (o tipo) de uma chave pública.
// O blob e o comentário (que costuma ser e-mail) são descartados sem
// serem guardados, exibidos ou resumidos em fingerprint.
func parsePublica(conteudo []byte) (string, error) {
	linha := strings.TrimSpace(strings.SplitN(string(conteudo), "\n", 2)[0])
	campos := strings.Fields(linha)
	if len(campos) == 0 {
		return "", errors.New("chave pública vazia")
	}
	tipo := campos[0]
	if !tiposPublicos[tipo] {
		return "", fmt.Errorf("tipo de chave pública não reconhecido")
	}
	return tipo, nil
}

// parseCertSSH extrai tipo e validade de um certificado SSH público
// (*-cert.pub). Do blob só saem as datas de validade; nonce, chave,
// principals e key-id são pulados sem serem guardados.
func parseCertSSH(conteudo []byte) (string, *time.Time, error) {
	linha := strings.TrimSpace(strings.SplitN(string(conteudo), "\n", 2)[0])
	campos := strings.Fields(linha)
	if len(campos) < 2 || !strings.Contains(campos[0], "-cert-v01@openssh.com") {
		return "", nil, errors.New("não é um certificado SSH reconhecido")
	}
	blob, err := base64.StdEncoding.DecodeString(campos[1])
	if err != nil {
		return campos[0], nil, errors.New("blob do certificado SSH ilegível")
	}
	r := &leitorSSH{b: blob}
	tipoBlob, err := r.texto()
	if err != nil || tipoBlob != campos[0] {
		return campos[0], nil, errors.New("blob do certificado SSH inconsistente")
	}
	if _, err := r.texto(); err != nil { // nonce, descartado
		return campos[0], nil, err
	}
	// Campos da chave pública, conforme o algoritmo (PROTOCOL.certkeys).
	switch {
	case strings.HasPrefix(tipoBlob, "ssh-ed25519-"), strings.HasPrefix(tipoBlob, "sk-ssh-ed25519-"):
		if _, err := r.texto(); err != nil {
			return campos[0], nil, err
		}
		if strings.HasPrefix(tipoBlob, "sk-") {
			if _, err := r.texto(); err != nil { // application
				return campos[0], nil, err
			}
		}
	case strings.HasPrefix(tipoBlob, "ssh-rsa-"):
		if _, err := r.texto(); err != nil { // e
			return campos[0], nil, err
		}
		if _, err := r.texto(); err != nil { // n
			return campos[0], nil, err
		}
	case strings.Contains(tipoBlob, "ecdsa"):
		if _, err := r.texto(); err != nil { // curva
			return campos[0], nil, err
		}
		if _, err := r.texto(); err != nil { // ponto
			return campos[0], nil, err
		}
		if strings.HasPrefix(tipoBlob, "sk-") {
			if _, err := r.texto(); err != nil {
				return campos[0], nil, err
			}
		}
	default:
		return campos[0], nil, errors.New("algoritmo de certificado SSH não suportado para validade")
	}
	if _, err := r.u64(); err != nil { // serial, descartado
		return campos[0], nil, err
	}
	if _, err := r.u32(); err != nil { // tipo (usuário/host), descartado
		return campos[0], nil, err
	}
	if _, err := r.texto(); err != nil { // key-id, descartado
		return campos[0], nil, err
	}
	if _, err := r.texto(); err != nil { // principals, descartados
		return campos[0], nil, err
	}
	if _, err := r.u64(); err != nil { // valid after
		return campos[0], nil, err
	}
	antes, err := r.u64() // valid before
	if err != nil {
		return campos[0], nil, err
	}
	if antes == 0 || antes > 253402300799 { // 9999-12-31; 0/sem teto não vira data
		return campos[0], nil, nil
	}
	t := time.Unix(int64(antes), 0).UTC()
	return campos[0], &t, nil
}

type leitorSSH struct {
	b   []byte
	pos int
}

func (r *leitorSSH) texto() (string, error) {
	if r.pos+4 > len(r.b) {
		return "", errors.New("certificado SSH truncado")
	}
	n := int(binary.BigEndian.Uint32(r.b[r.pos:]))
	r.pos += 4
	if n < 0 || r.pos+n > len(r.b) {
		return "", errors.New("certificado SSH truncado")
	}
	s := string(r.b[r.pos : r.pos+n])
	r.pos += n
	return s, nil
}

func (r *leitorSSH) u64() (uint64, error) {
	if r.pos+8 > len(r.b) {
		return 0, errors.New("certificado SSH truncado")
	}
	v := binary.BigEndian.Uint64(r.b[r.pos:])
	r.pos += 8
	return v, nil
}

func (r *leitorSSH) u32() (uint32, error) {
	if r.pos+4 > len(r.b) {
		return 0, errors.New("certificado SSH truncado")
	}
	v := binary.BigEndian.Uint32(r.b[r.pos:])
	r.pos += 4
	return v, nil
}

// cabecalhoPEM devolve o rótulo do primeiro bloco PEM ("CERTIFICATE",
// "PRIVATE KEY"…) lendo só o começo do conteúdo, ou "" se não for PEM.
func cabecalhoPEM(inicio []byte) string {
	s := strings.TrimSpace(string(inicio))
	if !strings.HasPrefix(s, "-----BEGIN ") {
		return ""
	}
	resto := s[len("-----BEGIN "):]
	if i := strings.Index(resto, "-----"); i >= 0 {
		return strings.TrimSpace(resto[:i])
	}
	return ""
}

// parseCertX509 extrai SÓ a expiração de um certificado público PEM/DER.
// Assunto, emissor, serial e chave pública não saem daqui.
func parseCertX509(conteudo []byte) (*time.Time, error) {
	if bloco, _ := pem.Decode(conteudo); bloco != nil {
		if bloco.Type != "CERTIFICATE" {
			return nil, errors.New("bloco PEM não é certificado; conteúdo descartado sem exibição")
		}
		conteudo = bloco.Bytes
	}
	cert, err := x509.ParseCertificate(conteudo)
	if err != nil {
		return nil, errors.New("certificado X.509 ilegível")
	}
	t := cert.NotAfter.UTC()
	return &t, nil
}
