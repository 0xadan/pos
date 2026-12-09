// ADR 0029, ADR 0002, CP-06, RN-03 @PC-2: PagosMP falso, elegido por prefijo de
// token y manejado por reloj. T-PC2-05, tanda 2.
//
// Contrato (STUB en pagos.go):
//
//	func NuevosPagosMP(r reloj.Reloj) *PagosMP
//	(*PagosMP).BuscarPagos(ctx, token, dominio.FiltroPagos) ([]dominio.PagoMP, error)
//	(*PagosMP).Inyectar(p dominio.PagoMP) // aparece en toda búsqueda, con cualquier token válido
//	(*PagosMP).Llamadas(token) int        // también cuenta las que fallan
//
// "Hace 10 s" se mide desde la primera búsqueda con esa ventana (Desde) y ese token.
package falso_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"pos/backend/internal/pagos/adaptadores/falso"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

var _ dominio.PagosMP = (*falso.PagosMP)(nil)

func TestFalsoPagos_Prefijos(t *testing.T) {
	inicio := time.Date(2026, 12, 9, 15, 5, 0, 0, time.UTC)
	r := reloj.NuevoFalso(inicio)
	f := falso.NuevosPagosMP(r)
	ctx := t.Context()
	const monto = dinero13000
	filtro := dominio.FiltroPagos{Desde: inicio.Add(-3 * time.Minute), Hasta: inicio.Add(5 * time.Minute), MontoSimulado: monto}
	buscar := func(token registro.Secreto) []dominio.PagoMP {
		t.Helper()
		p, err := f.BuscarPagos(ctx, token, filtro)
		if err != nil {
			t.Fatalf("%s: %v", token, err)
		}
		return p
	}

	// Un "TEST-" cualquiera: nada a los 9 s, una transferencia a los 10 s.
	buscar("TEST-uno")
	buscar("TEST-transf-doble-1")
	buscar("TEST-transf-nada-1")
	r.Avanzar(9 * time.Second)
	if p := buscar("TEST-uno"); len(p) != 0 {
		t.Fatalf("a los 9 s = %+v", p)
	}
	r.Avanzar(time.Second)
	uno := buscar("TEST-uno")
	if len(uno) != 1 || uno[0].Monto != monto || !uno[0].Creado.Equal(inicio.Add(10*time.Second)) ||
		!dominio.EsTransferenciaCVU(uno[0], 100001) || len(uno[0].E2EID) != 22 || uno[0].ID == 0 {
		t.Fatalf("a los 10 s = %+v", uno)
	}
	if otra := buscar("TEST-uno"); len(otra) != 1 || otra[0] != uno[0] {
		t.Errorf("la misma transferencia cambió entre búsquedas: %+v y %+v", uno, otra)
	}
	if len(dominio.Candidatas(uno, monto, filtro.Desde, filtro.Hasta)) != 1 {
		t.Error("la transferencia simulada cae dentro de la ventana")
	}

	// CP-06: dos transferencias iguales.
	doble := buscar("TEST-transf-doble-1")
	if len(doble) != 2 || doble[0].ID == doble[1].ID || doble[0].E2EID == doble[1].E2EID ||
		doble[0].Monto != monto || doble[1].Monto != monto {
		t.Fatalf("doble = %+v", doble)
	}
	// Nunca simula nada.
	r.Avanzar(time.Hour)
	if p := buscar("TEST-transf-nada-1"); len(p) != 0 {
		t.Errorf("transf-nada = %+v", p)
	}

	// Errores como en órdenes.
	casos := []struct {
		token  registro.Secreto
		quiero error
		espera time.Duration
	}{
		{"TEST-qr-caido-1", dominio.ErrMPSinConexion, 0},
		{"TEST-qr-limite-1", dominio.ErrMPLimite, 0},
		{"TEST-qr-limite5-1", dominio.ErrMPLimite, 5 * time.Second},
		{"APP-otro", dominio.ErrMPTokenRechazado, 0},
	}
	for _, k := range casos {
		_, err := f.BuscarPagos(ctx, k.token, filtro)
		if !errors.Is(err, k.quiero) {
			t.Errorf("%s: err = %v; quiero %v", k.token, err, k.quiero)
		}
		if l, ok := errors.AsType[*dominio.LimiteMP](err); k.espera != 0 && (!ok || l.Espera != k.espera) {
			t.Errorf("%s: espera = %+v; quiero %v", k.token, l, k.espera)
		}
	}
	if f.Llamadas("TEST-qr-limite-1") != 1 || f.Llamadas("TEST-uno") != 4 || f.Llamadas("TEST-nunca") != 0 {
		t.Errorf("llamadas = %d, %d, %d", f.Llamadas("TEST-qr-limite-1"), f.Llamadas("TEST-uno"), f.Llamadas("TEST-nunca"))
	}

	// Inyectar: para pruebas que necesitan un pago exacto.
	inyectado := dominio.PagoMP{ID: 77, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer", MedioPago: "cvu",
		Operacion: "account_fund", Monto: monto, Creado: inicio}
	f.Inyectar(inyectado)
	encontrado := false
	for _, p := range buscar("TEST-transf-nada-1") {
		encontrado = encontrado || p.ID == 77
	}
	if !encontrado {
		t.Error("el pago inyectado no apareció")
	}
}

