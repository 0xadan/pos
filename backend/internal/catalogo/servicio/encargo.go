package servicio

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

// Compra encargada (T-AND2-03, RF-78, RF-94, RN-27, ADR 0152). El Dueño manda un pedido al celular de quien compra; esa
// persona responde cada renglón, también sin conexión. No cambia costos, precios, stock ni la caja.

// AccionPedidoEncargado: el Dueño mandó un pedido a quien compra (RN-21).
const AccionPedidoEncargado = "PEDIDO_ENCARGADO"

// MaxFotoEncargo es el tope de una foto de boleta: el mismo de leerla con la IA.
const MaxFotoEncargo = 10 << 20

// Comprador es alguien a quien se le puede mandar una compra.
type Comprador struct {
	ID     int64
	Nombre string
	Rol    string
}

// FilaEncargo es una fila de PEDIDO_ENCARGO.
type FilaEncargo struct {
	dominio.DatosEncargo // ConCostos queda en el pedido
	PedidoID             int64
	MandadoPor           int64
	DispositivoID        int64
	Clave                string
	Huella               string
	CreatedAt            time.Time
}

// RepositorioEncargo es la parte del repositorio que usa la compra encargada.
type RepositorioEncargo interface {
	// Compradores: el Dueño y los Cajeros activos con «Hace las compras» (RF-94).
	Compradores(ctx context.Context, q db.Ejecutor) ([]Comprador, error)
	// UltimoEncargo trae lo elegido la última vez; false si nunca se mandó una compra.
	UltimoEncargo(ctx context.Context, q db.Ejecutor) (dominio.DatosEncargo, bool, error)
	EncargoDeClave(ctx context.Context, q db.Ejecutor, clave string) (pedidoID int64, huella string, hay bool, err error)
	InsertarEncargo(ctx context.Context, q db.Ejecutor, f FilaEncargo) error
	// FijarMotivo completa el motivo de un renglón de un borrador que no lo tiene.
	FijarMotivo(ctx context.Context, q db.Ejecutor, itemID int64, m dominio.MotivoPedido) error
	// LeerEncargo trae todo, con la respuesta que vale de cada renglón; dominio.ErrCompraNoExiste si no se encargó.
	LeerEncargo(ctx context.Context, q db.Ejecutor, pedidoID int64) (dominio.Encargo, error)
	// EncargosPendientes: pedidos ENVIADO de esa persona sin terminar, del más viejo al más nuevo.
	EncargosPendientes(ctx context.Context, q db.Ejecutor, compradorID int64) ([]int64, error)
	InsertarRespuesta(ctx context.Context, q db.Ejecutor, pedidoID, itemID, usuarioID int64, r dominio.RespuestaCompra, ahora time.Time) error
	InsertarCierreEncargo(ctx context.Context, q db.Ejecutor, pedidoID, usuarioID int64, c dominio.CierreEncargo, ahora time.Time) error
	InsertarFotoEncargo(ctx context.Context, q db.Ejecutor, f dominio.FotoEncargo, usuarioID int64) error
	LeerFotoEncargo(ctx context.Context, q db.Ejecutor, pedidoID, fotoID int64) (dominio.FotoEncargo, error)
	// UltimasCompras es la fecha (AAAA-MM-DD) de la última compra sin anular a cada proveedor que tiene.
	UltimasCompras(ctx context.Context, q db.Ejecutor) (map[int64]string, error)
	// UltimaCompraAProveedor es la de uno; vacía si no hay.
	UltimaCompraAProveedor(ctx context.Context, q db.Ejecutor, proveedorID int64) (string, error)
}

// FijarArchivosBoletas fija la carpeta de las fotos de boletas que manda quien compra.
func (s *Servicio) FijarArchivosBoletas(a ArchivosFoto) { s.fotosEncargo = a }

// OpcionesEncargo son quiénes pueden comprar y lo elegido la última vez (nil si es la primera).
func (s *Servicio) OpcionesEncargo(ctx context.Context) ([]Comprador, *dominio.DatosEncargo, error) {
	q := s.base.Lector()
	cs, err := s.repo.Compradores(ctx, q)
	if err != nil {
		return nil, nil, err
	}
	d, hay, err := s.repo.UltimoEncargo(ctx, q)
	if err != nil || !hay {
		return cs, nil, err
	}
	return cs, &d, nil
}

