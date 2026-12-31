package servicio

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/solicitud"
)

// Anotar sin conexión (T-AND2-05, RN-29, CP-114, CP-115, ADR 0151). El celular manda juntas las anotaciones que guardó.
// Cada una se aplica en su propia transacción, con su clave: repetir el envío no la aplica de nuevo y una rechazada no
// frena a las demás.

// MaxAnotaciones es el tope de un envío.
const MaxAnotaciones = 50

// antiguedadMaxima: más vieja que esto, la hora se toma como un reloj mal puesto.
const antiguedadMaxima = 180 * 24 * time.Hour

// FilaAnotacion es una fila de ANOTACION_CELULAR.
type FilaAnotacion struct {
	Clave         string
	Tipo          dominio.TipoAnotacion
	Huella        string
	UsuarioID     int64
	SubidaPor     int64
	DispositivoID int64
	AnotadaEn     time.Time
	CreatedAt     time.Time
}

// CrearNotaTx deja una nota del turno dentro de la transacción. Un texto que no sirve vuelve como *dominio.Error.
type CrearNotaTx func(ctx context.Context, tx db.Ejecutor, texto string, cuando time.Time) error

// ConNotasTurno fija cómo se guarda una nota del turno (vive en contabilidad).
func (s *Servicio) ConNotasTurno(f CrearNotaTx) { s.crearNota = f }

// SubirAnotaciones aplica las que guardó el celular, en orden, y dice qué pasó con cada una. Los errores internos van
// aparte, para el log: en la respuesta esa anotación es AnotacionFallo.
func (s *Servicio) SubirAnotaciones(ctx context.Context, as []dominio.Anotacion) (rs []dominio.ResultadoAnotacion, internos error, err error) {
	if len(as) == 0 || len(as) > MaxAnotaciones {
		return nil, nil, dominio.DatosInvalidos(fmt.Sprintf("Se suben de 1 a %d anotaciones por vez.", MaxAnotaciones))
	}
	rs = make([]dominio.ResultadoAnotacion, 0, len(as))
	for _, a := range as {
		r := dominio.ResultadoAnotacion{Clave: a.Clave}
		nueva, err := s.aplicarAnotacion(ctx, a)
		if e, ok := errors.AsType[*dominio.Error](err); ok {
			r.Estado, r.Motivo = dominio.AnotacionRechazada, e.Mensaje
		} else if err != nil {
			r.Estado = dominio.AnotacionFallo
			internos = errors.Join(internos, fmt.Errorf("anotación %s: %w", a.Tipo, err))
		} else if nueva {
			r.Estado = dominio.AnotacionAplicada
		} else {
			r.Estado = dominio.AnotacionRepetida
		}
		rs = append(rs, r)
	}
	return rs, internos, nil
}

func (s *Servicio) aplicarAnotacion(ctx context.Context, a dominio.Anotacion) (nueva bool, err error) {
	if err := anotacionValida(ctx, a); err != nil {
		return false, err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		nueva, err = s.conClaveTx(ctx, tx, a, huellaAnotacion(a), func(autor int64, cuando time.Time) error {
			return s.efectoAnotacion(ctx, tx, a, autor, cuando)
		})
		return err
	})
	return nueva && err == nil, err
}

// anotacionValida mira lo que no depende de la base.
func anotacionValida(ctx context.Context, a dominio.Anotacion) error {
	if !solicitud.ClaveValida(a.Clave) {
		return dominio.DatosInvalidos("La clave de la anotación no es válida.")
	}
	if a.Hora.IsZero() {
		return dominio.DatosInvalidos("Falta la hora de la anotación.")
	}
	return puedeSubir(ctx, a.Tipo)
}

// conClaveTx hace el efecto y registra la clave, todo en la transacción. Si la clave ya estaba con los mismos datos, no
// hace nada y nueva es false.
func (s *Servicio) conClaveTx(ctx context.Context, tx db.Ejecutor, a dominio.Anotacion, huella string, efecto func(autor int64, cuando time.Time) error) (nueva bool, err error) {
	previa, hay, err := s.repo.LeerAnotacion(ctx, tx, a.Clave)
	if err != nil {
		return false, err
	}
	if hay {
		if previa.Huella != huella {
			return false, dominio.ErrClaveRepetida
		}
		return false, nil
	}
	sube, err := s.actor(ctx, tx)
	if err != nil {
		return false, err
	}
	autor := sube.UsuarioID
	if a.UsuarioID > 0 {
		rol, err := s.repo.RolDeUsuario(ctx, tx, a.UsuarioID)
		if err != nil {
			return false, err
		}
		if puedeFirmar(ctx, a.Tipo, rol) {
			autor = a.UsuarioID
		}
	}
	ahora := s.ahora()
	// Un reloj mal puesto no puede fechar algo en el futuro ni años atrás.
	cuando := a.Hora.UTC().Truncate(time.Millisecond)
	if cuando.After(ahora) || ahora.Sub(cuando) > antiguedadMaxima {
		cuando = ahora
	}
	if err := efecto(autor, cuando); err != nil {
		return false, err
	}
	return true, s.repo.InsertarAnotacion(ctx, tx, FilaAnotacion{Clave: a.Clave, Tipo: a.Tipo, Huella: huella, UsuarioID: autor,
		SubidaPor: sube.UsuarioID, DispositivoID: sube.DispositivoID, AnotadaEn: cuando, CreatedAt: ahora})
}

