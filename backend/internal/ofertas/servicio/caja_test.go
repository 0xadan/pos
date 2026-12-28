// RF-14 RF-84 RN-18 CP-61 @PC-5 HU-11 T-PC5-01 (tanda 2a): lo que la caja lee de las ofertas y el aviso de
// venta cruzada (OFERTA_AVISO). Sin red ni IA (S7, offline).
//
// API nueva (ver también ofertas_test.go):
//
//	func (*Servicio) VigentesParaCaja(ctx, q db.Ejecutor) ([]Oferta, error) // ACTIVA con desde <= ahora <= hasta (reloj inyectado); q nil = lectura
//	type Aviso struct { ID, OfertaID, VentaID, UsuarioID int64; MostradoEn time.Time; Aceptado bool }
//	func (*Servicio) MarcarAviso(ctx, ventaID, ofertaID int64, aceptado bool) (Aviso, error)
//	    // idempotente: una fila por (venta, oferta); «aceptado» crea el «mostrado» si faltaba y nunca baja a falso;
//	    // la oferta tiene que estar vigente: si no, *dominio.Error código "aviso_no_corresponde",
//	    // mensaje «Ese aviso ya no corresponde.» (409)
//	func (*Servicio) AvisoDe(ctx, q db.Ejecutor, ventaID, ofertaID int64) (Aviso, bool, error)
//
// OFERTA_AVISO es una tabla de registro (oferta_aviso, 0039): no va a LOG_AUDITORIA.
package servicio_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

