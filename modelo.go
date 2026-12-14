package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Categorias do quadro. A distinção central do Chaveiro é o que pode ser
// aberto: só conteúdo público (.pub, certificado .crt/.cer). Chave privada
// e qualquer arquivo que possa guardar segredo NUNCA são abertos — deles
// entram no inventário apenas metadados do sistema de arquivos.
const (
	CatPrivada    = "chave-privada"     // nunca aberta
	CatPublica    = "chave-publica"     // só o campo do tipo é lido
	CatCertSSH    = "certificado-ssh"   // público; validade lida do blob
	CatCertX509   = "certificado-x509"  // público; expiração lida
	CatSegredo    = "segredo-potencial" // .pem/.key/.p12… nunca aberto
	CatArquivoSSH = "arquivo-ssh"       // known_hosts/config… não lido
)

const privacidadeTexto = "Somente metadados: nome, tipo, idade, permissão e expiração de certificado público. " +
	"Chave privada e arquivo que pode guardar segredo nunca são abertos; " +
	"blob de chave pública, comentário, fingerprint e assunto/emissor de certificado não são exibidos nem guardados."

// entrada é o registro interno bruto (antes dos achados).
type entrada struct {
	nome       string // caminho relativo à pasta escaneada
	categoria  string
	tipo       string
	modo       uint32 // permissão (bits 0o7777)
	modificado time.Time
	expira     *time.Time // só certificado público
	lido       bool       // conteúdo público foi lido (tipo/validade)
	symlink    bool
	tamanho    int64
	problema   string // problema de leitura pública, sem conteúdo
}

type Item struct {
	Gancho          int    `json:"gancho"`
	Nome            string `json:"nome"`
	Categoria       string `json:"categoria"`
	Tipo            string `json:"tipo"`
	Permissao       string `json:"permissao"`
	IdadeDias       int    `json:"idade_dias"`
	ModificadoEm    string `json:"modificado_em"`
	ExpiraEm        string `json:"expira_em,omitempty"`
	DiasParaExpirar *int   `json:"dias_para_expirar,omitempty"`
	ConteudoLido    bool   `json:"conteudo_publico_lido"`
	Observacao      string `json:"observacao"`
}

type Achado struct {
	Severidade string `json:"severidade"` // critico | alto | aviso | info
	Gancho     int    `json:"gancho"`     // 0 = a pasta em si
	Nome       string `json:"nome"`
	Mensagem   string `json:"mensagem"`
}

type Resumo struct {
	Total           int `json:"total"`
	Privadas        int `json:"chaves_privadas_nao_abertas"`
	Publicas        int `json:"chaves_publicas"`
	Certificados    int `json:"certificados"`
	Segredos        int `json:"segredos_potenciais_nao_abertos"`
	Criticos        int `json:"criticos"`
	Altos           int `json:"altos"`
	Avisos          int `json:"avisos"`
	Infos           int `json:"infos"`
	Expirados       int `json:"certificados_expirados"`
	ExpirandoEm30   int `json:"expirando_em_30_dias"`
	PermissaoAberta int `json:"permissao_aberta"`
	Antigas         int `json:"chaves_antigas_mais_de_730_dias"`
	Ignorados       int `json:"arquivos_ignorados"`
}

type Relatorio struct {
	Fonte       string   `json:"fonte"` // "demo fictícia" ou a pasta pedida
	Referencia  string   `json:"referencia"`
	Privacidade string   `json:"privacidade"`
	Itens       []Item   `json:"itens"`
	Achados     []Achado `json:"achados"`
	Resumo      Resumo   `json:"resumo"`
	Veredito    string   `json:"veredito"`
}

func diasEntre(de, ate time.Time) int {
	return int(ate.Sub(de).Hours() / 24)
}

func observacaoDe(e entrada) string {
	switch {
	case e.symlink:
		return "link simbólico: alvo não seguido, conteúdo não lido"
	case e.categoria == CatPrivada:
		return "chave privada: nunca aberta, só metadados"
	case e.categoria == CatSegredo:
		return "pode guardar segredo: nunca aberto, só metadados"
	case e.categoria == CatArquivoSSH:
		return "arquivo SSH: conteúdo não lido"
	case e.categoria == CatPublica:
		return "pública: só o tipo foi lido; blob e comentário descartados"
	case e.categoria == CatCertSSH:
		return "certificado SSH público: só tipo e validade lidos"
	case e.categoria == CatCertX509:
		return "certificado público: só expiração lida; assunto/emissor não exibidos"
	}
	return ""
}

