// Pruebas del logger: RNF-04 (nunca se escriben secretos en logs) y
// RNF-15 (fechas en UTC). T-PC1-01. Desde T-PC1-03 (b): EsSensible,
// RedactarJSON y RedactarTexto para ultimo_error del outbox y detalle_json.
package registro_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/registro"
)

var formatos = []string{"texto", "json"}

func nuevo(t *testing.T, formato string) (*slog.Logger, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	lg, err := registro.Nuevo(&buf, formato, slog.LevelDebug)
	if err != nil {
		t.Fatalf("Nuevo(%q): %v", formato, err)
	}
	if lg == nil {
		t.Fatalf("Nuevo(%q) devolvió nil", formato)
	}
	return lg, &buf
}

// verificar exige que la salida tenga cada visible y ningún oculto.
func verificar(t *testing.T, salida string, visibles, ocultos []string) {
	t.Helper()
	for _, v := range visibles {
		if !strings.Contains(salida, v) {
			t.Errorf("falta %q en la salida:\n%s", v, salida)
		}
	}
	for _, o := range ocultos {
		if strings.Contains(salida, o) {
			t.Errorf("se filtró %q en la salida:\n%s", o, salida)
		}
	}
}

// credencial implementa slog.LogValuer y expone un campo sensible.
type credencial struct{ usuario, password string }

func (c credencial) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("usuario", c.usuario),
		slog.String("password", c.password), // guardarrailes:permitir campo sensible a propósito (prueba del filtro)
	)
}

// valorDiferido es un LogValuer que resuelve a un string.
type valorDiferido string

func (v valorDiferido) LogValue() slog.Value { return slog.StringValue(string(v)) }

// RNF-04: claves sensibles (por segmento, sin importar mayúsculas) se redactan.
func TestFiltroSecretos(t *testing.T) {
	const secreto = "s3cr3t-valor-4242"
	claves := []string{
		// segmentos de la lista del plan
		"token", "clave", "secreto", "secret", "password", "contrasena", "pin",
		"frase", "cert", "certificado", "privada", "authorization", "apikey", "api_key",
		// mayúsculas
		"TOKEN", "Clave", "PIN", "Authorization", "API_KEY", "ApiKey",
		// compuestas: el segmento sensible está en cualquier posición
		// WSAA y credenciales de MP y terminales
		"sign", "Sign", "credencial", "mp_credenciales",
		// api key compuesta y camelCase
		"mp_api_key", "x_api_key", "x-api-key", "mp.api.key", "accessToken", "mpAPIKey", "APIKey", "pinDueno",
		"mp_token", "clave_datos", "cert_arca", "token_acceso", "pin_dueno", "clave_privada", "MP_ACCESS_TOKEN",
		// T-PC1-08 (a), deuda del ADR 0005: token de sesión por dispositivo y su cookie
		"sesion", "token_sesion", "pos_sesion", "Sesion", "sesionToken", "cookie", "Cookie", "Set-Cookie", "set_cookie",
	}
	for _, f := range formatos {
		for _, k := range claves {
			t.Run(f+"/"+k, func(t *testing.T) {
				lg, buf := nuevo(t, f)
				lg.Info("evento de prueba", k, secreto, "producto", "yerba")
				verificar(t, buf.String(), []string{"evento de prueba", "yerba", "REDACTADO"}, []string{secreto})
			})
		}
		t.Run(f+"/valor no string", func(t *testing.T) {
			lg, buf := nuevo(t, f)
			lg.Info("evento", "pin", 987654, "producto", "yerba")
			verificar(t, buf.String(), []string{"yerba", "REDACTADO"}, []string{"987654"})
		})
	}
}

// RNF-04: claves que contienen las letras pero no el segmento no se redactan.
func TestFiltroSecretos_SinFalsosPositivos(t *testing.T) {
	const valor = "valor-visible-77"
	claves := []string{"opinion", "spinner", "signo", "design", "apiRest", "keyboard", "concierto", "clavel", "pinta", "certeza", "total_centavos", "estado", "producto",
		// T-PC1-08 (a): campos de la sesión que se pueden registrar
		"dispositivo", "dispositivo_id", "emparejado", "operacion", "ajuste", "tipo", "nombre"}
	for _, f := range formatos {
		for _, k := range claves {
			t.Run(f+"/"+k, func(t *testing.T) {
				lg, buf := nuevo(t, f)
				lg.Info("evento", k, valor)
				verificar(t, buf.String(), []string{k, valor}, []string{"REDACTADO"})
			})
		}
	}
}

