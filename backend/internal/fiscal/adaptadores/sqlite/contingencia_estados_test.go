// RN-19 7.4 ADR-0045 ADR-0039 @PC-3 (T-PC3-08): las escrituras de contingencia exigen el estado esperado y, si falta,
// no tocan la fila.
package sqlite_test

import (
	"errors"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/db"
)

func estadoDe(t *testing.T, e *fiscaltest.Entorno, id int64) (estado string, cae *string) {
	t.Helper()
	if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT estado, cae FROM comprobante_fiscal WHERE id = ?`, id).Scan(&estado, &cae); err != nil {
		t.Fatal(err)
	}
	return estado, cae
}

// 7.4: Descartar y VolverAPendiente solo valen sobre RechazadaARCA; sobre Descartado o FacturadaCAE dan ErrNoRechazado.
func TestContingenciaRepo_SoloRechazadoSePuedeDescartarOReencolar(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	desc := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 100_000})
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, desc)
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE id = ?`, desc)
	fac := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 100_000})
	e.Facturar(fac, 1)
	r := &dominio.Receptor{DocTipo: 96, DocNro: "30123456", CondicionIVA: 5}
	for _, c := range []struct {
		nombre string
		id     int64
		quiero string
	}{{"Descartado", desc, "Descartado"}, {"FacturadaCAE", fac, "FacturadaCAE"}} {
		accs := map[string]func(tx db.Ejecutor) error{
			"Descartar": func(tx db.Ejecutor) error { return e.Repo.Descartar(t.Context(), tx, c.id, e.Reloj.Ahora()) },
			"VolverAPendiente": func(tx db.Ejecutor) error {
				return e.Repo.VolverAPendiente(t.Context(), tx, c.id, nil, e.Reloj.Ahora())
			},
			"VolverAPendiente(corregido)": func(tx db.Ejecutor) error { return e.Repo.VolverAPendiente(t.Context(), tx, c.id, r, e.Reloj.Ahora()) },
		}
		for n, f := range accs {
			if err := e.Base.EnTransaccion(t.Context(), f); !errors.Is(err, dominio.ErrNoRechazado) {
				t.Errorf("%s sobre %s = %v; quiero ErrNoRechazado", n, c.nombre, err)
			}
			if got, _ := estadoDe(t, e, c.id); got != c.quiero {
				t.Errorf("%s sobre %s dejó el estado en %s; quiero %s", n, c.nombre, got, c.quiero)
			}
		}
	}
}

// M4 (equivalente): `AND cae IS NULL` de LiberarNumero no se puede probar. Un PendienteCAE con CAE no existe: el CHECK
// de 0019 (estado en FacturadaCAE/ConNCParcial/AnuladaConNC <=> cae no nulo) lo impide, y sobre un comprobante ya
// facturado LiberarNumero igual falla por `estado = 'PendienteCAE'` (ADR 0039).