func (s *Servicio) haceCompras(ctx context.Context, q db.Ejecutor, usuarioID int64) (bool, error) {
	cs, err := s.repo.Compradores(ctx, q)
	for _, c := range cs {
		if c.ID == usuarioID {
			return true, err
		}
	}
	return false, err
}

// EncargarPedido envía un borrador al celular de quien compra. La misma clave con los mismos datos devuelve el que ya
// estaba (nuevo = false).
func (s *Servicio) EncargarPedido(ctx context.Context, id int64, d dominio.DatosEncargo, clave string) (e dominio.Encargo, nuevo bool, err error) {
	if err := claveCelularValida(clave); err != nil {
		return e, false, err
	}
	if err := dominio.ValidarEncargo(d); err != nil {
		return e, false, err
	}
	huella, err := huellaCelular("encargo", id, d)
	if err != nil {
		return e, false, err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		nuevo = false
		act, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		previo, laPrevia, hay, err := s.repo.EncargoDeClave(ctx, tx, clave)
		if err != nil {
			return err
		}
		if hay {
			if laPrevia != huella {
				return dominio.ErrEncargoRepetido
			}
			e, err = s.repo.LeerEncargo(ctx, tx, previo)
			return err
		}
		if puede, err := s.haceCompras(ctx, tx, d.CompradorID); err != nil {
			return err
		} else if !puede {
			return dominio.ErrNoPuedeComprar
		}
		p, texto, total, err := s.listoParaEnviar(ctx, tx, id, &d.ConCostos)
		if err != nil {
			return err
		}
		if err := s.completarMotivos(ctx, tx, p); err != nil {
			return err
		}
		ahora := s.ahora()
		// Sin medio, contacto ni fecha de llegada: no se le mandó al proveedor.
		if ok, err := s.repo.MarcarEnviado(ctx, tx, id, act.UsuarioID, d.ConCostos, texto, DatosEnvio{Total: total}, ahora); err != nil {
			return err
		} else if !ok {
			return dominio.ErrPedidoYaEnviado
		}
		if err := s.repo.InsertarEncargo(ctx, tx, FilaEncargo{DatosEncargo: d, PedidoID: id, MandadoPor: act.UsuarioID,
			DispositivoID: act.DispositivoID, Clave: clave, Huella: huella, CreatedAt: ahora}); err != nil {
			return err
		}
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: act.UsuarioID, DispositivoID: act.DispositivoID,
			Accion: AccionPedidoEncargado, Entidad: "pedido_proveedor", EntidadID: &id,
			Detalle: map[string]any{"comprador_id": d.CompradorID, "tope_centavos": d.Tope, "efectivo_centavos": d.Efectivo,
				"consultar_desde_pb": d.ConsultarDesde, "incluye_costos": d.ConCostos, "renglones": len(p.Items)}}); err != nil {
			return err
		}
		nuevo = true
		e, err = s.repo.LeerEncargo(ctx, tx, id)
		return err
	})
	return e, nuevo && err == nil, err
}