// puedeFirmar dice si queda a nombre de quien informa el celular, que la PC no puede comprobar. Una nota la leen todos:
// nadie deja una como si fuera el Dueño, y el Encargado no deja ninguna (RN-30). Si no, queda a nombre de quien la sube.
func puedeFirmar(ctx context.Context, tipo dominio.TipoAnotacion, rol string) bool {
	if tipo.DeCompra() {
		return false // la sube la misma persona a la que se la mandaron
	}
	if tipo != dominio.AnotacionNota {
		return rol != ""
	}
	op, _ := operador.De(ctx)
	return rol == operador.RolCajero || (rol == operador.RolDueno && op.Rol == operador.RolDueno)
}

// puedeSubir: un costo visto (RN-24, RN-30) y una foto (RF-56) son del Dueño, y las notas del turno no son del Encargado.
func puedeSubir(ctx context.Context, tipo dominio.TipoAnotacion) error {
	op, _ := operador.De(ctx)
	dueno := op.Rol == operador.RolDueno && op.DuenoVerificado
	switch {
	case tipo == dominio.AnotacionCostoVisto && !dueno:
		return dominio.ErrAnotacionSoloDueno
	case tipo == dominio.AnotacionFoto && !dueno:
		return dominio.ErrFotoSoloDueno
	case tipo == dominio.AnotacionNota && op.Rol != operador.RolDueno && op.Rol != operador.RolCajero:
		return dominio.ErrAnotacionNoEncargado
	}
	return nil
}

func (s *Servicio) efectoAnotacion(ctx context.Context, tx db.Ejecutor, a dominio.Anotacion, autor int64, cuando time.Time) error {
	switch a.Tipo {
	case dominio.AnotacionFaltante:
		return s.faltanteDeAntesTx(ctx, tx, a.ProductoID, autor, cmp.Or(a.Nivel, dominio.NivelAcabado), cuando)
	case dominio.AnotacionRespuesta:
		return s.responderCompraTx(ctx, tx, a, cuando)
	case dominio.AnotacionTerminada:
		return s.terminarCompraTx(ctx, tx, a, cuando)
	case dominio.AnotacionEtiqueta:
		_, err := s.pedirEtiquetaTx(ctx, tx, a.ProductoID)
		return err
	case dominio.AnotacionControl:
		return s.anotarControlTx(ctx, tx, a, autor, cuando)
	case dominio.AnotacionCostoVisto:
		p, err := pedidoCostoVisto(CostoVisto{ClaveSolicitud: a.Clave, ProveedorID: a.ProveedorID, ProductoID: a.ProductoID,
			UnidadesPorPack: a.UnidadesPorPack, PrecioPack: a.PrecioPack})
		if err != nil {
			return err
		}
		p.vistoEn = cuando
		// La misma clave que usó el envío directo que se cortó: si aquel entró, esto no lo repite.
		_, _, err = s.guardarCargaTx(ctx, tx, p, hashPedidoLista(p))
		return err
	case dominio.AnotacionNota:
		if s.crearNota == nil {
			return errors.New("faltan las notas del turno")
		}
		op, _ := operador.De(ctx)
		op.UsuarioID = autor
		return s.crearNota(operador.Con(ctx, op), tx, a.Texto, cuando)
	}
	return dominio.ErrAnotacionTipo
}

// huellaAnotacion cubre todo lo que manda el celular. Lo que se sumó después de la primera versión va al final y solo si
// viene, así las claves de antes siguen valiendo.
func huellaAnotacion(a dominio.Anotacion) string {
	b := fmt.Appendf(nil, "anotacion-v1|%s|%s|%d|%d|%d|%d|%d|%q", a.Tipo, db.Fecha(a.Hora), a.UsuarioID, a.ProductoID,
		a.ProveedorID, a.UnidadesPorPack, a.PrecioPack, a.Texto)
	if a.Nivel != "" {
		b = fmt.Appendf(b, "|nivel %s", a.Nivel)
	}
	if a.Tipo == dominio.AnotacionControl {
		b = fmt.Appendf(b, "|control %t|%d", a.Coincide, a.PrecioVisto)
	}
	if a.Tipo.DeCompra() {
		b = fmt.Appendf(b, "|compra %d|%d|%s|%d|%d|%d|%d|%d", a.PedidoID, a.ItemID, a.Compra.Resultado, a.Compra.Cantidad,
			a.Compra.UnidadesPorBulto, a.Compra.PrecioBulto, a.Compra.ReemplazoID, a.Gastado)
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
