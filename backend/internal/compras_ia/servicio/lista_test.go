// RF-17 CU-03 RN-17 RN-24 CP-17 CP-54 T-PC6-01: LeerLista y ConfirmarLista del servicio de compras_ia.
// SQLite y archivos en t.TempDir(), LLM falso y el catálogo real detrás del puente; nunca Gemini real.
//
// Firmas que fijan estas pruebas:
//
//	servicio.Deps suma Listas CatalogoLista, ArchivoListas ArchivoListas y LecturasLista RegistroLecturasLista
//	(s *Servicio) LeerLista(ctx, proveedorID int64, archivo []byte) (ResultadoLecturaLista, error)
//	(s *Servicio) ConfirmarLista(ctx, PedidoConfirmacionLista) (ResultadoConfirmacionLista, error)
//	(s *Servicio) PurgarListas(ctx)
package servicio_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/compras_ia/adaptadores/boletas"
	lectorcat "pos/backend/internal/compras_ia/adaptadores/catalogo"
	"pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

var pdfMinimo = append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte{0x02}, 64)...)

func otroPDF(n byte) []byte { return append(append([]byte(nil), pdfMinimo...), n) }

// archivoListaFalla deja fallar Mover mientras falla == true (la carga ya está guardada).
type archivoListaFalla struct {
	servicio.ArchivoListas
	mu    sync.Mutex
	falla bool
}

func (a *archivoListaFalla) Mover(token string) (string, error) {
	a.mu.Lock()
	f := a.falla
	a.mu.Unlock()
	if f {
		return "", errors.New("disco lleno")
	}
	return a.ArchivoListas.Mover(token)
}

func (a *archivoListaFalla) fallar(v bool) {
	a.mu.Lock()
	a.falla = v
	a.mu.Unlock()
}

type entornoLista struct {
	*entornoBoleta
	archivoL *archivoListaFalla
}

func nuevoEntornoLista(t *testing.T, ajustar func(*servicio.Deps)) *entornoLista {
	t.Helper()
	eb := nuevoEntornoBoleta(t, nil)
	el := &entornoLista{entornoBoleta: eb,
		archivoL: &archivoListaFalla{ArchivoListas: boletas.ParaServicio(boletas.NuevoListas(eb.datos))}}
	d := servicio.Deps{
		Base: eb.base, Reloj: eb.reloj,
		Auditoria:    auditoria.NuevoServicio(eb.reloj, eb.base, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...),
		Almacen:      sqlite.NuevoAlmacenClave(eb.cifrador),
		Catalogo:     lectorcat.NuevoLector(eb.cat),
		LLM:          eb.llm,
		Autorizador:  eb.aut,
		Config:       servicio.ConfigPorDefecto(),
		IAHabilitada: true,
		DuenoID:      eb.dueno,
		Logger:       slog.New(slog.NewTextHandler(eb.log, &slog.HandlerOptions{Level: slog.LevelDebug})),
		Listas:       lectorcat.NuevoLista(eb.cat), ArchivoListas: el.archivoL, LecturasLista: sqlite.NuevoLecturasLista(eb.base),
	}
	if ajustar != nil {
		ajustar(&d)
	}
	eb.svc = servicio.Nuevo(d)
	return el
}

// lecturaLista es una lista de cuatro líneas, la última desconocida (textos literales, como los da el LLM).
func lecturaLista() []dominio.LineaListaCruda {
	return []dominio.LineaListaCruda{
		{Descripcion: "Yerba Playadito 1 kg", Codigo: "7790387000013", PrecioTexto: "$ 12.000", PackTexto: "x12", Confianza: ent(95)},
		{Descripcion: "Fideos Matarazzo 500 g", PrecioTexto: "800,00", Confianza: ent(90)},
		{Descripcion: "Jamón cocido", PrecioTexto: "8.000,00", Confianza: ent(60)},
		{Descripcion: "Producto que no existe", PrecioTexto: "500,00", Confianza: ent(99)},
	}
}

func (e *entornoLista) programarLista(l []dominio.LineaListaCruda) {
	e.llm.ResponderLista = func(context.Context, registro.Secreto, dominio.DocumentoEntrada) ([]dominio.LineaListaCruda, error) {
		return l, nil
	}
}

