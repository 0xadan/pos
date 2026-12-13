package google_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/backups/dominio"
)

// RF-25 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (idempotencia: ID propio y 409)
func TestDrive_GenerarID_Y_Crear409(t *testing.T) {
	ctx := context.Background()
	creaciones := 0
	api, reg := servidor(t, func(w http.ResponseWriter, p pedido) {
		switch {
		case p.Metodo == http.MethodGet && p.Ruta == "/drive/v3/files/generateIds":
			json(w, 200, `{"ids":["ID-DE-DRIVE-1"],"space":"drive","kind":"drive#generatedIds"}`)
		case p.Metodo == http.MethodPost && p.Ruta == "/drive/v3/files":
			creaciones++
			json(w, 409, `{"error":{"code":409,"message":"The provided ID is already in use."}}`)
		default:
			json(w, 404, `{}`)
		}
	})
	ar := archivos(api.URL)

	id, err := ar.GenerarID(ctx)
	if err != nil || id != "ID-DE-DRIVE-1" {
		t.Fatalf("GenerarID = %q, %v", id, err)
	}
	if got := reg.todos()[0].URL; !strings.Contains(got, "count=1") {
		t.Fatalf("generateIds sin count=1: %s", got)
	}

	err = ar.CrearCarpeta(ctx, id, "POS Backups")
	esError(t, err, dominio.ErrYaExiste)
	if creaciones != 1 {
		t.Fatalf("un 409 no se reintenta: creaciones = %d", creaciones)
	}
	body := reg.todos()[1].Cuerpo
	for _, parte := range []string{`"id":"ID-DE-DRIVE-1"`, `"name":"POS Backups"`, `application/vnd.google-apps.folder`} {
		if !strings.Contains(strings.ReplaceAll(body, " ", ""), strings.ReplaceAll(parte, " ", "")) {
			t.Errorf("la carpeta no manda %s: %s", parte, body)
		}
	}
}

// RF-25 @PC-4 HU-06 "Backup del Cierre Z en Drive" (files.get para confirmar tras un 409)
func TestDrive_Obtener(t *testing.T) {
	ctx := context.Background()
	api, reg := servidor(t, func(w http.ResponseWriter, p pedido) {
		if p.Ruta == "/drive/v3/files/ID-1" {
			json(w, 200, `{"id":"ID-1","name":"pos-backup-20261212-turno7.posbkp","size":"3145738","sha256Checksum":"ab12","parents":["CARPETA1"],"appProperties":{"turno":"7","sha256":"ab12"}}`)
			return
		}
		json(w, 404, `{"error":{"code":404}}`)
	})
	ar := archivos(api.URL)
	a, err := ar.Obtener(ctx, "ID-1")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != "ID-1" || a.Tamano != 3145738 || a.SHA256 != "ab12" || a.Padres[0] != "CARPETA1" ||
		a.AppProperties["turno"] != "7" || a.AppProperties["sha256"] != "ab12" {
		t.Fatalf("archivo = %+v", a)
	}
	for _, campo := range []string{"size", "sha256Checksum", "appProperties"} {
		if !strings.Contains(reg.todos()[0].URL, campo) {
			t.Errorf("fields sin %s: %s", campo, reg.todos()[0].URL)
		}
	}
	_, err = ar.Obtener(ctx, "NO-EXISTE")
	esError(t, err, dominio.ErrNoExiste)
}

// paquete arma 2 trozos de 8 MiB y 10 bytes (con 3 trozos hay dos 308 intermedios).
func paquete() []byte {
	b := make([]byte, 2*dominio.TamanoTrozo+10)
	for i := range b {
		b[i] = byte(i % 251)
	}
	return b
}

