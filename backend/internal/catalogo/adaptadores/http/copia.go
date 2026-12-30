package http

import (
	"net/http"
	"time"

	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/servidor"
)

type codigoCopiaSalida struct {
	Codigo          string `json:"codigo"`
	UnidadesPorPack int64  `json:"unidades_por_pack"`
	PrecioPack      *int64 `json:"precio_pack_centavos"`
}

type productoCopiaSalida struct {
	ID          int64               `json:"id"`
	Nombre      string              `json:"nombre"`
	Marca       *string             `json:"marca"`
	Tipo        string              `json:"tipo"`
	CategoriaID int64               `json:"categoria_id"`
	Generico    *string             `json:"codigo_generico"`
	PLU         *int64              `json:"plu"`
	Precio      *int64              `json:"precio_centavos"`
	Codigos     []codigoCopiaSalida `json:"codigos"`
	// Costo solo para el Dueño (RF-95); el proveedor, para él y el Encargado.
	Costo       *int64 `json:"costo_centavos,omitempty"`
	ProveedorID *int64 `json:"proveedor_id,omitempty"`
}

type nombreCopiaSalida struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
}

type categoriaCopiaSalida struct {
	ID      int64  `json:"id"`
	Nombre  string `json:"nombre"`
	RubroID int64  `json:"rubro_id"`
	// Margen: la ganancia habitual, solo para el Dueño (RF-42, RN-30).
	Margen *int64 `json:"margen_pb,omitempty"`
}

type controlCopiaSalida struct {
	Productos   int64 `json:"productos"`
	Codigos     int64 `json:"codigos"`
	SumaPrecios int64 `json:"suma_precios_centavos"`
}

type copiaCatalogoSalida struct {
	Cursor      string                 `json:"cursor"`
	Completa    bool                   `json:"completa"`
	Productos   []productoCopiaSalida  `json:"productos"`
	Borrados    []int64                `json:"borrados"`
	Rubros      []nombreCopiaSalida    `json:"rubros"`
	Categorias  []categoriaCopiaSalida `json:"categorias"`
	Proveedores []nombreCopiaSalida    `json:"proveedores"`
	Control     controlCopiaSalida     `json:"control"`
	Redondeo    *int64                 `json:"redondeo_centavos,omitempty"` // solo para el Dueño
}

func aProductoCopia(p servicio.ProductoCopia, conCosto, conProveedor bool) productoCopiaSalida {
	s := productoCopiaSalida{ID: p.ID, Nombre: p.Nombre, Marca: p.Marca, Tipo: string(p.Tipo), CategoriaID: p.CategoriaID,
		Generico: p.CodigoGenerico, PLU: p.PLU, Precio: centavosOpcionales(p.Precio), Codigos: []codigoCopiaSalida{}}
	if conCosto && p.Costo > 0 {
		s.Costo = centavosOpcionales(&p.Costo)
	}
	if conProveedor {
		s.ProveedorID = p.ProveedorID
	}
	for _, c := range p.Codigos {
		s.Codigos = append(s.Codigos, codigoCopiaSalida{c.Codigo, c.UnidadesPorPack, centavosOpcionales(c.PrecioPackCentavos)})
	}
	return s
}

// copiaCatalogo es lo que el celular guarda para consultar sin conexión (RF-24). Un «desde» que no se entiende trae todo.
func (m *manejador) copiaCatalogo(w http.ResponseWriter, r *http.Request) {
	var desde time.Time
	if t, err := db.LeerFecha(r.URL.Query().Get("desde")); err == nil {
		desde = t
	}
	c, err := m.svc.CopiaCatalogo(r.Context(), desde)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	op, hay := operador.De(r.Context())
	conCosto := hay && op.Rol == operador.RolDueno
	conProveedor := conCosto || hay && op.Rol == operador.RolEncargado
	s := copiaCatalogoSalida{Cursor: db.Fecha(c.Cursor), Completa: c.Completa, Productos: make([]productoCopiaSalida, 0, len(c.Productos)),
		Borrados: append([]int64{}, c.Borrados...), Rubros: []nombreCopiaSalida{}, Categorias: []categoriaCopiaSalida{},
		Proveedores: []nombreCopiaSalida{},
		Control:     controlCopiaSalida{c.Control.Productos, c.Control.Codigos, int64(c.Control.SumaPrecios)}}
	for _, p := range c.Productos {
		s.Productos = append(s.Productos, aProductoCopia(p, conCosto, conProveedor))
	}
	for _, x := range c.Rubros {
		s.Rubros = append(s.Rubros, nombreCopiaSalida{x.ID, x.Nombre})
	}
	for _, x := range c.Categorias {
		cat := categoriaCopiaSalida{ID: x.ID, Nombre: x.Nombre, RubroID: x.RubroID}
		if conCosto {
			margen := int64(x.MargenObjetivoPB)
			cat.Margen = &margen
		}
		s.Categorias = append(s.Categorias, cat)
	}
	if conCosto {
		s.Redondeo = centavosOpcionales(&c.Redondeo)
	}
	if conProveedor {
		for _, x := range c.Proveedores {
			s.Proveedores = append(s.Proveedores, nombreCopiaSalida{x.ID, x.Nombre})
		}
	}
	servidor.ResponderJSON(w, http.StatusOK, s)
}
