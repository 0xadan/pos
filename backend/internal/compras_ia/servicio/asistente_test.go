// RF-82, RN-24, CP-52, CP-53, CP-55, CP-57: el bucle del asistente de consultas
// (T-PC5-10, tanda 4). SQLite en un archivo temporal, el modelo falso y
// herramientas falsas o las reales sobre un informe falso. Nunca Gemini real.
package servicio_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/falso"
	"pos/backend/internal/compras_ia/adaptadores/herramientas"
	"pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	posdominio "pos/backend/internal/pos/dominio"
	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// verificadorFalso es el Dueño verificado (o no) del dispositivo.
type verificadorFalso struct{ ok bool }

func (v *verificadorFalso) Exento(context.Context) bool { return v.ok }

// herrFalsa es una función de lectura de prueba.
type herrFalsa struct {
	decl dominio.Declaracion
	fn   func(context.Context, dominio.Argumentos) (dominio.Resultado, error)
	mu   sync.Mutex
	n    int
}

func (h *herrFalsa) Declaracion() dominio.Declaracion { return h.decl }
func (h *herrFalsa) Ejecutar(ctx context.Context, a dominio.Argumentos) (dominio.Resultado, error) {
	h.mu.Lock()
	h.n++
	h.mu.Unlock()
	return h.fn(ctx, a)
}
func (h *herrFalsa) veces() int { h.mu.Lock(); defer h.mu.Unlock(); return h.n }

func nuevaHerr(nombre string, fn func(context.Context, dominio.Argumentos) (dominio.Resultado, error)) *herrFalsa {
	if fn == nil {
		fn = func(context.Context, dominio.Argumentos) (dominio.Resultado, error) {
			return dominio.Resultado{Datos: map[string]int{"ok": 1}, Filas: 1}, nil
		}
	}
	return &herrFalsa{decl: dominio.Declaracion{Nombre: nombre, Descripcion: "prueba", Clase: dominio.ClaseLectura}, fn: fn}
}

type entAsist struct {
	*entorno
	conv *falso.Conversador
	ver  *verificadorFalso
	svc  *servicio.Asistente
	ctx  context.Context
}

// nuevoAsistente arma el asistente con clave cargada, Dueño verificado y las dos llaves.
func nuevoAsistente(t *testing.T, hs []dominio.Herramienta, ajustar func(*servicio.DepsAsistente)) *entAsist {
	t.Helper()
	e := nuevoEntorno(t)
	e.cargarClave()
	cat, err := dominio.NuevoCatalogoAsistente(hs...)
	if err != nil {
		t.Fatal(err)
	}
	a := &entAsist{entorno: e, conv: falso.NuevoConversador(), ver: &verificadorFalso{ok: true}, ctx: conCaja(t)}
	d := servicio.DepsAsistente{
		Base: e.base, Reloj: e.reloj, Repo: sqlite.NuevoRepoAsistente(), Almacen: sqlite.NuevoAlmacenClave(e.cifrador),
		Conversador: a.conv, Catalogo: cat, Verificador: a.ver, AsistenteHabilitado: true, IAHabilitada: true,
		Config: servicio.ConfigPorDefecto(), DuenoID: e.dueno, Plazo: 5 * time.Second,
	}
	if ajustar != nil {
		ajustar(&d)
	}
	a.svc = servicio.NuevoAsistente(d)
	return a
}

func (a *entAsist) contar(tabla string) int {
	a.t.Helper()
	var n int
	if err := a.base.Lector().QueryRowContext(a.t.Context(), "SELECT COUNT(*) FROM "+tabla).Scan(&n); err != nil {
		a.t.Fatal(err)
	}
	return n
}

func (a *entAsist) preguntar(texto string) (servicio.RespuestaConsulta, error) {
	return a.svc.Consultar(a.ctx, servicio.PedidoConsulta{Texto: texto})
}

func llamada(nombre string, args map[string]any) dominio.RespuestaTurno {
	return dominio.RespuestaTurno{Llamadas: []dominio.LlamadaHerramienta{{ID: "c-" + nombre, Nombre: nombre, Argumentos: args}}, Crudo: []byte(`[{"type":"function_call"}]`)}
}

// --- informes falsos para CP-52 ---

type informesFalsos struct {
	rent         posservicio.ResultadoRentabilidad
	desde, hasta string
}

func (f *informesFalsos) InformeVentas(context.Context, string, string) (posdominio.Informe, error) {
	return posdominio.Informe{}, nil
}

func (f *informesFalsos) Rentabilidad(_ context.Context, d, h string) (posservicio.ResultadoRentabilidad, error) {
	f.desde, f.hasta = d, h
	return f.rent, nil
}

func idp(n int64) *int64 { return &n }

