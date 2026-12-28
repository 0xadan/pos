// RF-57 RF-73 @PC-5 HU-11 HU-22 T-PC5-02: datos de publicación de una oferta y registro de «publicada»,
// con SQLite temporal, reloj falso y fotos falsas. Sin red. Reusa nuevoEntorno de ofertas_test.go.
//
// API que dev-backend tiene que crear (ofertas/servicio/publicacion.go y adaptador sqlite):
//
//	type FotosProductos interface { FotosDe(ctx, q db.Ejecutor, ids []int64) (map[int64]string, error) } // id → foto_url; sin foto = ausente
//	type RepositorioPublicacion interface{ ... }  // real: ofertas/adaptadores/sqlite.NuevoRepositorio(base) (LeerPublicada, MarcarPublicada)
//	func (s *Servicio) ConPublicacion(repo RepositorioPublicacion, fotos FotosProductos) *Servicio
//	type ItemPublicacion struct { ProductoID int64; Nombre, TipoProducto string; CantidadMilesimas dinero.Milesimas
//	  Rol dominio.Rol; FotoURL *string }
//	type Publicacion struct { OfertaID int64; Titulo string; Tipo dominio.TipoOferta; Estado Estado; Vigente bool
//	  PrecioNormalCentavos, PrecioOfertaCentavos dinero.Centavos; VigenciaDesde, VigenciaHasta time.Time
//	  VigenciaTexto string; PublicadaEn *time.Time; Items []ItemPublicacion; TextoPropuesto string }
//	type Publicada struct { OfertaID int64; PublicadaEn time.Time }
//	func (s *Servicio) Publicacion(ctx, id int64) (Publicacion, error)    // cualquier estado; no_existe «Esa oferta no existe.»
//	func (s *Servicio) MarcarPublicada(ctx, id int64) (Publicada, error)  // FINALIZADA → oferta_finalizada; no toca updated_at
package servicio_test

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	ofsqlite "pos/backend/internal/ofertas/adaptadores/sqlite"
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

// fotosFalsas: producto → foto_url; los que no están no tienen foto.
type fotosFalsas map[int64]string

func (f fotosFalsas) FotosDe(_ context.Context, _ db.Ejecutor, ids []int64) (map[int64]string, error) {
	r := map[int64]string{}
	for _, id := range ids {
		if u, ok := f[id]; ok {
			r[id] = u
		}
	}
	return r, nil
}

func (e *entorno) conPublicacion(fotos fotosFalsas) *servicio.Servicio {
	return e.svc.ConPublicacion(ofsqlite.NuevoRepositorio(e.base), fotos)
}

const textoYogures = "🛒 ¡Oferta de la semana!\n• 2 × Tregar Yogur Bebible 900ml por $3.500\nHasta el 20/12 o hasta agotar stock."

