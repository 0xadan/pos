package servicio

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"log/slog"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// ArchivosFoto es el puerto de la carpeta de fotos (RF-56). Leer de un nombre
// inexistente devuelve un error que cumple errors.Is(err, fs.ErrNotExist).
type ArchivosFoto interface {
	Escribir(ctx context.Context, nombre string, datos []byte) error
	Leer(ctx context.Context, nombre string) ([]byte, error)
}

// Errores de las fotos (RF-56).
var (
	ErrSinFoto        = errors.New("el producto no tiene foto")
	ErrFotoCambio     = errors.New("la foto cambió")
	ErrFotoNoGuardada = errors.New("no se pudo guardar la foto")
)

// FotoGuardada es el resultado de guardar una foto; Nombre es el foto_path.
type FotoGuardada struct {
	Nombre, Formato string
	Ancho, Alto     int
}

// FotoLeida es la foto vigente de un producto.
type FotoLeida struct {
	Nombre, Formato string
	Bytes           []byte
}

// FijarArchivosFoto fija el adaptador de la carpeta de fotos. Se llama al armar.
func (s *Servicio) FijarArchivosFoto(a ArchivosFoto) { s.fotos = a }

// GuardarFoto valida y recodifica la foto, la escribe y apunta producto.foto_path.
// Nunca borra archivos (plan T-PC5-04, C1).
func (s *Servicio) GuardarFoto(ctx context.Context, productoID int64, datos []byte) (FotoGuardada, error) {
	v, err := dominio.ValidarFoto(datos)
	if err != nil {
		return FotoGuardada{}, err
	}
	return s.fijarFoto(ctx, productoID, v, nil, nil, nil)
}

// ReemplazarFotoSi guarda la imagen solo si la foto vigente sigue siendo
// anterior (quitar fondo, H4); si no, ErrFotoCambio. La imagen nueva sale de
// la anterior: conserva su atribución (RF-12).
func (s *Servicio) ReemplazarFotoSi(ctx context.Context, productoID int64, anterior string, imagen []byte) (FotoGuardada, error) {
	v, err := dominio.ValidarFoto(imagen)
	if err != nil {
		return FotoGuardada{}, err
	}
	return s.fijarFoto(ctx, productoID, v, &anterior, s.atribucionDeFoto(ctx, anterior), nil)
}

// fijarFoto escribe el archivo y hace el CAS. esperada nil = sin condición;
// atrib nil = foto propia, sin atribución. enTx, si viene, decide dentro de la
// transacción si se llama a fijar.
func (s *Servicio) fijarFoto(ctx context.Context, id int64, v dominio.Foto, esperada *string, atrib *dominio.AtribucionFoto,
	enTx func(tx db.Ejecutor, p dominio.Producto, fijar func() error) error) (FotoGuardada, error) {
	s.muFoto.Lock()
	defer s.muFoto.Unlock()
	p, err := s.repo.LeerProducto(ctx, s.base.Lector(), id)
	if err != nil {
		return FotoGuardada{}, err
	}
	if esperada != nil && !mismaFoto(p.FotoPath, *esperada) {
		return FotoGuardada{}, ErrFotoCambio
	}
	if s.fotos == nil {
		return FotoGuardada{}, ErrFotoNoGuardada
	}
	nombre := dominio.NombreFoto(id, v.Bytes, v.Formato)
	if err := s.fotos.Escribir(ctx, nombre, v.Bytes); err != nil {
		slog.Error("fotos: no se pudo escribir", "producto", id, "error", err)
		return FotoGuardada{}, ErrFotoNoGuardada
	}
	if atrib != nil {
		if err := s.guardarAtribucionFoto(ctx, nombre, *atrib); err != nil {
			slog.Error("fotos: no se pudo escribir la atribución", "producto", id, "error", err)
			return FotoGuardada{}, ErrFotoNoGuardada
		}
	} else if arch, ok := s.fotos.(AtribucionesFoto); ok {
		// Foto propia: si antes hubo una sugerida con los mismos bytes (mismo nombre), su atribución no se hereda.
		if err := arch.BorrarAtribucion(ctx, nombre); err != nil {
			slog.Error("fotos: no se pudo quitar la atribución", "producto", id, "error", err)
			return FotoGuardada{}, ErrFotoNoGuardada
		}
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		actual, err := s.repo.LeerProducto(ctx, tx, id)
		if err != nil {
			return err
		}
		if esperada != nil && !mismaFoto(actual.FotoPath, *esperada) {
			return ErrFotoCambio
		}
		fijar := func() error {
			ok, err := s.repo.FijarFoto(ctx, tx, id, actual.FotoPath, &nombre)
			if err == nil && !ok {
				err = ErrFotoCambio
			}
			return err
		}
		if enTx != nil {
			return enTx(tx, actual, fijar)
		}
		return fijar()
	})
	_, deDominio := errors.AsType[*dominio.Error](err)
	switch {
	case errors.Is(err, ErrFotoCambio), errors.Is(err, dominio.ErrNoExiste), deDominio:
		return FotoGuardada{}, err
	case err != nil:
		slog.Error("fotos: no se pudo fijar foto_path", "producto", id, "error", err)
		return FotoGuardada{}, fmt.Errorf("%w: %v", ErrFotoNoGuardada, err)
	}
	return FotoGuardada{Nombre: nombre, Formato: v.Formato, Ancho: v.Ancho, Alto: v.Alto}, nil
}

