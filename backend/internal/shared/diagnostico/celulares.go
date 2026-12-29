package diagnostico

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"pos/backend/internal/shared/config"
)

// Renglón «Celulares» (T-AND1-01): lo que Tailscale dice de sí mismo, con dos consultas de solo lectura. Nunca da FALLA:
// la caja no depende de los celulares.

// diasAvisoClave: con cuánta anticipación se avisa que vence la clave de la PC en Tailscale.
const diasAvisoClave = 30

type estadoTailscale struct {
	BackendState string
	Self         struct {
		DNSName   string
		KeyExpiry *time.Time // nil = no vence
	}
}

type serveTailscale struct {
	Web map[string]struct {
		Handlers map[string]struct{ Proxy string }
	}
	AllowFunnel map[string]bool
	// Foreground son los `serve` y `funnel` que alguien dejó corriendo en una terminal.
	Foreground map[string]serveTailscale
}

// conFunnel dice si hay algo publicado en internet, guardado o en una terminal.
func (s serveTailscale) conFunnel() bool {
	for _, prendido := range s.AllowFunnel {
		if prendido {
			return true
		}
	}
	for _, f := range s.Foreground {
		if f.conFunnel() {
			return true
		}
	}
	return false
}

// ChequearCelulares usa las variables de la unidad pos.service o, sin unidad, las del proceso.
func ChequearCelulares(ctx context.Context, sis Sistema, u Unidad, getenv func(string) string, ahora time.Time) Resultado {
	origen, direccion := u.OrigenRemoto, u.DireccionRemota
	if !u.Existe && getenv != nil {
		origen, direccion = getenv("POS_ORIGEN_REMOTO"), getenv("POS_DIRECCION_REMOTA")
	}
	r, _ := chequearAcceso(ctx, sis, origen, direccion, ahora)
	return r
}

// chequearAcceso devuelve el resultado para la consola y la frase corta para la pantalla.
func chequearAcceso(ctx context.Context, sis Sistema, origen, direccion string, ahora time.Time) (Resultado, string) {
	if origen == "" {
		return ok(EtCelulares, "sin configurar: se usa solo la PC."), "Sin configurar"
	}
	if direccion == "" {
		direccion = config.DireccionRemotaPorDefecto
	}
	mal := func(corto, detalle string) (Resultado, string) { return aviso(EtCelulares, detalle), corto }
	o, err := url.Parse(origen)
	if err != nil {
		return mal("Dirección mal puesta", "POS_ORIGEN_REMOTO no es una dirección. Volvé a configurar los celulares.")
	}

	var estado estadoTailscale
	var serve serveTailscale
	for _, c := range []struct {
		destino any
		args    []string
	}{
		{&estado, []string{"status", "--json", "--peers=false"}}, // los demás equipos no hacen falta
		{&serve, []string{"serve", "status", "--json"}},
	} {
		salida, err := sis.Ejecutar(ctx, "tailscale", c.args...)
		if errors.Is(err, ErrSinComando) {
			return mal("Falta Tailscale", "Tailscale no está instalado.")
		}
		if err != nil || json.Unmarshal([]byte(salida), c.destino) != nil {
			return mal(sinRevisar, "no se pudo consultar Tailscale.")
		}
	}

	puerto := o.Port()
	if puerto == "" {
		puerto = "443"
	}
	nombre := strings.TrimSuffix(estado.Self.DNSName, ".")
	vence := estado.Self.KeyExpiry
	switch {
	case estado.BackendState != "Running":
		return mal("Tailscale sin conectar", "Tailscale no está conectado.")
	case serve.conFunnel():
		return mal("Funnel prendido: apagalo", "Funnel está prendido y publica la PC en internet: apagalo.")
	case !strings.EqualFold(nombre, o.Hostname()):
		return mal("Cambió el nombre de la PC", "la PC se llama "+nombre+" en Tailscale y los celulares entran por "+
			o.Hostname()+". Volvé a configurarlos.")
	case serve.Web[o.Hostname()+":"+puerto].Handlers["/"].Proxy != "http://"+direccion:
		return mal("Falta el reenvío de Tailscale", "`tailscale serve` no reenvía "+origen+" a "+direccion+".")
	case vence != nil && !vence.After(ahora):
		return mal("Venció la clave de Tailscale", "venció la clave de esta PC en Tailscale: volvé a conectarla.")
	case vence != nil && vence.Before(ahora.AddDate(0, 0, diasAvisoClave)):
		cuando := vence.In(BuenosAires).Format("02/01/2006")
		return mal("La clave vence el "+cuando, "la clave de esta PC en Tailscale vence el "+cuando+
			": desactivá el vencimiento.")
	}
	return ok(EtCelulares, "Tailscale conectado y reenviando "+origen+", Funnel apagado."), "Listo"
}