func (e *entornoLista) leerLista(archivo []byte) servicio.ResultadoLecturaLista {
	e.t.Helper()
	r, err := e.svc.LeerLista(conCaja(e.t), e.prov, archivo)
	if err != nil {
		e.t.Fatalf("LeerLista = %v", err)
	}
	return r
}

func TestServicioLeerLista_TopeConcurrenciaYNoMuta(t *testing.T) {
	e := nuevoEntornoLista(t, func(d *servicio.Deps) { d.Config.ListaLecturasPorDia = 2 })
	e.programarLista(lecturaLista())
	costos := e.estadoCostos()
	compras, historial, audit, etiquetas := e.cuenta("compra"), e.cuenta("historial_precio"), e.cuenta("log_auditoria"), e.cuenta("cola_etiqueta")

	// Antes de la IA: archivo muy grande, sin magia válida, proveedor inexistente. Nada se registra ni se llama.
	grande := append([]byte("%PDF-"), make([]byte, servicio.MaxListaBytes)...)
	if _, err := e.svc.LeerLista(conCaja(t), e.prov, grande); !errors.Is(err, dominio.ErrListaMuyGrande) {
		t.Errorf("archivo de más de 10 MiB = %v; quiero ErrListaMuyGrande", err)
	}
	for _, malo := range [][]byte{[]byte("hola"), []byte("PDF-1.4 sin porcentaje"), {}, []byte("GIF89a....")} {
		if _, err := e.svc.LeerLista(conCaja(t), e.prov, malo); !errors.Is(err, dominio.ErrListaInvalida) {
			t.Errorf("archivo %q = %v; quiero ErrListaInvalida", malo, err)
		}
	}
	if _, err := e.svc.LeerLista(conCaja(t), 9999, pdfMinimo); err == nil {
		t.Error("proveedor inexistente: tenía que fallar")
	}
	if n := len(e.llm.LlamadasLista()); n != 0 || e.cuenta("lectura_lista") != 0 {
		t.Fatalf("los chequeos previos llamaron a la IA (%d) o registraron (%d)", n, e.cuenta("lectura_lista"))
	}

	// Lectura buena: PDF. Registro antes de la IA, resultado después; el archivo queda pendiente.
	r := e.leerLista(pdfMinimo)
	if r.Formato != "pdf" || len(r.Lineas) != 4 || r.LecturasRestantesHoy != 1 || r.YaCargada != nil || r.ProveedorID != e.prov {
		t.Fatalf("lectura = %+v", r)
	}
	if !existeArchivo(filepath.Join(e.datos, "listas", "pendientes", r.Token+".pdf")) {
		t.Error("falta el archivo pendiente listas/pendientes/<token>.pdf")
	}
	yerba := r.Lineas[0]
	if yerba.Producto == nil || yerba.Producto.ID != e.yerba.ID || yerba.Propuesta == nil ||
		yerba.Propuesta.UnidadesPorPack != 12 || yerba.Propuesta.PrecioCostoCentavos != 1200000 || yerba.Propuesta.CostoUnitarioCentavos != 100000 {
		t.Errorf("yerba = %+v propuesta %+v", yerba, yerba.Propuesta)
	}
	if yerba.Dudosa || !yerba.Tildable || yerba.Revision == nil || yerba.Revision.CostoVigenteCentavos != 100000 || yerba.Revision.MejorOtra != nil {
		t.Errorf("yerba revisión = %+v dudosa=%v", yerba.Revision, yerba.Dudosa)
	}
	if jamon := r.Lineas[2]; !jamon.Dudosa || !contiene(jamon.Motivos, "confianza_baja") {
		t.Errorf("jamón = %+v; quiero dudosa por confianza baja", jamon)
	}
	if nueva := r.Lineas[3]; !nueva.Dudosa || nueva.Producto != nil || !contiene(nueva.Motivos, "sin_cruce") {
		t.Errorf("producto desconocido = %+v; quiero sin_cruce", nueva)
	}

	// La segunda falla en la IA: igual cuenta y deja su resultado (RN-24).
	e.llm.ResponderLista = func(context.Context, registro.Secreto, dominio.DocumentoEntrada) ([]dominio.LineaListaCruda, error) {
		return nil, dominio.ErrLLMRespuestaInvalida
	}
	if _, err := e.svc.LeerLista(conCaja(t), e.prov, otroPDF(2)); !errors.Is(err, dominio.ErrLLMRespuestaInvalida) {
		t.Fatalf("2ª lectura = %v; quiero ErrLLMRespuestaInvalida", err)
	}
	llamadas := len(e.llm.LlamadasLista())
	if _, err := e.svc.LeerLista(conCaja(t), e.prov, otroPDF(3)); !errors.Is(err, dominio.ErrTopeLecturasLista) {
		t.Fatalf("3ª lectura = %v; quiero ErrTopeLecturasLista", err)
	}
	if n := len(e.llm.LlamadasLista()); n != llamadas {
		t.Errorf("la lectura sobre el tope llamó a la IA (%d → %d)", llamadas, n)
	}
	if e.cuenta("lectura_lista") != 2 || e.cuenta("lectura_lista_resultado") != 2 {
		t.Errorf("lecturas = %d, resultados = %d; quiero 2 y 2", e.cuenta("lectura_lista"), e.cuenta("lectura_lista_resultado"))
	}
	var codigo string
	if err := e.base.Lector().QueryRowContext(t.Context(),
		"SELECT codigo FROM lectura_lista_resultado ORDER BY lectura_id DESC LIMIT 1").Scan(&codigo); err != nil || codigo != "ia_respuesta_invalida" {
		t.Errorf("resultado del error = %q, %v", codigo, err)
	}
	for _, q := range []string{
		"UPDATE lectura_lista SET modelo = 'x'", "DELETE FROM lectura_lista",
		"UPDATE lectura_lista_resultado SET lineas = 9", "DELETE FROM lectura_lista_resultado",
	} {
		if _, err := e.base.Escritor().ExecContext(t.Context(), q); err == nil {
			t.Errorf("%q anduvo; las tablas de lecturas son de solo agregado", q)
		}
	}

	// Leer no muta nada: costos, precios, compras, historial, etiquetas, auditoría ni cotizaciones.
	if got := e.estadoCostos(); got != costos {
		t.Errorf("leer cambió costos o precios:\n %s\n %s", costos, got)
	}
	if e.cuenta("compra") != compras || e.cuenta("historial_precio") != historial || e.cuenta("log_auditoria") != audit ||
		e.cuenta("cola_etiqueta") != etiquetas || e.cuenta("lista_proveedor_carga") != 0 || e.cuenta("lista_proveedor_item") != 0 {
		t.Error("leer escribió en compra, historial, etiquetas, auditoría o cotizaciones")
	}

	// Otro día local: el tope arranca de nuevo.
	if err := os.Chtimes(filepath.Join(e.datos, "listas", "pendientes", r.Token+".pdf"), inicio, inicio); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(24*time.Hour + time.Minute)
	e.programarLista(lecturaLista())
	if r, err := e.svc.LeerLista(conCaja(t), e.prov, otroPDF(4)); err != nil || r.LecturasRestantesHoy != 1 {
		t.Errorf("lectura del día siguiente = restantes %d, err %v; quiero 1 y sin error", r.LecturasRestantesHoy, err)
	}
	// La primera lectura ya pasó las 24 h: la próxima la purga.
	if existeArchivo(filepath.Join(e.datos, "listas", "pendientes", r.Token+".pdf")) {
		t.Error("el pendiente de más de 24 h tenía que purgarse")
	}
}