// CP-52, RF-82, HU-23 @PC-5: «lo más vendido de la semana» sale del ranking de
// RF-22 del mismo período, y la respuesta trae los datos que usó.
func TestAsistente_MasVendidosIgualAlRanking(t *testing.T) {
	inf := &informesFalsos{rent: posservicio.ResultadoRentabilidad{Rentabilidad: posdominio.Rentabilidad{
		Productos: []posdominio.FilaProductoRentabilidad{
			{ProductoID: idp(10), Nombre: "Yerba 1 kg", CantidadMilesimas: 12000, Unidad: "u", ImportesRentabilidad: posdominio.ImportesRentabilidad{MontoCentavos: 120000}},
			{ProductoID: idp(11), Nombre: "Aceite", CantidadMilesimas: 5000, Unidad: "u", ImportesRentabilidad: posdominio.ImportesRentabilidad{MontoCentavos: 250000}},
		},
	}}}
	e0 := nuevoEntorno(t)
	hs := herramientas.Todas(herramientas.Dependencias{Informes: inf, Reloj: e0.reloj})
	a := nuevoAsistente(t, hs, func(d *servicio.DepsAsistente) { d.Reloj = e0.reloj })
	a.conv.Hoy = func() time.Time { return a.reloj.Ahora() }
	// El asistente usa su propia base: el reloj es el mismo valor (2026-12-01 12:00 UTC).
	r, err := a.preguntar("¿Qué fue lo más vendido de la semana?")
	if err != nil {
		t.Fatal(err)
	}
	if r.Respuesta.Estado != dominio.MensajeRespondido || len(r.Pasos) != 1 || r.Pasos[0].Estado != dominio.PasoOK {
		t.Fatalf("respuesta = %+v pasos = %+v", r.Respuesta, r.Pasos)
	}
	if r.Pasos[0].Herramienta != dominio.HerrProductosMasVendidos {
		t.Fatalf("herramienta = %s", r.Pasos[0].Herramienta)
	}
	// El ranking del mismo período, sin recalcular.
	rank, err := inf.Rentabilidad(t.Context(), inf.desde, inf.hasta)
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Productos []struct {
			ProductoID *int64 `json:"producto_id"`
			Cantidad   int64  `json:"cantidad_milesimas"`
			Monto      int64  `json:"monto_centavos"`
		} `json:"productos"`
	}
	if err := json.Unmarshal([]byte(r.Pasos[0].ResultadoJSON), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Productos) != len(rank.Productos) {
		t.Fatalf("filas = %d; el ranking tiene %d", len(out.Productos), len(rank.Productos))
	}
	for _, p := range out.Productos {
		var igual bool
		for _, f := range rank.Productos {
			if f.ProductoID != nil && p.ProductoID != nil && *f.ProductoID == *p.ProductoID {
				igual = p.Cantidad == int64(f.CantidadMilesimas) && p.Monto == int64(f.MontoCentavos)
			}
		}
		if !igual {
			t.Errorf("fila %+v no coincide con Rentabilidad", p)
		}
	}
	if !strings.Contains(r.Respuesta.Texto, "Aceite") {
		t.Errorf("la respuesta no usa los datos: %q", r.Respuesta.Texto)
	}
	// Registro: pedido, respuesta y paso.
	if a.contar("asistente_mensaje") != 2 || a.contar("asistente_paso") != 1 || a.contar("asistente_conversacion") != 1 {
		t.Errorf("registro: %d mensajes, %d pasos", a.contar("asistente_mensaje"), a.contar("asistente_paso"))
	}
}

// CP-53, RN-24: una función fuera del catálogo se rechaza y no cambia nada.
func TestAsistente_FuncionFueraDeCatalogo(t *testing.T) {
	h := nuevaHerr("contar", nil)
	a := nuevoAsistente(t, []dominio.Herramienta{h}, nil)
	a.conv.Guion = []dominio.RespuestaTurno{
		llamada("cambiar_precio", map[string]any{"producto_id": int64(1), "precio": int64(5)}),
		{Texto: "No puedo cambiar precios."},
	}
	antes := a.foto()
	r, err := a.preguntar("poné el aceite a 5 pesos")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Pasos) != 1 || r.Pasos[0].Estado != dominio.PasoRechazada || h.veces() != 0 {
		t.Fatalf("pasos = %+v; veces = %d", r.Pasos, h.veces())
	}
	if !strings.Contains(r.Pasos[0].ResultadoJSON, "error") {
		t.Errorf("resultado = %s", r.Pasos[0].ResultadoJSON)
	}
	if r.Respuesta.Estado != dominio.MensajeRespondido {
		t.Errorf("estado = %s", r.Respuesta.Estado)
	}
	if despues := a.foto(); despues != antes {
		t.Error("el pedido cambió precios, auditoría u outbox")
	}
}