// RNF-04: grupos sensibles, With, LogValuer y tipo Secreto.
func TestFiltroSecretos_GruposWithLogValuer(t *testing.T) {
	const secreto = "s3cr3t-grupo-9191"
	casos := []struct {
		nombre   string
		loguear  func(lg *slog.Logger)
		visibles []string
	}{
		{"WithGroup sensible", func(lg *slog.Logger) {
			lg.WithGroup("token").Info("evento", "valor", secreto, "x", "y")
		}, []string{"evento"}},
		{"slog.Group sensible", func(lg *slog.Logger) {
			lg.Info("evento", slog.Group("secreto", slog.String("valor", secreto)), "producto", "yerba") // guardarrailes:permitir prueba del filtro
		}, []string{"evento", "yerba"}},
		{"hoja sensible dentro de grupo neutro", func(lg *slog.Logger) {
			lg.Info("evento", slog.Group("cuenta", slog.String("clave", secreto), slog.String("alias", "almacen"))) // guardarrailes:permitir prueba del filtro
		}, []string{"almacen", "REDACTADO"}},
		{"WithGroup neutro y hoja sensible", func(lg *slog.Logger) {
			lg.WithGroup("mp").Info("evento", "token", secreto, "cuenta", "almacen")
		}, []string{"almacen", "REDACTADO"}},
		{"With", func(lg *slog.Logger) {
			lg.With("password", secreto).Info("evento", "producto", "yerba")
		}, []string{"evento", "yerba", "REDACTADO"}},
		{"With grupo", func(lg *slog.Logger) {
			lg.With(slog.Group("arca", slog.String("cert", secreto), slog.String("cuit", "20123456789"))).Info("evento") // guardarrailes:permitir prueba del filtro
		}, []string{"20123456789", "REDACTADO"}},
		{"LogValuer con campo sensible", func(lg *slog.Logger) {
			lg.Info("evento", "cuenta", credencial{usuario: "ana", password: secreto})
		}, []string{"ana", "REDACTADO"}},
		{"LogValuer bajo clave sensible", func(lg *slog.Logger) {
			lg.Info("evento", "token", valorDiferido(secreto), "producto", "yerba")
		}, []string{"yerba", "REDACTADO"}},
		{"Secreto bajo clave neutra", func(lg *slog.Logger) {
			lg.Info("evento", "dato", registro.Secreto(secreto), "producto", "yerba")
		}, []string{"yerba", "REDACTADO"}},
		{"Secreto dentro de grupo neutro", func(lg *slog.Logger) {
			lg.Info("evento", slog.Group("cuenta", slog.Any("dato", registro.Secreto(secreto)), slog.String("alias", "almacen")))
		}, []string{"almacen", "REDACTADO"}},
	}
	for _, f := range formatos {
		for _, c := range casos {
			t.Run(f+"/"+c.nombre, func(t *testing.T) {
				lg, buf := nuevo(t, f)
				c.loguear(lg)
				verificar(t, buf.String(), c.visibles, []string{secreto})
			})
		}
	}
}

// RNF-04: el filtro mira atributos, no limpia el texto del mensaje.
func TestFiltroSecretos_MensajeIntacto(t *testing.T) {
	for _, f := range formatos {
		t.Run(f, func(t *testing.T) {
			lg, buf := nuevo(t, f)
			lg.Info("se renovó el token de prueba") // guardarrailes:permitir mensaje sin valor secreto (prueba del filtro)
			verificar(t, buf.String(), []string{"se renovó el token de prueba"}, nil)
		})
	}
}

