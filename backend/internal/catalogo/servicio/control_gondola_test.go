// RF-96 (T-AND3-04): el control de góndola se anota una sola vez y la lista ofrece primero lo que hace más tiempo no se
// mira.
package servicio_test

import (
	"slices"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

func (e *entorno) control(clave string, producto int64, coincide bool, precio int64) dominio.Anotacion {
	a := e.anotacion(clave, dominio.AnotacionControl, producto)
	a.Coincide, a.PrecioVisto = coincide, *centavos(precio)
	return a
}

// CP-114: el control queda con su hora, su precio y quién lo hizo, una sola vez aunque suba dos.
func TestControlGondola_SeAnotaUnaVez_RF96(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.crearSinEtiqueta(e.yerba("7790387000013"))
	bien, mal := e.control("c-1", yerba.ID, true, 480_000), e.control("c-2", yerba.ID, false, 485_000)
	for vuelta, quiero := range []dominio.EstadoAnotacion{dominio.AnotacionAplicada, dominio.AnotacionRepetida} {
		for _, r := range e.subir(e.comoDueno(), bien, mal) {
			if r.Estado != quiero {
				t.Errorf("vuelta %d = %+v; quiero %s", vuelta, r, quiero)
			}
		}
	}
	if n := e.contar("SELECT count(*) FROM control_gondola"); n != 2 {
		t.Errorf("controles = %d; quiero 2", n)
	}
	if n := e.contar(`SELECT count(*) FROM control_gondola WHERE producto_id = ? AND coincide = 0 AND precio_centavos = 485000
		AND usuario_id = ? AND controlado_en = ?`, yerba.ID, e.dueno, db.Fecha(mal.Hora)); n != 1 {
		t.Errorf("el «No» con su precio, quién y la hora = %d; quiero 1", n)
	}
	// La etiqueta la manda el celular aparte: la que ya salió no se pide de nuevo.
	if n := e.contar("SELECT count(*) FROM cola_etiqueta WHERE estado = 'PENDIENTE'"); n != 0 {
		t.Errorf("etiquetas = %d; quiero 0", n)
	}
	// La misma clave con otra respuesta o con otro precio no pasa por repetida.
	otra, precio := bien, bien
	otra.Coincide, precio.PrecioVisto = false, 1
	for _, r := range e.subir(e.comoDueno(), otra, precio) {
		if r.Estado != dominio.AnotacionRechazada {
			t.Errorf("misma clave, otros datos = %+v", r)
		}
	}
}

func TestControlGondola_LoQueNoSirve_RF96(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.crear(e.yerba("7790387000013"))
	for _, r := range e.subir(e.comoDueno(), e.control("n-1", yerba.ID, true, 0), e.control("n-2", 999_999, true, 485_000)) {
		if r.Estado != dominio.AnotacionRechazada || r.Motivo == "" {
			t.Errorf("%s = %+v; quiero rechazada con motivo", r.Clave, r)
		}
	}
	// Se dio de baja antes de subir: igual queda que se miró.
	ahora := db.Fecha(e.reloj.Ahora())
	if _, err := e.base.Escritor().Exec("UPDATE producto SET activo = 0, deleted_at = ? WHERE id = ?", ahora, yerba.ID); err != nil {
		t.Fatal(err)
	}
	if r := e.subir(e.comoDueno(), e.control("n-3", yerba.ID, true, 485_000))[0]; r.Estado != dominio.AnotacionAplicada {
		t.Errorf("de baja = %+v", r)
	}
	if n := e.contar("SELECT count(*) FROM control_gondola"); n != 1 {
		t.Errorf("controles = %d; quiero 1", n)
	}
}

// Primero lo que nunca se miró, por nombre; después, lo que hace más tiempo. El último control es el que cuenta.
func TestControlGondola_LoMasViejoPrimero_RF96(t *testing.T) {
	e := nuevoEntorno(t, true)
	nuevo := func(ref, nombre string) int64 {
		d := e.yerba(ref)
		d.Nombre = nombre
		return e.crear(d).ID
	}
	b, a := nuevo("7790387000013", "Bizcochos"), nuevo("7790387000020", "Arroz")
	viejo, reciente := nuevo("7790387000037", "Aceite"), nuevo("7790387000044", "Azúcar")
	jamon := e.crear(e.jamon())
	baja := nuevo("7790387000051", "Dado de baja")
	ahora := db.Fecha(e.reloj.Ahora())
	if _, err := e.base.Escritor().Exec("UPDATE producto SET activo = 0, deleted_at = ? WHERE id = ?", ahora, baja); err != nil {
		t.Fatal(err)
	}
	if _, err := e.base.Escritor().Exec(`INSERT INTO producto (nombre, categoria_id, tipo, codigo_generico, margen_estimado_pb, precio_actualizado_en, created_at, updated_at)
		SELECT 'Varios', categoria_id, 'PRECIO_LIBRE', '09', 3000, ?, ?, ? FROM producto WHERE id = ?`, ahora, ahora, ahora, a); err != nil {
		t.Fatal(err)
	}
	hace := func(clave string, id int64, dias int) dominio.Anotacion {
		c := e.control(clave, id, true, 485_000)
		c.Hora = e.reloj.Ahora().Add(-time.Duration(dias) * 24 * time.Hour)
		return c
	}
	// «Azúcar» se miró hace mucho y también ayer: cuenta ayer. Suben desordenados.
	e.subir(e.comoDueno(), hace("v-1", reciente, 1), hace("v-2", reciente, 90), hace("v-3", viejo, 40), hace("v-4", jamon.ID, 10))

	ids := func(rubro int64) (l []int64) {
		t.Helper()
		ps, err := e.svc.ParaControlar(e.comoDueno(), rubro)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range ps {
			l = append(l, p.ProductoID)
		}
		return l
	}
	if l, quiero := ids(0), []int64{a, b, viejo, jamon.ID, reciente}; !slices.Equal(l, quiero) {
		t.Errorf("orden = %v; quiero %v", l, quiero)
	}
	var fiambres int64
	if err := e.base.Lector().QueryRow("SELECT rubro_id FROM categoria WHERE id = ?", jamon.CategoriaID).Scan(&fiambres); err != nil {
		t.Fatal(err)
	}
	if l := ids(fiambres); !slices.Equal(l, []int64{jamon.ID}) {
		t.Errorf("de Fiambrería = %v; quiero solo el jamón", l)
	}
	ps, err := e.svc.ParaControlar(e.comoDueno(), fiambres)
	if err != nil || len(ps) != 1 {
		t.Fatal(ps, err)
	}
	if p := ps[0]; p.Nombre != "Jamón cocido" || !p.Pesable || p.Precio != 1_200_000 || !p.ControladoEn.Equal(e.reloj.Ahora().Add(-240*time.Hour).Truncate(time.Millisecond)) {
		t.Errorf("jamón = %+v", p)
	}
}