// VolverAFoto deja como vigente una foto anterior del producto que sigue en
// disco (RF-56), sin recodificarla y con la atribución que tenía (RF-12).
// actual y anterior son los hashes de las dos fotos: si la vigente ya no es
// actual, ErrFotoCambio; si no hay archivo de la anterior, ErrSinFoto.
func (s *Servicio) VolverAFoto(ctx context.Context, productoID int64, actual, anterior string) (FotoGuardada, error) {
	s.muFoto.Lock()
	defer s.muFoto.Unlock()
	if s.fotos == nil {
		return FotoGuardada{}, ErrSinFoto
	}
	var g FotoGuardada
	for _, nombre := range dominio.NombresDeFoto(productoID, anterior) {
		b, err := s.fotos.Leer(ctx, nombre)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return FotoGuardada{}, fmt.Errorf("leer foto anterior del producto %d: %w", productoID, err)
		}
		cfg, formato, err := image.DecodeConfig(bytes.NewReader(b))
		if err != nil {
			return FotoGuardada{}, fmt.Errorf("foto anterior del producto %d: %w", productoID, err)
		}
		g = FotoGuardada{Nombre: nombre, Formato: formato, Ancho: cfg.Width, Alto: cfg.Height}
		break
	}
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		p, err := s.repo.LeerProducto(ctx, tx, productoID)
		if err != nil {
			return err
		}
		if g.Nombre == "" {
			return ErrSinFoto
		}
		if p.FotoPath == nil || dominio.HashFoto(*p.FotoPath) != actual {
			return ErrFotoCambio
		}
		ok, err := s.repo.FijarFoto(ctx, tx, productoID, p.FotoPath, &g.Nombre)
		if err != nil {
			return fmt.Errorf("volver a la foto anterior del producto %d: %w", productoID, err)
		}
		if !ok {
			return ErrFotoCambio
		}
		return nil
	})
	if err != nil {
		return FotoGuardada{}, err
	}
	return g, nil
}

// mismaFoto compara la foto vigente con la esperada ("" = sin foto).
func mismaFoto(actual *string, esperada string) bool {
	if actual == nil {
		return esperada == ""
	}
	return *actual == esperada
}

// QuitarFoto pone foto_path en NULL; el archivo queda en disco (C1). Sin foto no hace nada.
func (s *Servicio) QuitarFoto(ctx context.Context, productoID int64) error {
	s.muFoto.Lock()
	defer s.muFoto.Unlock()
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		actual, err := s.repo.LeerProducto(ctx, tx, productoID)
		if err != nil {
			return err
		}
		if actual.FotoPath == nil {
			return nil
		}
		ok, err := s.repo.FijarFoto(ctx, tx, productoID, actual.FotoPath, nil)
		if err != nil {
			return fmt.Errorf("quitar foto del producto %d: %w", productoID, err)
		}
		if !ok {
			return ErrFotoCambio
		}
		return nil
	})
}

// LeerFoto devuelve la foto vigente; ErrSinFoto si no tiene o falta el archivo.
func (s *Servicio) LeerFoto(ctx context.Context, productoID int64) (FotoLeida, error) {
	p, err := s.repo.LeerProducto(ctx, s.base.Lector(), productoID)
	if err != nil {
		return FotoLeida{}, err
	}
	if p.FotoPath == nil || s.fotos == nil {
		return FotoLeida{}, ErrSinFoto
	}
	b, err := s.fotos.Leer(ctx, *p.FotoPath)
	if errors.Is(err, fs.ErrNotExist) {
		return FotoLeida{}, ErrSinFoto
	}
	if err != nil {
		return FotoLeida{}, fmt.Errorf("leer foto del producto %d: %w", productoID, err)
	}
	return FotoLeida{Nombre: *p.FotoPath, Formato: dominio.FormatoDeNombreFoto(*p.FotoPath), Bytes: b}, nil
}