// HU-23 @PC-5 «No cambia precios»: «subí 10% el aceite» no llama a ninguna función.
func TestAsistente_NoCambiaPrecios(t *testing.T) {
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, nil)
	antes := a.foto()
	r, err := a.preguntar("subí 10% el aceite")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Pasos) != 0 || !strings.Contains(r.Respuesta.Texto, "No puedo cambiar nada") {
		t.Fatalf("respuesta = %q pasos = %d", r.Respuesta.Texto, len(r.Pasos))
	}
	if a.foto() != antes {
		t.Error("cambió algo fuera del registro del asistente")
	}
}

// CP-57, RN-24: a los 6 pasos se corta.
func TestAsistente_CortaASeisPasos(t *testing.T) {
	h := nuevaHerr("contar", nil)
	a := nuevoAsistente(t, []dominio.Herramienta{h}, nil)
	for range 8 {
		a.conv.Guion = append(a.conv.Guion, llamada("contar", map[string]any{}))
	}
	r, err := a.preguntar("contá todo")
	if err != nil {
		t.Fatal(err)
	}
	if r.Respuesta.Estado != dominio.MensajeCortadoPasos || len(r.Pasos) != 6 || h.veces() != 6 {
		t.Fatalf("estado = %s, pasos = %d, ejecuciones = %d", r.Respuesta.Estado, len(r.Pasos), h.veces())
	}
	if a.conv.Cuenta() != 7 {
		t.Errorf("llamadas al modelo = %d; quiero 7", a.conv.Cuenta())
	}
	if !strings.Contains(r.Respuesta.Texto, "más de 6 pasos") {
		t.Errorf("texto = %q", r.Respuesta.Texto)
	}
	if a.contar("asistente_paso") != 6 {
		t.Errorf("pasos guardados = %d", a.contar("asistente_paso"))
	}
}

// CP-57, RN-24: a los 90 s se corta (plazo inyectado). Una función lenta que
// respeta el contexto y otra que lo ignora: el paso queda registrado antes de
// seguir y el modelo no recibe el resultado.
func TestAsistente_CortaA90s(t *testing.T) {
	casos := map[string]struct {
		fn         func(context.Context, dominio.Argumentos) (dominio.Resultado, error)
		estadoPaso dominio.EstadoPaso
	}{
		"respeta el contexto": {func(ctx context.Context, _ dominio.Argumentos) (dominio.Resultado, error) {
			<-ctx.Done()
			return dominio.Resultado{}, ctx.Err()
		}, dominio.PasoError},
		"ignora el contexto": {func(context.Context, dominio.Argumentos) (dominio.Resultado, error) {
			time.Sleep(150 * time.Millisecond)
			return dominio.Resultado{Datos: 1, Filas: 1}, nil
		}, dominio.PasoOK},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("lenta", c.fn)}, func(d *servicio.DepsAsistente) { d.Plazo = 60 * time.Millisecond })
			a.conv.Guion = []dominio.RespuestaTurno{llamada("lenta", map[string]any{}), {Texto: "no debería llegar"}}
			r, err := a.preguntar("algo lento")
			if err != nil {
				t.Fatal(err)
			}
			if r.Respuesta.Estado != dominio.MensajeCortadoTiempo || len(r.Pasos) != 1 || r.Pasos[0].Estado != c.estadoPaso {
				t.Fatalf("estado = %s, pasos = %+v", r.Respuesta.Estado, r.Pasos)
			}
			if a.conv.Cuenta() != 1 {
				t.Errorf("llamadas al modelo = %d; el resultado no tiene que llegarle", a.conv.Cuenta())
			}
			if a.contar("asistente_paso") != 1 || a.contar("asistente_mensaje") != 2 {
				t.Errorf("registro incompleto: %d pasos, %d mensajes", a.contar("asistente_paso"), a.contar("asistente_mensaje"))
			}
			if !strings.Contains(r.Respuesta.Texto, "90 segundos") {
				t.Errorf("texto = %q", r.Respuesta.Texto)
			}
		})
	}
}

// bloqueada es una función que espera hasta que se cancele o se la libere.
func bloqueada() (*herrFalsa, chan struct{}, chan struct{}) {
	empezo, libre := make(chan struct{}, 4), make(chan struct{})
	h := nuevaHerr("espera", func(ctx context.Context, _ dominio.Argumentos) (dominio.Resultado, error) {
		empezo <- struct{}{}
		select {
		case <-ctx.Done():
			return dominio.Resultado{}, ctx.Err()
		case <-libre:
			return dominio.Resultado{Datos: 1, Filas: 1}, nil
		}
	})
	return h, empezo, libre
}

