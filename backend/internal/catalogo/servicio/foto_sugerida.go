package servicio

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"slices"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// DescargadorFotoEAN es el puerto que baja la foto que sugiere una fuente de
// códigos (RF-12, ADR 0080). El adaptador valida la dirección contra su lista
// cerrada de hosts, no sigue redirecciones y acota tipo, tamaño y tiempo.
type DescargadorFotoEAN interface {
	Descargar(ctx context.Context, direccion string) ([]byte, error)
}

// AtribucionesFoto es la parte opcional del puerto ArchivosFoto que guarda la
// atribución al lado de la foto (RF-12). Leer la de una foto que no tiene
// devuelve un error que cumple errors.Is(err, fs.ErrNotExist).
type AtribucionesFoto interface {
	EscribirAtribucion(ctx context.Context, nombreFoto string, datos []byte) error
	LeerAtribucion(ctx context.Context, nombreFoto string) ([]byte, error)
	BorrarAtribucion(ctx context.Context, nombreFoto string) error
}

// Errores de la foto sugerida (RF-12).
var (
	ErrSinFotoSugerida          = errors.New("no hay foto sugerida para el código")
	ErrFotoSugeridaNoDisponible = errors.New("no se pudo traer la foto sugerida")
)

// fotoEANBajada es la última foto sugerida que se bajó: la miniatura y «Usar
// esta foto» comparten la descarga.
type fotoEANBajada struct {
	direccion string
	foto      dominio.Foto
}

// FijarDescargadorFotoEAN fija el adaptador que baja la foto sugerida. Se llama al armar.
func (s *Servicio) FijarDescargadorFotoEAN(d DescargadorFotoEAN) { s.fotosEAN = d }

// sugerenciaFotoEAN busca en CACHE_EAN la foto que ofrece la primera fuente
// prendida que tenga una. Nunca sale a la red.
func (s *Servicio) sugerenciaFotoEAN(ctx context.Context, codigo string) (dominio.FotoSugeridaEAN, error) {
	if err := validarFormatoCodigo(codigo); err != nil {
		return dominio.FotoSugeridaEAN{}, err
	}
	if !dominio.EsEANConsultable(codigo) {
		return dominio.FotoSugeridaEAN{}, ErrSinFotoSugerida
	}
	fila, hay, err := s.repo.LeerCacheEAN(ctx, s.base.Lector(), codigo)
	if err != nil {
		return dominio.FotoSugeridaEAN{}, err
	}
	if !hay {
		return dominio.FotoSugeridaEAN{}, ErrSinFotoSugerida
	}
	for _, f := range s.fuentesEANActivas() {
		e, ok := fila.Entradas[f.Fuente()]
		if !ok || !e.Encontrado || e.Resultado.FotoURL == "" {
			continue
		}
		return dominio.FotoSugeridaEAN{URL: e.Resultado.FotoURL,
			AtribucionFoto: dominio.AtribucionDeFuenteEAN(f.Fuente(), e.Resultado.FichaURL)}, nil
	}
	return dominio.FotoSugeridaEAN{}, ErrSinFotoSugerida
}

// bajarFotoEAN baja y valida la foto (recodificada, sin metadatos, como una
// foto subida). Cualquier falla es ErrFotoSugeridaNoDisponible.
func (s *Servicio) bajarFotoEAN(ctx context.Context, codigo, direccion string) (dominio.Foto, error) {
	s.muFotoEAN.Lock()
	defer s.muFotoEAN.Unlock()
	if s.ultimaFotoEAN.direccion == direccion {
		return s.ultimaFotoEAN.foto, nil
	}
	if s.fotosEAN == nil {
		return dominio.Foto{}, ErrFotoSugeridaNoDisponible
	}
	datos, err := s.fotosEAN.Descargar(ctx, direccion)
	if err != nil {
		slog.WarnContext(ctx, "foto sugerida: no se pudo bajar", "ean", codigo, "error", err)
		return dominio.Foto{}, ErrFotoSugeridaNoDisponible
	}
	v, err := dominio.ValidarFoto(datos)
	if err != nil {
		slog.WarnContext(ctx, "foto sugerida: la imagen no sirve", "ean", codigo)
		return dominio.Foto{}, ErrFotoSugeridaNoDisponible
	}
	s.ultimaFotoEAN = fotoEANBajada{direccion: direccion, foto: v}
	return v, nil
}

// FotoSugeridaEAN devuelve la foto que sugiere una fuente para el código, para
// mostrarla como miniatura en el alta: la baja el servidor (la pantalla nunca
// le pide nada a un tercero). ErrSinFotoSugerida si no hay.
func (s *Servicio) FotoSugeridaEAN(ctx context.Context, codigo string) (FotoLeida, error) {
	sug, err := s.sugerenciaFotoEAN(ctx, codigo)
	if err != nil {
		return FotoLeida{}, err
	}
	v, err := s.bajarFotoEAN(ctx, codigo, sug.URL)
	if err != nil {
		return FotoLeida{}, err
	}
	return FotoLeida{Formato: v.Formato, Bytes: v.Bytes}, nil
}

