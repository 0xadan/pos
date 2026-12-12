// RN-13, RN-10, CP-10 @PC-3 (T-PC3-06, revisión F4 ronda 1, punto 1): plazo TOTAL por Emitir. FECompUltimoAutorizado,
// FECAESolicitar y FECompConsultar comparten un solo plazo menor que la espera del CAE del ticket (10 s). Al vencer, un
// comprobante con número guardado queda incierto (se resuelve con FECompConsultar antes de reenviar) y las
// escrituras en la base no dependen del plazo vencido.
package servicio_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
)

// colgante cuelga la operación elegida hasta que su contexto vence.
type colgante struct {
	*espia
	ultimo, consultar, solicitar bool
	rechazar                     bool  // FECAESolicitar responde un rechazo firme
	consultarDesde               int32 // si > 0, FECompConsultar se cuelga desde la llamada número N (1 = la primera)
	consultas                    atomic.Int32
}

func (c *colgante) UltimoAutorizado(ctx context.Context, a dominio.AuthWSFE, pv, tipo int) (int64, error) {
	if c.ultimo {
		<-ctx.Done()
		return 0, ctx.Err()
	}
	return c.espia.UltimoAutorizado(ctx, a, pv, tipo)
}

func (c *colgante) ConsultarComprobante(ctx context.Context, a dominio.AuthWSFE, pv, tipo int, nro int64) (dominio.ComprobanteARCA, bool, error) {
	n := c.consultas.Add(1)
	if c.consultar || (c.consultarDesde > 0 && n >= c.consultarDesde) {
		<-ctx.Done()
		return dominio.ComprobanteARCA{}, false, ctx.Err()
	}
	return c.espia.ConsultarComprobante(ctx, a, pv, tipo, nro)
}

func (c *colgante) SolicitarCAE(ctx context.Context, a dominio.AuthWSFE, s dominio.SolicitudCAE) (dominio.RespuestaCAE, error) {
	if c.solicitar {
		<-ctx.Done()
		return dominio.RespuestaCAE{}, ctx.Err()
	}
	if c.rechazar {
		return rechazo10016(dominio.SolicitudCAE{})
	}
	return c.espia.SolicitarCAE(ctx, a, s)
}

const plazoPrueba = 150 * time.Millisecond

func (m *em) emisorColgante(c *colgante) *servicio.Emisor {
	cli := servicio.NuevoClienteWSFE(m.Base, m.Repo, m.TA, c)
	return servicio.NuevoEmisor(m.Base, m.Repo, cli, m.Reloj).ConPlazo(plazoPrueba)
}

// emitirAcotado emite y comprueba que el plazo corta la llamada. Un corte por el plazo (150 ms) tarda poco; si el
// plazo no se respeta, Emitir queda colgado hasta el contexto de seguridad de 4 s y la prueba falla. El margen de
// 3 s es amplio para un CI cargado.
func (m *em) emitirAcotado(e *servicio.Emisor, id int64) error {
	m.T.Helper()
	ctx, cancel := context.WithTimeout(m.Ctx, 4*time.Second)
	defer cancel()
	ini := time.Now()
	err := e.Emitir(ctx, id)
	if d := time.Since(ini); d < plazoPrueba/2 || d > 3*time.Second {
		m.T.Errorf("Emitir tardó %v; quiero ~%v (plazo total)", d, plazoPrueba)
	}
	if ctx.Err() != nil {
		m.T.Error("Emitir no respetó su plazo: se cortó por el contexto de seguridad")
	}
	return err
}

// RN-13: la constante queda por debajo de la espera del CAE del ticket (10 s).
func TestPlazoEmision_MenorQueLaEsperaDelCAE(t *testing.T) {
	if servicio.PlazoEmision <= 0 || servicio.PlazoEmision >= 10*time.Second {
		t.Errorf("PlazoEmision = %v; quiero > 0 y < 10 s", servicio.PlazoEmision)
	}
}

// RN-13 CP-10: FECompUltimoAutorizado colgado (antes de reservar el número) también corta en el plazo total; no se
// guarda número ni se envía nada.
func TestEmitir_PlazoTotalCubreUltimoAutorizado(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	e := m.emisorColgante(&colgante{espia: m.esp, ultimo: true})
	if err := m.emitirAcotado(e, id); err == nil {
		t.Fatal("Emitir con ARCA colgado devolvió nil")
	}
	f := m.fila(id)
	if f.Estado != "PendienteCAE" || f.Numero.Valid || f.Intentos != 0 {
		t.Errorf("fila = %+v; quiero PendienteCAE sin número y sin intentos", f)
	}
	if m.esp.nSolicitudes() != 0 {
		t.Error("se pidió CAE sin número reservado")
	}
	// ARCA vuelve: el mismo comprobante se emite normalmente.
	m.debeEmitir(id)
	m.debeFacturada(id, 1)
}

