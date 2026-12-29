// RN-19 CP-10 RN-10 7.4 @PC-3 HU-08 (T-PC3-08, tanda 1): contingencia fiscal. Funciones puras: el reloj entra como parámetro.
package dominio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
)

func ba(t *testing.T, s string) time.Time {
	t.Helper()
	loc, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		t.Fatal(err)
	}
	v, err := time.ParseInLocation("2006-01-02 15:04:05", s, loc)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// RN-19 CP-10: la alerta salta a las 24 h exactas.
func TestMasDe24h(t *testing.T) {
	creado := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	casos := []struct {
		nombre string
		ahora  time.Time
		quiero bool
	}{
		{"23:59:59", creado.Add(24*time.Hour - time.Second), false},
		{"24:00:00", creado.Add(24 * time.Hour), true},
		{"24:00:01", creado.Add(24*time.Hour + time.Second), true},
		{"recién creado", creado, false},
		{"reloj atrasado", creado.Add(-time.Hour), false},
		{"creado con la hora adelantada un mes", creado.Add(-30 * 24 * time.Hour), true},
	}
	for _, c := range casos {
		if got := dominio.MasDe24h(creado, c.ahora); got != c.quiero {
			t.Errorf("%s: MasDe24h = %v; quiero %v", c.nombre, got, c.quiero)
		}
	}
	if dominio.AlertaPendienteCAE != 24*time.Hour || dominio.DiasLimiteCbte != 5 {
		t.Errorf("constantes = %v, %d; quiero 24h y 5 días", dominio.AlertaPendienteCAE, dominio.DiasLimiteCbte)
	}
}

// RN-19: ARCA no acepta más de 5 días corridos desde la fecha del comprobante (día de Buenos Aires).
func TestVencido(t *testing.T) {
	fecha := ba(t, "2026-12-01 10:00:00") // fecha de comprobante: 1/12
	casos := []struct {
		nombre string
		ahora  time.Time
		quiero bool
	}{
		{"mismo día", fecha, false},
		{"6/12 23:59:59 BA (02:59:59Z del 7)", time.Date(2026, 12, 7, 2, 59, 59, 0, time.UTC), false},
		{"7/12 00:00:00 BA (03:00Z)", time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC), true},
		{"mucho después", ba(t, "2026-12-20 09:00:00"), true},
	}
	for _, c := range casos {
		if got := dominio.CbteVencido(fecha, c.ahora); got != c.quiero {
			t.Errorf("%s: CbteVencido = %v; quiero %v", c.nombre, got, c.quiero)
		}
	}
	if dominio.CbteVencido(time.Time{}, ba(t, "2026-12-20 09:00:00")) {
		t.Error("sin fecha (comprobante sin número) no está vencido")
	}
}

// comprobante base del destrabe: Factura C N.º 8 del PV 3, $13.000, DNI 12345678, fecha 7/12.
func cbteDestrabe(numero int64) dominio.Comprobante {
	loc, _ := time.LoadLocation("America/Argentina/Buenos_Aires")
	return dominio.Comprobante{ID: 7, CUIT: cuitA, PuntoVenta: 3, TipoCbte: 11, Numero: numero,
		FechaCbte: time.Date(2026, 12, 7, 15, 0, 0, 0, loc), DocTipo: 96, DocNro: 12345678, MontoCentavos: 1300000,
		Estado: dominio.PendienteCAE, Intentos: 1}
}

func arcaIgual() dominio.ComprobanteARCA {
	return dominio.ComprobanteARCA{PtoVta: 3, CbteTipo: 11, Nro: 8, Resultado: "A", CAE: "74123456789012",
		ImpTotalCentavos: 1300000, DocTipo: 96, DocNro: 12345678, CbteFch: "20261207"}
}