// UsarFotoSugeridaEAN baja la foto sugerida del código y la guarda como foto
// del producto por el mismo camino que una foto subida (RF-56), con su
// atribución al lado. El código tiene que ser de ese producto.
func (s *Servicio) UsarFotoSugeridaEAN(ctx context.Context, productoID int64, codigo string) (FotoGuardada, dominio.AtribucionFoto, error) {
	sug, err := s.sugerenciaFotoEAN(ctx, codigo)
	if err != nil {
		return FotoGuardada{}, dominio.AtribucionFoto{}, err
	}
	var c dominio.CodigoBarra
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		c, err = s.repo.LeerCodigo(ctx, q, codigo)
		return err
	}); err != nil && !errors.Is(err, dominio.ErrNoExiste) {
		return FotoGuardada{}, dominio.AtribucionFoto{}, err
	}
	if c.ProductoID != productoID {
		return FotoGuardada{}, dominio.AtribucionFoto{}, dominio.DatosInvalidos("Ese código no es de este producto.")
	}
	v, err := s.bajarFotoEAN(ctx, codigo, sug.URL)
	if err != nil {
		return FotoGuardada{}, dominio.AtribucionFoto{}, err
	}
	g, err := s.fijarFoto(ctx, productoID, v, nil, &sug.AtribucionFoto)
	if err != nil {
		return FotoGuardada{}, dominio.AtribucionFoto{}, err
	}
	return g, sug.AtribucionFoto, nil
}

// AtribucionFoto devuelve la atribución de la foto vigente del producto; nil
// si no tiene foto o la foto no lleva atribución (una foto propia).
func (s *Servicio) AtribucionFoto(ctx context.Context, productoID int64) (*dominio.AtribucionFoto, error) {
	p, err := s.repo.LeerProducto(ctx, s.base.Lector(), productoID)
	if err != nil {
		return nil, err
	}
	if p.FotoPath == nil {
		return nil, nil
	}
	return s.atribucionDeFoto(ctx, *p.FotoPath), nil
}

// atribucionDeFoto lee la atribución guardada al lado de la foto; nil si no hay o no se puede leer.
func (s *Servicio) atribucionDeFoto(ctx context.Context, nombreFoto string) *dominio.AtribucionFoto {
	arch, ok := s.fotos.(AtribucionesFoto)
	if !ok || nombreFoto == "" {
		return nil
	}
	b, err := arch.LeerAtribucion(ctx, nombreFoto)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			slog.WarnContext(ctx, "fotos: no se pudo leer la atribución", "foto", nombreFoto, "error", err)
		}
		return nil
	}
	var a dominio.AtribucionFoto
	if json.Unmarshal(b, &a) != nil || a.Fuente == "" {
		return nil
	}
	return &a
}

// guardarAtribucionFoto escribe la atribución al lado de la foto.
func (s *Servicio) guardarAtribucionFoto(ctx context.Context, nombreFoto string, a dominio.AtribucionFoto) error {
	arch, ok := s.fotos.(AtribucionesFoto)
	if !ok {
		return errors.New("la carpeta de fotos no guarda atribuciones")
	}
	b, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return arch.EscribirAtribucion(ctx, nombreFoto, b)
}

// BuscarFotoSugeridaProducto busca la foto sugerida de un producto ya guardado
// (RF-12, T-NUE-28), aunque su código no se haya consultado en el alta: recorre
// las fuentes con la misma caché. Solo se llama cuando el Dueño lo pide. La
// foto no se baja acá: la baja el servidor cuando la pantalla muestra la
// miniatura o el Dueño toca «Usar esta foto».
func (s *Servicio) BuscarFotoSugeridaProducto(ctx context.Context, productoID int64) (string, dominio.FotoSugeridaEAN, error) {
	var codigos []dominio.CodigoBarra
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.repo.LeerProducto(ctx, q, productoID); err != nil {
			return err
		}
		var err error
		codigos, err = s.repo.ListarCodigosProducto(ctx, q, productoID)
		return err
	}); err != nil {
		return "", dominio.FotoSugeridaEAN{}, err
	}
	// Primero el código de la unidad.
	slices.SortStableFunc(codigos, func(a, b dominio.CodigoBarra) int { return cmp.Compare(a.UnidadesPorPack, b.UnidadesPorPack) })
	sinConexion := false
	for _, c := range codigos {
		if !dominio.EsEANConsultable(c.Codigo) {
			continue
		}
		var fila FilaCacheEAN
		if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
			var err error
			fila, _, err = s.repo.LeerCacheEAN(ctx, q, c.Codigo)
			return err
		}); err != nil {
			return "", dominio.FotoSugeridaEAN{}, err
		}
		resp, err := s.consultarCadenaEAN(ctx, c.Codigo, fila)
		if err != nil {
			return "", dominio.FotoSugeridaEAN{}, err
		}
		if resp.Foto != nil {
			return c.Codigo, *resp.Foto, nil
		}
		sinConexion = sinConexion || resp.Estado == dominio.EstadoEANSinConexion
	}
	if sinConexion {
		return "", dominio.FotoSugeridaEAN{}, ErrFotoSugeridaNoDisponible
	}
	return "", dominio.FotoSugeridaEAN{}, ErrSinFotoSugerida
}