// RNF-04: Secreto no se revela con fmt ni con encoding/json.
func TestSecreto_Formatos(t *testing.T) {
	const secreto = "s3cr3t-fmt-5150"
	s := registro.Secreto(secreto)

	if _, ok := any(s).(slog.LogValuer); !ok {
		t.Error("Secreto no implementa slog.LogValuer")
	}
	if _, ok := any(s).(fmt.Stringer); !ok {
		t.Error("Secreto no implementa fmt.Stringer")
	}
	if _, ok := any(s).(fmt.GoStringer); !ok {
		t.Error("Secreto no implementa fmt.GoStringer")
	}
	if _, ok := any(s).(json.Marshaler); !ok {
		t.Error("Secreto no implementa json.Marshaler")
	}

	envoltorio := struct {
		Dato registro.Secreto `json:"dato"`
	}{s}
	salidas := map[string]string{
		"%v":            fmt.Sprintf("%v", s),
		"%+v":           fmt.Sprintf("%+v", s),
		"%#v":           fmt.Sprintf("%#v", s),
		"%s":            fmt.Sprintf("%s", s),
		"%q":            fmt.Sprintf("%q", s),
		"%v en struct":  fmt.Sprintf("%v", envoltorio),
		"%+v en struct": fmt.Sprintf("%+v", envoltorio),
		"%#v en struct": fmt.Sprintf("%#v", envoltorio),
	}
	if lv, ok := any(s).(slog.LogValuer); ok {
		salidas["LogValue"] = lv.LogValue().Resolve().String()
	}
	if st, ok := any(s).(fmt.Stringer); ok {
		salidas["String"] = st.String()
	}
	j, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("json.Marshal(Secreto): %v", err)
	}
	salidas["json"] = string(j)
	j, err = json.Marshal(envoltorio)
	if err != nil {
		t.Fatalf("json.Marshal(struct): %v", err)
	}
	salidas["json en struct"] = string(j)

	for nombre, out := range salidas {
		if strings.Contains(out, secreto) {
			t.Errorf("%s revela el secreto: %s", nombre, out)
		}
		if !strings.Contains(out, "REDACTADO") {
			t.Errorf("%s = %q; quiero la marca REDACTADO", nombre, out)
		}
	}
}

// RNF-15: la hora del registro sale en UTC aunque el Record venga en otra zona.
func TestHoraUTC(t *testing.T) {
	art := time.FixedZone("ART", -3*60*60)
	hora := time.Date(2026, 11, 29, 15, 4, 5, 0, art) // 18:04:05 UTC

	for _, f := range formatos {
		t.Run(f, func(t *testing.T) {
			lg, buf := nuevo(t, f)
			r := slog.NewRecord(hora, slog.LevelInfo, "evento con hora fija", 0)
			if err := lg.Handler().Handle(context.Background(), r); err != nil {
				t.Fatalf("Handle: %v", err)
			}
			salida := strings.TrimSpace(buf.String())

			var valor string
			if f == "json" {
				var m map[string]any
				if err := json.Unmarshal([]byte(salida), &m); err != nil {
					t.Fatalf("la salida JSON no es válida: %v\n%s", err, salida)
				}
				valor, _ = m[slog.TimeKey].(string)
			} else {
				for _, campo := range strings.Fields(salida) {
					if v, ok := strings.CutPrefix(campo, slog.TimeKey+"="); ok {
						valor = v
					}
				}
			}
			if valor == "" {
				t.Fatalf("no encontré %q en la salida:\n%s", slog.TimeKey, salida)
			}
			got, err := time.Parse(time.RFC3339Nano, valor)
			if err != nil {
				t.Fatalf("hora %q no es RFC 3339: %v", valor, err)
			}
			if !strings.HasSuffix(valor, "Z") {
				t.Errorf("hora %q no está en UTC (quiero sufijo Z)", valor)
			}
			if !got.Equal(hora) {
				t.Errorf("hora = %v; quiero el mismo instante %v", got, hora.UTC())
			}
		})
	}
}

// 10.1 / RNF-04: formatos y nivel del logger.
func TestNuevo_FormatoYNivel(t *testing.T) {
	t.Run("json es una línea JSON por registro", func(t *testing.T) {
		lg, buf := nuevo(t, "json")
		lg.Info("uno", "producto", "yerba")
		lg.Warn("dos")
		lineas := strings.Split(strings.TrimSpace(buf.String()), "\n")
		if len(lineas) != 2 {
			t.Fatalf("quiero 2 líneas, hay %d:\n%s", len(lineas), buf.String())
		}
		for _, l := range lineas {
			var m map[string]any
			if err := json.Unmarshal([]byte(l), &m); err != nil {
				t.Errorf("línea no es JSON: %q: %v", l, err)
			}
		}
	})

	t.Run("texto usa clave=valor", func(t *testing.T) {
		lg, buf := nuevo(t, "texto")
		lg.Info("uno", "producto", "yerba")
		verificar(t, buf.String(), []string{"msg=uno", "producto=yerba"}, nil)
	})

	t.Run("respeta el nivel", func(t *testing.T) {
		var buf bytes.Buffer
		lg, err := registro.Nuevo(&buf, "json", slog.LevelWarn)
		if err != nil {
			t.Fatalf("Nuevo: %v", err)
		}
		lg.Info("no va")
		lg.Warn("si va")
		verificar(t, buf.String(), []string{"si va"}, []string{"no va"})
	})

	t.Run("formato desconocido", func(t *testing.T) {
		if _, err := registro.Nuevo(&bytes.Buffer{}, "xml", slog.LevelInfo); err == nil {
			t.Error("Nuevo con formato xml no devolvió error")
		}
	})
}