// RN-24: una lectura de lista a la vez.
func TestServicioLeerLista_UnaALaVez(t *testing.T) {
	e := nuevoEntornoLista(t, nil)
	entro, soltar := make(chan struct{}), make(chan struct{})
	e.llm.ResponderLista = func(context.Context, registro.Secreto, dominio.DocumentoEntrada) ([]dominio.LineaListaCruda, error) {
		close(entro)
		<-soltar
		return lecturaLista(), nil
	}
	hecho := make(chan error, 1)
	go func() {
		_, err := e.svc.LeerLista(conCaja(t), e.prov, pdfMinimo)
		hecho <- err
	}()
	<-entro
	if _, err := e.svc.LeerLista(conCaja(t), e.prov, otroPDF(9)); !errors.Is(err, dominio.ErrLeyendoLista) {
		t.Errorf("lectura simultánea = %v; quiero ErrLeyendoLista", err)
	}
	close(soltar)
	if err := <-hecho; err != nil {
		t.Errorf("la primera lectura = %v", err)
	}
	if e.cuenta("lectura_lista") != 1 {
		t.Errorf("lecturas = %d; la rechazada por concurrencia no se registra", e.cuenta("lectura_lista"))
	}
}

func (e *entornoLista) lineasGuardar() []servicio.LineaGuardar {
	return []servicio.LineaGuardar{
		{ProductoID: e.yerba.ID, CodigoProveedor: "YP-1", Descripcion: "Yerba Playadito 1 kg", UnidadesPorPack: 12, PrecioCostoCentavos: 1200000, ConfianzaPB: 9500},
		{ProductoID: e.fideos.ID, Descripcion: "Fideos Matarazzo 500 g", UnidadesPorPack: 1, PrecioCostoCentavos: 80000, ConfianzaPB: 9000},
	}
}