// RN-13 RN-10: FECAESolicitar colgado hasta el plazo total: queda incierto con su número (la escritura del incierto
// anda aunque el plazo ya venció) y el próximo Emitir consulta antes de reenviar.
func TestEmitir_PlazoTotalEnSolicitarDejaIncierto(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	e := m.emisorColgante(&colgante{espia: m.esp, solicitar: true})
	if err := m.emitirAcotado(e, id); err == nil {
		t.Fatal("Emitir con FECAESolicitar colgado devolvió nil")
	}
	f := m.debePendiente(id, 1)
	if f.Intentos != 1 {
		t.Errorf("intentos = %d; quiero 1 (incierto)", f.Intentos)
	}
	m.debeEmitir(id) // consulta (no existe) y reenvía el mismo número
	m.debeFacturada(id, 1)
}

// RN-13 RN-10: con número guardado, FECompConsultar colgado corta en el plazo total y queda incierto sin reenviar a ciegas.
func TestEmitir_PlazoTotalEnConsultarDejaIncierto(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.w.PerderRespuestaVeces = 1
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.debePendiente(id, 1)
	antes := m.esp.nSolicitudes()
	e := m.emisorColgante(&colgante{espia: m.esp, consultar: true})
	if err := m.emitirAcotado(e, id); err == nil {
		t.Fatal("Emitir con FECompConsultar colgado devolvió nil")
	}
	f := m.debePendiente(id, 1)
	if f.Intentos != 2 {
		t.Errorf("intentos = %d; quiero 2", f.Intentos)
	}
	if m.esp.nSolicitudes() != antes {
		t.Error("reenvió a ciegas sin poder consultar")
	}
	if !errors.Is(m.emitir(id), nil) {
		t.Error("con ARCA de vuelta tiene que resolverse")
	}
}

// RN-13 RN-10: un rechazo con envío previo consulta antes de liberar el número; si esa consulta se cuelga, el plazo
// total la corta y el comprobante queda incierto con su número (no se libera ni se marca rechazado).
func TestEmitir_PlazoTotalEnConsultaTrasRechazoDejaIncierto(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.esp.guion = []paso{incierto} // el envío se pierde antes de llegar a ARCA
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.debePendiente(id, 1)
	// 1.ª consulta (antes de reenviar) responde; el reenvío es rechazado; la 2.ª consulta se cuelga.
	e := m.emisorColgante(&colgante{espia: m.esp, rechazar: true, consultarDesde: 2})
	if err := m.emitirAcotado(e, id); err == nil {
		t.Fatal("Emitir con la consulta posterior al rechazo colgada devolvió nil")
	}
	f := m.debePendiente(id, 1)
	if f.Intentos != 2 {
		t.Errorf("intentos = %d; quiero 2 (el incierto se escribe aunque venció el plazo)", f.Intentos)
	}
}

// RN-13 CP-10: el TA de WSAA entra en el plazo total. Con WSAA colgado y sin TA, Emitir corta en el plazo, no manda
// nada a ARCA y no bloquea al worker; el pedido sigue solo, el TA tardío se guarda y el próximo Emitir anda.
func TestEmitir_PlazoTotalCubreElTADeWSAA(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	liberar := make(chan struct{})
	t.Cleanup(func() {
		select {
		case <-liberar:
		default:
			close(liberar)
		}
	})
	m.WSAA.AlLlamar = func(dominio.Credencial) { <-liberar }
	e := m.emisorColgante(&colgante{espia: m.esp})
	if err := m.emitirAcotado(e, id); err == nil {
		t.Fatal("Emitir con WSAA colgado devolvió nil")
	}
	if f := m.fila(id); f.Estado != "PendienteCAE" || f.Numero.Valid {
		t.Errorf("fila = %+v; quiero PendienteCAE sin número", f)
	}
	if m.esp.nSolicitudes() != 0 {
		t.Error("se pidió CAE sin TA")
	}
	close(liberar)
	// El TA obtenido tarde se guarda (no se pierde por alreadyAuthenticated) y el candado se libera.
	for range 200 {
		if _, ok := m.guardado(); ok {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, ok := m.guardado(); !ok {
		t.Fatal("el TA tardío no se guardó")
	}
	m.debeEmitir(id)
	m.debeFacturada(id, 1)
	if m.WSAA.Llamadas() != 1 {
		t.Errorf("WSAA llamado %d veces; quiero 1", m.WSAA.Llamadas())
	}
}
