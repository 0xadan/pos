// T-AND1-01 tanda 2: datos que piden las láminas de Dispositivos (RF-23, RF-26): intentos que quedan, «Caja PC» y el
// código anulado por errores.
package sesion_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"pos/backend/internal/shared/registro"
)

// intentosDe devuelve error.intentos_restantes; -1 si no viene.
func intentosDe(t *testing.T, cuerpo []byte) int {
	t.Helper()
	var e struct {
		Error struct {
			Quedan *int `json:"intentos_restantes"`
		} `json:"error"`
	}
	if err := json.Unmarshal(cuerpo, &e); err != nil {
		t.Fatalf("cuerpo %s: %v", cuerpo, err)
	}
	if e.Error.Quedan == nil {
		return -1
	}
	return *e.Error.Quedan
}

func TestDispositivos_IntentosRestantes(t *testing.T) {
	a := nuevaAPIDisp(t)
	v := a.vincular("Celu")
	a.usu.OlvidarVerificacion(a.caja) // emparejar lo dejó verificado: la baja no pediría el PIN
	malo := map[string]string{"pin": string(pinMalo)}
	for i, ruta := range []string{"/api/dispositivos/codigo", "/api/dispositivos/" + strconv.FormatInt(v.Dispositivo.ID, 10) + "/baja"} {
		w := a.pedir("POST", ruta, malo)
		a.quiereError(ruta, w, http.StatusForbidden, "pin_incorrecto", "")
		if got := intentosDe(t, w.Body.Bytes()); got != 4-i {
			t.Errorf("%s: intentos_restantes = %d; quiero %d", ruta, got, 4-i)
		}
	}
}

type extrasJSON struct {
	Caja *struct {
		VinculadoEn string `json:"vinculado_en"`
	} `json:"caja"`
	Anulado *bool `json:"codigo_anulado_por_errores"`
}

func (a *apiDisp) extras() extrasJSON {
	a.t.Helper()
	w := a.pedir("GET", "/api/dispositivos", nil)
	var e extrasJSON
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &e) != nil || e.Anulado == nil {
		a.t.Fatalf("GET = %d %s", w.Code, w.Body)
	}
	return e
}

func TestDispositivos_CajaPC(t *testing.T) {
	a := nuevaAPIDisp(t)
	var creada string
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT created_at FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&creada); err != nil {
		t.Fatal(err)
	}
	if e := a.extras(); e.Caja == nil || e.Caja.VinculadoEn != creada {
		t.Errorf("caja = %+v; quiero %s", e.Caja, creada)
	}
}

// El quinto error lo anula y se avisa en la PC, hasta pedir otro o anular a mano. El celular recibe lo de siempre.
func TestDispositivos_CodigoAnuladoPorErrores(t *testing.T) {
	a := nuevaAPIDisp(t)
	errar := func(veces int) {
		t.Helper()
		c := a.codigo().Codigo
		malo := "111111"
		if malo == c {
			malo = "222222"
		}
		for range veces {
			if _, err := a.cel.Vincular(t.Context(), registro.Secreto(malo), "Celu"); err == nil {
				t.Fatal("entró con un código malo")
			}
		}
	}
	errar(4)
	if *a.extras().Anulado {
		t.Error("con 4 errores ya figura anulado")
	}
	errar(5)
	if !*a.extras().Anulado {
		t.Error("con 5 errores no figura anulado")
	}
	a.codigo()
	if *a.extras().Anulado {
		t.Error("sigue anulado tras pedir otro")
	}
	errar(5)
	a.pedir("POST", "/api/dispositivos/codigo/anular", nil)
	if *a.extras().Anulado {
		t.Error("sigue anulado tras anular a mano")
	}
}