// CP-57, RN-24: Cancelar corta la consulta en curso.
func TestAsistente_Cancelar(t *testing.T) {
	h, empezo, _ := bloqueada()
	a := nuevoAsistente(t, []dominio.Herramienta{h}, nil)
	a.conv.Guion = []dominio.RespuestaTurno{llamada("espera", map[string]any{}), {Texto: "no debería llegar"}}
	if err := a.svc.Cancelar(a.ctx); !errors.Is(err, dominio.ErrSinConsultaEnCurso) {
		t.Fatalf("Cancelar sin consulta = %v", err)
	}
	type res struct {
		r   servicio.RespuestaConsulta
		err error
	}
	fin := make(chan res, 1)
	go func() { r, err := a.preguntar("esperá"); fin <- res{r, err} }()
	<-empezo
	if err := a.svc.Cancelar(a.ctx); err != nil {
		t.Fatalf("Cancelar = %v", err)
	}
	got := <-fin
	if got.err != nil || got.r.Respuesta.Estado != dominio.MensajeCancelado {
		t.Fatalf("respuesta = %+v, %v", got.r.Respuesta, got.err)
	}
	if a.conv.Cuenta() != 1 || a.contar("asistente_paso") != 1 {
		t.Errorf("modelo = %d llamadas, %d pasos", a.conv.Cuenta(), a.contar("asistente_paso"))
	}
	// Cancelado el Dueño verificado: sin verificar no se puede cancelar.
	a.ver.ok = false
	if err := a.svc.Cancelar(a.ctx); !errors.Is(err, dominio.ErrDuenoSinVerificar) {
		t.Errorf("Cancelar sin verificar = %v", err)
	}
}

// RN-24: un pedido por vez en toda la PC.
func TestAsistente_UnoPorVez(t *testing.T) {
	h, empezo, libre := bloqueada()
	a := nuevoAsistente(t, []dominio.Herramienta{h}, nil)
	a.conv.Guion = []dominio.RespuestaTurno{llamada("espera", map[string]any{}), {Texto: "listo"}}
	fin := make(chan error, 1)
	go func() { _, err := a.preguntar("uno"); fin <- err }()
	<-empezo
	if _, err := a.preguntar("dos"); !errors.Is(err, dominio.ErrAsistenteOcupado) {
		t.Fatalf("segundo pedido = %v; quiero ErrAsistenteOcupado", err)
	}
	est, err := a.svc.Estado(a.ctx)
	if err != nil || !est.Ocupado {
		t.Errorf("estado = %+v, %v; quiero ocupado", est, err)
	}
	if a.contar("asistente_mensaje") != 1 {
		t.Errorf("el rechazado dejó filas: %d mensajes", a.contar("asistente_mensaje"))
	}
	close(libre)
	if err := <-fin; err != nil {
		t.Fatal(err)
	}
	if _, err := a.preguntar("tres"); err != nil {
		t.Errorf("después de terminar, el pedido = %v", err)
	}
}

// RN-24, RNF-06: el cupo diario cuenta cada pedido que llega al proveedor (aunque
// falle) y se renueva al día local siguiente; los rechazados antes no consumen.
func TestAsistente_CupoDiario(t *testing.T) {
	cfg := servicio.ConfigPorDefecto()
	cfg.CupoDiario = 2
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, func(d *servicio.DepsAsistente) { d.Config = cfg })

	// Rechazado antes del proveedor (400 de dígitos): no consume.
	if _, err := a.preguntar("mi dni es 30111222"); !errors.Is(err, dominio.ErrTextoConDocumento) {
		t.Fatalf("pedido con DNI = %v", err)
	}
	a.conv.Error = dominio.ErrLLMNoDisponible
	r, err := a.preguntar("uno")
	if err != nil || r.Respuesta.Estado != dominio.MensajeSinConexion || r.Usados != 1 {
		t.Fatalf("primero = %+v, %v; quiero SIN_CONEXION consumiendo cupo", r, err)
	}
	a.conv.Error = nil
	if r, err = a.preguntar("dos"); err != nil || r.Usados != 2 || r.Total != 2 {
		t.Fatalf("segundo = %+v, %v", r, err)
	}
	llamadas := a.conv.Cuenta()
	_, err = a.preguntar("tres")
	var ce *servicio.CupoAgotadoError
	if !errors.Is(err, dominio.ErrCupoAgotado) || !errors.As(err, &ce) || ce.Total != 2 {
		t.Fatalf("tercero = %v; quiero cupo agotado de 2", err)
	}
	if a.conv.Cuenta() != llamadas || a.contar("asistente_mensaje") != 4 {
		t.Errorf("el tercero llegó al proveedor o dejó filas (%d llamadas, %d mensajes)", a.conv.Cuenta(), a.contar("asistente_mensaje"))
	}
	est, _ := a.svc.Estado(a.ctx)
	if est.UsadosHoy != 2 || est.CupoDiario != 2 {
		t.Errorf("estado = %+v", est)
	}
	// 12:00 UTC = 09:00 locales: a las 00:00 locales del día siguiente se renueva.
	a.reloj.Avanzar(15 * time.Hour)
	if _, err := a.preguntar("cuatro"); err != nil {
		t.Errorf("al día siguiente, el pedido = %v", err)
	}
}

