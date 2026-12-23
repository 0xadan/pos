package servicio

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// EntradaCacheEAN es lo que una fuente contestó sobre un código (RF-12, ADR
// 0080). Vieja marca una fila del formato anterior (una sola fuente, sin
// foto): se vuelve a consultar y, si la fuente no responde, sigue sirviendo.
type EntradaCacheEAN struct {
	Encontrado   bool
	Resultado    dominio.ResultadoEAN
	ConsultadoEn time.Time
	Vieja        bool
}

// FilaCacheEAN es una fila de CACHE_EAN (RF-12): una entrada por fuente. Lo
// encontrado no vence; un "no encontrado" vence a
// dominio.VencimientoEANNoEncontrado; las fallas no se guardan.
type FilaCacheEAN struct {
	Codigo       string
	Entradas     map[string]EntradaCacheEAN
	ConsultadoEn time.Time
}

// FijarFuentesEAN fija las fuentes de códigos en el orden de la cadena
// (RF-12, ADR 0080). Se llama al armar, antes de atender pedidos.
func (s *Servicio) FijarFuentesEAN(fuentes ...ConsultorEAN) { s.fuentesEAN = fuentes }

// FijarConsultorEAN fija una sola fuente (nil = sin consulta). Se llama al armar.
func (s *Servicio) FijarConsultorEAN(c ConsultorEAN) {
	if c == nil {
		s.fuentesEAN = nil
		return
	}
	s.fuentesEAN = []ConsultorEAN{c}
}

// FijarFuenteEANPrendida fija cómo se lee si una fuente está prendida en
// Configuración (fuentes_codigos); se lee en cada consulta, sin reinicio.
// Sin fijar, todas están prendidas.
func (s *Servicio) FijarFuenteEANPrendida(f func(fuente string) bool) { s.fuenteEANPrendida = f }

// FijarPlazoCadenaEAN cambia el plazo de toda la cadena de fuentes (por
// defecto dominio.PlazoCadenaEAN). Se llama al armar.
func (s *Servicio) FijarPlazoCadenaEAN(d time.Duration) { s.plazoCadenaEAN = d }

// fuentesEANActivas son las fuentes prendidas, en el orden de la cadena.
func (s *Servicio) fuentesEANActivas() []ConsultorEAN {
	if s.fuenteEANPrendida == nil {
		return s.fuentesEAN
	}
	activas := make([]ConsultorEAN, 0, len(s.fuentesEAN))
	for _, f := range s.fuentesEAN {
		if s.fuenteEANPrendida(f.Fuente()) {
			activas = append(activas, f)
		}
	}
	return activas
}

// ConsultarEAN arma lo que necesita el alta al cargar un código (RF-12,
// CP-13): código ya cargado → existe_producto; no EAN-8/13 válido →
// no_consultable; si no, recorre las fuentes prendidas en orden (ADR 0080):
// cada una sale de la caché si su entrada sigue vigente y, si no, se consulta
// y se guarda. A la segunda fuente solo se le pregunta si la primera no
// encontró o trajo un nombre pobre (lo que ya tiene en la caché se usa igual). Una fuente caída, lenta o con una respuesta rara no
// corta nada: se sigue con la otra y sus fallas no se guardan. Solo lo que no
// es un código de barras da datos_invalidos: todo lo demás es una respuesta
// para que el alta siga.
func (s *Servicio) ConsultarEAN(ctx context.Context, codigo string) (dominio.RespuestaEAN, error) {
	if err := validarFormatoCodigo(codigo); err != nil {
		return dominio.RespuestaEAN{}, err
	}
	var (
		resp dominio.RespuestaEAN
		fila FilaCacheEAN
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
		fila, _, err = s.repo.LeerCacheEAN(ctx, q, codigo)
		return err
	})
	if err != nil {
		return dominio.RespuestaEAN{}, err
	}
	if resp.Estado != "" {
		return resp, nil
	}
	return s.consultarCadenaEAN(ctx, codigo, fila)
}