// analisar transforma entradas brutas no relatório do quadro, aplicando as
// regras de achados. Determinístico para a mesma referência.
func analisar(fonte string, entradas []entrada, ignorados int, pastaModo *uint32, ref time.Time) Relatorio {
	sort.SliceStable(entradas, func(i, j int) bool { return entradas[i].nome < entradas[j].nome })
	rel := Relatorio{
		Fonte: fonte, Referencia: ref.Format("2006-01-02"),
		Privacidade: privacidadeTexto, Itens: []Item{}, Achados: []Achado{},
	}
	rel.Resumo.Ignorados = ignorados

	nomes := map[string]bool{}
	for _, e := range entradas {
		nomes[e.nome] = true
	}

	// A pasta em si: ~/.ssh aberto para grupo/outros expõe o quadro todo.
	if pastaModo != nil && *pastaModo&0o077 != 0 {
		rel.Achados = append(rel.Achados, Achado{"alto", 0, "(pasta)",
			fmt.Sprintf("pasta com permissão %04o: grupo/outros têm acesso; o esperado é 0700", *pastaModo&0o777)})
	}

	for i, e := range entradas {
		gancho := i + 1
		idade := diasEntre(e.modificado, ref)
		if idade < 0 {
			idade = 0
		}
		item := Item{
			Gancho: gancho, Nome: e.nome, Categoria: e.categoria, Tipo: e.tipo,
			Permissao: fmt.Sprintf("%04o", e.modo&0o777), IdadeDias: idade,
			ModificadoEm: e.modificado.Format("2006-01-02"),
			ConteudoLido: e.lido, Observacao: observacaoDe(e),
		}
		if e.expira != nil {
			d := diasEntre(ref, *e.expira)
			item.ExpiraEm = e.expira.Format("2006-01-02")
			item.DiasParaExpirar = &d
		}
		rel.Itens = append(rel.Itens, item)

		switch e.categoria {
		case CatPrivada:
			rel.Resumo.Privadas++
		case CatPublica:
			rel.Resumo.Publicas++
		case CatCertSSH, CatCertX509:
			rel.Resumo.Certificados++
		case CatSegredo:
			rel.Resumo.Segredos++
		}

		add := func(sev, msg string) {
			rel.Achados = append(rel.Achados, Achado{sev, gancho, e.nome, msg})
		}
		if e.symlink {
			add("aviso", "link simbólico no quadro: o Chaveiro não segue o alvo; confira para onde ele aponta")
		}
		if e.problema != "" {
			add("aviso", e.problema)
		}
		if e.tamanho == 0 && !e.symlink {
			add("aviso", "arquivo vazio (0 bytes): etiqueta sem chave pendurada")
		}
		// Permissão: privada/segredo não podem ser lidos por grupo/outros.
		if e.categoria == CatPrivada || e.categoria == CatSegredo {
			if e.modo&0o077 != 0 {
				rel.Resumo.PermissaoAberta++
				sev := "alto"
				if e.modo&0o044 != 0 { // leitura por grupo ou outros
					sev = "critico"
					if e.categoria == CatSegredo {
						sev = "alto" // pode nem ser segredo; não abrimos para saber
					}
				}
				add(sev, fmt.Sprintf("permissão %04o em arquivo que pode guardar segredo: restrinja para 0600 (chmod 600)", e.modo&0o777))
			}
		}
		// Idade: chave privada velha pede rotação planejada.
		if e.categoria == CatPrivada && idade > 730 {
			rel.Resumo.Antigas++
			add("aviso", fmt.Sprintf("chave privada com %d dias: planeje a rotação (gerar nova, distribuir a pública, revogar a antiga)", idade))
		}
		if e.categoria == CatPrivada && !nomes[e.nome+".pub"] {
			add("info", "sem a chave pública correspondente (.pub) no quadro")
		}
		if e.categoria == CatSegredo && (strings.HasSuffix(e.nome, ".p12") || strings.HasSuffix(e.nome, ".pfx")) {
			add("info", "pacote PKCS#12: pode conter chave privada e certificado; não foi aberto, expiração desconhecida")
		}
		// Expiração de certificado público.
		if e.expira != nil {
			d := diasEntre(ref, *e.expira)
			switch {
			case d < 0:
				rel.Resumo.Expirados++
				add("critico", fmt.Sprintf("certificado expirado há %d dias (em %s): renove ou retire do quadro", -d, e.expira.Format("2006-01-02")))
			case d <= 30:
				rel.Resumo.ExpirandoEm30++
				add("aviso", fmt.Sprintf("certificado expira em %d dias (em %s): agende a renovação", d, e.expira.Format("2006-01-02")))
			}
		}
	}
	rel.Resumo.Total = len(rel.Itens)
	ordem := map[string]int{"critico": 0, "alto": 1, "aviso": 2, "info": 3}
	sort.SliceStable(rel.Achados, func(i, j int) bool {
		if ordem[rel.Achados[i].Severidade] != ordem[rel.Achados[j].Severidade] {
			return ordem[rel.Achados[i].Severidade] < ordem[rel.Achados[j].Severidade]
		}
		return rel.Achados[i].Gancho < rel.Achados[j].Gancho
	})
	for _, a := range rel.Achados {
		switch a.Severidade {
		case "critico":
			rel.Resumo.Criticos++
		case "alto":
			rel.Resumo.Altos++
		case "aviso":
			rel.Resumo.Avisos++
		case "info":
			rel.Resumo.Infos++
		}
	}
	rel.Veredito = veredito(rel.Resumo)
	return rel
}

