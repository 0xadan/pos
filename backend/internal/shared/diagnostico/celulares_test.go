// T-AND1-01 tanda 2: renglón «Celulares» del diagnóstico (RF-23, RNF-04, ADR 0070). Tailscale simulado con el puerto
// Sistema: nunca el real.
//
// Contrato:
//
//	const EtCelulares = "Celulares"
//	Unidad.OrigenRemoto, Unidad.DireccionRemota   // ParsearUnidad los toma de POS_ORIGEN_REMOTO y POS_DIRECCION_REMOTA
//	func ChequearCelulares(ctx context.Context, sis Sistema, u Unidad, getenv func(string) string, ahora time.Time) Resultado
//	    // con unidad, sus variables; sin unidad, getenv. Dirección vacía = 127.0.0.1:7071.
//	    // Solo corre «tailscale status --json --peers=false» y «tailscale serve status --json».
//	ParametrosPantalla.OrigenRemoto, ParametrosPantalla.DireccionRemota
//	    // renglón "celulares" («Celulares»); sin origen no se ejecuta tailscale
package diagnostico_test

import (
	"strings"
	"testing"

	d "pos/backend/internal/shared/diagnostico"
	"pos/backend/internal/shared/diagnostico/adaptadores/falso"
)

const (
	cmdEstado = "tailscale status --json --peers=false" // sin los demás equipos de la red
	cmdServe  = "tailscale serve status --json"

	estadoBien = `{"BackendState":"Running","Self":{"DNSName":"pc.prueba.ts.net."},
		"User":{"1":{"LoginName":"MARCA-CUENTA@ejemplo"}}}`
	serveBien = `{"TCP":{"443":{"HTTPS":true}},"Web":{"pc.prueba.ts.net:443":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:7071"}}}}}`
)

var unidadCel = d.Unidad{Existe: true, OrigenRemoto: "https://pc.prueba.ts.net", DireccionRemota: "127.0.0.1:7071"}

func tailscale(estado, serve string) *falso.Sistema {
	s := falso.Nuevo()
	s.Comando(cmdEstado, estado, nil)
	s.Comando(cmdServe, serve, nil)
	return s
}

func sinEntorno(string) string { return "" }

func soloConsultas(t *testing.T, s *falso.Sistema) {
	t.Helper()
	for _, c := range s.Ejecutados {
		if c != cmdEstado && c != cmdServe {
			t.Errorf("ejecutó %q", c)
		}
	}
}

func TestCelulares(t *testing.T) {
	estado := func(nombre, extra string) string {
		return `{"BackendState":"Running","Self":{"DNSName":"` + nombre + `"` + extra + `}}`
	}
	casos := []struct {
		nombre, estado, serve string
		marca                 d.Marca
		contiene              []string
	}{
		{"todo bien", estadoBien, serveBien, d.OK, nil},
		{"sin conectar", `{"BackendState":"NeedsLogin","Self":{"DNSName":""}}`, serveBien, d.Aviso, nil},
		{"apagado", `{"BackendState":"Stopped","Self":{"DNSName":"pc.prueba.ts.net."}}`, serveBien, d.Aviso, nil},
		{"cambió el nombre", estado("otra.prueba.ts.net.", ""), serveBien, d.Aviso, nil},
		{"sin serve", estadoBien, `{}`, d.Aviso, nil},
		{"serve al puerto de la caja", estadoBien, strings.Replace(serveBien, ":7071", ":7070", 1), d.Aviso, nil},
		{"Funnel prendido", estadoBien, strings.TrimSuffix(serveBien, "}") + `,"AllowFunnel":{"pc.prueba.ts.net:443":true}}`, d.Aviso, []string{"Funnel"}},
		{"Funnel dejado en una terminal", estadoBien, strings.TrimSuffix(serveBien, "}") +
			`,"Foreground":{"abc":{"AllowFunnel":{"pc.prueba.ts.net:8443":true}}}}`, d.Aviso, []string{"Funnel"}},
		{"clave vencida", estado("pc.prueba.ts.net.", `,"KeyExpiry":"2026-12-01T00:00:00Z"`), serveBien, d.Aviso, nil},
		{"clave por vencer", estado("pc.prueba.ts.net.", `,"KeyExpiry":"2026-12-19T00:00:00Z"`), serveBien, d.Aviso, nil},
		{"respuesta ilegible", `no es JSON`, serveBien, d.Aviso, nil},
		{"serve ilegible", estadoBien, `no es JSON`, d.Aviso, nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := tailscale(c.estado, c.serve)
			r := d.ChequearCelulares(ctx, s, unidadCel, sinEntorno, ahora)
			esperar(t, r, d.EtCelulares, c.marca, c.contiene...)
			if strings.Contains(r.Detalle, "MARCA-CUENTA") {
				t.Errorf("el detalle trae la cuenta: %q", r.Detalle)
			}
			soloConsultas(t, s)
		})
	}
}