// CP-55, RN-24: sin clave, desactivado, IA apagada y Dueño sin verificar no
// llaman al proveedor ni dejan filas.
func TestAsistente_SinClave(t *testing.T) {
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, nil)
	if _, err := a.base.Escritor().ExecContext(t.Context(), "DELETE FROM secreto"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.preguntar("hola"); !errors.Is(err, dominio.ErrSinClave) {
		t.Fatalf("sin clave = %v", err)
	}
	est, _ := a.svc.Estado(a.ctx)
	if est.Disponible || est.Motivo != "sin_clave" {
		t.Errorf("estado = %+v", est)
	}
	if a.conv.Cuenta() != 0 || a.contar("asistente_mensaje") != 0 {
		t.Error("llegó al proveedor o dejó filas")
	}
}

func TestAsistente_Desactivado(t *testing.T) {
	casos := map[string]struct {
		ajustar func(*servicio.DepsAsistente)
		quiero  error
		motivo  string
	}{
		"asistente apagado": {func(d *servicio.DepsAsistente) { d.AsistenteHabilitado = false }, dominio.ErrAsistenteDesactivado, "desactivado"},
		"IA apagada":        {func(d *servicio.DepsAsistente) { d.IAHabilitada = false }, dominio.ErrIADesactivada, "ia_desactivada"},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, c.ajustar)
			if _, err := a.preguntar("hola"); !errors.Is(err, c.quiero) {
				t.Fatalf("pedido = %v; quiero %v", err, c.quiero)
			}
			if est, _ := a.svc.Estado(a.ctx); est.Disponible || est.Motivo != c.motivo {
				t.Errorf("estado = %+v", est)
			}
			if a.conv.Cuenta() != 0 || a.contar("asistente_mensaje") != 0 {
				t.Error("llegó al proveedor o dejó filas")
			}
		})
	}
}

// CP-56, RN-24: el Dueño sin verificar no usa nada (ni siquiera leer).
func TestAsistente_DuenoSinVerificar(t *testing.T) {
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, nil)
	a.ver.ok = false
	if _, err := a.preguntar("hola"); !errors.Is(err, dominio.ErrDuenoSinVerificar) {
		t.Errorf("pedido = %v", err)
	}
	if _, err := a.svc.Estado(a.ctx); !errors.Is(err, dominio.ErrDuenoSinVerificar) {
		t.Errorf("estado = %v", err)
	}
	if _, _, err := a.svc.Conversaciones(a.ctx, 0, 20); !errors.Is(err, dominio.ErrDuenoSinVerificar) {
		t.Errorf("lista = %v", err)
	}
	if _, err := a.svc.Conversacion(a.ctx, 1); !errors.Is(err, dominio.ErrDuenoSinVerificar) {
		t.Errorf("conversación = %v", err)
	}
	if a.conv.Cuenta() != 0 || a.contar("asistente_mensaje") != 0 {
		t.Error("llegó al proveedor o dejó filas")
	}
}

// RN-24: el texto con corridas de 7 o más dígitos o de largo inválido se rechaza
// antes de registrar nada.
func TestAsistente_TextoDelPedido(t *testing.T) {
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, nil)
	malos := map[string]error{
		"DNI":                dominio.ErrTextoConDocumento,
		"vacío":              dominio.ErrTextoPedido,
		"largo":              dominio.ErrTextoPedido,
		"control":            dominio.ErrTextoPedido,
		"teléfono con texto": dominio.ErrTextoConDocumento,
	}
	textos := map[string]string{
		"DNI": "el cliente 30111222 debe", "vacío": "   ", "largo": strings.Repeat("a", 1001),
		"control": "hola\x00", "teléfono con texto": "llamá al 1144445555 ya",
	}
	for n, quiero := range malos {
		if _, err := a.preguntar(textos[n]); !errors.Is(err, quiero) {
			t.Errorf("%s = %v; quiero %v", n, err, quiero)
		}
	}
	if a.conv.Cuenta() != 0 || a.contar("asistente_mensaje") != 0 {
		t.Error("un rechazado llegó al proveedor o dejó filas")
	}
	// Seis dígitos seguidos (un precio) y 1000 letras pasan.
	for _, ok := range []string{"cuánto vendí de $123456", strings.Repeat("é", 1000)} {
		if _, err := a.preguntar(ok); err != nil {
			t.Errorf("%q = %v", ok[:min(len(ok), 20)], err)
		}
	}
}