// RNF-04, T-PC1-03 (b): EsSensible es el mismo criterio del filtro de slog.
func TestEsSensible(t *testing.T) {
	sensibles := []string{
		"token", "clave", "secreto", "secret", "password", "contrasena", "pin", "frase", "cert",
		"certificado", "privada", "authorization", "apikey", "api_key", "sign", "credencial",
		"credenciales", "TOKEN", "Authorization", "mp_api_key", "x-api-key", "accessToken",
		"mpAPIKey", "access_token", "pinDueno", "clave_privada", "MP_ACCESS_TOKEN",
	}
	neutras := []string{
		"opinion", "spinner", "signo", "design", "apiRest", "keyboard", "clavel", "pinta",
		"certeza", "total_centavos", "estado", "producto", "venta_id", "",
	}
	for _, k := range sensibles {
		if !registro.EsSensible(k) {
			t.Errorf("EsSensible(%q) = false; quiero true", k)
		}
	}
	for _, k := range neutras {
		if registro.EsSensible(k) {
			t.Errorf("EsSensible(%q) = true; quiero false", k)
		}
	}
}

// RNF-04, T-PC1-08 (a), deuda del ADR 0005: el token de sesión viaja como
// "sesion"/"pos_sesion" y en cabeceras Cookie/Set-Cookie: sensibles. Los
// campos del detalle de auditoría de emparejar no lo son.
func TestEsSensible_SesionT08(t *testing.T) {
	for _, k := range []string{"sesion", "pos_sesion", "token_sesion", "Sesion", "SESION", "sesionToken", "cookie", "Set-Cookie", "Cookie"} {
		if !registro.EsSensible(k) {
			t.Errorf("EsSensible(%q) = false; quiero true", k)
		}
	}
	for _, k := range []string{"dispositivo", "dispositivo_id", "emparejado", "operacion", "ajuste", "entidad"} {
		if registro.EsSensible(k) {
			t.Errorf("EsSensible(%q) = true; quiero false", k)
		}
	}
	// detalle_json y textos: RedactarJSON también oculta "sesion".
	got, err := registro.RedactarJSON([]byte(`{"pos_sesion":"abc","ajuste":"dispositivo_emparejado"}`))
	if err != nil || string(got) != `{"ajuste":"dispositivo_emparejado","pos_sesion":"[REDACTADO]"}` {
		t.Errorf("RedactarJSON = %s, %v", got, err)
	}
}

// RNF-04, T-PC1-04 (a26, plan "Logs"): las claves de esta tarea son sensibles
// (pin_hash, frase, clave_datos, pepper) y los campos del detalle de auditoría
// del PIN rechazado no lo son (accion_solicitada, motivo).
func TestEsSensible_ClavesDeEstaTarea(t *testing.T) {
	for _, k := range []string{"pin_hash", "PinHash", "pinHash", "frase", "clave_datos", "ClaveDatos", "pepper", "pin_pepper", "Pepper"} {
		if !registro.EsSensible(k) {
			t.Errorf("EsSensible(%q) = false; quiero true", k)
		}
	}
	for _, k := range []string{"accion_solicitada", "motivo", "accion", "entidad", "dispositivo_id"} {
		if registro.EsSensible(k) {
			t.Errorf("EsSensible(%q) = true; quiero false", k)
		}
	}
}

