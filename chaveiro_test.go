package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDemoDeterministica(t *testing.T) {
	a, b := relatorioDemo(), relatorioDemo()
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	if !bytes.Equal(ja, jb) {
		t.Fatal("demo não é determinística")
	}
	r := a.Resumo
	if r.Total != 12 || r.Privadas != 3 || r.Publicas != 2 || r.Certificados != 4 || r.Segredos != 2 {
		t.Fatalf("resumo inesperado: %+v", r)
	}
	if r.Criticos != 2 || r.Altos != 1 || r.Avisos != 2 || r.Infos != 2 {
		t.Fatalf("achados inesperados: %+v (%v)", r, a.Achados)
	}
	if r.Expirados != 1 || r.ExpirandoEm30 != 1 || r.PermissaoAberta != 2 || r.Antigas != 1 {
		t.Fatalf("contadores inesperados: %+v", r)
	}
	if a.Referencia != "2026-12-14" {
		t.Fatalf("referência = %s", a.Referencia)
	}
}

func TestDemoValores(t *testing.T) {
	rel := relatorioDemo()
	porNome := map[string]Item{}
	for _, it := range rel.Itens {
		porNome[it.Nome] = it
		if it.Gancho < 1 || it.Gancho > 12 {
			t.Fatalf("gancho fora do quadro: %+v", it)
		}
	}
	if porNome["id_rsa"].Permissao != "0644" || porNome["id_ed25519"].Permissao != "0600" {
		t.Fatal("permissões da demo erradas")
	}
	if d := porNome["api.crt"].DiasParaExpirar; d == nil || *d != 22 {
		t.Fatalf("api.crt dias = %v", d)
	}
	if d := porNome["legado.crt"].DiasParaExpirar; d == nil || *d != -43 {
		t.Fatalf("legado.crt dias = %v", d)
	}
	if porNome["id_ed25519"].ConteudoLido || porNome["deploy.pem"].ConteudoLido {
		t.Fatal("privada/segredo marcados como lidos")
	}
	if !porNome["id_ed25519.pub"].ConteudoLido || !porNome["servidor.crt"].ConteudoLido {
		t.Fatal("públicos deveriam constar como lidos")
	}
}

func escrever(t *testing.T, dir, nome, conteudo string, modo os.FileMode) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, nome), []byte(conteudo), modo); err != nil {
		t.Fatal(err)
	}
}

const segredoFicticio = "SEGREDO-FICTICIO-QUE-NAO-PODE-APARECER"

// A prova central: chave privada e .pem ilegíveis (0000) e com marcador
// dentro — o scan funciona, não abre e o marcador não vaza em lugar nenhum.
func TestScanNuncaAbrePrivada(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "id_ed25519", "-----BEGIN OPENSSH PRIVATE KEY-----\n"+segredoFicticio+"\n", 0o600)
	escrever(t, dir, "deploy.pem", segredoFicticio, 0o600)
	escrever(t, dir, "id_ed25519.pub", "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIFicticio pessoa@exemplo.invalid\n", 0o644)
	for _, nome := range []string{"id_ed25519", "deploy.pem"} {
		if err := os.Chmod(filepath.Join(dir, nome), 0o000); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(filepath.Join(dir, nome), 0o600)
	}
	rel, err := escanear(dir, referenciaDemo)
	if err != nil {
		t.Fatalf("scan falhou (tentou abrir privada?): %v", err)
	}
	saida, _ := json.Marshal(rel)
	for _, proibido := range []string{segredoFicticio, "pessoa@exemplo", "AAAAC3", "PRIVATE KEY"} {
		if bytes.Contains(saida, []byte(proibido)) || strings.Contains(textoRelatorio(rel), proibido) {
			t.Fatalf("vazou %q no relatório", proibido)
		}
	}
	if rel.Resumo.Total != 3 || rel.Resumo.Privadas != 1 || rel.Resumo.Segredos != 1 {
		t.Fatalf("resumo: %+v", rel.Resumo)
	}
}

func TestScanPermissaoEOrfa(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "id_rsa", "ficticio", 0o644)
	rel, err := escanear(dir, referenciaDemo)
	if err != nil {
		t.Fatal(err)
	}
	// pasta temporária pode ter modo próprio; olhamos só o gancho da chave
	var crit, info bool
	for _, a := range rel.Achados {
		if a.Nome == "id_rsa" && a.Severidade == "critico" {
			crit = true
		}
		if a.Nome == "id_rsa" && a.Severidade == "info" {
			info = true
		}
	}
	if !crit || !info {
		t.Fatalf("esperava crítico de permissão e info sem .pub: %v", rel.Achados)
	}
}