// RF-25 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (subida resumable en trozos de 8 MiB)
func TestDrive_ResumableEnTrozos(t *testing.T) {
	ctx := context.Background()
	datos := paquete()
	total := int64(len(datos))
	var recibido []byte
	var base string
	api, reg := servidor(t, func(w http.ResponseWriter, p pedido) {
		switch {
		case p.Metodo == http.MethodPost && p.Ruta == "/upload/drive/v3/files":
			w.Header().Set("Location", base+"/upload/sesion/S1")
			w.WriteHeader(200)
		case p.Metodo == http.MethodPut && p.Ruta == "/upload/sesion/S1":
			var desde, hasta, tot int64
			if _, err := fmt.Sscanf(p.Cabeceras.Get("Content-Range"), "bytes %d-%d/%d", &desde, &hasta, &tot); err != nil {
				t.Errorf("Content-Range invalido %q", p.Cabeceras.Get("Content-Range"))
				json(w, 400, `{}`)
				return
			}
			largo := hasta - desde + 1
			if tot != total || desde != int64(len(recibido)) || int64(len(p.Cuerpo)) != largo {
				t.Errorf("trozo fuera de lugar: %s con cuerpo de %d", p.Cabeceras.Get("Content-Range"), len(p.Cuerpo))
			}
			if hasta+1 < total && largo%(256<<10) != 0 {
				t.Errorf("trozo intermedio de %d bytes no es multiplo de 256 KiB", largo)
			}
			recibido = append(recibido, p.Cuerpo...)
			if hasta+1 < total {
				w.Header().Set("Range", fmt.Sprintf("bytes=0-%d", hasta))
				w.WriteHeader(308)
				return
			}
			json(w, 201, `{"id":"ID-1","name":"pos-backup-20261212-turno7.posbkp","size":"`+strconv.FormatInt(total, 10)+`"}`)
		default:
			json(w, 404, `{}`)
		}
	})
	base = api.URL
	ar := archivos(api.URL)

	ses, err := ar.IniciarSubida(ctx, dominio.MetaSubida{ID: "ID-1", Nombre: "pos-backup-20261212-turno7.posbkp",
		CarpetaID: "CARPETA1", Total: total, AppProperties: map[string]string{"turno": "7", "sha256": "ab12"}})
	if err != nil {
		t.Fatal(err)
	}
	if ses != base+"/upload/sesion/S1" {
		t.Fatalf("sesion = %q", ses)
	}
	ini := reg.todos()[0]
	if !strings.Contains(ini.URL, "uploadType=resumable") {
		t.Errorf("no es resumable: %s", ini.URL)
	}
	if ini.Cabeceras.Get("X-Upload-Content-Length") != strconv.FormatInt(total, 10) {
		t.Errorf("X-Upload-Content-Length = %q", ini.Cabeceras.Get("X-Upload-Content-Length"))
	}
	meta := strings.ReplaceAll(ini.Cuerpo, " ", "")
	for _, parte := range []string{`"id":"ID-1"`, `"name":"pos-backup-20261212-turno7.posbkp"`, `"parents":["CARPETA1"]`, `"turno":"7"`, `"sha256":"ab12"`} {
		if !strings.Contains(meta, parte) {
			t.Errorf("metadatos sin %s: %s", parte, ini.Cuerpo)
		}
	}

	var desde int64
	for desde < total {
		fin := min(desde+dominio.TamanoTrozo, total)
		pr, err := ar.SubirTrozo(ctx, ses, desde, datos[desde:fin], total)
		if err != nil {
			t.Fatalf("trozo desde %d: %v", desde, err)
		}
		if fin < total {
			if pr.Archivo != nil || pr.Recibido != fin {
				t.Fatalf("308 intermedio: %+v (se esperaba Recibido=%d sin Archivo)", pr, fin)
			}
		} else if pr.Archivo == nil || pr.Archivo.ID != "ID-1" || pr.Archivo.Tamano != total || pr.Recibido != total {
			t.Fatalf("trozo final: %+v", pr)
		}
		desde = fin
	}
	if !bytes.Equal(recibido, datos) {
		t.Fatal("el servidor no recibio el paquete completo")
	}
}

// RF-25 @PC-4 HU-06 "Backup del Cierre Z en Drive" (retomar una subida cortada)
func TestDrive_Reanudar_ConsultaRango(t *testing.T) {
	ctx := context.Background()
	api, reg := servidor(t, func(w http.ResponseWriter, p pedido) {
		switch p.Ruta {
		case "/upload/sesion/PARCIAL":
			w.Header().Set("Range", "bytes=0-524287")
			w.WriteHeader(308)
		case "/upload/sesion/VACIA":
			w.WriteHeader(308)
		case "/upload/sesion/TERMINADA":
			json(w, 200, `{"id":"ID-1","size":"1000"}`)
		default:
			json(w, 404, `{"error":{"code":404}}`)
		}
	})
	ar := archivos(api.URL)

	pr, err := ar.ConsultarSubida(ctx, api.URL+"/upload/sesion/PARCIAL", 1000000)
	if err != nil || pr.Recibido != 524288 || pr.Archivo != nil {
		t.Fatalf("parcial: %+v, %v", pr, err)
	}
	p := reg.todos()[0]
	if p.Metodo != http.MethodPut || p.Cabeceras.Get("Content-Range") != "bytes */1000000" || p.Cuerpo != "" {
		t.Fatalf("consulta mal armada: %s Content-Range=%q cuerpo=%q", p.Metodo, p.Cabeceras.Get("Content-Range"), p.Cuerpo)
	}

	pr, err = ar.ConsultarSubida(ctx, api.URL+"/upload/sesion/VACIA", 1000000)
	if err != nil || pr.Recibido != 0 || pr.Archivo != nil {
		t.Fatalf("308 sin Range: %+v, %v", pr, err)
	}
	pr, err = ar.ConsultarSubida(ctx, api.URL+"/upload/sesion/TERMINADA", 1000)
	if err != nil || pr.Archivo == nil || pr.Archivo.ID != "ID-1" || pr.Recibido != 1000 {
		t.Fatalf("ya terminada: %+v, %v", pr, err)
	}

	_, err = ar.ConsultarSubida(ctx, api.URL+"/upload/sesion/VENCIDA", 1000)
	esError(t, err, dominio.ErrNoExiste)
	_, err = ar.SubirTrozo(ctx, api.URL+"/upload/sesion/VENCIDA", 0, []byte("x"), 1)
	esError(t, err, dominio.ErrNoExiste)
}

