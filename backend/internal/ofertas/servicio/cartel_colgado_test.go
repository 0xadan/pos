// RF-16, HU-11, CP-95 (T-NUE-134, propuesta 0134, ADR 0119): «Sacá el cartel» cuando termina una oferta. SQLite temporal,
// impresora falsa y reloj falso.
package servicio_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"slices"
	"testing"
	"time"

	hwdominio "pos/backend/internal/hardware/dominio"
	hwservicio "pos/backend/internal/hardware/servicio"
	ofimpresora "pos/backend/internal/ofertas/adaptadores/impresora"
	"pos/backend/internal/ofertas/adaptadores/sqlite"
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

// pngHoja es un cartel de media hoja A4 (2 por hoja).
func pngHoja(t testing.TB) []byte {
	t.Helper()
	img := image.NewPaletted(image.Rect(0, 0, 2480, 1754), color.Palette{color.White, color.Black})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func (e *entorno) ofertaDe(titulo string, producto int64) servicio.Oferta {
	e.t.Helper()
	precio := int64(95000)
	if producto == e.yogur || producto == e.yogur2 {
		precio = 150000
	}
	return e.crear(e.precioUno(titulo, producto, precio, inicio.Add(-time.Hour), inicio.Add(48*time.Hour)))
}

func (e *entorno) avisos() []int64 {
	e.t.Helper()
	as, err := e.svc.CartelesColgados(e.ctx)
	if err != nil {
		e.t.Fatal(err)
	}
	ids := []int64{}
	for _, a := range as {
		ids = append(ids, a.OfertaID)
	}
	return ids
}

func (e *entorno) quiereAvisos(que string, ids ...int64) {
	e.t.Helper()
	if got := e.avisos(); !slices.Equal(got, append([]int64{}, ids...)) {
		e.t.Errorf("%s: avisos = %v; quiero %v", que, got, ids)
	}
}

// CP-95: con cartel en la Epson, con PDF A4, sin cartel y con la impresora que no respondió.
func TestCartelColgado_CP95(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	epson, a4 := e.ofertaDe("Yerba 1kg a $3.500", e.pan), e.ofertaDe("Leche", e.yogur)
	sin, fallo := e.ofertaDe("Fideos a $900", e.pan2), e.ofertaDe("Yogur", e.yogur2)
	if _, err := e.encolar(pngCartel(t, 30, 0), 3, epson.ID, e.version(epson.ID)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CartelesPDF(e.ctx, 2, []servicio.ImagenCartelPDF{
		{PNG: pngHoja(t), OfertaID: &a4.ID, Version: e.version(a4.ID)}, {PNG: pngHoja(t), OfertaID: &a4.ID, Version: e.version(a4.ID)}}); err != nil {
		t.Fatal(err)
	}
	imp.FallarProximos(errSinPapel)
	if _, err := e.encolar(pngCartel(t, 30, 1), 2, fallo.ID, e.version(fallo.ID)); err != nil {
		t.Fatal(err)
	}
	e.quiereAvisos("vigentes")
	for id, quiero := range map[int64]bool{epson.ID: true, a4.ID: true, sin.ID: false, fallo.ID: false} {
		if hay, err := e.svc.TieneCartelColgado(e.ctx, id); err != nil || hay != quiero {
			t.Errorf("oferta %d: cartel colgado = %v, %v; quiero %v", id, hay, err, quiero)
		}
	}
	// Una termina a mano y las demás vencen. La que terminó primero va arriba.
	e.reloj.Avanzar(time.Hour)
	if _, err := e.svc.Finalizar(e.ctx, a4.ID); err != nil {
		t.Fatal(err)
	}
	e.quiereAvisos("terminada a mano", a4.ID)
	e.reloj.Avanzar(48 * time.Hour)
	e.quiereAvisos("vencidas", a4.ID, epson.ID)
	as, _ := e.svc.CartelesColgados(e.ctx)
	if as[1].Titulo != "Yerba 1kg a $3.500" || !as[1].TerminoEn.Equal(epson.VigenciaHasta) || !as[1].ImpresoEn.Equal(inicio) {
		t.Errorf("aviso = %+v", as[1])
	}

	// «Ya lo saqué»: se va y no vuelve; dos veces no cambia nada. No se audita.
	auditadas := e.contar("SELECT count(*) FROM log_auditoria")
	quedan, err := e.svc.SacarCarteles(e.ctx, []int64{epson.ID})
	if err != nil || len(quedan) != 1 || quedan[0].OfertaID != a4.ID {
		t.Fatalf("sacar = %+v, %v; quiero que quede solo el de A4", quedan, err)
	}
	sacadoEn := func() int {
		return e.contar("SELECT count(*) FROM oferta_cartel WHERE oferta_id = ? AND sacado_en = ? AND sacado_por = ?", epson.ID, db.Fecha(inicio.Add(49*time.Hour)), e.dueno)
	}
	if sacadoEn() != 1 {
		t.Error("falta quién y cuándo lo marcó")
	}
	e.reloj.Avanzar(time.Hour)
	if quedan, err = e.svc.SacarCarteles(e.ctx, []int64{epson.ID, a4.ID, a4.ID, sin.ID}); err != nil || len(quedan) != 0 {
		t.Errorf("de nuevo = %+v, %v; quiero vacío", quedan, err)
	}
	if sacadoEn() != 1 {
		t.Error("tocarlo dos veces cambió la primera marca")
	}
	if n := e.contar("SELECT count(*) FROM oferta_cartel"); n != 2 {
		t.Errorf("filas = %d; quiero 2 (una por oferta con cartel)", n)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria"); n != auditadas {
		t.Errorf("auditoría = %d; quiero %d", n, auditadas)
	}
}

// Con que salga la primera copia alcanza, aunque la segunda falle; el reintento no hace otro aviso.
func TestCartelColgado_FallaEnLaSegundaCopia(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	imp.FallarProximos(nil, errSinPapel)
	if r, err := e.encolar(pngCartel(t, 30, 0), 2, id, ver); err != nil || r.Cartel.Estado != "PENDIENTE" {
		t.Fatalf("cartel = %+v, %v", r.Cartel, err)
	}
	e.reloj.Avanzar(49 * time.Hour)
	e.quiereAvisos("salió una copia", id)
}

// El cartel de una oferta que sigue vigente no se marca: el aviso tiene que salir cuando termine. Imprimir de nuevo
// después de sacarlo vuelve a avisar.
func TestCartelColgado_VigenteNoSeMarcaYReimpresaVuelve(t *testing.T) {
	e := nuevoEntorno(t)
	e.conCarteles()
	id, ver := e.ofertaCartel()
	if _, err := e.encolar(pngCartel(t, 30, 0), 1, id, ver); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SacarCarteles(e.ctx, []int64{id}); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(49 * time.Hour)
	e.quiereAvisos("vencida", id)
	if _, err := e.svc.SacarCarteles(e.ctx, []int64{id}); err != nil {
		t.Fatal(err)
	}
	e.quiereAvisos("sacado")
	// Sin ventas se puede correr la fecha: vigente otra vez, se imprime otro cartel.
	ahora := e.reloj.Ahora()
	if _, err := e.svc.Modificar(e.ctx, id, e.precioUno("Pan a precio", e.pan, 95000, inicio, ahora.Add(24*time.Hour))); err != nil {
		t.Fatal(err)
	}
	if hay, _ := e.svc.TieneCartelColgado(e.ctx, id); hay {
		t.Error("ya se sacó y no se imprimió de nuevo")
	}
	if _, err := e.encolar(pngCartel(t, 30, 1), 1, id, e.version(id)); err != nil {
		t.Fatal(err)
	}
	e.quiereAvisos("vigente")
	e.reloj.Avanzar(25 * time.Hour)
	e.quiereAvisos("reimpresa y vencida", id)
}

// Correr la fecha de una vencida saca el aviso solo.
func TestCartelColgado_CorrerLaFecha(t *testing.T) {
	e := nuevoEntorno(t)
	e.conCarteles()
	id, ver := e.ofertaCartel()
	if _, err := e.encolar(pngCartel(t, 30, 0), 1, id, ver); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(49 * time.Hour)
	e.quiereAvisos("vencida", id)
	if _, err := e.svc.Modificar(e.ctx, id, e.precioUno("Pan a precio", e.pan, 95000, inicio, e.reloj.Ahora().Add(24*time.Hour))); err != nil {
		t.Fatal(err)
	}
	e.quiereAvisos("vigente otra vez")
}

// La «Lista de ofertas» no se anota, ni en la Epson ni en A4.
func TestCartelColgado_LaListaNoSeAnota(t *testing.T) {
	e := nuevoEntorno(t)
	e.conCarteles()
	e.ofertaCartel()
	l, err := e.svc.CartelesVigentes(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.EncolarEImprimir(e.ctx, pngCartel(t, 30, 0), 1, nil, l.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CartelesPDF(e.ctx, 2, []servicio.ImagenCartelPDF{{PNG: pngHoja(t), Version: l.Version}}); err != nil {
		t.Fatal(err)
	}
	if n := e.contar("SELECT count(*) FROM oferta_cartel"); n != 0 {
		t.Errorf("filas = %d; quiero 0", n)
	}
}

func TestCartelColgado_Errores(t *testing.T) {
	e := nuevoEntorno(t)
	e.conCarteles()
	id, ver := e.ofertaCartel()
	if _, err := e.encolar(pngCartel(t, 30, 0), 1, id, ver); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(49 * time.Hour)
	_, err := e.svc.SacarCarteles(e.ctx, nil)
	quiere(t, err, dominio.CodigoDatosInvalidos, "Elegí al menos una oferta.")
	_, err = e.svc.SacarCarteles(e.ctx, []int64{id, 9999})
	quiere(t, err, dominio.CodigoNoExiste, "")
	e.quiereAvisos("con una inexistente no se marca ninguna", id)
	if _, err := e.svc.SacarCarteles(operador.Con(e.ctx, operador.Operador{}), []int64{id}); err == nil {
		t.Error("sin operador no se marca")
	}
}

type repoSinAnotar struct{ *sqlite.Repositorio }

func (repoSinAnotar) AnotarCartelImpreso(context.Context, db.Ejecutor, int64, time.Time) error {
	return errors.New("disco lleno")
}

// Si no se puede anotar, el cartel sale igual (Epson y A4).
func TestCartelColgado_SiFallaLaAnotacionElCartelSale(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	hw, err := hwservicio.NuevaImpresoraEtiquetas(imp, hwdominio.ConfigImpresoraPorDefecto())
	if err != nil {
		t.Fatal(err)
	}
	e.svc.ConCarteles(repoSinAnotar{sqlite.NuevoRepositorio(e.base)}, ofimpresora.NuevoCarteles(hw))
	id, ver := e.ofertaCartel()
	r, err := e.encolar(pngCartel(t, 30, 0), 2, id, ver)
	if err != nil || r.Cartel.Estado != "IMPRESA" || r.Cartel.Mensaje != "" || len(imp.Envios()) != 2 {
		t.Errorf("cartel = %+v, %v; quiero IMPRESA con 2 copias", r.Cartel, err)
	}
	if b, err := e.svc.CartelesPDF(e.ctx, 2, []servicio.ImagenCartelPDF{{PNG: pngHoja(t), OfertaID: &id, Version: ver}}); err != nil || len(b) == 0 {
		t.Errorf("PDF = %d bytes, %v", len(b), err)
	}
}