// consultarCadenaEAN recorre las fuentes prendidas con lo que ya hay en la
// caché y guarda lo nuevo.
func (s *Servicio) consultarCadenaEAN(ctx context.Context, codigo string, fila FilaCacheEAN) (dominio.RespuestaEAN, error) {
	var resp dominio.RespuestaEAN
	activas := s.fuentesEANActivas()
	if len(activas) == 0 {
		return dominio.RespuestaEAN{Estado: dominio.EstadoEANSinConexion}, nil
	}

	ahora := s.reloj.Ahora()
	entradas := make(map[string]EntradaCacheEAN, len(fila.Entradas)+len(activas))
	for f, e := range fila.Entradas {
		entradas[f] = e
	}
	plazo := s.plazoCadenaEAN
	if plazo <= 0 {
		plazo = dominio.PlazoCadenaEAN
	}
	// La cadena no se corta si la pantalla deja de esperar (su corte es más corto): lo que llegue queda en la
	// caché para la próxima lectura del mismo código.
	ctxCadena, cancelar := context.WithTimeout(context.WithoutCancel(ctx), plazo)
	defer cancelar()
	var (
		orden       = make([]string, 0, len(activas))
		encontrados = map[string]dominio.ResultadoEAN{}
		vistas      []string
		consultadas int
		cambio      bool
		huboFalla   bool
	)
	for i, f := range activas {
		nombre := f.Fuente()
		orden = append(orden, nombre)
		e, hay := entradas[nombre]
		if hay && !e.Vieja && (e.Encontrado || ahora.Sub(e.ConsultadoEn) <= dominio.VencimientoEANNoEncontrado) {
			// Lo que ya está en la caché se usa siempre: no cuesta un pedido.
			vistas = append(vistas, nombre)
			if e.Encontrado {
				encontrados[nombre] = e.Resultado
			}
			continue
		}
		if i > 0 && !faltanDatosEAN(orden[:i], encontrados) {
			continue // con lo que hay alcanza: a esta fuente no se le pregunta
		}
		var (
			res    dominio.ResultadoEAN
			errFte = dominio.ErrEANSinConexion // plazo de la cadena vencido: no se consulta
		)
		if ctxCadena.Err() == nil {
			consultadas++
			res, errFte = f.Consultar(ctxCadena, codigo)
		}
		switch {
		case errFte == nil:
			res.Codigo = codigo
			entradas[nombre] = EntradaCacheEAN{Encontrado: true, Resultado: res, ConsultadoEn: ahora}
			encontrados[nombre] = res
			vistas, cambio = append(vistas, nombre), true
		case errors.Is(errFte, dominio.ErrEANNoEncontrado):
			entradas[nombre] = EntradaCacheEAN{ConsultadoEn: ahora}
			vistas, cambio = append(vistas, nombre), true
		default:
			huboFalla = true
			if !errors.Is(errFte, dominio.ErrEANSinConexion) {
				slog.WarnContext(ctx, "consulta EAN fallida", "ean", codigo, "fuente", nombre, "error", errFte)
			}
			if hay && e.Vieja && e.Encontrado { // la fila vieja sigue sirviendo
				encontrados[nombre] = e.Resultado
				vistas = append(vistas, nombre)
			}
		}
	}
	if cambio {
		nueva := FilaCacheEAN{Codigo: codigo, Entradas: entradas, ConsultadoEn: ahora}
		// Se guarda aunque la pantalla ya no espere la respuesta.
		ctxGuardar := context.WithoutCancel(ctx)
		if err := s.base.EnTransaccion(ctxGuardar, func(tx db.Ejecutor) error {
			return s.repo.GuardarCacheEAN(ctxGuardar, tx, nueva)
		}); err != nil {
			// La caché no corta el alta: se responde igual.
			slog.WarnContext(ctx, "no se pudo guardar la caché EAN", "ean", codigo, "error", err)
		}
	}

	resp = dominio.CombinarEAN(orden, encontrados)
	resp.DesdeCache = consultadas == 0
	switch {
	case len(encontrados) > 0:
		resp.Estado = dominio.EstadoEANEncontrado
		if resp.Fuente == "" {
			resp.Fuente = strings.Join(vistas, "+")
		}
	case huboFalla:
		return dominio.RespuestaEAN{Estado: dominio.EstadoEANSinConexion}, nil
	default:
		resp = dominio.RespuestaEAN{Estado: dominio.EstadoEANNoEncontrado, Fuente: strings.Join(vistas, "+"),
			DesdeCache: consultadas == 0}
	}
	return resp, nil
}

// faltanDatosEAN dice si hay que seguir con la fuente siguiente: nada
// encontrado todavía, o el nombre que hay es pobre.
func faltanDatosEAN(orden []string, encontrados map[string]dominio.ResultadoEAN) bool {
	for _, f := range orden {
		if r, hay := encontrados[f]; hay && !dominio.NombrePobreEAN(r) {
			return false
		}
	}
	return true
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