func veredito(r Resumo) string {
	switch {
	case r.Total == 0:
		return "Quadro vazio: nenhum gancho ocupado nesta pasta."
	case r.Criticos > 0:
		return "Quadro com ganchos em risco: corrija permissão aberta e certificado vencido antes de qualquer outra coisa."
	case r.Altos > 0 || r.Avisos > 0:
		return "Quadro utilizável, com etiquetas para revisar: veja os achados no livro de ocorrências."
	default:
		return "Quadro em ordem: permissões fechadas e nenhum certificado vencendo."
	}
}

// textoRelatorio é a saída legível da CLI (demo/scan).
func textoRelatorio(rel Relatorio) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 456 Chaveiro — %s (referência %s)\n", rel.Fonte, rel.Referencia)
	fmt.Fprintf(&b, "Privacidade: %s\n\n", rel.Privacidade)
	fmt.Fprintf(&b, "QUADRO DE GANCHOS (%d etiquetas)\n", rel.Resumo.Total)
	for _, it := range rel.Itens {
		exp := ""
		if it.ExpiraEm != "" {
			exp = fmt.Sprintf(" · expira %s (%d dias)", it.ExpiraEm, *it.DiasParaExpirar)
		}
		fmt.Fprintf(&b, "  gancho %02d · %-24s %-18s %-28s perm %s · %4d dias%s\n",
			it.Gancho, it.Nome, it.Categoria, it.Tipo, it.Permissao, it.IdadeDias, exp)
	}
	fmt.Fprintf(&b, "\nLIVRO DE OCORRÊNCIAS (%d achados: %d críticos · %d altos · %d avisos · %d infos)\n",
		len(rel.Achados), rel.Resumo.Criticos, rel.Resumo.Altos, rel.Resumo.Avisos, rel.Resumo.Infos)
	for _, a := range rel.Achados {
		fmt.Fprintf(&b, "  [%s] gancho %02d %s — %s\n", strings.ToUpper(a.Severidade), a.Gancho, a.Nome, a.Mensagem)
	}
	fmt.Fprintf(&b, "\nResumo: %d privadas (não abertas) · %d públicas · %d certificados · %d segredos potenciais (não abertos) · %d ignorados\n",
		rel.Resumo.Privadas, rel.Resumo.Publicas, rel.Resumo.Certificados, rel.Resumo.Segredos, rel.Resumo.Ignorados)
	fmt.Fprintf(&b, "Veredito: %s\n", rel.Veredito)
	return b.String()
}