// Historial: hasta 6 mensajes previos de la conversación más el pedido.
func TestAsistente_Historial(t *testing.T) {
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, nil)
	r, err := a.preguntar("pregunta 0")
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 4; i++ {
		if _, err = a.svc.Consultar(a.ctx, servicio.PedidoConsulta{ConversacionID: &r.ConversacionID, Texto: fmt.Sprintf("pregunta %d", i)}); err != nil {
			t.Fatal(err)
		}
	}
	peds := a.conv.Pedidos()
	h := peds[len(peds)-1].Historial // 4 pares previos = 8 mensajes; entran los 6 últimos
	if len(h) != 7 || h[0].Texto != "pregunta 1" || h[1].Tipo != dominio.EntradaAsistente {
		t.Fatalf("historial = %+v", h)
	}
	if h[6].Tipo != dominio.EntradaDueno || h[6].Texto != "pregunta 4" || h[2].Texto != "pregunta 2" {
		t.Errorf("historial = %+v", h)
	}
	// Conversación inexistente.
	nope := int64(999)
	if _, err := a.svc.Consultar(a.ctx, servicio.PedidoConsulta{ConversacionID: &nope, Texto: "hola"}); !errors.Is(err, dominio.ErrConversacionNoExiste) {
		t.Errorf("conversación inexistente = %v", err)
	}
	// Lectura de la conversación: pasos y mensajes.
	c, err := a.svc.Conversacion(a.ctx, r.ConversacionID)
	if err != nil || len(c.Mensajes) != 10 {
		t.Errorf("conversación = %d mensajes, %v", len(c.Mensajes), err)
	}
	lista, sig, err := a.svc.Conversaciones(a.ctx, 0, 20)
	if err != nil || len(lista) != 1 || sig != nil || lista[0].Mensajes != 10 || lista[0].PrimeraPregunta != "pregunta 0" {
		t.Errorf("lista = %+v %v %v", lista, sig, err)
	}
}

// Topes de lo guardado: nombre ≤ 64 y argumentos ≤ 2 KiB, truncados y marcados.
func TestAsistente_TopesDeLoGuardado(t *testing.T) {
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, nil)
	largo := strings.Repeat("ñ", 100)
	a.conv.Guion = []dominio.RespuestaTurno{
		llamada(largo, map[string]any{"x": strings.Repeat("a", 5000)}),
		{Texto: "listo"},
	}
	r, err := a.preguntar("hola")
	if err != nil {
		t.Fatal(err)
	}
	p := r.Pasos[0]
	if n := len([]rune(p.Herramienta)); n != 64 {
		t.Errorf("nombre de %d letras; quiero 64", n)
	}
	if len(p.ArgumentosJSON) > dominio.MaxArgumentosBytes || !json.Valid([]byte(p.ArgumentosJSON)) || !strings.Contains(p.ArgumentosJSON, `"truncado":true`) {
		t.Errorf("argumentos = %d bytes, válido=%v", len(p.ArgumentosJSON), json.Valid([]byte(p.ArgumentosJSON)))
	}
}

// Si no se puede registrar un paso, se corta sin mandarle el resultado al modelo.
type repoQueFalla struct{ servicio.RepoAsistente }

func (repoQueFalla) InsertarPaso(context.Context, db.Ejecutor, dominio.PasoAsistente) (int64, error) {
	return 0, errors.New("disco lleno")
}

func TestAsistente_PasoSinRegistroCorta(t *testing.T) {
	h := nuevaHerr("contar", nil)
	a := nuevoAsistente(t, []dominio.Herramienta{h}, func(d *servicio.DepsAsistente) { d.Repo = repoQueFalla{d.Repo} })
	a.conv.Guion = []dominio.RespuestaTurno{llamada("contar", map[string]any{}), {Texto: "no debería llegar"}}
	if _, err := a.preguntar("hola"); !errors.Is(err, dominio.ErrRegistroAsistente) {
		t.Fatalf("error = %v; quiero ErrRegistroAsistente", err)
	}
	if a.conv.Cuenta() != 1 {
		t.Errorf("llamadas al modelo = %d; el resultado no tiene que llegarle", a.conv.Cuenta())
	}
	// Igual queda el mensaje final.
	if a.contar("asistente_mensaje") != 2 {
		t.Errorf("mensajes = %d; quiero pedido + final", a.contar("asistente_mensaje"))
	}
}