// RF-25 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (429, 5xx, cuota y 401)
func TestDrive_Errores(t *testing.T) {
	ctx := context.Background()
	casos := []struct {
		nombre  string
		estado  int
		retry   string
		cuerpo  string
		esperar error
		espera  time.Duration
	}{
		{"429 con Retry-After", 429, "120", `{"error":{"code":429,"errors":[{"reason":"rateLimitExceeded"}]}}`, dominio.ErrLimite{}, 120 * time.Second},
		{"403 rateLimitExceeded", 403, "", `{"error":{"code":403,"errors":[{"reason":"rateLimitExceeded"}]}}`, dominio.ErrLimite{}, 0},
		{"403 userRateLimitExceeded", 403, "", `{"error":{"code":403,"errors":[{"reason":"userRateLimitExceeded"}]}}`, dominio.ErrLimite{}, 0},
		{"503", 503, "", `{"error":{"code":503}}`, dominio.ErrServidor, 0},
		{"500", 500, "", `{}`, dominio.ErrServidor, 0},
		{"403 storageQuotaExceeded", 403, "", `{"error":{"code":403,"errors":[{"reason":"storageQuotaExceeded"}]}}`, dominio.ErrDriveLleno, 0},
		{"401", 401, "", `{"error":{"code":401}}`, dominio.ErrNoAutorizado, 0},
		{"400", 400, "", `{"error":{"code":400}}`, dominio.ErrRechazado, 0},
		{"403 otro motivo", 403, "", `{"error":{"code":403,"errors":[{"reason":"forbidden"}]}}`, dominio.ErrRechazado, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			api, _ := servidor(t, func(w http.ResponseWriter, p pedido) {
				if c.retry != "" {
					w.Header().Set("Retry-After", c.retry)
				}
				json(w, c.estado, c.cuerpo)
			})
			_, err := archivos(api.URL).GenerarID(ctx)
			if _, ok := c.esperar.(dominio.ErrLimite); ok {
				var got dominio.ErrLimite
				if !errorsAs(err, &got) {
					t.Fatalf("error = %v; se esperaba ErrLimite", err)
				}
				if got.RetryAfter != c.espera {
					t.Fatalf("RetryAfter = %v; se esperaba %v", got.RetryAfter, c.espera)
				}
				return
			}
			esError(t, err, c.esperar)
		})
	}
}

// RF-25 RNF-04 @PC-4 HU-06 "Backup del Cierre Z en Drive" (la sesion es una credencial: solo Google)
func TestDrive_LocationAjeno_Rechazado(t *testing.T) {
	ctx := context.Background()
	ajeno, rajeno := servidor(t, func(w http.ResponseWriter, p pedido) { json(w, 200, `{}`) })

	t.Run("Location de otro host al abrir la sesion", func(t *testing.T) {
		api, _ := servidor(t, func(w http.ResponseWriter, p pedido) {
			w.Header().Set("Location", ajeno.URL+"/upload/sesion/ROBADA")
			w.WriteHeader(200)
		})
		_, err := archivos(api.URL).IniciarSubida(ctx, dominio.MetaSubida{ID: "ID-1", Nombre: "n", Total: 10})
		esError(t, err, dominio.ErrRechazado)
	})

	t.Run("sesion de otro host al subir un trozo", func(t *testing.T) {
		_, err := archivos("http://127.0.0.1:1").SubirTrozo(ctx, ajeno.URL+"/upload/sesion/X", 0, []byte("0123456789"), 10)
		esError(t, err, dominio.ErrRechazado)
		_, err = archivos("http://127.0.0.1:1").ConsultarSubida(ctx, ajeno.URL+"/upload/sesion/X", 10)
		esError(t, err, dominio.ErrRechazado)
	})

	t.Run("las redirecciones no se siguen", func(t *testing.T) {
		api, _ := servidor(t, func(w http.ResponseWriter, p pedido) {
			w.Header().Set("Location", ajeno.URL+"/drive/v3/files/generateIds")
			w.WriteHeader(http.StatusFound)
		})
		_, err := archivos(api.URL).GenerarID(ctx)
		if err == nil {
			t.Fatal("una redireccion no debe tomarse como exito")
		}
		esError(t, err, dominio.ErrRechazado)
	})

	if rajeno.cuantos() != 0 {
		t.Fatalf("el host ajeno recibio %d pedidos (token o sesion filtrados)", rajeno.cuantos())
	}
}