// completarMotivos le pone el suyo a lo que se agregó a mano y alguien había anotado.
func (s *Servicio) completarMotivos(ctx context.Context, tx db.Ejecutor, p dominio.Pedido) error {
	fs, err := s.repo.ListarFaltantes(ctx, tx, 0, s.ahora())
	if err != nil {
		return err
	}
	for _, it := range p.Items {
		for _, f := range fs {
			if it.Motivo == "" && f.ProductoID == it.ProductoID {
				if err := s.repo.FijarMotivo(ctx, tx, it.ID, f.Nivel.Motivo()); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// Encargo es la compra encargada, para el Dueño.
func (s *Servicio) Encargo(ctx context.Context, pedidoID int64) (dominio.Encargo, error) {
	return s.repo.LeerEncargo(ctx, s.base.Lector(), pedidoID)
}

// MisCompras son las que le mandaron a quien opera y no terminó (CP-107). Sin el permiso, sin_permiso.
func (s *Servicio) MisCompras(ctx context.Context) ([]dominio.Encargo, error) {
	q := s.base.Lector()
	yo, err := s.soyComprador(ctx, q)
	if err != nil {
		return nil, err
	}
	ids, err := s.repo.EncargosPendientes(ctx, q, yo)
	if err != nil {
		return nil, err
	}
	out := make([]dominio.Encargo, 0, len(ids))
	for _, id := range ids {
		e, err := s.repo.LeerEncargo(ctx, q, id)
		if err != nil {
			return nil, err
		}
		out = append(out, sinCostosDe(e))
	}
	return out, nil
}

// sinCostosDe saca el último costo si el pedido va «sin costos».
func sinCostosDe(e dominio.Encargo) dominio.Encargo {
	if !e.ConCostos {
		for i := range e.Renglones {
			e.Renglones[i].UltimoCosto = nil
		}
	}
	return e
}

func (s *Servicio) soyComprador(ctx context.Context, q db.Ejecutor) (int64, error) {
	yo := operador.ID(ctx, 0)
	if puede, err := s.haceCompras(ctx, q, yo); err != nil {
		return 0, err
	} else if yo == 0 || !puede {
		return 0, dominio.ErrSinPermisoCompras
	}
	return yo, nil
}

// miCompra lee una compra que le mandaron a quien opera.
func (s *Servicio) miCompra(ctx context.Context, q db.Ejecutor, pedidoID int64) (dominio.Encargo, int64, error) {
	yo, err := s.soyComprador(ctx, q)
	if err != nil {
		return dominio.Encargo{}, 0, err
	}
	e, err := s.repo.LeerEncargo(ctx, q, pedidoID)
	switch {
	case err != nil:
		return e, 0, err
	case e.CompradorID != yo:
		return dominio.Encargo{}, 0, dominio.ErrCompraDeOtro
	case e.Estado == dominio.PedidoAnulado:
		return e, 0, dominio.ErrEncargoAnulado
	}
	return e, yo, nil
}

// responderCompraTx guarda la respuesta de un renglón. Una de antes de terminar entra aunque llegue después.
func (s *Servicio) responderCompraTx(ctx context.Context, tx db.Ejecutor, a dominio.Anotacion, cuando time.Time) error {
	e, yo, err := s.miCompra(ctx, tx, a.PedidoID)
	if err != nil {
		return err
	}
	if e.Cierre != nil && cuando.After(e.Cierre.AnotadaEn) {
		return dominio.ErrCompraTerminada
	}
	r := a.Compra
	r.AnotadaEn = cuando
	for _, it := range e.Renglones {
		if it.ID != a.ItemID {
			continue
		}
		if err := dominio.ValidarRespuesta(it.ItemPedido, r); err != nil {
			return err
		}
		if r.ReemplazoID > 0 {
			p, err := s.repo.LeerProducto(ctx, tx, r.ReemplazoID)
			if errors.Is(err, dominio.ErrNoExiste) || (err == nil && p.Tipo == dominio.TipoPrecioLibre) {
				return dominio.DatosInvalidos("El producto que llevaste en su lugar no se puede cargar.")
			}
			if err != nil {
				return err
			}
			if err := dominio.ValidarReemplazo(p.Tipo, r); err != nil {
				return err
			}
		}
		return s.repo.InsertarRespuesta(ctx, tx, e.PedidoID, it.ID, yo, r, s.ahora())
	}
	return dominio.DatosInvalidos("Ese producto no está en la compra.")
}

// terminarCompraTx guarda «Terminé la compra» con lo gastado que mostró el celular.
func (s *Servicio) terminarCompraTx(ctx context.Context, tx db.Ejecutor, a dominio.Anotacion, cuando time.Time) error {
	e, yo, err := s.miCompra(ctx, tx, a.PedidoID)
	switch {
	case err != nil:
		return err
	case e.Cierre != nil:
		return dominio.ErrCompraTerminada
	case a.Gastado < 0:
		return dominio.DatosInvalidos("Lo gastado no es válido.")
	}
	return s.repo.InsertarCierreEncargo(ctx, tx, e.PedidoID, yo, dominio.CierreEncargo{Gastado: a.Gastado, AnotadaEn: cuando}, s.ahora())
}

// GuardarFotoCompra guarda una hoja de la boleta, también con la compra ya terminada. La misma foto dos veces queda una
// sola vez (nueva = false).
func (s *Servicio) GuardarFotoCompra(ctx context.Context, pedidoID int64, datos []byte) (nueva bool, err error) {
	return s.guardarFotoPedido(ctx, pedidoID, datos, func(q db.Ejecutor) ([]dominio.FotoEncargo, int64, error) {
		e, yo, err := s.miCompra(ctx, q, pedidoID)
		return e.Fotos, yo, err
	}, s.repo.InsertarFotoEncargo)
}

// guardarFotoPedido guarda una foto de un pedido (boleta o remito). fotosDe revisa que se pueda y da las que ya están y
// quién la sube.
func (s *Servicio) guardarFotoPedido(ctx context.Context, pedidoID int64, datos []byte,
	fotosDe func(db.Ejecutor) ([]dominio.FotoEncargo, int64, error),
	insertar func(context.Context, db.Ejecutor, dominio.FotoEncargo, int64) error) (nueva bool, err error) {
	if s.fotosEncargo == nil {
		return false, ErrFotoNoGuardada
	}
	f := dominio.FotoEncargo{PedidoID: pedidoID, Extension: extensionDeFoto(datos)}
	if f.Extension == "" {
		if _, _, err := fotosDe(s.base.Lector()); err != nil {
			return false, err
		}
		return false, dominio.ErrFotoInvalida
	}
	h := sha256.Sum256(datos)
	f.SHA256 = hex.EncodeToString(h[:])
	// Una hoja a la vez: así el tope se mira antes de escribir el archivo.
	s.muBoleta.Lock()
	defer s.muBoleta.Unlock()
	falta := func(q db.Ejecutor) (bool, int64, error) {
		fotos, yo, err := fotosDe(q)
		if err != nil {
			return false, 0, err
		}
		for _, x := range fotos {
			if x.SHA256 == f.SHA256 {
				return false, yo, nil
			}
		}
		if len(fotos) >= dominio.MaxFotosEncargo {
			return false, yo, dominio.ErrMuchasFotos
		}
		return true, yo, nil
	}
	hace, _, err := falta(s.base.Lector())
	if err != nil {
		return false, err
	}
	// El nombre es el sha256: escribirlo de nuevo recupera un archivo perdido.
	if err := s.fotosEncargo.Escribir(ctx, nombreFotoEncargo(f), datos); err != nil {
		return false, errors.Join(ErrFotoNoGuardada, err)
	}
	if !hace {
		return false, nil
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		nueva = false
		hace, yo, err := falta(tx)
		if err != nil || !hace {
			return err
		}
		nueva = true
		f.CreatedAt = s.ahora()
		return insertar(ctx, tx, f, yo)
	})
	return nueva && err == nil, err
}

// FotoCompra devuelve una hoja de la boleta, para el Dueño; ErrSinFoto si el archivo no está.
func (s *Servicio) FotoCompra(ctx context.Context, pedidoID, fotoID int64) (dominio.FotoEncargo, []byte, error) {
	f, err := s.repo.LeerFotoEncargo(ctx, s.base.Lector(), pedidoID, fotoID)
	if err != nil {
		return f, nil, err
	}
	return s.leerFotoPedido(ctx, f)
}

func (s *Servicio) leerFotoPedido(ctx context.Context, f dominio.FotoEncargo) (dominio.FotoEncargo, []byte, error) {
	if s.fotosEncargo == nil {
		return f, nil, ErrSinFoto
	}
	b, err := s.fotosEncargo.Leer(ctx, nombreFotoEncargo(f))
	if errors.Is(err, fs.ErrNotExist) {
		err = ErrSinFoto
	}
	return f, b, err
}

func nombreFotoEncargo(f dominio.FotoEncargo) string { return f.SHA256 + "." + f.Extension }

// extensionDeFoto mira los primeros bytes; vacía si no es JPEG ni PNG.
func extensionDeFoto(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF}):
		return "jpg"
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "png"
	}
	return ""
}
