package servicio

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// AutorizadorPIN verifica el PIN del Dueño. Se llama fuera de toda
// transacción y devuelve quién autorizó.
type AutorizadorPIN interface {
	VerificarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error)
}

// DatosGenerico es lo editable de un genérico. Codigo solo se usa en el alta.
type DatosGenerico struct {
	Codigo           string
	Nombre           string
	CategoriaID      int64
	MargenEstimadoPB dinero.PuntosBasicos
}

// Genericos administra los genéricos 01–09 desde Configuración (RF-59), con
// PIN y auditoría (RN-21).
type Genericos struct {
	s   *Servicio
	pin AutorizadorPIN
}

// NuevosGenericos arma el caso de uso. La auditoría del servicio tiene que
// aceptar CONFIGURACION_CAMBIADA.
func NuevosGenericos(s *Servicio, pin AutorizadorPIN) *Genericos {
	return &Genericos{s: s, pin: pin}
}

// Listar devuelve los genéricos activos en orden de código.
func (g *Genericos) Listar(ctx context.Context) ([]dominio.Producto, error) {
	l, err := g.s.repo.ListarProductos(ctx, g.s.base.Lector(), FiltroProductos{Tipo: dominio.TipoPrecioLibre})
	if err != nil {
		return nil, fmt.Errorf("listar genéricos: %w", err)
	}
	l = slices.DeleteFunc(l, func(p dominio.Producto) bool { return !p.Activo || p.CodigoGenerico == nil })
	slices.SortFunc(l, func(a, b dominio.Producto) int { return cmp.Compare(*a.CodigoGenerico, *b.CodigoGenerico) })
	return l, nil
}

func (g *Genericos) porCodigo(ctx context.Context, codigo string) (dominio.Producto, error) {
	l, err := g.Listar(ctx)
	if err != nil {
		return dominio.Producto{}, err
	}
	for _, p := range l {
		if *p.CodigoGenerico == codigo {
			return p, nil
		}
	}
	return dominio.Producto{}, dominio.ErrNoExiste
}

// esGenerico dice si p sigue siendo el genérico activo de ese código.
func esGenerico(p dominio.Producto, codigo string) bool {
	return p.Activo && p.CodigoGenerico != nil && *p.CodigoGenerico == codigo
}

func (g *Genericos) autorizar(ctx context.Context, pin registro.Secreto) (Actor, int64, error) {
	quien, err := g.s.actor(ctx, g.s.base.Lector())
	if err != nil {
		return Actor{}, 0, err
	}
	autorizo, err := g.pin.VerificarDueno(ctx, auditoria.AccionConfiguracionCambiada, quien.UsuarioID, quien.DispositivoID, pin)
	return quien, autorizo, err
}

// campoGenerico es un cambio de un genérico para la auditoría.
type campoGenerico struct {
	nombre         string
	antes, despues any
}

func cambiosGenerico(a, d dominio.DatosProducto) []campoGenerico {
	var out []campoGenerico
	if a.Nombre != d.Nombre {
		out = append(out, campoGenerico{"nombre", a.Nombre, d.Nombre})
	}
	if a.CategoriaID != d.CategoriaID {
		out = append(out, campoGenerico{"categoria_id", a.CategoriaID, d.CategoriaID})
	}
	if a.MargenEstimadoPB == nil || *a.MargenEstimadoPB != *d.MargenEstimadoPB {
		out = append(out, campoGenerico{"margen_estimado_pb", a.MargenEstimadoPB, d.MargenEstimadoPB})
	}
	return out
}

// detalleGenerico es el detalle_json de CONFIGURACION_CAMBIADA.
type detalleGenerico struct {
	Seccion string `json:"seccion"`
	Campo   string `json:"campo"`
	Antes   any    `json:"antes"`
	Despues any    `json:"despues"`
}

func (g *Genericos) auditar(ctx context.Context, tx db.Ejecutor, quien Actor, autorizo, productoID int64, codigo string, cambios []campoGenerico) error {
	for _, c := range cambios {
		if _, err := g.s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     quien.UsuarioID,
			AutorizadoPor: &autorizo,
			DispositivoID: quien.DispositivoID,
			Accion:        auditoria.AccionConfiguracionCambiada,
			Entidad:       entidadProducto,
			EntidadID:     &productoID,
			Detalle:       detalleGenerico{"genericos", codigo + "." + c.nombre, c.antes, c.despues},
		}); err != nil {
			return err
		}
	}
	return nil
}

