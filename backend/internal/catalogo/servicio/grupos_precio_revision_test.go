// RF-93 RN-21 CP-77 (T-DIS-23, revisión F4 ronda 1, P1 P2 P3 P4 P9): pruebas que faltaban de ModificarGrupo, del
// costo y el margen del grupo, de sacar con rutas cruzadas, de la muestra de la lista y de la auditoría.
// Se escriben contra el comportamiento corregido (D2, D3, B2, S3 de 04-revision.md).
package servicio_test

import (
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/catalogo/servicio"
)

// auditorias cuenta las filas de log_auditoria con esa acción.
func (e *entorno) auditorias(accion string) int {
	e.t.Helper()
	return e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", accion)
}

func (e *entorno) cocaGrupo() (a, b int64, g int64) {
	e.t.Helper()
	pa := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	pb := e.normalGrupo("Coca-Cola 1,5 L Zero", 250_000, 180_000)
	return pa.ID, pb.ID, e.grupoCon("Coca-Cola 1,5 L", pa, pb).ID
}

// RF-93 CP-77 P1 «Costo solo desde la ficha del grupo»: pide confirmar; confirmado cambia el costo de los dos,
// con historial MANUAL de COSTO, sin tocar el precio, sin etiquetas, y el margen del grupo se recalcula.
func TestGrupo_ModificarGrupo_SoloCosto_P1(t *testing.T) {
	e := nuevoEntorno(t, true)
	a, b, g := e.cocaGrupo()
	datos := servicio.DatosGrupo{Nombre: "Coca-Cola 1,5 L", CostoCentavos: centavos(190_000)}

	_, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g, datos)
	quiereCodigo(t, err, "confirmar_grupo")
	e.quierePrecioCosto(250_000, 180_000, a, b)
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("historial sin confirmar = %d; quiero 0", n)
	}

	datos.ConfirmarGrupo = true
	if _, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g, datos); err != nil {
		t.Fatalf("ModificarGrupo costo: %v", err)
	}
	e.quierePrecioCosto(250_000, 190_000, a, b)
	e.quiereGrupo(g, "Coca-Cola 1,5 L", 250_000, 190_000, 3158)
	for _, id := range []int64{a, b} {
		e.quiereHistorial(id, "MANUAL", "COSTO", 180_000, 190_000)
		if n := e.pendientes(id, ""); n != 0 {
			t.Errorf("producto %d: %d etiquetas; el costo no encola", id, n)
		}
	}
	if n := e.auditorias("COSTO_CAMBIADO"); n != 2 {
		t.Errorf("COSTO_CAMBIADO = %d; quiero 2", n)
	}
}

// RF-93 CP-77 P1: costo y precio juntos: un solo pedido, los dos importes en los dos productos, un historial por
// campo y una etiqueta PRECIO_MANUAL por producto. Margen: 90000 × 10000 / 190000 = 4736,84 → 4737.
func TestGrupo_ModificarGrupo_CostoYPrecio_P1(t *testing.T) {
	e := nuevoEntorno(t, true)
	a, b, g := e.cocaGrupo()
	datos := servicio.DatosGrupo{Nombre: "Coca-Cola 1,5 L", PrecioVentaCentavos: centavos(280_000), CostoCentavos: centavos(190_000)}

	_, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g, datos)
	quiereCodigo(t, err, "confirmar_grupo")
	e.quierePrecioCosto(250_000, 180_000, a, b)

	datos.ConfirmarGrupo = true
	if _, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g, datos); err != nil {
		t.Fatal(err)
	}
	e.quierePrecioCosto(280_000, 190_000, a, b)
	e.quiereGrupo(g, "Coca-Cola 1,5 L", 280_000, 190_000, 4737)
	for _, id := range []int64{a, b} {
		if hs := e.historialDe(id, "MANUAL"); len(hs) != 2 {
			t.Errorf("historial MANUAL del producto %d = %+v; quiero PRECIO y COSTO", id, hs)
		}
		if n := e.pendientes(id, "PRECIO_MANUAL"); n != 1 {
			t.Errorf("producto %d: %d etiquetas PRECIO_MANUAL; quiero 1", id, n)
		}
	}
}