func TestScanCertX509(t *testing.T) {
	dir := t.TempDir()
	chave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	expira := time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(456), Subject: pkix.Name{CommonName: "ficticio.invalid"},
		NotBefore: referenciaDemo.Add(-time.Hour), NotAfter: expira,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &chave.PublicKey, chave)
	if err != nil {
		t.Fatal(err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	escrever(t, dir, "site.crt", string(pemBytes), 0o644)
	rel, err := escanear(dir, referenciaDemo)
	if err != nil {
		t.Fatal(err)
	}
	if len(rel.Itens) != 1 || rel.Itens[0].ExpiraEm != "2027-01-20" {
		t.Fatalf("itens: %+v", rel.Itens)
	}
	saida, _ := json.Marshal(rel)
	if bytes.Contains(saida, []byte("ficticio.invalid")) {
		t.Fatal("assunto do certificado vazou")
	}
	if rel.Resumo.ExpirandoEm30 != 0 {
		t.Fatalf("37 dias não é ≤30; resumo %+v", rel.Resumo)
	}
}

func TestScanCrtComBlocoPrivado(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "disfarce.crt", "-----BEGIN PRIVATE KEY-----\n"+segredoFicticio+"\n-----END PRIVATE KEY-----\n", 0o644)
	rel, err := escanear(dir, referenciaDemo)
	if err != nil {
		t.Fatal(err)
	}
	saida, _ := json.Marshal(rel)
	if bytes.Contains(saida, []byte(segredoFicticio)) {
		t.Fatal("marcador vazou")
	}
	if len(rel.Itens) != 1 || rel.Itens[0].Categoria != CatSegredo || rel.Itens[0].ConteudoLido {
		t.Fatalf("disfarce não virou segredo potencial: %+v", rel.Itens)
	}
}

func campoSSH(b []byte) []byte {
	out := make([]byte, 4)
	binary.BigEndian.PutUint32(out, uint32(len(b)))
	return append(out, b...)
}

func TestParseCertSSH(t *testing.T) {
	var blob []byte
	blob = append(blob, campoSSH([]byte("ssh-ed25519-cert-v01@openssh.com"))...)
	blob = append(blob, campoSSH([]byte("nonce-ficticio"))...)
	blob = append(blob, campoSSH(make([]byte, 32))...) // chave pública fictícia
	serial := make([]byte, 8)
	binary.BigEndian.PutUint64(serial, 7)
	blob = append(blob, serial...)
	tipo := make([]byte, 4)
	binary.BigEndian.PutUint32(tipo, 1)
	blob = append(blob, tipo...)
	blob = append(blob, campoSSH([]byte("id-ficticio"))...)
	blob = append(blob, campoSSH(campoSSH([]byte("principal-ficticio")))...)
	depois := make([]byte, 8)
	binary.BigEndian.PutUint64(depois, uint64(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Unix()))
	antes := make([]byte, 8)
	validade := time.Date(2027, 6, 15, 0, 0, 0, 0, time.UTC)
	binary.BigEndian.PutUint64(antes, uint64(validade.Unix()))
	blob = append(blob, depois...)
	blob = append(blob, antes...)
	linha := "ssh-ed25519-cert-v01@openssh.com " + base64.StdEncoding.EncodeToString(blob) + " comentario@exemplo.invalid\n"
	tipoLido, expira, err := parseCertSSH([]byte(linha))
	if err != nil || tipoLido != "ssh-ed25519-cert-v01@openssh.com" || expira == nil || !expira.Equal(validade) {
		t.Fatalf("tipo=%s expira=%v err=%v", tipoLido, expira, err)
	}
}

func TestParsePublicaDescartaResto(t *testing.T) {
	tipo, err := parsePublica([]byte("ecdsa-sha2-nistp256 AAAAficticio alguem@exemplo.invalid\n"))
	if err != nil || tipo != "ecdsa-sha2-nistp256" {
		t.Fatalf("%s %v", tipo, err)
	}
	if _, err := parsePublica([]byte("lixo qualquer\n")); err == nil {
		t.Fatal("tipo desconhecido deveria falhar")
	}
	if _, err := parsePublica([]byte("\n")); err == nil {
		t.Fatal("vazio deveria falhar")
	}
}

