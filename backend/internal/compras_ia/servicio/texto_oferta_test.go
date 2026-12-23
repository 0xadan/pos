// RF-57 RN-24 T-PC6-22: «Proponer con IA»: texto con número inventado descartado, registro y cupo compartido.
package servicio_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
)

type ofertasFijas struct{}

func (ofertasFijas) OfertasParaTexto(context.Context, []int64) ([]dominio.OfertaParaTexto, error) {
	return []dominio.OfertaParaTexto{{Titulo: "Yerba", Productos: []string{"Yerba"}, Oferta: "$1.800", PrecioNormal: "$2.000", PrecioOferta: "$1.800"}}, nil
}

func TestProponerTextoOfertas(t *testing.T) {
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, func(d *servicio.DepsAsistente) {
		d.TextoOfertas = ofertasFijas{}
		d.Config.CupoDiario = 2
	})
	a.conv.Guion = []dominio.RespuestaTurno{{Texto: "Yerba a $1.500"}, {Texto: " Yerba a $1.800 "}}

	if _, err := a.svc.ProponerTextoOfertas(a.ctx, []int64{1}); !errors.Is(err, dominio.ErrTextoNumeroInventado) {
		t.Fatalf("inventado = %v", err)
	}
	r, err := a.svc.ProponerTextoOfertas(a.ctx, []int64{1})
	if err != nil || r.Texto != "Yerba a $1.800" || r.Usados != 2 || r.Total != 2 {
		t.Fatalf("texto = %+v (%v)", r, err)
	}
	if _, err := a.svc.ProponerTextoOfertas(a.ctx, []int64{1}); !errors.Is(err, dominio.ErrCupoAgotado) {
		t.Errorf("tercer pedido = %v; quiero cupo agotado", err)
	}
	if _, err := a.preguntar("ventas de hoy"); !errors.Is(err, dominio.ErrCupoAgotado) {
		t.Errorf("consulta = %v; el cupo es compartido", err)
	}
	if a.conv.Cuenta() != 2 {
		t.Errorf("llamadas = %d; no hay reintentos", a.conv.Cuenta())
	}
	for _, p := range a.conv.Pedidos() {
		if len(p.Herramientas) != 0 {
			t.Errorf("se mandaron funciones: %+v", p.Herramientas)
		}
	}
	var inventados, respondidos int
	if err := a.base.Lector().QueryRowContext(t.Context(), `SELECT sum(estado = 'NUMERO_INVENTADO' AND texto IS NULL),
		sum(estado = 'RESPONDIDO') FROM asistente_texto_pedido`).Scan(&inventados, &respondidos); err != nil || inventados != 1 || respondidos != 1 {
		t.Errorf("registro = %d inventados, %d respondidos (%v)", inventados, respondidos, err)
	}
}

// Cancelar y el plazo vencido no son «sin conexión», y el registro no miente.
func TestProponerTextoOfertas_Cortes(t *testing.T) {
	for _, caso := range []struct {
		nombre   string
		plazo    time.Duration
		cancelar bool
		quiero   error
	}{
		{"cancelado", 5 * time.Second, true, dominio.ErrTextoCancelado},
		{"plazo", 50 * time.Millisecond, false, dominio.ErrTextoPlazo},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr("contar", nil)}, func(d *servicio.DepsAsistente) {
				d.TextoOfertas = ofertasFijas{}
				d.Plazo = caso.plazo
			})
			a.conv.Responder = func(ctx context.Context, _ dominio.PedidoTurno) (dominio.RespuestaTurno, error) {
				if caso.cancelar {
					if err := a.svc.Cancelar(a.ctx); err != nil {
						t.Error(err)
					}
				}
				<-ctx.Done()
				return dominio.RespuestaTurno{}, dominio.ErrLLMNoDisponible
			}
			if _, err := a.svc.ProponerTextoOfertas(a.ctx, []int64{1}); !errors.Is(err, caso.quiero) {
				t.Fatalf("err = %v; quiero %v", err, caso.quiero)
			}
			var estado string
			if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT estado FROM asistente_texto_pedido").Scan(&estado); err != nil || estado == "SIN_CONEXION" {
				t.Errorf("estado = %q (%v)", estado, err)
			}
		})
	}
}
