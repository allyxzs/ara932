package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("health: status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara932" || corpo["porta"] != float64(9320) {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestPaginaTeatro(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("página: status %d", rec.Code)
	}
	pagina := rec.Body.String()
	for _, trecho := range []string{"Teatro de Fantoches", "cortina", ".balao.nuvem",
		".balao.oval", ".balao.estrela", ".balao.quadrado", "SIMULAÇÃO rotulada", "/api/simular"} {
		if !strings.Contains(pagina, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if strings.Contains(pagina, "http://") && !strings.Contains(pagina, "127.0.0.1") {
		t.Error("página não deveria apontar para rede externa")
	}
}

func TestAPIDemo(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/api/demo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("demo: status %d", rec.Code)
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	lia := estadoDe(t, r, "Lia")
	if lia.Previsao.LocalProcurado != "cesta" || lia.Previsao.VaiEncontrar {
		t.Errorf("demo via API: previsão da Lia errada: %+v", lia.Previsao)
	}
}

func TestAPISimular(t *testing.T) {
	corpo := `{"titulo":"Teste","fatos_iniciais":[{"objeto":"moeda","local":"bolso"}],
		"personagens":[{"nome":"Ivo","quer":"moeda"},{"nome":"Eva","quer":"moeda"}],
		"presentes_no_inicio":["Ivo","Eva"],
		"eventos":[{"tipo":"mover","objeto":"moeda","de":"bolso","para":"cofre","presentes":["Eva"]}]}`
	rec := pedir(t, http.MethodPost, "/api/simular", corpo)
	if rec.Code != http.StatusOK {
		t.Fatalf("simular: status %d corpo %s", rec.Code, rec.Body.String())
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	ivo := estadoDe(t, r, "Ivo")
	if ivo.Previsao.LocalProcurado != "bolso" || ivo.Previsao.VaiEncontrar {
		t.Errorf("Ivo deveria procurar no bolso (falsa crença): %+v", ivo.Previsao)
	}
}

func TestAPIErros(t *testing.T) {
	if rec := pedir(t, http.MethodPost, "/api/simular", "{quebrado"); rec.Code != http.StatusBadRequest {
		t.Errorf("JSON quebrado: status %d", rec.Code)
	}
	if rec := pedir(t, http.MethodPost, "/api/simular", `{"personagens":[]}`); rec.Code != http.StatusBadRequest {
		t.Errorf("cenário vazio: status %d", rec.Code)
	}
	if rec := pedir(t, http.MethodGet, "/api/simular", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET em /api/simular: status %d", rec.Code)
	}
	if rec := pedir(t, http.MethodGet, "/nada", ""); rec.Code != http.StatusNotFound {
		t.Errorf("rota desconhecida: status %d", rec.Code)
	}
}