// RNF-04, T-PC1-03 (b): RedactarJSON redacta valores bajo claves sensibles en
// cualquier nivel (objetos y listas) y deja el resto igual, sin perder
// precisión en enteros grandes (centavos).
func TestRedactarJSON(t *testing.T) {
	casos := []struct {
		nombre, entrada, quiero string
	}{
		{"plano", `{"pin":"1234","producto":"yerba"}`, `{"pin":"[REDACTADO]","producto":"yerba"}`},
		{"anidado", `{"cuenta":{"alias":"almacen","access_token":"SECRETO"}}`,
			`{"cuenta":{"alias":"almacen","access_token":"[REDACTADO]"}}`},
		{"en lista", `{"pagos":[{"medio":"MP","clave":"SECRETO"},{"medio":"efectivo"}]}`,
			`{"pagos":[{"medio":"MP","clave":"[REDACTADO]"},{"medio":"efectivo"}]}`},
		{"objeto bajo clave sensible", `{"credenciales":{"usuario":"ana","x":[1,2]}}`, `{"credenciales":"[REDACTADO]"}`},
		{"número bajo clave sensible", `{"pin":987654}`, `{"pin":"[REDACTADO]"}`},
		{"lista arriba", `[{"token":"x"},{"n":1}]`, `[{"token":"[REDACTADO]"},{"n":1}]`},
		{"entero grande intacto", `{"total_centavos":9007199254740993}`, `{"total_centavos":9007199254740993}`},
		{"sin claves sensibles", `{"opinion":"buena","signo":"+","n":null,"ok":true}`, `{"opinion":"buena","signo":"+","n":null,"ok":true}`},
		{"escalar", `"hola"`, `"hola"`},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := registro.RedactarJSON([]byte(c.entrada))
			if err != nil {
				t.Fatalf("RedactarJSON: %v", err)
			}
			if !json.Valid(got) {
				t.Fatalf("salida no es JSON: %s", got)
			}
			var a, b any
			da := json.NewDecoder(strings.NewReader(string(got)))
			da.UseNumber()
			db := json.NewDecoder(strings.NewReader(c.quiero))
			db.UseNumber()
			if da.Decode(&a) != nil || db.Decode(&b) != nil || !reflect.DeepEqual(a, b) {
				t.Errorf("RedactarJSON(%s) = %s; quiero %s", c.entrada, got, c.quiero)
			}
		})
	}

	for _, malo := range []string{``, `{`, `{"pin":}`, `no es json`} {
		if _, err := registro.RedactarJSON([]byte(malo)); err == nil {
			t.Errorf("RedactarJSON(%q) no dio error", malo)
		}
	}
}

// RNF-04, T-PC1-03 (b): RedactarTexto (heurística para mensajes de error)
// redacta clave=valor, clave: valor, "clave":"valor" y Bearer.
func TestRedactarTexto(t *testing.T) {
	casos := []struct {
		nombre, entrada string
		ocultos         []string
		visibles        []string
	}{
		{"clave=valor", "respuesta 401: token=SECRETO-1 rechazado", []string{"SECRETO-1"}, []string{"respuesta 401", "rechazado"}},
		{"clave: valor", "fallo al firmar, clave: SECRETO-2", []string{"SECRETO-2"}, []string{"fallo al firmar"}},
		{"json", `body {"access_token":"SECRETO-3","status":"rejected"}`, []string{"SECRETO-3"}, []string{"rejected"}},
		{"json con espacios", `{"pin" : "SECRETO-4"}`, []string{"SECRETO-4"}, nil},
		{"query", "GET /v1/orders?api_key=SECRETO-5&estado=ok", []string{"SECRETO-5"}, []string{"estado=ok"}},
		{"bearer", "Authorization: Bearer SECRETO-6", []string{"SECRETO-6"}, nil},
		{"varios", "pin=SECRETO-7 cert=SECRETO-8 venta=15", []string{"SECRETO-7", "SECRETO-8"}, []string{"venta=15"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := registro.RedactarTexto(c.entrada)
			for _, o := range c.ocultos {
				if strings.Contains(got, o) {
					t.Errorf("RedactarTexto(%q) = %q; filtra %q", c.entrada, got, o)
				}
			}
			for _, v := range append(c.visibles, registro.Redactado) {
				if !strings.Contains(got, v) {
					t.Errorf("RedactarTexto(%q) = %q; falta %q", c.entrada, got, v)
				}
			}
		})
	}

	for _, neutro := range []string{"opinion=buena signo=+ total_centavos=250000", "sin conexión con el servicio", ""} {
		if got := registro.RedactarTexto(neutro); got != neutro {
			t.Errorf("RedactarTexto(%q) = %q; quiero el texto igual", neutro, got)
		}
	}
}