func TestClassificar(t *testing.T) {
	casos := map[string]struct {
		cat  string
		abre bool
	}{
		"id_ed25519": {CatPrivada, false}, "id_rsa.pub": {CatPublica, true},
		"id_rsa-cert.pub": {CatCertSSH, true}, "site.crt": {CatCertX509, true},
		"site.cer": {CatCertX509, true}, "chave.pem": {CatSegredo, false},
		"chave.key": {CatSegredo, false}, "pacote.p12": {CatSegredo, false},
		"known_hosts": {CatArquivoSSH, false}, "config": {CatArquivoSSH, false},
		"leiame.txt": {"", false},
	}
	for nome, esp := range casos {
		cat, abre := classificar(nome)
		if cat != esp.cat || abre != esp.abre {
			t.Errorf("%s: (%s,%v), esperado (%s,%v)", nome, cat, abre, esp.cat, esp.abre)
		}
	}
}

func TestScanErrosESymlink(t *testing.T) {
	if _, err := escanear(filepath.Join(t.TempDir(), "nada"), referenciaDemo); err == nil {
		t.Fatal("pasta inexistente deveria falhar")
	}
	dir := t.TempDir()
	arquivo := filepath.Join(dir, "solto.pub")
	escrever(t, dir, "solto.pub", "ssh-ed25519 AAAA ficticio\n", 0o644)
	if _, err := escanear(arquivo, referenciaDemo); err == nil {
		t.Fatal("arquivo como pasta deveria falhar")
	}
	if err := os.Symlink(arquivo, filepath.Join(dir, "atalho.pub")); err != nil {
		t.Skip("sem symlink neste ambiente")
	}
	rel, err := escanear(dir, referenciaDemo)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range rel.Itens {
		if it.Nome == "atalho.pub" && it.ConteudoLido {
			t.Fatal("symlink foi lido")
		}
	}
}

func TestAPI(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	checar := func(metodo, caminho, corpo string, esperado int) []byte {
		t.Helper()
		var leitor *strings.Reader
		if corpo != "" {
			leitor = strings.NewReader(corpo)
		} else {
			leitor = strings.NewReader("")
		}
		req, _ := http.NewRequest(metodo, srv.URL+caminho, leitor)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(resp.Body)
		if resp.StatusCode != esperado {
			t.Fatalf("%s %s = %d, esperado %d (%s)", metodo, caminho, resp.StatusCode, esperado, buf)
		}
		return buf.Bytes()
	}
	checar("GET", "/", "", 200)
	checar("GET", "/api/saude", "", 200)
	demo := checar("GET", "/api/demo", "", 200)
	if !bytes.Contains(demo, []byte(`"total":12`)) {
		t.Fatalf("demo da API: %s", demo)
	}
	checar("GET", "/api/inexistente", "", 404)
	checar("GET", "/api/scan", "", 405)
	checar("POST", "/api/demo", "", 405)
	checar("POST", "/api/scan", `{}`, 400)
	checar("POST", "/api/scan", `não-json`, 400)
	checar("POST", "/api/scan", `{"pasta":"/nao/existe/ara456"}`, 400)
	dir := t.TempDir()
	escrever(t, dir, "id_ed25519.pub", "ssh-ed25519 AAAA ficticio\n", 0o644)
	corpo, _ := json.Marshal(map[string]string{"pasta": dir})
	checar("POST", "/api/scan", string(corpo), 200)
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := graficoSVG(), graficoSVG()
	if a != b || !strings.Contains(a, "12 etiquetas") || !strings.Contains(a, "<svg") {
		t.Fatal("gráfico não determinístico ou incompleto")
	}
	if strings.Contains(a, segredoFicticio) {
		t.Fatal("gráfico vazou marcador")
	}
}

func TestCLI(t *testing.T) {
	if rodar([]string{"help"}) != 0 || rodar([]string{"demo"}) != 0 ||
		rodar([]string{"demo", "--json"}) != 0 {
		t.Fatal("help/demo deveriam sair 0")
	}
	if rodar([]string{}) != 2 || rodar([]string{"voar"}) != 2 ||
		rodar([]string{"demo", "extra"}) != 2 || rodar([]string{"scan", "a", "b"}) != 2 {
		t.Fatal("uso errado deveria sair 2")
	}
	dir := t.TempDir()
	if rodar([]string{"scan", dir}) != 0 {
		t.Fatal("scan de pasta vazia deveria sair 0")
	}
	if rodar([]string{"scan", filepath.Join(dir, "nada")}) != 1 {
		t.Fatal("scan inexistente deveria sair 1")
	}
	saida := filepath.Join(dir, "g.svg")
	if rodar([]string{"grafico", saida}) != 0 {
		t.Fatal("grafico deveria sair 0")
	}
	conteudo, err := os.ReadFile(saida)
	if err != nil || string(conteudo) != graficoSVG() {
		t.Fatal("grafico da CLI difere do gerador")
	}
}