// RN-10 7.4 ADR 0039: las 7 filas del destrabe, el conflicto, la precondición y la espera de 10 min.
func TestDecidirDestrabe(t *testing.T) {
	ahora := time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)
	viejo := ahora.Add(-25 * time.Hour) // creado hace más de 24 h
	base := func(num int64) dominio.EntradaDestrabe {
		return dominio.EntradaDestrabe{Comprobante: cbteDestrabe(num), PVActual: 3, Creado: viejo,
			UltimoIntento: ahora.Add(-time.Hour), Ahora: ahora}
	}
	con := func(e dominio.EntradaDestrabe, c dominio.ConsultaARCA) dominio.EntradaDestrabe {
		e.Consulta = &c
		return e
	}
	otroMonto := arcaIgual()
	otroMonto.ImpTotalCentavos = 1250000
	sinCAE := arcaIgual()
	sinCAE.CAE, sinCAE.Resultado = "", ""
	vencido := base(8) // fecha 7/12 + 5 → vencido desde el 13/12 BA
	vencido.Ahora = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	vencido.UltimoIntento = vencido.Ahora.Add(-time.Hour)
	pvOtro := base(8)
	pvOtro.PVActual = 4
	sinNumPV := base(0)
	sinNumPV.PVActual = 4
	conflicto := con(base(8), dominio.ConsultaARCA{Existe: true, ARCA: otroMonto})
	conflictoOk := conflicto
	conflictoOk.ConfirmarConflicto = true
	justo10 := conflictoOk
	justo10.UltimoIntento = ahora.Add(-10 * time.Minute)
	casi10 := conflictoOk
	casi10.UltimoIntento = ahora.Add(-10*time.Minute + time.Second) // 9:59
	noExisteN1 := con(base(8), dominio.ConsultaARCA{Ultimo: 7})
	noExisteN1Casi := noExisteN1
	noExisteN1Casi.UltimoIntento = ahora.Add(-10*time.Minute + time.Second)

	casos := []struct {
		nombre string
		e      dominio.EntradaDestrabe
		quiero dominio.ResultadoDestrabe
		err    *dominio.Error
	}{
		// fila 1: sin número, PV cambiado: nada en ARCA, se libera
		{"1 sin número, PV cambiado", sinNumPV, dominio.DestrabeLiberado, nil},
		// fila 2: sin número, mismo PV: evento nuevo sin llamar a ARCA
		{"2 sin número, mismo PV", base(0), dominio.DestrabeReencolado, nil},
		// fila 3: consulta fallida / existe sin CAE / no existe y último != N-1
		{"3a consulta falla", con(base(8), dominio.ConsultaARCA{Fallo: true}), 0, dominio.ErrConsultaFallida},
		{"3b existe sin CAE", con(base(8), dominio.ConsultaARCA{Existe: true, ARCA: sinCAE}), 0, dominio.ErrConsultaAmbigua},
		{"3c no existe y último 5", con(base(8), dominio.ConsultaARCA{Ultimo: 5}), 0, dominio.ErrConsultaAmbigua},
		{"3d no existe y último 8 (ya pasó)", con(base(8), dominio.ConsultaARCA{Ultimo: 8}), 0, dominio.ErrConsultaAmbigua},
		// fila 4: mismo contenido, adopta
		{"4 mismo contenido adopta", con(base(8), dominio.ConsultaARCA{Existe: true, ARCA: arcaIgual()}), dominio.DestrabeFacturado, nil},
		// fila 5: otro contenido: primer pedido muestra el conflicto; confirmado con 10 min libera
		{"5a conflicto sin confirmar", conflicto, 0, dominio.ErrConflictoARCA},
		{"5b conflicto confirmado a 10:00", justo10, dominio.DestrabeLiberado, nil},
		{"5c conflicto confirmado a 9:59", casi10, 0, dominio.ErrConsultaAmbigua},
		{"5d conflicto confirmado a 10:01", func() dominio.EntradaDestrabe {
			e := conflictoOk
			e.UltimoIntento = ahora.Add(-10*time.Minute - time.Second)
			return e
		}(), dominio.DestrabeLiberado, nil},
		// fila 6: no existe, último = N-1, mismo PV, no vencido: se reencola (no es liberar: sin espera)
		{"6 no existe, último N-1", noExisteN1, dominio.DestrabeReencolado, nil},
		{"6b reencolar no espera 10 min", func() dominio.EntradaDestrabe {
			e := noExisteN1
			e.UltimoIntento = ahora.Add(-time.Minute)
			return e
		}(), dominio.DestrabeReencolado, nil},
		// fila 7: no existe, último = N-1, vencido o PV cambiado: se libera el número
		{"7a vencido", con(vencido, dominio.ConsultaARCA{Ultimo: 7}), dominio.DestrabeLiberado, nil},
		{"7b PV cambiado", con(pvOtro, dominio.ConsultaARCA{Ultimo: 7}), dominio.DestrabeLiberado, nil},
		{"6c mismo PV y no vencido: reencola aunque falten segundos", noExisteN1Casi, dominio.DestrabeReencolado, nil}, // mismo PV y no vencido: sigue siendo fila 6
		{"7d vencido a 9:59 desde el último intento", func() dominio.EntradaDestrabe {
			e := con(vencido, dominio.ConsultaARCA{Ultimo: 7})
			e.UltimoIntento = e.Ahora.Add(-10*time.Minute + time.Second)
			return e
		}(), 0, dominio.ErrConsultaAmbigua},
		{"7e vencido a 10:00", func() dominio.EntradaDestrabe {
			e := con(vencido, dominio.ConsultaARCA{Ultimo: 7})
			e.UltimoIntento = e.Ahora.Add(-10 * time.Minute)
			return e
		}(), dominio.DestrabeLiberado, nil},
		// adoptar no libera ningún número: sin espera
		{"4b adopta aunque el último intento sea de hace 1 min", func() dominio.EntradaDestrabe {
			e := con(base(8), dominio.ConsultaARCA{Existe: true, ARCA: arcaIgual()})
			e.UltimoIntento = ahora.Add(-time.Minute)
			return e
		}(), dominio.DestrabeFacturado, nil},
	}
	for _, c := range casos {
		got, err := dominio.DecidirDestrabe(c.e)
		if c.err != nil {
			var de *dominio.Error
			if !errors.As(err, &de) || de.Codigo != c.err.Codigo {
				t.Errorf("%s: error = %v; quiero código %s", c.nombre, err, c.err.Codigo)
			}
			continue
		}
		if err != nil || got != c.quiero {
			t.Errorf("%s: = (%v, %v); quiero %v", c.nombre, got, err, c.quiero)
		}
	}
}