// Siempre OK o AVISO, nunca FALLA: sin Tailscale o sin configurar no rompe el diagnóstico.
func TestCelulares_NuncaFalla(t *testing.T) {
	sinPrograma := falso.Nuevo()
	sinPrograma.Comando(cmdEstado, "", d.ErrSinComando)
	sinPrograma.Comando(cmdServe, "", d.ErrSinComando)
	if r := d.ChequearCelulares(ctx, sinPrograma, unidadCel, sinEntorno, ahora); r.Marca != d.Aviso || r.Etiqueta != d.EtCelulares {
		t.Errorf("configurado y sin Tailscale = %+v; quiero AVISO", r)
	}
	for _, s := range []*falso.Sistema{falso.Nuevo(), tailscale(estadoBien, serveBien)} {
		if r := d.ChequearCelulares(ctx, s, d.Unidad{Existe: true}, sinEntorno, ahora); r.Marca == d.Falla || r.Detalle == "" {
			t.Errorf("sin configurar = %+v", r)
		}
		soloConsultas(t, s)
	}
}

// Sin unidad pos.service, las variables del proceso.
func TestCelulares_SinUnidad(t *testing.T) {
	env := func(k string) string {
		return map[string]string{"POS_ORIGEN_REMOTO": "https://pc.prueba.ts.net"}[k]
	}
	s := tailscale(estadoBien, serveBien)
	esperar(t, d.ChequearCelulares(ctx, s, d.Unidad{}, env, ahora), d.EtCelulares, d.OK)
	if len(s.Ejecutados) == 0 {
		t.Error("no consultó Tailscale")
	}
}

// RNF-04: del Environment se toman solo las variables que hacen falta.
func TestParsearUnidad_Celulares(t *testing.T) {
	u := d.ParsearUnidad("LoadState=loaded\nUser=pos\nSupplementaryGroups=\nEnvironment=POS_ARCA=homologacion " +
		"POS_ORIGEN_REMOTO=https://pc.prueba.ts.net POS_DIRECCION_REMOTA=127.0.0.1:7071\nMainPID=1\n")
	if u.OrigenRemoto != "https://pc.prueba.ts.net" || u.DireccionRemota != "127.0.0.1:7071" || u.POSARCA != "homologacion" {
		t.Errorf("unidad = %+v", u)
	}
}

// ADR 0070: el informe pasa de 13 a 14 renglones y «Celulares» va último.
func TestDiagnosticar_Catorce(t *testing.T) {
	s, _, p := entornoOK()
	s.Comando(cmdUnid, "LoadState=loaded\nUser=pos\nSupplementaryGroups=\nEnvironment=POS_ARCA=homologacion "+
		"POS_ORIGEN_REMOTO=https://pc.prueba.ts.net\nMainPID=4242\n", nil)
	s.Comando(cmdEstado, estadoBien, nil)
	s.Comando(cmdServe, serveBien, nil)
	i := d.Diagnosticar(ctx, p)
	if len(i.Resultados) != 14 {
		t.Fatalf("renglones = %d; quiero 14", len(i.Resultados))
	}
	esperar(t, i.Resultados[13], d.EtCelulares, d.OK)
	if i.Codigo() != 0 || strings.Contains(i.Texto(), "MARCA-CUENTA") {
		t.Errorf("código %d, texto:\n%s", i.Codigo(), i.Texto())
	}
}

func TestPantalla_Celulares(t *testing.T) {
	rutas := d.Rutas{Datos: datos, Config: cfg, Backups: backups, Secretos: secretos, Impresora: "falso"}
	renglon := func(s *falso.Sistema, origen string) (d.Renglon, bool) {
		for _, r := range d.Pantalla(ctx, d.ParametrosPantalla{Sis: s, Rutas: rutas, Version: "1", Ahora: ahora,
			OrigenRemoto: origen, DireccionRemota: "127.0.0.1:7071"}) {
			if r.Que == "celulares" {
				return r, true
			}
		}
		return d.Renglon{}, false
	}
	for _, c := range []struct{ serve, estado string }{{serveBien, d.PantallaOK}, {`{}`, d.PantallaAviso}} {
		r, hay := renglon(tailscale(estadoBien, c.serve), "https://pc.prueba.ts.net")
		if !hay || r.Estado != c.estado || r.Detalle == "" || len([]rune(r.Detalle)) > 40 || d.NombreRenglon("celulares") != "Celulares" {
			t.Errorf("renglón = %+v (hay %v); quiero %s, corto", r, hay, c.estado)
		}
	}
	s := tailscale(estadoBien, serveBien)
	renglon(s, "")
	for _, e := range s.Ejecutados {
		if strings.HasPrefix(e, "tailscale") {
			t.Errorf("sin configurar ejecutó %q", e)
		}
	}
}
