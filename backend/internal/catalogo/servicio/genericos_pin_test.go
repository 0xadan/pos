// T-PC1-24, RF-59, RN-17, RN-20, RN-21: genéricos 01–09 desde Configuración,
// con PIN y auditoría. Sin migración; baja = activo 0. Supuesto aprobado:
// se puede dar de baja cualquiera y el alta posterior crea un producto nuevo.
//
// Contrato:
//
//	catalogo/servicio:
//		type AutorizadorPIN interface {
//			VerificarDueno(ctx, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error)
//		}
//		type DatosGenerico struct { Codigo, Nombre string; CategoriaID int64; MargenEstimadoPB dinero.PuntosBasicos }
//		func NuevosGenericos(s *Servicio, pin AutorizadorPIN) *Genericos
//		func (*Genericos) Listar(ctx) ([]dominio.Producto, error)   // activos, por código
//		func (*Genericos) Alta(ctx, d DatosGenerico, pin) (dominio.Producto, error)
//		func (*Genericos) Modificar(ctx, codigo string, d DatosGenerico, pin) (dominio.Producto, error) // no cambia el código
//		func (*Genericos) Baja(ctx, codigo string, pin) error
//	catalogo/adaptadores/usuarios:
//		func Nuevo(s *usuarios.Servicio) servicio.AutorizadorPIN
//		// errores de dominio: "pin_incorrecto", "pin_formato", "falta_dueno"
//
// Auditoría CONFIGURACION_CAMBIADA, entidad "producto", detalle
// {"seccion":"genericos","campo":"02.nombre","antes":…,"despues":…} por campo.
package servicio_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"testing"

	"pos/backend/internal/catalogo/adaptadores/sqlite"
	catusuarios "pos/backend/internal/catalogo/adaptadores/usuarios"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

const pinGenericos = "739154"

func entornoGenericos(t *testing.T) (*entorno, *servicio.Genericos) {
	t.Helper()
	e := armar(t, sinDueno, servicio.Acciones())
	acciones := append(append(servicio.Acciones(), usuarios.Acciones()...), auditoria.AccionConfiguracionCambiada)
	aud := auditoria.NuevoServicio(e.reloj, e.base, acciones...)
	h := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	usu := usuarios.NuevoServicio(e.base, e.reloj, h, aud)
	d, _, err := usu.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	e.dueno = d.ID
	if err := usu.FijarPINDueno(t.Context(), pinGenericos, e.caja); err != nil {
		t.Fatal(err)
	}
	e.svc = servicio.Nuevo(e.base, sqlite.NuevoRepositorio(e.base), e.reloj, aud)
	return e, servicio.NuevosGenericos(e.svc, catusuarios.Nuevo(usu))
}

func (e *entorno) auditGenericos() []string {
	e.t.Helper()
	rows, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT detalle_json, autorizado_por
		FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' ORDER BY id`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var det string
		var aut int64
		if err := rows.Scan(&det, &aut); err != nil {
			e.t.Fatal(err)
		}
		var d struct {
			Seccion, Campo string
			Antes, Despues any
		}
		if err := json.Unmarshal([]byte(det), &d); err != nil {
			e.t.Fatal(err)
		}
		if aut != e.dueno || d.Seccion != "genericos" {
			e.t.Errorf("autorizado_por=%d detalle=%s", aut, det)
		}
		out = append(out, fmt.Sprintf("%s %v %v", d.Campo, d.Antes, d.Despues))
	}
	sort.Strings(out)
	return out
}

func codigosDe(t *testing.T, g *servicio.Genericos) []string {
	t.Helper()
	l, err := g.Listar(conCaja(t))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range l {
		out = append(out, *p.CodigoGenerico)
	}
	return out
}

// RF-59 RN-17: nombre, categoría y margen del 02, con PIN y auditoría.
func TestGenericosPIN_Modificar_RF59_RN21(t *testing.T) {
	e, g := entornoGenericos(t)
	id := e.generico("02")
	previo, _ := e.svc.Producto(conCaja(t), id)
	d := servicio.DatosGenerico{Nombre: "Pan francés", CategoriaID: previo.CategoriaID, MargenEstimadoPB: 3500}
	p, err := g.Modificar(conCaja(t), "02", d, pinGenericos)
	if err != nil {
		t.Fatalf("Modificar: %v", err)
	}
	if p.ID != id || p.Nombre != "Pan francés" || *p.MargenEstimadoPB != 3500 || *p.CodigoGenerico != "02" ||
		p.Tipo != dominio.TipoPrecioLibre || p.PrecioVentaCentavos != nil {
		t.Errorf("genérico = %+v", p)
	}
	want := []string{"02.margen_estimado_pb 3000 3500", "02.nombre Pan Pan francés"}
	if got := e.auditGenericos(); !slices.Equal(got, want) {
		t.Errorf("auditoría = %v; quiero %v", got, want)
	}
	// Sin cambios: no pide PIN ni audita.
	if _, err := g.Modificar(conCaja(t), "02", d, ""); err != nil {
		t.Errorf("sin cambios: %v", err)
	}
	if got := e.auditGenericos(); len(got) != 2 {
		t.Errorf("sin cambios auditó: %v", got)
	}
}

