package servicio

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// PlazoPrueba acota un envío pedido desde la pantalla, incluida la espera del que esté imprimiendo: pasado el plazo
// no sale nada.
const PlazoPrueba = 8 * time.Second

var (
	// ErrPinCajon: la conexión pedida para probar el cajón no es 2 ni 5.
	ErrPinCajon = errors.New("hardware: el pin del cajón es 2 o 5")
	// ErrCajonSinRegistrar: salió el pulso y no se pudo auditar.
	ErrCajonSinRegistrar = errors.New("hardware: el pulso del cajón no quedó registrado")
	// ErrPanelOcupado: ya hay otra prueba enviándose.
	ErrPanelOcupado = errors.New("hardware: ya hay una prueba de impresora en curso")
)

// DuenoPIN verifica el PIN del Dueño (lo cumple *usuarios.Servicio).
type DuenoPIN interface {
	Dueno(ctx context.Context) (usuarios.Usuario, error)
	RequierePIN(ctx context.Context, s usuarios.Solicitud) (usuarios.Autorizacion, error)
}

// Auditor escribe en LOG_AUDITORIA (lo cumple *auditoria.Servicio).
type Auditor interface {
	RegistrarSolo(ctx context.Context, e auditoria.Entrada) (int64, error)
}

type detalleCajonPrueba struct {
	Origen   string `json:"origen"`
	Envio    string `json:"envio"`
	Conexion int    `json:"conexion"` // 2 o 5; sin "pin" en la clave, que la auditoría la redacta
}

// Panel son las acciones sobre la impresora pedidas desde la pantalla (Local y equipos, primer uso). Mandan en el
// momento, por el mismo adaptador que los workers (su cerrojo evita que se mezclen), y nunca quedan en el outbox:
// si fallan, nada se reintenta después.
type Panel struct {
	m          *Manejadores
	encontrada func() bool
	dueno      DuenoPIN
	aud        Auditor
	// enviando deja pasar una prueba a la vez: las demás no se encolan delante del ticket de una venta.
	enviando sync.Mutex
}

// NuevoPanel arma el panel; encontrada mira el dispositivo sin escribirle.
func NuevoPanel(m *Manejadores, encontrada func() bool, dueno DuenoPIN, aud Auditor) *Panel {
	return &Panel{m: m, encontrada: encontrada, dueno: dueno, aud: aud}
}

// Encontrada dice si hay una impresora conectada.
func (p *Panel) Encontrada() bool { return p.encontrada() }

// Avisos son las fallas de impresión y del cajón de esa caja que siguen vigentes: las pide al volver la conexión, porque
// un aviso por WebSocket que no llegó no se repite.
func (p *Panel) Avisos(dispositivoID int64) []AvisoVigente { return p.m.avisosVigentes(dispositivoID) }

func (p *Panel) enviar(ctx context.Context, datos []byte) error {
	if !p.enviando.TryLock() {
		return ErrPanelOcupado
	}
	defer p.enviando.Unlock()
	ctx, cancelar := context.WithTimeout(ctx, PlazoPrueba)
	defer cancelar()
	return p.m.d.Impresora.Enviar(ctx, datos)
}

// ImprimirPrueba manda la página de prueba (encabezado, acentos y corte), sin pulso de cajón.
func (p *Panel) ImprimirPrueba(ctx context.Context) error {
	comercio, columnas, _ := p.m.vigente()
	datos, err := dominio.PaginaPrueba(comercio, columnas)
	if err != nil {
		return fmt.Errorf("hardware: página de prueba: %w", err)
	}
	return p.enviar(ctx, datos)
}

// AbrirCajon manda un pulso para probar el cajón (RN-21): PIN del Dueño siempre y CAJON_ABIERTO si salió o pudo salir.
// cajonPin nil = el configurado; 2 o 5 prueba la otra conexión sin guardarla.
func (p *Panel) AbrirCajon(ctx context.Context, pin registro.Secreto, cajonPin *int) error {
	p.m.mu.RLock()
	conexion := p.m.d.Config.CajonPin
	p.m.mu.RUnlock()
	if cajonPin != nil {
		conexion = *cajonPin
	}
	if conexion != 2 && conexion != 5 {
		return ErrPinCajon
	}
	pulso, err := dominio.PulsoCajon(conexion)
	if err != nil {
		return fmt.Errorf("hardware: %w", err)
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return errors.New("hardware: pedido sin dispositivo")
	}
	dueno, err := p.dueno.Dueno(ctx)
	if err != nil {
		return err
	}
	operadorID := operador.ID(ctx, dueno.ID)
	aut, err := p.dueno.RequierePIN(ctx, usuarios.Solicitud{
		Accion: AccionCajonAbierto, OperadorID: operadorID, DispositivoID: disp.ID, PIN: pin,
	})
	if err != nil {
		return err
	}
	errEnvio := p.enviar(ctx, pulso)
	envio := "ok"
	switch {
	case errors.Is(errEnvio, ErrIncierto):
		envio = "incierto"
	case errEnvio != nil:
		return errEnvio
	}
	// El pulso ya salió: se audita aunque la pantalla haya cortado el pedido.
	if _, err := p.aud.RegistrarSolo(context.WithoutCancel(ctx), auditoria.Entrada{
		UsuarioID: operadorID, AutorizadoPor: &aut.AutorizadoPor, DispositivoID: disp.ID,
		Accion: AccionCajonAbierto, Entidad: "cajon",
		Detalle: detalleCajonPrueba{Origen: "configuracion", Envio: envio, Conexion: conexion},
	}); err != nil {
		return errors.Join(ErrCajonSinRegistrar, err, errEnvio)
	}
	return errEnvio
}