func (e *entornoLista) pedidoLista(clave, token string, lineas []servicio.LineaGuardar) servicio.PedidoConfirmacionLista {
	return servicio.PedidoConfirmacionLista{ClaveSolicitud: clave, ListaToken: token, ProveedorID: e.prov,
		VigenciaDesde: "2026-12-01", Lineas: lineas}
}

func TestServicioConfirmarLista_IdempotenciaYNoPisaCosto(t *testing.T) {
	e := nuevoEntornoLista(t, nil)
	e.programarLista(lecturaLista())
	r := e.leerLista(pdfMinimo)
	costos := e.estadoCostos()
	compras, historial, audit, etiquetas := e.cuenta("compra"), e.cuenta("historial_precio"), e.cuenta("log_auditoria"), e.cuenta("cola_etiqueta")

	// Errores previos al guardado: nada se guarda.
	if _, err := e.svc.ConfirmarLista(conCaja(t), e.pedidoLista("c0", "no-existe", e.lineasGuardar())); !errors.Is(err, dominio.ErrListaNoExiste) {
		t.Errorf("token inexistente = %v; quiero ErrListaNoExiste", err)
	}
	otro := e.pedidoLista("c0", r.Token, e.lineasGuardar())
	otro.ProveedorID = e.prov + 1
	if _, err := e.svc.ConfirmarLista(conCaja(t), otro); !errors.Is(err, dominio.ErrListaOtroProveedor) {
		t.Errorf("otro proveedor = %v; quiero ErrListaOtroProveedor", err)
	}
	futura := e.pedidoLista("c0", r.Token, e.lineasGuardar())
	futura.VigenciaDesde = "2026-12-02" // mañana en Buenos Aires
	chico := e.pedidoLista("c0", r.Token, []servicio.LineaGuardar{{ProductoID: e.fideos.ID, Descripcion: "x", UnidadesPorPack: 9999, PrecioCostoCentavos: 5, ConfianzaPB: 100}})
	for nombre, p := range map[string]servicio.PedidoConfirmacionLista{"vigencia futura": futura, "costo por unidad < 1 centavo": chico} {
		var ec *dominio.ErrorCompra
		if _, err := e.svc.ConfirmarLista(conCaja(t), p); !errors.As(err, &ec) || ec.Codigo != "datos_invalidos" {
			t.Errorf("%s = %v; quiero datos_invalidos", nombre, err)
		}
	}
	if e.cuenta("lista_proveedor_carga") != 0 {
		t.Fatal("un pedido inválido guardó una carga")
	}

	// Confirmar: guarda cotizaciones, mueve el archivo y no toca costos reales (RN-17).
	res, err := e.svc.ConfirmarLista(conCaja(t), e.pedidoLista("c1", r.Token, e.lineasGuardar()))
	if err != nil || !res.Nueva || res.AvisoArchivo != "" {
		t.Fatalf("confirmar = %+v, %v", res, err)
	}
	if res.Carga.ItemsGuardados != 2 || len(res.Carga.Items) != 2 || res.Carga.ProveedorID != e.prov ||
		res.Carga.Items[0].CostoUnitarioCentavos != 100000 || res.Carga.Items[1].CostoUnitarioCentavos != 80000 {
		t.Errorf("carga = %+v", res.Carga)
	}
	if got := e.estadoCostos(); got != costos {
		t.Errorf("confirmar pisó costos o precios (RN-17):\n %s\n %s", costos, got)
	}
	if e.cuenta("compra") != compras || e.cuenta("historial_precio") != historial || e.cuenta("log_auditoria") != audit || e.cuenta("cola_etiqueta") != etiquetas {
		t.Error("confirmar escribió en compra, historial, etiquetas o auditoría")
	}
	if !existeArchivo(filepath.Join(e.datos, "listas", r.Token+".pdf")) || existeArchivo(filepath.Join(e.datos, "listas", "pendientes", r.Token+".pdf")) {
		t.Error("el archivo tenía que pasar a listas/<token>.pdf")
	}

	// Misma clave y mismos datos: la misma carga, sin duplicar.
	rep, err := e.svc.ConfirmarLista(conCaja(t), e.pedidoLista("c1", r.Token, e.lineasGuardar()))
	if err != nil || rep.Nueva || rep.Carga.ID != res.Carga.ID {
		t.Errorf("reintento = %+v, %v; quiero la misma carga y Nueva=false", rep, err)
	}
	if e.cuenta("lista_proveedor_carga") != 1 || e.cuenta("lista_proveedor_item") != 2 {
		t.Errorf("cargas = %d, ítems = %d; quiero 1 y 2", e.cuenta("lista_proveedor_carga"), e.cuenta("lista_proveedor_item"))
	}
	// Misma clave, otros datos: clave_repetida.
	cambiadas := e.lineasGuardar()
	cambiadas[0].PrecioCostoCentavos = 1300000
	var ec *dominio.ErrorCompra
	if _, err := e.svc.ConfirmarLista(conCaja(t), e.pedidoLista("c1", r.Token, cambiadas)); !errors.As(err, &ec) || ec.Codigo != "clave_repetida" {
		t.Errorf("misma clave con otros datos = %v; quiero clave_repetida", err)
	}
	// Otra clave sobre una lista ya guardada: lista_ya_cargada.
	if _, err := e.svc.ConfirmarLista(conCaja(t), e.pedidoLista("c2", r.Token, e.lineasGuardar())); !errors.As(err, &ec) || ec.Codigo != "lista_ya_cargada" {
		t.Errorf("otra clave sobre lista guardada = %v; quiero lista_ya_cargada", err)
	}

	// El mismo archivo otra vez: avisa y pide confirmación; con aceptar_lista_repetida guarda (la más nueva gana).
	r2 := e.leerLista(pdfMinimo)
	if r2.YaCargada == nil || r2.YaCargada.CargaID != res.Carga.ID || r2.YaCargada.ProveedorID != e.prov || r2.YaCargada.VigenciaDesde != "2026-12-01" {
		t.Fatalf("ya_cargada = %+v", r2.YaCargada)
	}
	if _, err := e.svc.ConfirmarLista(conCaja(t), e.pedidoLista("c3", r2.Token, e.lineasGuardar())); !errors.Is(err, dominio.ErrListaRepetida) {
		t.Errorf("archivo repetido = %v; quiero ErrListaRepetida", err)
	}
	acepto := e.pedidoLista("c3", r2.Token, cambiadas)
	acepto.AceptarListaRepetida = true
	if res2, err := e.svc.ConfirmarLista(conCaja(t), acepto); err != nil || !res2.Nueva {
		t.Errorf("aceptando el repetido = %+v, %v", res2, err)
	}

	// Vencida: más de 24 h sin confirmar.
	r3 := e.leerLista(otroPDF(7))
	e.reloj.Avanzar(25 * time.Hour)
	if _, err := e.svc.ConfirmarLista(conCaja(t), e.pedidoLista("c4", r3.Token, e.lineasGuardar())); !errors.Is(err, dominio.ErrListaVencida) {
		t.Errorf("lista de más de 24 h = %v; quiero ErrListaVencida", err)
	}

	// Si el archivo no se puede mover, la carga queda y avisa.
	e.programarLista(lecturaLista())
	r4 := e.leerLista(otroPDF(8))
	e.archivoL.fallar(true)
	res4, err := e.svc.ConfirmarLista(conCaja(t), e.pedidoLista("c5", r4.Token, e.lineasGuardar()))
	if err != nil || !res4.Nueva || res4.AvisoArchivo == "" {
		t.Errorf("con el disco fallando = %+v, %v; quiero carga y aviso", res4, err)
	}
	e.archivoL.fallar(false)
	if rep, err := e.svc.ConfirmarLista(conCaja(t), e.pedidoLista("c5", r4.Token, e.lineasGuardar())); err != nil || rep.Nueva || rep.AvisoArchivo != "" {
		t.Errorf("reintento con el disco sano = %+v, %v", rep, err)
	}
	if !existeArchivo(filepath.Join(e.datos, "listas", r4.Token+".pdf")) {
		t.Error("el reintento tenía que archivar el archivo")
	}
	if got := e.estadoCostos(); got != costos {
		t.Error("alguna confirmación pisó costos (RN-17)")
	}
}

