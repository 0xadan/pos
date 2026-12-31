// RF-82, RN-24, T-NUE-156: nombres con números largos y fiado con pocos deudores.
package herramientas_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/compras_ia/adaptadores/herramientas"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	condominio "pos/backend/internal/contabilidad/dominio"
	pagdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/dinero"
)

const conTelefono = "Juancho 11 5555-4444"

func TestNombres_SinNumerosLargos(t *testing.T) {
	e := nuevoEntorno()
	for i := range e.cmp.provs {
		e.cmp.provs[i].Nombre = conTelefono
	}
	e.dep.Cobros = fakeCobros{[]pagdominio.CobroRecibido{{ID: 1, CuentaNombre: conTelefono, Monto: 100, FechaPago: ahora}}}
	for nombre, args := range map[string]map[string]any{
		dominio.HerrComprasResumen:  rangoSemana,
		dominio.HerrCompararCostos:  {"producto_id": int64(10)},
		dominio.HerrCobrosRecibidos: rangoSemana,
	} {
		_, js := ejecutar(t, e, nombre, args)
		if strings.Contains(js, "5555") || !strings.Contains(js, "Juancho …") {
			t.Errorf("%s: %s", nombre, js)
		}
	}
}

type reposicionConTelefono struct {
	pedido *int64
}

func (reposicionConTelefono) Proveedores(context.Context, bool) ([]catdominio.Proveedor, error) {
	return []catdominio.Proveedor{{ID: 7, DatosProveedor: catdominio.DatosProveedor{Nombre: conTelefono}}}, nil
}

func (reposicionConTelefono) Reposicion(context.Context, int, int64) (catdominio.Reposicion, error) {
	return catdominio.Reposicion{Grupos: []catdominio.GrupoReposicion{{ProveedorID: 7, ProveedorNombre: conTelefono,
		Items: []catdominio.ItemReposicion{{ProductoID: 1, Nombre: "Yerba", CantidadSugerida: 2000}}}}}, nil
}

func (r reposicionConTelefono) CrearPedidoAsistente(_ context.Context, d catdominio.DatosPedido, _ catservicio.RegistrarPedidoAsistente) (catservicio.PedidoVista, bool, error) {
	*r.pedido = d.ProveedorID
	return catservicio.PedidoVista{Pedido: catdominio.Pedido{ID: 3, ProveedorNombre: conTelefono}}, false, nil
}

// El modelo solo conoce el nombre tapado: con ese nombre el pedido se tiene que poder armar.
func TestArmarReposicion_EncuentraElNombreTapado(t *testing.T) {
	for _, pedido := range []string{"Juancho …", "juancho …", conTelefono} {
		var proveedor int64
		e := nuevoEntorno()
		e.dep.Reposiciones = reposicionConTelefono{pedido: &proveedor}
		var h interface {
			EjecutarBorrador(context.Context, dominio.Argumentos, servicio.PasoEnCurso) (dominio.Resultado, error)
		}
		for _, x := range herramientas.Todas(e.dep) {
			if x.Declaracion().Nombre == dominio.FuncArmarReposicion {
				h = x.(interface {
					EjecutarBorrador(context.Context, dominio.Argumentos, servicio.PasoEnCurso) (dominio.Resultado, error)
				})
				va, err := dominio.ValidarArgumentos(x.Declaracion(), map[string]any{"proveedor": pedido})
				if err != nil {
					t.Fatal(err)
				}
				res, err := h.EjecutarBorrador(t.Context(), va, servicio.PasoEnCurso{})
				js, _ := json.Marshal(res.Datos)
				if err != nil || proveedor != 7 || strings.Contains(string(js), "5555") {
					t.Errorf("%q: proveedor %d, %v, %s", pedido, proveedor, err, js)
				}
			}
		}
	}
}

// deuda arma un cliente por sus tramos (0 a 30, 31 a 60, más de 60) y lo vencido.
func deuda(t30, t60, mas, vencido dinero.Centavos) condominio.Deudor {
	return condominio.Deudor{Cliente: condominio.Cliente{Nombre: "Juan", SaldoCentavos: t30 + t60 + mas,
		Antiguedad: condominio.Antiguedad{Tramo0a30Centavos: t30, Tramo31a60Centavos: t60, TramoMas60Centavos: mas, VencidoCentavos: vencido}}}
}

func veces(n int, d condominio.Deudor) []condominio.Deudor {
	out := make([]condominio.Deudor, n)
	for i := range out {
		out[i] = d
	}
	return out
}

func TestFiadoTotales_NoDejaDeducirUnSaldo(t *testing.T) {
	nuevo, viejo := deuda(100, 0, 0, 0), deuda(0, 0, 100, 100)
	tramos := []string{"de_0_a_30_dias", "de_31_a_60_dias", "mas_de_60_dias"}
	todo := append([]string{"clientes_con_deuda", "deuda_total", "clientes_con_deuda_vencida", "deuda_vencida"}, tramos...)
	soloTotal := []string{"aviso", "clientes_con_deuda", "clientes_con_deuda_vencida", "deuda_total"}
	casos := []struct {
		nombre string
		ds     []condominio.Deudor
		quiero []string
	}{
		{"sin deudores", nil, []string{"aviso", "muy_pocos_clientes"}},
		{"uno solo", veces(1, nuevo), []string{"aviso", "muy_pocos_clientes"}},
		{"dos", veces(2, viejo), []string{"aviso", "muy_pocos_clientes"}},
		{"nada vencido", veces(3, nuevo), todo},
		{"todo en grupos de tres", append(veces(3, nuevo), veces(3, viejo)...), todo},
		{"un solo vencido", append(veces(4, nuevo), viejo), soloTotal},
		{"un solo sin vencer", append(veces(4, viejo), nuevo), soloTotal},
		{"un tramo de uno solo", append(append(veces(3, nuevo), veces(3, viejo)...), deuda(0, 100, 0, 100)),
			[]string{"aviso", "clientes_con_deuda", "clientes_con_deuda_vencida", "deuda_total", "deuda_vencida"}},
		// Plazo de menos de 30 días: vencido − más de 60 daría lo vencido del único cliente del primer tramo.
		{"vencido dentro del primer tramo", append(append(veces(2, nuevo), deuda(100, 0, 0, 40)), veces(3, viejo)...),
			[]string{"aviso", "clientes_con_deuda", "clientes_con_deuda_vencida", "deuda_total", "deuda_vencida"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno()
			e.dep.Deudores = fakeDeudores{c.ds}
			_, js := ejecutar(t, e, dominio.HerrFiadoTotales, map[string]any{})
			var m map[string]any
			if err := json.Unmarshal([]byte(js), &m); err != nil {
				t.Fatal(err)
			}
			if len(m) != len(c.quiero) {
				t.Errorf("claves de más o de menos: %s", js)
			}
			for _, k := range c.quiero {
				if _, ok := m[k]; !ok {
					t.Errorf("falta %s: %s", k, js)
				}
			}
		})
	}
}