// RF-93 P1: renombrar mandando el mismo precio y costo del grupo no pide confirmar ni toca productos; audita
// RENOMBRADO. Mandar solo el precio igual (costo nil) tampoco pide.
func TestGrupo_ModificarGrupo_RenombreConMismoPrecio_P1(t *testing.T) {
	e := nuevoEntorno(t, true)
	a, b, g := e.cocaGrupo()

	datos := servicio.DatosGrupo{Nombre: "Coca 1,5 L", PrecioVentaCentavos: centavos(250_000), CostoCentavos: centavos(180_000)}
	got, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g, datos)
	if err != nil {
		t.Fatalf("renombre con el mismo precio y costo: %v; no debe pedir confirmar_grupo", err)
	}
	if got.Nombre != "Coca 1,5 L" {
		t.Errorf("nombre devuelto = %q", got.Nombre)
	}
	e.quiereGrupo(g, "Coca 1,5 L", 250_000, 180_000, 3889)
	e.quierePrecioCosto(250_000, 180_000, a, b)
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("historial = %d; quiero 0", n)
	}
	if n := e.auditorias("GRUPO_PRECIO_RENOMBRADO"); n != 1 {
		t.Errorf("RENOMBRADO = %d; quiero 1", n)
	}

	datos = servicio.DatosGrupo{Nombre: "Coca 1,5 L Retornable", PrecioVentaCentavos: centavos(250_000)}
	if _, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g, datos); err != nil {
		t.Errorf("renombre con solo el precio igual: %v", err)
	}
	if n := e.auditorias("GRUPO_PRECIO_RENOMBRADO"); n != 2 {
		t.Errorf("RENOMBRADO = %d; quiero 2", n)
	}
}

// RF-93 P9: guardar con el mismo nombre (y sin importes) no audita RENOMBRADO ni cambia nada (B2: saltea).
func TestGrupo_ModificarGrupo_SinCambios_P9(t *testing.T) {
	e := nuevoEntorno(t, true)
	_, _, g := e.cocaGrupo()
	antes := e.contar("SELECT count(*) FROM log_auditoria")
	var actualizado string
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT updated_at FROM grupo_precio WHERE id = ?", g).Scan(&actualizado); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Hour) // el reloj falso corre: si se reescribe el grupo, updated_at cambia
	for _, d := range []servicio.DatosGrupo{
		{Nombre: "Coca-Cola 1,5 L"},
		{Nombre: "Coca-Cola 1,5 L", PrecioVentaCentavos: centavos(250_000), CostoCentavos: centavos(180_000)},
	} {
		if _, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g, d); err != nil {
			t.Fatal(err)
		}
	}
	if n := e.auditorias("GRUPO_PRECIO_RENOMBRADO"); n != 0 {
		t.Errorf("RENOMBRADO = %d; quiero 0 si el nombre no cambia", n)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria"); n != antes {
		t.Errorf("auditorías %d → %d; quiero ninguna nueva", antes, n)
	}
	var despues string
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT updated_at FROM grupo_precio WHERE id = ?", g).Scan(&despues); err != nil {
		t.Fatal(err)
	}
	if despues != actualizado {
		t.Errorf("updated_at %s → %s; sin cambios no se reescribe el grupo", actualizado, despues)
	}
}