// RF-57 RF-73 HU-11 HU-22: BORRADOR, ACTIVA y FINALIZADA se leen; ítems con foto_url del falso o nil.
func TestPublicacion_DatosEnCadaEstado(t *testing.T) {
	e := nuevoEntorno(t)
	svc := e.conPublicacion(fotosFalsas{e.yogur: fmt.Sprintf("/api/productos/%d/foto?v=ab12cd34", e.yogur)})

	// BORRADOR futura: 18/12 00:00 BA a 20/12 23:59:59.999 BA.
	p := e.yogures("2 Yogures Tregar 900ml a $3.500")
	p.Estado = servicio.EstadoBorrador
	p.VigenciaDesde = time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	p.VigenciaHasta = time.Date(2026, 12, 21, 2, 59, 59, int(999*time.Millisecond), time.UTC)
	bor := e.crear(p)
	got, err := svc.Publicacion(e.ctx, bor.ID)
	if err != nil {
		t.Fatalf("Publicacion(BORRADOR): %v", err)
	}
	if got.OfertaID != bor.ID || got.Titulo != "2 Yogures Tregar 900ml a $3.500" || got.Estado != servicio.EstadoBorrador || got.Vigente {
		t.Errorf("BORRADOR = %+v", got)
	}
	if got.PrecioNormalCentavos != 380000 || got.PrecioOfertaCentavos != 350000 {
		t.Errorf("precios = %d / %d; quiero 380000 / 350000", got.PrecioNormalCentavos, got.PrecioOfertaCentavos)
	}
	if got.VigenciaTexto != "Válido del 18/12 al 20/12." || got.TextoPropuesto != textoYogures || got.PublicadaEn != nil {
		t.Errorf("textos = %q / %q / %v", got.VigenciaTexto, got.TextoPropuesto, got.PublicadaEn)
	}
	if !got.VigenciaDesde.Equal(p.VigenciaDesde) || !got.VigenciaHasta.Equal(p.VigenciaHasta) {
		t.Errorf("vigencia = %v a %v", got.VigenciaDesde, got.VigenciaHasta)
	}
	if len(got.Items) != 1 || got.Items[0].ProductoID != e.yogur || got.Items[0].Nombre != "Tregar Yogur Bebible 900ml" ||
		got.Items[0].CantidadMilesimas != 1000 || got.Items[0].Rol != "ITEM" || got.Items[0].TipoProducto != "NORMAL" ||
		got.Items[0].FotoURL == nil || *got.Items[0].FotoURL != fmt.Sprintf("/api/productos/%d/foto?v=ab12cd34", e.yogur) {
		t.Errorf("items = %+v", got.Items)
	}

	// FINALIZADA: combo de hamburguesa + pan (sin foto), finalizada antes de activar la cruzada del mismo par.
	com := e.crear(e.combo(230000))
	if _, err := e.svc.Finalizar(e.ctx, com.ID); err != nil {
		t.Fatal(err)
	}
	fin, err := svc.Publicacion(e.ctx, com.ID)
	if err != nil || fin.Estado != servicio.EstadoFinalizada || fin.Vigente || len(fin.Items) != 2 {
		t.Fatalf("Publicacion(FINALIZADA) = %+v, %v", fin, err)
	}
	for _, it := range fin.Items {
		if it.FotoURL != nil {
			t.Errorf("%s: foto_url = %v; quiero nil (sin foto)", it.Nombre, *it.FotoURL)
		}
	}

	// ACTIVA y vigente (reloj de prueba dentro de la vigencia).
	act := e.crear(e.cruzada(30000))
	a, err := svc.Publicacion(e.ctx, act.ID)
	if err != nil || a.Estado != servicio.EstadoActiva || !a.Vigente || a.PrecioNormalCentavos != 272000 || a.PrecioOfertaCentavos != 242000 {
		t.Fatalf("Publicacion(ACTIVA) = %+v, %v", a, err)
	}
	if a.TextoPropuesto != "🛒 ¡Oferta de la semana!\n• Llevando Hamburguesa: $300 menos en Pan\nHasta el 30/12 o hasta agotar stock." {
		t.Errorf("TextoPropuesto ACTIVA = %q", a.TextoPropuesto)
	}

	_, err = svc.Publicacion(e.ctx, 999)
	quiere(t, err, "no_existe", "Esa oferta no existe.")
}