const dinero13000 = 1_300_000

// RF-80, RN-23 @PC-2: cuando MontoSimulado == 0, el token con "-recibidos"
// devuelve de forma determinista entrantes CVU, MP→MP, otros ingresos y
// salidas (descartables al clasificar), y "-corte" devuelve ErrMPSinConexion.
func TestFalsoPagos_CobrosRecibidos_RF80(t *testing.T) {
	inicio := time.Date(2026, 12, 9, 15, 5, 0, 0, time.UTC)
	r := reloj.NuevoFalso(inicio)
	f := falso.NuevosPagosMP(r)
	ctx := t.Context()
	filtro := dominio.FiltroPagos{Desde: inicio.Add(-time.Hour), Hasta: inicio}

	// Token con "-corte" simula caída de red.
	for _, tok := range []registro.Secreto{"TEST-corte-1", "TEST-recibidos-corte-1"} {
		if _, err := f.BuscarPagos(ctx, tok, filtro); !errors.Is(err, dominio.ErrMPSinConexion) {
			t.Errorf("%s: err = %v; quiero ErrMPSinConexion", tok, err)
		}
	}

	// Sin "-recibidos" y MontoSimulado == 0: no simula cobros recibidos.
	sinPrefijo, err := f.BuscarPagos(ctx, "TEST-normal", filtro)
	if err != nil || len(sinPrefijo) != 0 {
		t.Fatalf("TEST-normal con MontoSimulado=0 = %+v, %v; quiero vacío", sinPrefijo, err)
	}

	// Con "-recibidos" y MontoSimulado == 0: respuesta determinista con los 4 casos.
	p1, err := f.BuscarPagos(ctx, "TEST-recibidos-1", filtro)
	if err != nil {
		t.Fatalf("TEST-recibidos-1: %v", err)
	}
	p2, err := f.BuscarPagos(ctx, "TEST-recibidos-1", filtro)
	if err != nil {
		t.Fatalf("segunda llamada TEST-recibidos-1: %v", err)
	}
	if !reflect.DeepEqual(p1, p2) {
		t.Fatalf("respuesta no determinista:\n1: %+v\n2: %+v", p1, p2)
	}

	var cvu, envioMP, otro, salidas int
	for _, p := range p1 {
		if p.Creado.Before(filtro.Desde) || p.Creado.After(filtro.Hasta) {
			t.Errorf("pago %d fuera de ventana [%v, %v]: %v", p.ID, filtro.Desde, filtro.Hasta, p.Creado)
		}
		tipo, estado, ok := dominio.ClasificarPagoRecibido(p, 100001)
		if !ok {
			salidas++
			continue
		}
		switch {
		case tipo == dominio.TipoCobroTransferenciaCVU && estado == dominio.CobroRecibidoRecibido:
			cvu++
		case tipo == dominio.TipoCobroEnvioMP && estado == dominio.CobroRecibidoRecibido:
			envioMP++
		case tipo == dominio.TipoCobroOtroIngreso && estado == dominio.CobroRecibidoARevisar:
			otro++
		default:
			t.Errorf("clasificación inesperada: (%s, %s) para %+v", tipo, estado, p)
		}
	}
	if cvu == 0 || envioMP == 0 || otro == 0 || salidas == 0 {
		t.Errorf("faltan categorías en TEST-recibidos-1: cvu=%d, mp=%d, otro=%d, salidas=%d", cvu, envioMP, otro, salidas)
	}
}