// 7.4: solo se destraba un PendienteCAE que está trabado, con más de 24 h o vencido (alternativas, no conjunción).
func TestDecidirDestrabe_Precondicion(t *testing.T) {
	ahora := time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)
	reciente := ahora.Add(-time.Hour)
	mk := func(mut func(*dominio.EntradaDestrabe)) dominio.EntradaDestrabe {
		e := dominio.EntradaDestrabe{Comprobante: cbteDestrabe(0), PVActual: 3, Creado: reciente,
			UltimoIntento: reciente, Ahora: ahora}
		mut(&e)
		return e
	}
	casos := []struct {
		nombre string
		e      dominio.EntradaDestrabe
		ok     bool
	}{
		{"reciente, no trabado, no vencido", mk(func(*dominio.EntradaDestrabe) {}), false},
		{"solo trabado", mk(func(e *dominio.EntradaDestrabe) { e.Trabado = true }), true},
		{"solo más de 24 h", mk(func(e *dominio.EntradaDestrabe) { e.Creado = ahora.Add(-24 * time.Hour) }), true},
		{"solo vencido", mk(func(e *dominio.EntradaDestrabe) {
			e.Comprobante.Numero = 8
			e.Comprobante.FechaCbte = time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
			e.Consulta = &dominio.ConsultaARCA{Ultimo: 7}
		}), true},
		{"trabado pero FacturadaCAE", mk(func(e *dominio.EntradaDestrabe) {
			e.Trabado = true
			e.Comprobante.Estado = dominio.FacturadaCAE
		}), false},
		{"trabado pero RechazadaARCA", mk(func(e *dominio.EntradaDestrabe) {
			e.Trabado = true
			e.Comprobante.Estado = dominio.RechazadaARCA
		}), false},
	}
	for _, c := range casos {
		_, err := dominio.DecidirDestrabe(c.e)
		var de *dominio.Error
		noTrabado := errors.As(err, &de) && de.Codigo == dominio.ErrNoTrabado.Codigo
		if c.ok && noTrabado || !c.ok && !noTrabado {
			t.Errorf("%s: error = %v; ok esperado = %v", c.nombre, err, c.ok)
		}
	}
}
