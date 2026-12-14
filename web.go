package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Servidor 100% local: escuta só em 127.0.0.1:4560, sem CDN, sem rede
// externa. O scan pela web exige POST (nada de GET disparado por outra
// página) e Host/Origin locais, contra rebind/CSRF de site aberto no
// mesmo navegador.
const enderecoWeb = "127.0.0.1:4560"

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}

func hostLocal(r *http.Request) bool {
	h := r.Host
	return strings.HasPrefix(h, "127.0.0.1") || strings.HasPrefix(h, "localhost")
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			erroJSON(w, http.StatusNotFound, "rota não encontrada")
			return
		}
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "use GET")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; img-src data:")
		_, _ = w.Write([]byte(paginaHTML))
	})
	mux.HandleFunc("/api/saude", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "use GET")
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "servico": "ara456-chaveiro", "endereco": enderecoWeb,
			"privacidade": privacidadeTexto,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "use GET")
			return
		}
		escreverJSON(w, http.StatusOK, relatorioDemo())
	})
	mux.HandleFunc("/api/scan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			erroJSON(w, http.StatusMethodNotAllowed, "use POST com {\"pasta\":\"~/.ssh\"}")
			return
		}
		if !hostLocal(r) {
			erroJSON(w, http.StatusBadRequest, "host não local recusado")
			return
		}
		if origem := r.Header.Get("Origin"); origem != "" &&
			!strings.HasPrefix(origem, "http://127.0.0.1") && !strings.HasPrefix(origem, "http://localhost") {
			erroJSON(w, http.StatusBadRequest, "origem não local recusada")
			return
		}
		var corpo struct {
			Pasta string `json:"pasta"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		if err := dec.Decode(&corpo); err != nil || strings.TrimSpace(corpo.Pasta) == "" {
			erroJSON(w, http.StatusBadRequest, "informe {\"pasta\":\"~/.ssh\"}")
			return
		}
		rel, err := escanear(corpo.Pasta, time.Now().UTC())
		if err != nil {
			erroJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		escreverJSON(w, http.StatusOK, rel)
	})
	return mux
}

func servir() error {
	fmt.Printf("ARA 456 Chaveiro — quadro da portaria em http://%s (só nesta máquina)\n", enderecoWeb)
	srv := &http.Server{Addr: enderecoWeb, Handler: novoMux(), ReadHeaderTimeout: 5 * time.Second}
	return srv.ListenAndServe()
}
