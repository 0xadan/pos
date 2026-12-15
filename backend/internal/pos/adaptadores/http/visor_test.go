// RF-52, CP-16, RNF-10 (T-PC5-05): GET /api/visor/ticket y el aviso ticket_visor tras cada cambio de la caja.
package http_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"sync"
	"testing"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catservicio "pos/backend/internal/catalogo/servicio"
	contsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contservicio "pos/backend/internal/contabilidad/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	poshttp "pos/backend/internal/pos/adaptadores/http"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

type avisosVisor struct {
	mu    sync.Mutex
	tipos []string
}

func (a *avisosVisor) Publicar(tipo string, _ any) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.tipos = append(a.tipos, tipo)
	return nil
}

func (a *avisosVisor) cuantos(tipo string) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := 0
	for _, t := range a.tipos {
		if t == tipo {
			n++
		}
	}
	return n
}

func nuevaAPIVisor(t *testing.T, activo bool) (*api, *avisosVisor) {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(fechaRef)
	aud := auditoria.NuevoServicio(r, b, append(append(catservicio.Acciones(), contservicio.Acciones()...), posservicio.Acciones()...)...)
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", u.ID); err != nil {
		t.Fatal(err)
	}
	cat := catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), r, aud)
	cont, err := contservicio.Nuevo(b, contsqlite.NuevoRepositorio(b), contsqlite.NuevoVentas(), r, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	ad := poscont.Nuevo(cont)
	av := &avisosVisor{}
	svc := posservicio.NuevoConClientes(b, possqlite.NuevoRepositorio(b), ad, poscat.Nuevo(cat), ad, r, aud, true, false).
		ConVisor(av, func() bool { return activo })
	mux := servidor.NuevoMux("v-prueba", poshttp.Rutas(svc, nil))
	h := servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificador{}, poshttp.AvisarVisor(svc, mux), nil), nil)
	a := &api{t: t, h: h, base: b, cat: cat, cont: cont}
	if _, err := cont.AbrirTurno(sesion.ConDispositivo(t.Context(), cajaPC), 2_000_000); err != nil {
		t.Fatal(err)
	}
	return a, av
}

// RF-52, CP-16, RNF-04: sesión obligatoria, 404 con el flag apagado y la vista con ítems y total.
func TestHTTP_Visor_VistaYFlag(t *testing.T) {
	a, _ := nuevaAPIVisor(t, true)
	a.hacer(pedido{metodo: "GET", ruta: "/api/visor/ticket", sinCookie: true}).quiere(t, http.StatusUnauthorized)
	a.hacer(pedido{metodo: "POST", ruta: "/api/visor/ticket"}).quiere(t, http.StatusMethodNotAllowed)

	var vacio struct {
		Estado string `json:"estado"`
		Items  []any  `json:"items"`
	}
	if err := json.Unmarshal(a.get("/api/visor/ticket").quiere(t, http.StatusOK).cuerpo, &vacio); err != nil {
		t.Fatal(err)
	}
	if vacio.Estado != "vacio" || vacio.Items == nil {
		t.Fatalf("vista inicial = %+v; quiero vacío con items []", vacio)
	}

	a.sembrarProducto("Yerba", 250_000, "7790000000011")
	a.post("/api/caja/ticket/escanear", `{"codigo":"7790000000011","origen":"lector"}`).quiere(t, http.StatusOK)
	var v struct {
		Estado string `json:"estado"`
		Items  []struct {
			Descripcion string `json:"descripcion"`
		} `json:"items"`
		Total int64 `json:"total_centavos"`
	}
	if err := json.Unmarshal(a.get("/api/visor/ticket").quiere(t, http.StatusOK).cuerpo, &v); err != nil {
		t.Fatal(err)
	}
	if v.Estado != "en_curso" || len(v.Items) != 1 || v.Items[0].Descripcion != "Yerba" || v.Total != 250_000 {
		t.Fatalf("vista = %+v", v)
	}

	apagado, _ := nuevaAPIVisor(t, false)
	if cod := apagado.get("/api/visor/ticket").quiere(t, http.StatusNotFound).codigoError(t); cod != "visor_apagado" {
		t.Fatalf("código = %s; quiero visor_apagado", cod)
	}
}

// RF-52: cada cambio exitoso de la caja avisa al visor; un rechazo y las lecturas no.
func TestHTTP_Visor_AvisaTrasCadaCambio(t *testing.T) {
	a, av := nuevaAPIVisor(t, true)
	a.sembrarProducto("Yerba", 250_000, "7790000000011")

	a.post("/api/caja/ticket/escanear", `{"codigo":"7790000000011","origen":"lector"}`).quiere(t, http.StatusOK)
	if n := av.cuantos("ticket_visor"); n != 1 {
		t.Fatalf("avisos tras escanear = %d; quiero 1", n)
	}
	a.post("/api/caja/ticket/escanear", `{"codigo":"0000","origen":"lector"}`) // rechazado
	a.get("/api/caja/ticket")
	if n := av.cuantos("ticket_visor"); n != 1 {
		t.Fatalf("avisos tras un rechazo y una lectura = %d; quiero 1", n)
	}

	apagado, avA := nuevaAPIVisor(t, false)
	apagado.sembrarProducto("Yerba", 250_000, "7790000000011")
	apagado.post("/api/caja/ticket/escanear", `{"codigo":"7790000000011","origen":"lector"}`).quiere(t, http.StatusOK)
	if n := avA.cuantos("ticket_visor"); n != 0 {
		t.Fatalf("con el flag apagado hubo %d avisos; quiero 0", n)
	}
}