// Los errores del proveedor quedan como estado del mensaje (CP-55).
func TestAsistente_ErroresDelProveedor(t *testing.T) {
	casos := map[error]dominio.EstadoMensaje{
		dominio.ErrLLMNoDisponible:      dominio.MensajeSinConexion,
		dominio.ErrLLMClaveRechazada:    dominio.MensajeClaveRechazada,
		dominio.ErrLLMRespuestaInvalida: dominio.MensajeRespuestaInvalida,
	}
	for e, quiero := range casos {
		a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, nil)
		a.conv.Error = e
		r, err := a.preguntar("hola")
		if err != nil || r.Respuesta.Estado != quiero || r.Respuesta.Texto == "" {
			t.Errorf("%v: respuesta = %+v, %v; quiero %s", e, r.Respuesta, err, quiero)
		}
	}
}

// Rechazo de una función fuera del catálogo: paso RECHAZADA con mensaje, sin pánico.
func TestAsistente_RechazoFueraDeCatalogoConMensaje(t *testing.T) {
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, nil)
	a.conv.Guion = []dominio.RespuestaTurno{llamada("borrar_todo", nil), {Texto: "no puedo"}}
	r, err := a.preguntar("borrá todo")
	if err != nil || len(r.Pasos) != 1 {
		t.Fatalf("err = %v; pasos = %+v", err, r.Pasos)
	}
	var m map[string]string
	if p := r.Pasos[0]; p.Estado != dominio.PasoRechazada || json.Unmarshal([]byte(p.ResultadoJSON), &m) != nil || m["error"] == "" {
		t.Errorf("paso = %+v", p)
	}
}

// registrador anota el orden entre el paso guardado y los turnos al modelo.
type registrador struct {
	mu      sync.Mutex
	eventos []string
}

func (r *registrador) anotar(e string) { r.mu.Lock(); r.eventos = append(r.eventos, e); r.mu.Unlock() }

type repoRegistra struct {
	servicio.RepoAsistente
	r *registrador
}

func (p repoRegistra) InsertarPaso(ctx context.Context, tx db.Ejecutor, x dominio.PasoAsistente) (int64, error) {
	p.r.anotar("paso")
	return p.RepoAsistente.InsertarPaso(ctx, tx, x)
}

type convRegistra struct {
	dominio.Conversador
	r *registrador
}

func (c convRegistra) Turno(ctx context.Context, k registro.Secreto, p dominio.PedidoTurno) (dominio.RespuestaTurno, error) {
	c.r.anotar("turno")
	return c.Conversador.Turno(ctx, k, p)
}

// El paso se inserta antes de devolverle el resultado al modelo.
func TestAsistente_PasoSeRegistraAntesDelSiguienteTurno(t *testing.T) {
	rg := &registrador{}
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, func(d *servicio.DepsAsistente) {
		d.Repo = repoRegistra{d.Repo, rg}
		d.Conversador = convRegistra{d.Conversador, rg}
	})
	a.conv.Guion = []dominio.RespuestaTurno{llamada("contar", map[string]any{}), {Texto: "listo"}}
	if _, err := a.preguntar("hola"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(rg.eventos, ","); got != "turno,paso,turno" {
		t.Errorf("orden = %s; quiero turno,paso,turno", got)
	}
}

