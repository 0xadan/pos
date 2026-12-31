package servicio

import (
	"context"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// Control de góndola (T-AND3-04, RF-96). Cada respuesta llega como una anotación del celular (RN-29): así no se repite y
// anda sin conexión. La etiqueta la manda el celular aparte, porque con conexión la imprime en el momento.

// maxParaControlar: lo que se alcanza a recorrer de una vez.
const maxParaControlar = 100

// FilaControl es una fila de CONTROL_GONDOLA.
type FilaControl struct {
	dominio.Anotacion
	UsuarioID    int64
	ControladoEn time.Time
	CreatedAt    time.Time
}

// anotarControlTx acepta también uno dado de baja después de mirarlo: es un registro de lo que se hizo.
func (s *Servicio) anotarControlTx(ctx context.Context, tx db.Ejecutor, a dominio.Anotacion, autor int64, cuando time.Time) error {
	if a.PrecioVisto <= 0 {
		return dominio.ErrControlSinPrecio
	}
	if _, err := s.repo.LeerProducto(ctx, tx, a.ProductoID); err != nil {
		return err
	}
	return s.repo.InsertarControl(ctx, tx, FilaControl{Anotacion: a, UsuarioID: autor, ControladoEn: cuando, CreatedAt: s.ahora()})
}

// ParaControlar da lo que hace más tiempo no se mira, primero lo que nunca se miró. rubroID 0 = todos.
func (s *Servicio) ParaControlar(ctx context.Context, rubroID int64) ([]dominio.ParaControlar, error) {
	return s.repo.ListarParaControlar(ctx, s.base.Lector(), rubroID, maxParaControlar)
}