// RF-93 CP-77 P2: costo del grupo en $0 → costo_real = 0 y margen NULL (sin costo no hay margen); precio menor al
// costo → margen negativo exacto: (150000 − 180000) × 10000 / 180000 = −1666,67 → −1667.
func TestGrupo_CostoCeroYMargenNegativo_P2(t *testing.T) {
	e := nuevoEntorno(t, true)
	a, b, g := e.cocaGrupo()
	conf := func(precio, costo int64) servicio.DatosGrupo {
		return servicio.DatosGrupo{Nombre: "Coca-Cola 1,5 L", PrecioVentaCentavos: centavos(precio), CostoCentavos: centavos(costo), ConfirmarGrupo: true}
	}

	if _, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g, conf(150_000, 180_000)); err != nil {
		t.Fatal(err)
	}
	e.quiereGrupo(g, "Coca-Cola 1,5 L", 150_000, 180_000, -1667)
	e.quierePrecioCosto(150_000, 180_000, a, b)

	if _, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g, conf(150_000, 0)); err != nil {
		t.Fatal(err)
	}
	e.quiereGrupo(g, "Coca-Cola 1,5 L", 150_000, 0, -1)
	if gs := e.grupoSQL(g); gs.costoReal != 0 {
		t.Errorf("costo_real del grupo con costo 0 = %d; quiero 0", gs.costoReal)
	}
	e.quierePrecioCosto(150_000, 0, a, b)
	for _, id := range []int64{a, b} {
		if e.producto(id).CostoReal {
			t.Errorf("producto %d con costo 0 quedó con costo real", id)
		}
	}
}

// RF-93 P2 (D3): con costo > 0 el grupo queda con costo real, sea por ModificarGrupo o por sumar un producto.
func TestGrupo_CostoReal_UnaSolaRegla_P2(t *testing.T) {
	e := nuevoEntorno(t, true)
	_, _, g := e.cocaGrupo()
	if _, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g, servicio.DatosGrupo{Nombre: "Coca-Cola 1,5 L", CostoCentavos: centavos(190_000), ConfirmarGrupo: true}); err != nil {
		t.Fatal(err)
	}
	if gs := e.grupoSQL(g); gs.costoReal != 1 {
		t.Errorf("costo_real del grupo con costo $1.900 = %d; quiero 1", gs.costoReal)
	}
}