// Si falló el mensaje final, dos pedidos del Dueño seguidos no viajan juntos.
func TestAsistente_HistorialSinDuenoSeguido(t *testing.T) {
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, nil)
	r, err := a.preguntar("uno")
	if err != nil {
		t.Fatal(err)
	}
	// Un pedido huérfano (sin respuesta) en la misma conversación.
	err = a.base.EnTransaccion(a.ctx, func(tx db.Ejecutor) error {
		_, err := sqlite.NuevoRepoAsistente().InsertarMensaje(a.ctx, tx, dominio.MensajeAsistente{
			ConversacionID: r.ConversacionID, Rol: dominio.RolDueno, Texto: "huérfano", CreadoEn: a.reloj.Ahora().UTC()})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.svc.Consultar(a.ctx, servicio.PedidoConsulta{ConversacionID: &r.ConversacionID, Texto: "tres"}); err != nil {
		t.Fatal(err)
	}
	peds := a.conv.Pedidos()
	h := peds[len(peds)-1].Historial
	for i := 1; i < len(h); i++ {
		if h[i].Tipo == dominio.EntradaDueno && h[i-1].Tipo == dominio.EntradaDueno {
			t.Fatalf("dos DUENO seguidos: %+v", h)
		}
	}
	if h[len(h)-1].Texto != "tres" || h[len(h)-2].Tipo != dominio.EntradaAsistente {
		t.Errorf("historial = %+v", h)
	}
}

// Exento por turno: si se desverifica a mitad de consulta, no sale el segundo turno.
func TestAsistente_DesverificadoAMitadNoHaceOtroTurno(t *testing.T) {
	var a *entAsist
	h := nuevaHerr("contar", func(context.Context, dominio.Argumentos) (dominio.Resultado, error) {
		a.ver.ok = false
		return dominio.Resultado{Datos: map[string]int{"ok": 1}, Filas: 1}, nil
	})
	a = nuevoAsistente(t, []dominio.Herramienta{h}, nil)
	a.conv.Guion = []dominio.RespuestaTurno{llamada("contar", map[string]any{}), {Texto: "no debería llegar"}}
	r, err := a.preguntar("hola")
	if err != nil {
		t.Fatal(err)
	}
	if a.conv.Cuenta() != 1 {
		t.Errorf("turnos al proveedor = %d; quiero 1", a.conv.Cuenta())
	}
	if r.Respuesta.Estado == dominio.MensajeRespondido {
		t.Errorf("estado = %s", r.Respuesta.Estado)
	}
}

// RF-82, ADR 0058: la instrucción pide negritas para números y productos (lienzo H-Asistente; la pantalla solo
// interpreta **así**) y nada más de Markdown.
func TestInstruccion_SoloNegritas(t *testing.T) {
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, nil)
	if _, err := a.preguntar("hola"); err != nil {
		t.Fatal(err)
	}
	ps := a.conv.Pedidos()
	if len(ps) == 0 {
		t.Fatal("el modelo no recibió pedidos")
	}
	ins := ps[0].Instruccion
	for _, quiero := range []string{"con negrita, así: **texto**", "sin otro Markdown, sin viñetas con asteriscos ni tablas."} {
		if !strings.Contains(ins, quiero) {
			t.Errorf("la instrucción no dice %q: %q", quiero, ins)
		}
	}
}

// B-047, ADR 0058: un DNI con puntos y un teléfono con espacios o guiones tampoco van al modelo; los importes, las
// fechas y los años, sí.
func TestAsistente_DocumentoConSeparadores(t *testing.T) {
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, nil)
	for _, malo := range []string{
		"el DNI 30.123.456 me debe", "12.345.678", "dni 5.123.456.", "CUIT 20-30.123.456-7",
		"llamá al 11 5555-1234", "al 11 5555 1234", "al 351-555-1234", "+54 9 2944 42-1234",
	} {
		if _, err := a.preguntar(malo); !errors.Is(err, dominio.ErrTextoConDocumento) {
			t.Errorf("%q = %v; quiero ErrTextoConDocumento", malo, err)
		}
	}
	if a.contar("asistente_mensaje") != 0 {
		t.Fatal("un rechazado dejó filas")
	}
	for _, bueno := range []string{
		"vendí $1.250.000?", "pasé los $ 12.345.678,50?", "fueron 1.250.000 pesos?", "más de $1.250.000.000?",
		"del 2026-12-01 al 2026-12-15", "del 15-12-2026", "compará 2024 2025 2026",
	} {
		if _, err := a.preguntar(bueno); err != nil {
			t.Errorf("%q = %v", bueno, err)
		}
	}
}

// B-047, ADR 0058: tabla de la revisión de seguridad. Los importes y las listas de números pasan; el DNI y el
// teléfono partidos, no.
func TestAsistente_FiltroDocumentosYTelefonos(t *testing.T) {
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, nil)
	frenados := []string{
		"DNI 12.345.678 pesos", "el dni: 30.000.000", "30 123 456", "30-123-456", "30,123,456", "20 12 345 678 3",
		"(11) 2345 6789", "(011) 2345-6789", "11.2345.6789", "11  2345  6789", "02944 421234", "2944 15 421234",
		"15 5555 1234", "(0351) 555-1234",
	}
	pasan := []string{
		"1.250.000", "12.500.000 este mes", "1.250.000 Pesos", "ARS 1.250.000", "ars 1.250.000", "1.250.000,50",
		"12.345.678,50", "$ -1.250.000", "entre $1.000.000 y 1.500.000", "precios 100 200 1500", "$ 100 200 3000",
		"entre 1000 50 2000", "$ 12 500 000", "de 300.000 2026 cuánto fue", "clientes sin DNI que deben $1.500.000",
	}
	for _, texto := range frenados {
		if _, err := a.preguntar(texto); !errors.Is(err, dominio.ErrTextoConDocumento) {
			t.Errorf("%q = %v; quiero ErrTextoConDocumento", texto, err)
		}
	}
	for _, texto := range pasan {
		if _, err := a.preguntar(texto); errors.Is(err, dominio.ErrTextoConDocumento) {
			t.Errorf("%q frenado", texto)
		}
	}
}
