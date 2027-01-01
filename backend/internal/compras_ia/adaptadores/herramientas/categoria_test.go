// RN-30 RF-14 T-NUE-159: el asistente no arma ofertas por categoría: su lista de tipos es cerrada.
package herramientas_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/herramientas"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/reloj"
)

func TestProponerOferta_NoArmaCategoria_RN30(t *testing.T) {
	hs := herramientas.Todas(herramientas.Dependencias{
		Reloj: reloj.NuevoFalso(ahora), OfertasBorrador: ofertasQueFallan{errors.New("no tenía que llegar a ofertas")},
	})
	dia := ahora.Add(24 * time.Hour).Format(time.DateOnly)
	for _, h := range hs {
		if h.Declaracion().Nombre != dominio.FuncProponerOferta {
			continue
		}
		args, err := dominio.ValidarArgumentos(h.Declaracion(), map[string]any{"titulo": "Lácteos", "tipo": "CATEGORIA",
			"producto_ids": []any{int64(1)}, "precio_centavos": int64(90000), "desde": dia, "hasta": dia})
		if err != nil {
			t.Fatal(err)
		}
		borrador, ok := h.(interface {
			EjecutarBorrador(context.Context, dominio.Argumentos, servicio.PasoEnCurso) (dominio.Resultado, error)
		})
		if !ok {
			t.Fatal("proponer_oferta no es de borrador")
		}
		_, err = borrador.EjecutarBorrador(t.Context(), args, servicio.PasoEnCurso{})
		if !errors.Is(err, dominio.ErrArgumentosInvalidos) ||
			!strings.Contains(err.Error(), "el tipo tiene que ser PRECIO, CANTIDAD o COMBO") {
			t.Errorf("err = %v", err)
		}
		return
	}
	t.Fatal("no está proponer_oferta")
}