// I54 RF-57 RF-14: una oferta por días lo dice en el mensaje y en la vigencia, sola o en una pieza.
func TestPublicacion_OfertaPorDias(t *testing.T) {
	e := nuevoEntorno(t)
	svc := e.conPublicacion(fotosFalsas{})
	p := e.yogures("Yogures")
	p.DiasSemana, _ = dominio.MascaraDias([]int{2, 7}) // el reloj de prueba arranca un martes
	o := e.crear(p)
	got, err := svc.Publicacion(e.ctx, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	pieza, err := svc.PublicacionVarias(e.ctx, []int64{o.ID}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []string{got.VigenciaTexto, strings.ToLower(got.TextoPropuesto), strings.ToLower(pieza.Texto)} {
		if !strings.Contains(x, "solo los martes y domingos") {
			t.Errorf("no dice los días: %q", x)
		}
	}
}

// RF-57 (CU-04 p.5): guarda la última fecha; no cambia updated_at, estado ni otro campo; BORRADOR se puede marcar;
// FINALIZADA → 409 sin tocar publicada_en; inexistente → no_existe.
func TestMarcarPublicada(t *testing.T) {
	e := nuevoEntorno(t)
	svc := e.conPublicacion(nil)

	// BORRADOR explícito: 200, sigue BORRADOR y updated_at intacto.
	p := e.yogures("Borrador de yogures")
	p.Estado = servicio.EstadoBorrador
	bor := e.crear(p)
	e.reloj.Avanzar(time.Hour)
	m, err := svc.MarcarPublicada(e.ctx, bor.ID)
	if err != nil || m.OfertaID != bor.ID || !m.PublicadaEn.Equal(inicio.Add(time.Hour)) {
		t.Fatalf("MarcarPublicada(BORRADOR) = %+v, %v", m, err)
	}
	despues, err := e.svc.Oferta(e.ctx, bor.ID)
	if err != nil || despues.Estado != servicio.EstadoBorrador || !despues.UpdatedAt.Equal(bor.UpdatedAt) {
		t.Fatalf("BORRADOR después = estado %s, updated_at %v (antes %v), %v", despues.Estado, despues.UpdatedAt, bor.UpdatedAt, err)
	}
	if !reflect.DeepEqual(despues, bor) {
		t.Errorf("la oferta cambió al publicar:\nantes   %+v\ndespués %+v", bor, despues)
	}

	// ACTIVA: dos llamadas, queda la última fecha; repetir no falla.
	act := e.crear(e.cruzada(30000))
	e.reloj.Avanzar(time.Hour)
	primera, err := svc.MarcarPublicada(e.ctx, act.ID)
	if err != nil || !primera.PublicadaEn.Equal(inicio.Add(2*time.Hour)) {
		t.Fatalf("primera = %+v, %v", primera, err)
	}
	e.reloj.Avanzar(25 * time.Minute)
	segunda, err := svc.MarcarPublicada(e.ctx, act.ID)
	if err != nil || !segunda.PublicadaEn.Equal(inicio.Add(2*time.Hour+25*time.Minute)) {
		t.Fatalf("segunda = %+v, %v", segunda, err)
	}
	pub, err := svc.Publicacion(e.ctx, act.ID)
	if err != nil || pub.PublicadaEn == nil || !pub.PublicadaEn.Equal(segunda.PublicadaEn) {
		t.Fatalf("publicada_en = %v, %v; quiero %v", pub.PublicadaEn, err, segunda.PublicadaEn)
	}
	act2, _ := e.svc.Oferta(e.ctx, act.ID)
	if act2.Estado != servicio.EstadoActiva || !act2.UpdatedAt.Equal(act.UpdatedAt) || !reflect.DeepEqual(act2, act) {
		t.Errorf("ACTIVA cambió al publicar:\nantes   %+v\ndespués %+v", act, act2)
	}

	// FINALIZADA: 409 y la fecha anterior queda intacta.
	if _, err := e.svc.Finalizar(e.ctx, act.ID); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Hour)
	_, err = svc.MarcarPublicada(e.ctx, act.ID)
	quiere(t, err, "oferta_finalizada", "Esa oferta ya terminó: no se puede marcar como publicada.")
	pub, err = svc.Publicacion(e.ctx, act.ID)
	if err != nil || pub.PublicadaEn == nil || !pub.PublicadaEn.Equal(segunda.PublicadaEn) {
		t.Errorf("publicada_en tras 409 = %v, %v; quiero %v", pub.PublicadaEn, err, segunda.PublicadaEn)
	}

	_, err = svc.MarcarPublicada(e.ctx, 999)
	quiere(t, err, "no_existe", "Esa oferta no existe.")
}