// ventaEnCurso inserta una venta EnCurso y devuelve su id (la que pos crea al escanear).
func (e *entorno) ventaEnCurso(numero int) int64 {
	e.t.Helper()
	ahora := db.Fecha(inicio)
	var turno int64
	if err := e.base.Escritor().QueryRowContext(e.t.Context(), "SELECT id FROM caja_turno LIMIT 1").Scan(&turno); err != nil {
		r, err := e.base.Escritor().ExecContext(e.t.Context(), `INSERT INTO caja_turno (usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
			VALUES (?, 1, 'ABIERTO', 0, ?, ?)`, e.dueno, ahora, ahora)
		if err != nil {
			e.t.Fatal(err)
		}
		turno, _ = r.LastInsertId()
	}
	dispositivo := int64(1)
	if numero > 1 { // un solo EnCurso por dispositivo: las demás ventas quedan confirmadas
		r, err := e.base.Escritor().ExecContext(e.t.Context(), `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (?, ?, ?, ?, ?, 0, 0, 0, 'Cancelada', 0, ?)`, numero, turno, e.dueno, dispositivo, ahora, ahora)
		if err != nil {
			e.t.Fatal(err)
		}
		id, _ := r.LastInsertId()
		return id
	}
	r, err := e.base.Escritor().ExecContext(e.t.Context(), `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
		total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		VALUES (?, ?, ?, ?, ?, 0, 0, 0, 'EnCurso', 0, ?)`, numero, turno, e.dueno, dispositivo, ahora, ahora)
	if err != nil {
		e.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	return id
}

// Huecos 1 y 12: la caja lee solo ACTIVA y dentro de la vigencia (extremos incluidos), con precios normales.
func TestCaja_VigentesParaCaja(t *testing.T) {
	e := nuevoEntorno(t)
	y := e.yogures("2 yogures")
	y.VigenciaDesde, y.VigenciaHasta = inicio.Add(time.Hour), inicio.Add(2*time.Hour)
	oy := e.crear(y)
	cru := e.crear(e.cruzada(42000)) // vigente ya
	bor := e.cruzada(42000)
	bor.Titulo, bor.Estado = "Borrador", servicio.EstadoBorrador
	bor.Items[0].ProductoID, bor.Items[1].ProductoID = e.yogur2, e.pan2
	e.crear(bor)

	ids := func() []int64 {
		v, err := e.svc.VigentesParaCaja(e.ctx, nil)
		if err != nil {
			t.Fatalf("VigentesParaCaja: %v", err)
		}
		var out []int64
		for _, o := range v {
			out = append(out, o.ID)
		}
		return out
	}
	hay := func(momento string, quiero ...int64) {
		t.Helper()
		got := ids()
		if len(got) != len(quiero) {
			t.Fatalf("%s: vigentes %v; quiero %v", momento, got, quiero)
		}
		for _, q := range quiero {
			ok := false
			for _, g := range got {
				ok = ok || g == q
			}
			if !ok {
				t.Fatalf("%s: vigentes %v; quiero %v", momento, got, quiero)
			}
		}
	}
	hay("ahora (la de yogures empieza en 1 h; el borrador nunca)", cru.ID)
	e.reloj.Avanzar(time.Hour) // justo en vigencia_desde: ya vale
	hay("en vigencia_desde", cru.ID, oy.ID)
	e.reloj.Avanzar(time.Hour) // justo en vigencia_hasta: todavía vale
	hay("en vigencia_hasta", cru.ID, oy.ID)
	e.reloj.Avanzar(time.Millisecond)
	hay("un milisegundo después", cru.ID)

	// Finalizada: deja de leerse.
	if _, err := e.svc.Finalizar(e.ctx, cru.ID); err != nil {
		t.Fatal(err)
	}
	hay("finalizada")

	// Lo que lee la caja trae los precios normales de hoy y los roles (la cruzada vuelve al leer).
	c2 := e.cruzada(30000)
	c2.Titulo = "Otra"
	oc := e.crear(c2)
	v, _ := e.svc.VigentesParaCaja(e.ctx, nil)
	if len(v) != 1 || v[0].ID != oc.ID || len(v[0].Items) != 2 || v[0].DescuentoCentavos != 30000 {
		t.Fatalf("lectura = %+v", v)
	}
	for _, it := range v[0].Items {
		if it.PrecioNormalCentavos == 0 || it.Nombre == "" || it.Rol == "" || it.CantidadMilesimas != 1000 {
			t.Errorf("ítem sin datos para la caja: %+v", it)
		}
	}
}

// RF-84: «mostrado» y «aceptado» son idempotentes y hay uno por oferta y venta.
func TestCaja_AvisoMostradoYAceptadoIdempotente(t *testing.T) {
	e := nuevoEntorno(t)
	o := e.crear(e.cruzada(42000))
	venta := e.ventaEnCurso(1)

	if _, ok, err := e.svc.AvisoDe(e.ctx, nil, venta, o.ID); err != nil || ok {
		t.Fatalf("AvisoDe antes de mostrar = %v, %v", ok, err)
	}
	a1, err := e.svc.MarcarAviso(e.ctx, venta, o.ID, false)
	if err != nil || a1.ID == 0 || a1.Aceptado || a1.OfertaID != o.ID || a1.VentaID != venta || a1.UsuarioID != e.dueno || !a1.MostradoEn.Equal(inicio) {
		t.Fatalf("mostrado = %+v, %v", a1, err)
	}
	e.reloj.Avanzar(time.Minute)
	a2, err := e.svc.MarcarAviso(e.ctx, venta, o.ID, false)
	if err != nil || a2.ID != a1.ID || !a2.MostradoEn.Equal(inicio) {
		t.Fatalf("mostrado repetido = %+v, %v; quiero el mismo aviso y la misma hora", a2, err)
	}
	a3, err := e.svc.MarcarAviso(e.ctx, venta, o.ID, true)
	if err != nil || a3.ID != a1.ID || !a3.Aceptado {
		t.Fatalf("aceptado = %+v, %v", a3, err)
	}
	// Aceptado nunca baja; repetirlo tampoco duplica.
	for _, acept := range []bool{false, true} {
		a, err := e.svc.MarcarAviso(e.ctx, venta, o.ID, acept)
		if err != nil || a.ID != a1.ID || !a.Aceptado {
			t.Fatalf("repetido (aceptado=%v) = %+v, %v", acept, a, err)
		}
	}
	if n := e.contar("SELECT count(*) FROM oferta_aviso WHERE venta_id = ? AND oferta_id = ?", venta, o.ID); n != 1 {
		t.Errorf("filas = %d; quiero 1", n)
	}
	if g, ok, err := e.svc.AvisoDe(e.ctx, nil, venta, o.ID); err != nil || !ok || !g.Aceptado || g.ID != a1.ID {
		t.Errorf("AvisoDe = %+v %v %v", g, ok, err)
	}

	// «Aceptado» sin «mostrado» previo crea el aviso ya aceptado; otra venta tiene su propio aviso.
	otra := e.ventaEnCurso(2)
	b, err := e.svc.MarcarAviso(e.ctx, otra, o.ID, true)
	if err != nil || b.ID == a1.ID || !b.Aceptado {
		t.Errorf("aceptado sin mostrado = %+v, %v", b, err)
	}
	if n := e.contar("SELECT count(*) FROM oferta_aviso"); n != 2 {
		t.Errorf("avisos = %d; quiero 2 (uno por oferta y venta)", n)
	}

	// Ya no corresponde: oferta finalizada, vencida o inexistente.
	const msg = "Ese aviso ya no corresponde."
	if _, err := e.svc.Finalizar(e.ctx, o.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{o.ID, 9999} {
		_, err := e.svc.MarcarAviso(e.ctx, e.ventaEnCurso(10+int(id%7)), id, false)
		quiere(t, err, "aviso_no_corresponde", msg)
	}
	if n := e.contar("SELECT count(*) FROM oferta_aviso"); n != 2 {
		t.Errorf("avisos tras los rechazos = %d; quiero 2", n)
	}
}

// RF-84: el aviso de una oferta vencida tampoco corresponde.
func TestCaja_AvisoDeOfertaVencida(t *testing.T) {
	e := nuevoEntorno(t)
	o := e.crear(e.cruzada(42000))
	venta := e.ventaEnCurso(1)
	e.reloj.Avanzar(16 * 24 * time.Hour)
	_, err := e.svc.MarcarAviso(e.ctx, venta, o.ID, false)
	quiere(t, err, "aviso_no_corresponde", "Ese aviso ya no corresponde.")
}

// CP-61 S7: el flujo cruzado anda solo con SQLite y reloj (sin red ni IA) y ni ofertas ni pos/dominio
// importan red ni IA.
func TestCP61_SinRedNiIA(t *testing.T) {
	e := nuevoEntorno(t)
	o := e.crear(e.cruzada(42000))
	v, err := e.svc.VigentesParaCaja(e.ctx, nil)
	if err != nil || len(v) != 1 {
		t.Fatalf("VigentesParaCaja = %v, %v", v, err)
	}
	venta := e.ventaEnCurso(1)
	if _, err := e.svc.MarcarAviso(e.ctx, venta, o.ID, true); err != nil {
		t.Fatalf("aviso sin red: %v", err)
	}

	prohibidos := []string{"net", "net/http", "net/rpc", "net/smtp", "crypto/tls", "compras_ia", "gemini", "genai", "llm", "anthropic", "openai"}
	dirs := []string{"../dominio", "../servicio", "../../pos/dominio"}
	fset := token.NewFileSet()
	for _, d := range dirs {
		ents, err := os.ReadDir(d)
		if err != nil {
			t.Fatal(err)
		}
		for _, ent := range ents {
			if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".go") || strings.HasSuffix(ent.Name(), "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, filepath.Join(d, ent.Name()), nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range f.Imports {
				ruta, _ := strconv.Unquote(imp.Path.Value)
				for _, p := range prohibidos {
					if ruta == p || strings.HasPrefix(ruta, p+"/") || strings.Contains(ruta, "/"+p) {
						t.Errorf("%s importa %q (CP-61: sin red ni IA)", filepath.Join(d, ent.Name()), ruta)
					}
				}
			}
		}
	}
}
