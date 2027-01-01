// Package servicio implementa los casos de uso de ofertas (RF-14, RF-84, RN-18, RN-25):
// ABM con piso de margen, activar y finalizar, alertas de piso y lectura para la caja.
// Sin red ni IA: solo SQLite y el reloj (CP-61).
package servicio

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

// AccionOfertaBorrador: el Encargado armó, cambió o descartó un borrador desde el celular (RF-99, RN-21).
const AccionOfertaBorrador = "OFERTA_BORRADOR"

// AccionOfertaBajoPiso es la acción de auditoría de una oferta guardada o activada
// bajo el piso de margen con el PIN del Dueño (RN-25, RN-21).
const AccionOfertaBajoPiso = "OFERTA_BAJO_PISO"

// Acciones devuelve las acciones de auditoría que usa el módulo.
func Acciones() []string {
	return []string{AccionOfertaBajoPiso, AccionOfertaBorrador, AccionOfertaProductoAceptado,
		AccionSorteoCambiado, AccionSorteoCuponGratis, AccionSorteoCuponReimpreso, AccionSorteoGanador, AccionSorteoPremioRetirado}
}

// ErrSinDispositivo: el pedido no vino de un dispositivo emparejado.
var ErrSinDispositivo = dominio.NuevoError("sin_dispositivo", "Este equipo no está emparejado.")

// Estado de una oferta (7.2).
type Estado string

// Estados de la oferta: BORRADOR → ACTIVA → FINALIZADA (final).
const (
	EstadoBorrador   Estado = "BORRADOR"
	EstadoActiva     Estado = "ACTIVA"
	EstadoFinalizada Estado = "FINALIZADA"
)

// AutorizadorPIN valida el PIN del Dueño fuera de toda transacción (RN-21).
type AutorizadorPIN interface {
	VerificarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error)
}

// Catalogo da los datos vigentes de los productos: precio normal, costo (real o no),
// margen estimado (del producto o de su categoría), tipo y nombre. Un producto
// ausente o dado de baja no está en el mapa.
type Catalogo interface {
	ProductosParaOferta(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64]dominio.ItemOferta, error)
	// ProductosDeCategoria son los activos de la categoría, por nombre, leídos de una vez: sin códigos ni fotos.
	ProductosDeCategoria(ctx context.Context, q db.Ejecutor, categoriaID int64) ([]dominio.ItemOferta, error)
	// ProductosActivos son todos los activos (oferta por monto), de una vez y sin códigos ni fotos.
	ProductosActivos(ctx context.Context, q db.Ejecutor) ([]dominio.ItemOferta, error)
	// ProductosPorID es ProductosParaOferta leído de una vez y sin códigos de barras (la caja, en cada escaneo).
	ProductosPorID(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64]dominio.ItemOferta, error)
	// NombreCategoria dice si la categoría existe y está activa.
	NombreCategoria(ctx context.Context, q db.Ejecutor, id int64) (string, bool, error)
}

// Guardada es la oferta tal como está en la base: los ítems solo llevan producto, cantidad y rol.
type Guardada struct {
	ID int64
	dominio.Oferta
	Estado Estado
	Origen string
	// AsistentePasoID es el paso del asistente que armó el borrador (T-PC6-09); nil si no nació de uno.
	AsistentePasoID *int64
	// ArmadaPorID es quien la dio de alta (0 = una anterior a ese dato) y ArmadaPor, su nombre (RF-99).
	ArmadaPorID int64
	ArmadaPor   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	// BajoPisoAutorizada: se guardó o activó con la autorización del Dueño. CostosAutorizados son los costos que aprobó, por
	// producto: solo uno más alto la apaga (RN-25).
	BajoPisoAutorizada bool
	CostosAutorizados  map[int64]dinero.Centavos
	// Apagada es el apagado sin resolver (nil = ninguno), con los datos como se guardaron; ApagadaSacada: «Ya lo saqué».
	Apagada       *dominio.Apagada
	ApagadaSacada bool
	// SalidasVistasID es la última fila de participante que el Dueño vio.
	SalidasVistasID int64
}

// Conflicto es un producto que ya está en otra oferta ACTIVA con vigencia superpuesta.
type Conflicto struct {
	ProductoID int64
	OfertaID   int64
	Titulo     string
	Desde      time.Time
	Hasta      time.Time
}

// Aviso es una fila de OFERTA_AVISO (RF-84): uno por oferta y venta.
type Aviso struct {
	ID         int64
	OfertaID   int64
	VentaID    int64
	UsuarioID  int64
	MostradoEn time.Time
	Aceptado   bool
}