// Alta crea un genérico en un código libre (RF-59, RN-20).
func (g *Genericos) Alta(ctx context.Context, d DatosGenerico, pin registro.Secreto) (dominio.Producto, error) {
	datos, err := dominio.ValidarProducto(dominio.DatosProducto{
		Nombre:           d.Nombre,
		CategoriaID:      d.CategoriaID,
		Tipo:             dominio.TipoPrecioLibre,
		CodigoGenerico:   &d.Codigo,
		MargenEstimadoPB: &d.MargenEstimadoPB,
	})
	if err != nil {
		return dominio.Producto{}, err
	}
	quien, autorizo, err := g.autorizar(ctx, pin)
	if err != nil {
		return dominio.Producto{}, err
	}
	var p dominio.Producto
	err = g.s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := g.s.categoriaActiva(ctx, tx, datos.CategoriaID); err != nil {
			return err
		}
		if err := g.s.sinRepetidos(ctx, tx, datos, 0); err != nil {
			return err
		}
		ahora := g.s.ahora()
		id, err := g.s.repo.InsertarProducto(ctx, tx, dominio.Producto{
			DatosProducto: datos, PrecioActualizadoEn: ahora, Activo: true, CreatedAt: ahora, UpdatedAt: ahora,
		})
		if err != nil {
			return err
		}
		if err := g.auditar(ctx, tx, quien, autorizo, id, d.Codigo, []campoGenerico{
			{"nombre", nil, datos.Nombre},
			{"categoria_id", nil, datos.CategoriaID},
			{"margen_estimado_pb", nil, datos.MargenEstimadoPB},
		}); err != nil {
			return err
		}
		p, err = g.s.repo.LeerProducto(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Producto{}, fmt.Errorf("alta del genérico %s: %w", d.Codigo, err)
	}
	return p, nil
}

// Modificar cambia nombre, categoría y margen; el código no cambia. Sin
// cambios no pide PIN.
func (g *Genericos) Modificar(ctx context.Context, codigo string, d DatosGenerico, pin registro.Secreto) (dominio.Producto, error) {
	actual, err := g.porCodigo(ctx, codigo)
	if err != nil {
		return dominio.Producto{}, err
	}
	nuevos := func(a dominio.DatosProducto) (dominio.DatosProducto, error) {
		a.Nombre, a.CategoriaID, a.MargenEstimadoPB = d.Nombre, d.CategoriaID, &d.MargenEstimadoPB
		return dominio.ValidarProducto(a)
	}
	datos, err := nuevos(actual.DatosProducto)
	if err != nil {
		return dominio.Producto{}, err
	}
	if len(cambiosGenerico(actual.DatosProducto, datos)) == 0 {
		return actual, nil
	}
	quien, autorizo, err := g.autorizar(ctx, pin)
	if err != nil {
		return dominio.Producto{}, err
	}
	var p dominio.Producto
	err = g.s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		vigente, err := g.s.repo.LeerProducto(ctx, tx, actual.ID)
		if err != nil {
			return err
		}
		if !esGenerico(vigente, codigo) {
			return dominio.ErrNoExiste
		}
		datos, err := nuevos(vigente.DatosProducto)
		if err != nil {
			return err
		}
		if p, err = g.s.guardar(ctx, tx, vigente, datos, dominio.OrigenManual, ""); err != nil {
			return err
		}
		return g.auditar(ctx, tx, quien, autorizo, actual.ID, codigo, cambiosGenerico(vigente.DatosProducto, datos))
	})
	if err != nil {
		return dominio.Producto{}, fmt.Errorf("modificar el genérico %s: %w", codigo, err)
	}
	return p, nil
}

// Baja da de baja lógica el genérico: el código queda libre.
func (g *Genericos) Baja(ctx context.Context, codigo string, pin registro.Secreto) error {
	actual, err := g.porCodigo(ctx, codigo)
	if err != nil {
		return err
	}
	quien, autorizo, err := g.autorizar(ctx, pin)
	if err != nil {
		return err
	}
	err = g.s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		vigente, err := g.s.repo.LeerProducto(ctx, tx, actual.ID)
		if err != nil {
			return err
		}
		if !esGenerico(vigente, codigo) {
			return dominio.ErrNoExiste
		}
		ahora := g.s.ahora()
		if err := g.s.repo.FijarBajaProducto(ctx, tx, actual.ID, &ahora, ahora); err != nil {
			return err
		}
		return g.auditar(ctx, tx, quien, autorizo, actual.ID, codigo, []campoGenerico{{"activo", true, false}})
	})
	if err != nil {
		return fmt.Errorf("baja del genérico %s: %w", codigo, err)
	}
	return nil
}