// RF-17, revisión F4 ronda 1 (punto 4): carga guardada con el archivo sin mover; el reintento con la misma
// clave y datos pasadas las 24 h devuelve la carga original, no «vencida». Con otros datos, clave_repetida.
func TestConfirmarLista_ReintentoTrasVencerConCargaGuardada(t *testing.T) {
	e := nuevoEntornoLista(t, nil)
	e.programarLista(lecturaLista())
	r := e.leerLista(otroPDF(11))
	e.archivoL.fallar(true)
	res, err := e.svc.ConfirmarLista(conCaja(t), e.pedidoLista("cv", r.Token, e.lineasGuardar()))
	if err != nil || !res.Nueva {
		t.Fatalf("primera confirmación = %+v, %v", res, err)
	}
	e.reloj.Avanzar(25 * time.Hour)
	rep, err := e.svc.ConfirmarLista(conCaja(t), e.pedidoLista("cv", r.Token, e.lineasGuardar()))
	if err != nil || rep.Nueva || rep.Carga.ID != res.Carga.ID {
		t.Errorf("reintento tras 25 h = %+v, %v; quiero la carga original", rep, err)
	}
	cambiadas := e.lineasGuardar()
	cambiadas[0].PrecioCostoCentavos++
	var ec *dominio.ErrorCompra
	if _, err := e.svc.ConfirmarLista(conCaja(t), e.pedidoLista("cv", r.Token, cambiadas)); !errors.As(err, &ec) || ec.Codigo != "clave_repetida" {
		t.Errorf("otros datos tras 25 h = %v; quiero clave_repetida", err)
	}
}