// RF-93 P3 «Sacar por la ruta de otro grupo»: no_esta_en_grupo y el producto sigue donde estaba; grupo inexistente
// no_existe; producto inexistente no_esta_en_grupo (no hay tal producto en ese grupo).
func TestGrupo_Sacar_RutaCruzada_P3(t *testing.T) {
	e := nuevoEntorno(t, true)
	a, _, g1 := e.cocaGrupo()
	g2, err := e.svc.CrearGrupo(conCaja(t), "Gaseosas", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.SacarDeGrupo(conCaja(t), g2.ID, a)
	quiereCodigo(t, err, "no_esta_en_grupo")
	if e.grupoDe(a) != g1 {
		t.Errorf("el producto quedó en el grupo %d; quiero %d", e.grupoDe(a), g1)
	}
	if n := e.auditorias("GRUPO_PRECIO_PRODUCTO_SACADO"); n != 0 {
		t.Errorf("SACADO = %d; el rechazo no audita", n)
	}

	_, err = e.svc.SacarDeGrupo(conCaja(t), g1, 99_999)
	quiereCodigo(t, err, "no_esta_en_grupo")
	_, err = e.svc.SacarDeGrupo(conCaja(t), 99_999, a)
	quiereCodigo(t, err, "no_existe")
}

// RF-93 P9: la lista trae hasta 4 nombres por grupo, en orden de id; el 5.º queda afuera; sin productos, lista vacía.
func TestGrupo_ListaMuestra_P9(t *testing.T) {
	e := nuevoEntorno(t, true)
	var lista []int64
	for i := 1; i <= 5; i++ {
		p := e.normalGrupo(fmt.Sprintf("Yogur Ser %d", i), 120_000, 100_000)
		lista = append(lista, p.ID)
	}
	g, err := e.svc.CrearGrupo(conCaja(t), "Yogur", &lista[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range lista[1:] {
		if _, _, err := e.svc.SumarAGrupo(conCaja(t), g.ID, id, false); err != nil {
			t.Fatal(err)
		}
	}
	vacio, err := e.svc.CrearGrupo(conCaja(t), "Zzz vacío", nil)
	if err != nil {
		t.Fatal(err)
	}
	gs, err := e.svc.GruposPrecio(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range gs {
		switch x.ID {
		case g.ID:
			quiero := []string{"Yogur Ser 1", "Yogur Ser 2", "Yogur Ser 3", "Yogur Ser 4"}
			if fmt.Sprint(x.ProductosMuestra) != fmt.Sprint(quiero) || x.CantidadProductos != 5 {
				t.Errorf("muestra = %v (%d productos); quiero %v y 5", x.ProductosMuestra, x.CantidadProductos, quiero)
			}
		case vacio.ID:
			if x.ProductosMuestra == nil || len(x.ProductosMuestra) != 0 {
				t.Errorf("muestra del vacío = %#v; quiero lista vacía no nula", x.ProductosMuestra)
			}
		}
	}
}

// RF-93 P9: buscar trata % y _ como letras, no como comodines.
func TestGrupo_BuscarConPorcentajeLiteral_P9(t *testing.T) {
	e := nuevoEntorno(t, true)
	for _, n := range []string{"Leche 3% grasa", "Leche entera", "Sal_fina"} {
		if _, err := e.svc.CrearGrupo(conCaja(t), n, nil); err != nil {
			t.Fatal(err)
		}
	}
	casos := map[string][]string{
		"%":     {"Leche 3% grasa"},
		"3%":    {"Leche 3% grasa"},
		"_":     {"Sal_fina"},
		"ch_":   nil, // «_» es literal: «Leche entera» no matchea
		"leche": {"Leche 3% grasa", "Leche entera"},
	}
	for buscar, quiero := range casos {
		gs, err := e.svc.GruposPrecio(t.Context(), buscar)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, g := range gs {
			got = append(got, g.Nombre)
		}
		if fmt.Sprint(got) != fmt.Sprint(quiero) && !(len(got) == 0 && len(quiero) == 0) {
			t.Errorf("buscar %q = %v; quiero %v", buscar, got, quiero)
		}
	}
}

// RF-93 P9 (S3): un nombre con caracteres de control se rechaza.
func TestGrupo_NombreConControl_S3(t *testing.T) {
	e := nuevoEntorno(t, true)
	for _, mal := range []string{"Yo\ngur", "Yo\x00gur", "Yo\tgur"} {
		_, err := e.svc.CrearGrupo(conCaja(t), mal, nil)
		quiereCodigo(t, err, "datos_invalidos")
	}
}

// RF-93 P9: el cambio de costo del grupo deja COSTO_CAMBIADO con grupo_precio_id en el detalle, uno por producto.
func TestGrupo_CostoCambiadoConGrupoID_P9(t *testing.T) {
	e := nuevoEntorno(t, true)
	a, b, g := e.cocaGrupo()
	if _, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g, servicio.DatosGrupo{Nombre: "Coca-Cola 1,5 L", CostoCentavos: centavos(190_000), ConfirmarGrupo: true}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{a, b} {
		if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'COSTO_CAMBIADO' AND entidad_id = ?
			AND json_extract(detalle_json, '$.grupo_precio_id') = ?`, id, g); n != 1 {
			t.Errorf("producto %d: COSTO_CAMBIADO con grupo_precio_id %d = %d; quiero 1", id, g, n)
		}
	}
}

// RF-93 CP-77 P4: un PUT del agrupado con nombre nuevo y precio nuevo conserva el nombre en ese producto y
// propaga el precio al hermano (que conserva el suyo).
func TestGrupo_PUT_NombreYPrecio_P4(t *testing.T) {
	e := nuevoEntorno(t, true)
	a, b, g := e.cocaGrupo()
	pa := e.producto(a)
	d := e.conDatos(pa, 280_000, 180_000, true)
	d.Nombre = "Coca-Cola 1,5 L Original retornable"
	if _, err := e.svc.ModificarProducto(e.ctxDuenoVerificado(), a, d); err != nil {
		t.Fatal(err)
	}
	if got := e.producto(a).Nombre; got != "Coca-Cola 1,5 L Original retornable" {
		t.Errorf("nombre = %q; el PUT perdió el nombre nuevo", got)
	}
	if got := e.producto(b).Nombre; got != "Coca-Cola 1,5 L Zero" {
		t.Errorf("nombre del hermano = %q; no debía cambiar", got)
	}
	e.quierePrecioCosto(280_000, 180_000, a, b)
	e.quiereGrupo(g, "Coca-Cola 1,5 L", 280_000, 180_000, 5556)
}