// Repositorio persiste las ofertas y sus avisos. Todo corre en el ejecutor de quien llama.
type Repositorio interface {
	Insertar(ctx context.Context, q db.Ejecutor, g Guardada, ahora time.Time) (int64, error)
	// SolicitudDeClave busca la oferta que dejó esa clave de solicitud y la huella de su pedido (RF-99).
	SolicitudDeClave(ctx context.Context, q db.Ejecutor, clave string) (id int64, huella string, hay bool, err error)
	FijarSolicitud(ctx context.Context, q db.Ejecutor, id int64, clave, huella string) error
	// Actualizar reescribe los campos y los ítems (no el estado ni el origen).
	Actualizar(ctx context.Context, q db.Ejecutor, g Guardada, ahora time.Time) error
	ActualizarTituloYHasta(ctx context.Context, q db.Ejecutor, id int64, titulo string, hasta, ahora time.Time) error
	// CambiarEstado pasa de desde a hacia solo si la oferta sigue en desde; si no, transicion_invalida (PC-5 H10).
	CambiarEstado(ctx context.Context, q db.Ejecutor, id int64, desde, hacia Estado, ahora time.Time) error
	Leer(ctx context.Context, q db.Ejecutor, id int64) (Guardada, bool, error)
	Listar(ctx context.Context, q db.Ejecutor, estado Estado) ([]Guardada, error)
	// ActivasEn: las ACTIVA cuya vigencia incluye ese momento.
	ActivasEn(ctx context.Context, q db.Ejecutor, momento time.Time) ([]Guardada, error)
	// Solapadas devuelve los productos de la lista que están en otra oferta ACTIVA
	// (distinta de excluirID) cuya vigencia se superpone con [desde, hasta]; con
	// incluirBorradores también los de ofertas en BORRADOR.
	// FijarPasoAsistente guarda el paso del asistente en una oferta de origen ASISTENTE (T-PC6-09).
	FijarPasoAsistente(ctx context.Context, q db.Ejecutor, id, pasoID int64) error
	Solapadas(ctx context.Context, q db.Ejecutor, productoIDs []int64, desde, hasta time.Time, excluirID int64, incluirBorradores bool) ([]Conflicto, error)
	// Duplicada busca una venta cruzada BORRADOR o ACTIVA (sin mirar la vigencia) con exactamente
	// esos disparadores y ese complemento (RF-85 a).
	Duplicada(ctx context.Context, q db.Ejecutor, disparadores []int64, complemento int64) (Conflicto, bool, error)
	// ContarAvisos devuelve los avisos mostrados y los aceptados de la oferta (RF-85 b).
	ContarAvisos(ctx context.Context, q db.Ejecutor, ofertaID int64) (mostrados, aceptados int, err error)
	TieneVentas(ctx context.Context, q db.Ejecutor, id int64) (bool, error)
	// Apagar anota el apagado si la oferta no tiene uno abierto; ResolverApagado lo cierra (RN-25).
	Apagar(ctx context.Context, q db.Ejecutor, ofertaID int64, a dominio.Apagada) error
	ResolverApagado(ctx context.Context, q db.Ejecutor, ofertaID int64, ahora time.Time) error
	// FijarBajoPiso reemplaza los costos que el Dueño aprobó con su PIN (ninguno = sin autorización).
	FijarBajoPiso(ctx context.Context, q db.Ejecutor, ofertaID int64, aprobados map[int64]dinero.Centavos) error
	LeerAviso(ctx context.Context, q db.Ejecutor, ventaID, ofertaID int64) (Aviso, bool, error)
	InsertarAviso(ctx context.Context, q db.Ejecutor, a Aviso, ahora time.Time) (int64, error)
	AceptarAviso(ctx context.Context, q db.Ejecutor, id int64) error
	// Participantes son las filas vigentes de la oferta, por producto.
	Participantes(ctx context.Context, q db.Ejecutor, ofertaID int64) (map[int64]dominio.FilaParticipante, error)
	AgregarParticipante(ctx context.Context, q db.Ejecutor, p Participacion) error
	// ParticipaSegunLoGuardado dice si la última fila de ese producto en la oferta es de entrada.
	ParticipaSegunLoGuardado(ctx context.Context, q db.Ejecutor, ofertaID, productoID int64) (bool, error)
	FijarSalidasVistas(ctx context.Context, q db.Ejecutor, ofertaID, hasta int64) error
}

// Servicio junta los casos de uso de ofertas.
type Servicio struct {
	base     *db.Base
	repo     Repositorio
	cat      Catalogo
	reloj    reloj.Reloj
	aud      *auditoria.Servicio
	pin      AutorizadorPIN
	margenPB dinero.PuntosBasicos
	ventas   Ventas
	combos   dominio.ConfigCombos
	redactor Redactor
	comercio string
	// datosLocal da nombre y dirección para el mensaje de WhatsApp.
	datosLocal func() (string, string)
	pubRepo    RepositorioPublicacion
	fotos      FotosProductos
	cola       colaCartel
	disenos    RepositorioDisenos
	multiplo   func() dinero.Centavos // RF-40: se lee en cada cálculo; nil = sin redondeo
	comisiones Comisiones             // RN-31; nil = comisión 0
	// comisionRevisada es la última con la que RevisarComisiones miró las categorías (nil = ninguna todavía).
	comisionRevisada atomic.Pointer[dominio.ComisionAlta]
}

// Nuevo arma el servicio. margenMinimoPB es el margen por defecto de las ofertas
// (flag oferta_margen_minimo_pb).
func Nuevo(base *db.Base, repo Repositorio, cat Catalogo, rel reloj.Reloj, aud *auditoria.Servicio,
	pin AutorizadorPIN, margenMinimoPB dinero.PuntosBasicos) *Servicio {
	return &Servicio{base: base, repo: repo, cat: cat, reloj: rel, aud: aud, pin: pin, margenPB: margenMinimoPB}
}

func (s *Servicio) ahora() time.Time { return s.reloj.Ahora().UTC().Truncate(time.Millisecond) }

// enLectura corre fn con q, o con una lectura propia si q es nil.
func (s *Servicio) enLectura(ctx context.Context, q db.Ejecutor, fn func(q db.Ejecutor) error) error {
	if q != nil {
		return fn(q)
	}
	return s.base.EnLectura(ctx, fn)
}

var errSinPublicacion = errors.New("ofertas: publicación sin cablear")

var errSinOperador = errors.New("ofertas: pedido sin operador")