// RN-21: PIN incorrecto en alta, cambio y baja no toca nada.
func TestGenericosPIN_Rechazado_RN21(t *testing.T) {
	e, g := entornoGenericos(t)
	cat := e.categoria("Almacén", "General")
	_, err := g.Modificar(conCaja(t), "02", servicio.DatosGenerico{Nombre: "X", CategoriaID: cat, MargenEstimadoPB: 1}, "000000")
	quiereCodigo(t, err, "pin_incorrecto")
	_, err = g.Alta(conCaja(t), servicio.DatosGenerico{Codigo: "07", Nombre: "Varios", CategoriaID: cat, MargenEstimadoPB: 3000}, "000000")
	quiereCodigo(t, err, "pin_incorrecto")
	quiereCodigo(t, g.Baja(conCaja(t), "05", "000000"), "pin_incorrecto")

	p, _ := e.svc.Producto(conCaja(t), e.generico("02"))
	if p.Nombre != "Pan" || *p.MargenEstimadoPB != 3000 {
		t.Errorf("el 02 cambió: %+v", p)
	}
	if got := codigosDe(t, g); !slices.Equal(got, []string{"01", "02", "03", "04", "05", "06"}) {
		t.Errorf("genéricos = %v", got)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PIN_RECHAZADO'"); n != 3 {
		t.Errorf("PIN_RECHAZADO = %d; quiero 3", n)
	}
	if got := e.auditGenericos(); len(got) != 0 {
		t.Errorf("auditoría = %v", got)
	}
}

// RF-59 RN-20: alta de 07–09 y de códigos liberados; baja de cualquiera.
func TestGenericosPIN_AltaYBaja_RF59_RN20(t *testing.T) {
	e, g := entornoGenericos(t)
	d := servicio.DatosGenerico{Codigo: "07", Nombre: "Varios", CategoriaID: e.categoria("Almacén", "General"), MargenEstimadoPB: 3000}
	p, err := g.Alta(conCaja(t), d, pinGenericos)
	if err != nil {
		t.Fatalf("alta 07: %v", err)
	}
	if p.Tipo != dominio.TipoPrecioLibre || *p.CodigoGenerico != "07" || !p.Activo || p.CostoReal {
		t.Errorf("alta = %+v", p)
	}
	_, err = g.Alta(conCaja(t), d, pinGenericos)
	quiereCodigo(t, err, "codigo_generico_repetido")
	for _, malo := range []string{"00", "10", "7", ""} {
		d.Codigo = malo
		_, err = g.Alta(conCaja(t), d, pinGenericos)
		quiereCodigo(t, err, "datos_invalidos")
	}

	// Supuesto aprobado: baja del 02 y alta nueva con el mismo código.
	viejo := e.generico("02")
	if err := g.Baja(conCaja(t), "02", pinGenericos); err != nil {
		t.Fatalf("baja 02: %v", err)
	}
	if n := e.contar("SELECT count(*) FROM producto WHERE id = ? AND activo = 0", viejo); n != 1 {
		t.Error("la baja es lógica (activo = 0), no borra")
	}
	if got := codigosDe(t, g); !slices.Equal(got, []string{"01", "03", "04", "05", "06", "07"}) {
		t.Errorf("genéricos = %v", got)
	}
	d.Codigo, d.Nombre = "02", "Pan casero"
	nuevo, err := g.Alta(conCaja(t), d, pinGenericos)
	if err != nil {
		t.Fatalf("alta 02 liberado: %v", err)
	}
	if nuevo.ID == viejo {
		t.Error("el alta tiene que crear un producto nuevo")
	}
	if n := len(e.auditGenericos()); n < 3 {
		t.Errorf("alta 07, baja 02 y alta 02 auditadas: %d filas", n)
	}
	quiereCodigo(t, g.Baja(conCaja(t), "09", pinGenericos), dominio.ErrNoExiste.Codigo)
}

// pinQueMueve cambia el genérico entre la lectura y la transacción.
type pinQueMueve struct{ mover func() }

func (p pinQueMueve) VerificarDueno(context.Context, string, int64, int64, registro.Secreto) (int64, error) {
	p.mover()
	return 1, nil
}

// RF-59 RN-20: si el código ya no es de ese producto, no se toca.
func TestGenericosPIN_CodigoCambiado_RF59(t *testing.T) {
	e, _ := entornoGenericos(t)
	id := e.generico("02")
	g := servicio.NuevosGenericos(e.svc, pinQueMueve{func() {
		if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE producto SET codigo_generico = '08' WHERE id = ?", id); err != nil {
			t.Fatal(err)
		}
	}})
	previo, _ := e.svc.Producto(conCaja(t), id)
	d := servicio.DatosGenerico{Nombre: "Otro", CategoriaID: previo.CategoriaID, MargenEstimadoPB: 1}
	_, err := g.Modificar(conCaja(t), "02", d, pinGenericos)
	quiereCodigo(t, err, dominio.ErrNoExiste.Codigo)

	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE producto SET codigo_generico = '02' WHERE id = ?", id); err != nil {
		t.Fatal(err)
	}
	quiereCodigo(t, g.Baja(conCaja(t), "02", pinGenericos), dominio.ErrNoExiste.Codigo)
	if n := e.contar("SELECT count(*) FROM producto WHERE id = ? AND activo = 1 AND nombre = 'Pan'", id); n != 1 {
		t.Error("el producto no tenía que cambiar")
	}
	if got := e.auditGenericos(); len(got) != 0 {
		t.Errorf("auditoría = %v", got)
	}
}
