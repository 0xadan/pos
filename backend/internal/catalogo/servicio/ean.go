package servicio

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// FilaCacheEAN es una fila de CACHE_EAN (RF-12). Encontrado=false guarda
// {"encontrado":false} y vence a dominio.VencimientoEANNoEncontrado.
type FilaCacheEAN struct {
	Codigo       string
	Fuente       string
	Encontrado   bool
	Resultado    dominio.ResultadoEAN
	ConsultadoEn time.Time
}

// ConsultarEAN arma lo que necesita el alta al cargar un código (RF-12,
// CP-13): código ya cargado → existe_producto; no EAN-8/13 válido →
// no_consultable; caché vigente; si no, el puerto (y guarda la caché). Las
// fallas de red no se guardan. Solo lo que no es un código de barras da
// datos_invalidos: todo lo demás es una respuesta para que el alta siga.
func (s *Servicio) ConsultarEAN(ctx context.Context, codigo string) (dominio.RespuestaEAN, error) {
	if err := validarFormatoCodigo(codigo); err != nil {
		return dominio.RespuestaEAN{}, err
	}
	var (
		resp   dominio.RespuestaEAN
		fila   FilaCacheEAN
		hayFil bool
	)
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		c, err := s.repo.LeerCodigo(ctx, q, codigo)
		if err == nil {
			resp = dominio.RespuestaEAN{Estado: dominio.EstadoEANExisteProducto, ProductoID: c.ProductoID}
			return nil
		}
		if !errors.Is(err, dominio.ErrNoExiste) {
			return err
		}
		if !dominio.EsEANConsultable(codigo) {
			resp = dominio.RespuestaEAN{Estado: dominio.EstadoEANNoConsultable}
			return nil
		}
		fila, hayFil, err = s.repo.LeerCacheEAN(ctx, q, codigo)
		return err
	})
	if err != nil {
		return dominio.RespuestaEAN{}, err
	}
	if resp.Estado != "" {
		return resp, nil
	}
	ahora := s.reloj.Ahora()
	if hayFil && (fila.Encontrado || ahora.Sub(fila.ConsultadoEn) <= dominio.VencimientoEANNoEncontrado) {
		r := respuestaDeFila(fila)
		r.DesdeCache = true
		return r, nil
	}

	if s.ean == nil {
		return dominio.RespuestaEAN{Estado: dominio.EstadoEANSinConexion}, nil
	}
	res, err := s.ean.Consultar(ctx, codigo)
	nueva := FilaCacheEAN{Codigo: codigo, Fuente: s.ean.Fuente(), ConsultadoEn: ahora}
	switch {
	case err == nil:
		res.Codigo = codigo
		nueva.Encontrado, nueva.Resultado = true, res
	case errors.Is(err, dominio.ErrEANNoEncontrado):
	default:
		if !errors.Is(err, dominio.ErrEANSinConexion) {
			slog.WarnContext(ctx, "consulta EAN fallida", "ean", codigo, "error", err)
		}
		return dominio.RespuestaEAN{Estado: dominio.EstadoEANSinConexion}, nil
	}
	if err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return s.repo.GuardarCacheEAN(ctx, tx, nueva)
	}); err != nil {
		// La caché no corta el alta: se responde igual.
		slog.WarnContext(ctx, "no se pudo guardar la caché EAN", "ean", codigo, "error", err)
	}
	return respuestaDeFila(nueva), nil
}

// validarFormatoCodigo: de 1 a 20 dígitos (lo que no es un código de barras).
func validarFormatoCodigo(codigo string) error {
	if codigo == "" || len(codigo) > dominio.MaxCodigoBarra {
		return dominio.DatosInvalidos("El código de barras lleva solo números, hasta 20.")
	}
	for i := 0; i < len(codigo); i++ {
		if codigo[i] < '0' || codigo[i] > '9' {
			return dominio.DatosInvalidos("El código de barras lleva solo números, hasta 20.")
		}
	}
	return nil
}

func respuestaDeFila(f FilaCacheEAN) dominio.RespuestaEAN {
	if !f.Encontrado {
		return dominio.RespuestaEAN{Estado: dominio.EstadoEANNoEncontrado, Fuente: f.Fuente}
	}
	return dominio.RespuestaEAN{
		Estado:   dominio.EstadoEANEncontrado,
		Nombre:   dominio.NombreDesdeEAN(f.Resultado),
		Marca:    f.Resultado.Marca,
		Cantidad: f.Resultado.Cantidad,
		Fuente:   f.Fuente,
	}
}