// B-044, RF-17: un proveedor que pasa sus precios sin IVA se compara en precio final. $661,16 + 21 % = $800,00, que
// es el costo vigente de los fideos: no hay variación.
func TestServicioLeerLista_SinIVASeComparaConImpuestos(t *testing.T) {
	e := nuevoEntornoLista(t, nil)
	if _, err := e.cat.GuardarImpuestosProveedor(conCaja(t), e.prov,
		catdominio.PreferenciaImpuestos{CostoSinImpuestos: true, IVAPB: 2100}); err != nil {
		t.Fatal(err)
	}
	e.programarLista([]dominio.LineaListaCruda{{Descripcion: "Fideos Matarazzo 500 g", PrecioTexto: "661,16", Confianza: ent(90)}})
	r := e.leerLista(pdfMinimo)
	l := r.Lineas[0]
	if l.Revision == nil || l.Propuesta == nil || l.Revision.VariacionGrande || l.Revision.CostoVigenteCentavos != 80000 {
		t.Fatalf("revisión = %+v; quiero sin variación grande", l.Revision)
	}
	if l.Propuesta.CostoUnitarioCentavos != 66116 {
		t.Fatalf("costo propuesto = %d; quiero el de la lista (66116)", l.Propuesta.CostoUnitarioCentavos)
	}
}
