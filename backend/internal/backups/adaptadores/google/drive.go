package google

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/backups/dominio"
)

const (
	camposArchivo = "id,name,size,sha256Checksum,parents,appProperties"
	mimeCarpeta   = "application/vnd.google-apps.folder"
)

// Archivos implementa dominio.ArchivosDrive.
type Archivos struct {
	c      *cliente
	fuente dominio.FuenteToken
}

func NuevoArchivos(cfg Config, fuente dominio.FuenteToken) *Archivos {
	return &Archivos{c: nuevoCliente(cfg), fuente: fuente}
}

// llamar hace un pedido con el token de la fuente; ante un 401 invalida el
// token, pide otro y reintenta una sola vez.
func (a *Archivos) llamar(ctx context.Context, plazo time.Duration, metodo, destino string,
	cab map[string]string, cuerpo []byte) (*respuesta, error) {
	for intento := 0; ; intento++ {
		tok, err := a.fuente.Token(ctx)
		if err != nil {
			return nil, err
		}
		r, err := a.c.enviar(ctx, plazo, metodo, destino, cab, cuerpo, tok)
		if err != nil {
			return nil, err
		}
		if r.estado == http.StatusUnauthorized && intento == 0 {
			a.fuente.Invalidar()
			continue
		}
		return r, nil
	}
}

func (a *Archivos) json(ctx context.Context, metodo, destino string, cuerpo any) (*respuesta, error) {
	var b []byte
	cab := map[string]string{}
	if cuerpo != nil {
		var err error
		if b, err = json.Marshal(cuerpo); err != nil {
			return nil, dominio.ErrRechazado
		}
		cab["Content-Type"] = "application/json; charset=UTF-8"
	}
	return a.llamar(ctx, plazoPedido, metodo, destino, cab, b)
}

type archivoJSON struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Size          string            `json:"size"`
	SHA256        string            `json:"sha256Checksum"`
	Parents       []string          `json:"parents"`
	AppProperties map[string]string `json:"appProperties"`
}

func (j archivoJSON) dominio() dominio.ArchivoDrive {
	n, _ := strconv.ParseInt(j.Size, 10, 64)
	return dominio.ArchivoDrive{ID: j.ID, Nombre: j.Name, Tamano: n, SHA256: j.SHA256,
		Padres: j.Parents, AppProperties: j.AppProperties}
}

func decodificarArchivo(cuerpo []byte) (dominio.ArchivoDrive, error) {
	var j archivoJSON
	if json.Unmarshal(cuerpo, &j) != nil || j.ID == "" {
		return dominio.ArchivoDrive{}, dominio.ErrRechazado
	}
	return j.dominio(), nil
}

func (a *Archivos) GenerarID(ctx context.Context) (string, error) {
	r, err := a.json(ctx, http.MethodGet, a.c.api+"/drive/v3/files/generateIds?count=1&space=drive", nil)
	if err != nil {
		return "", err
	}
	if !r.exito() {
		return "", errorDrive(r, time.Now())
	}
	var d struct {
		IDs []string `json:"ids"`
	}
	if json.Unmarshal(r.cuerpo, &d) != nil || len(d.IDs) == 0 || d.IDs[0] == "" {
		return "", dominio.ErrRechazado
	}
	return d.IDs[0], nil
}

func (a *Archivos) CrearCarpeta(ctx context.Context, id, nombre string) error {
	r, err := a.json(ctx, http.MethodPost, a.c.api+"/drive/v3/files?fields=id",
		map[string]any{"id": id, "name": nombre, "mimeType": mimeCarpeta})
	if err != nil {
		return err
	}
	if !r.exito() {
		return errorDrive(r, time.Now())
	}
	return nil
}

func (a *Archivos) Obtener(ctx context.Context, id string) (dominio.ArchivoDrive, error) {
	r, err := a.json(ctx, http.MethodGet,
		a.c.api+"/drive/v3/files/"+url.PathEscape(id)+"?fields="+url.QueryEscape(camposArchivo), nil)
	if err != nil {
		return dominio.ArchivoDrive{}, err
	}
	if !r.exito() {
		return dominio.ArchivoDrive{}, errorDrive(r, time.Now())
	}
	return decodificarArchivo(r.cuerpo)
}

func (a *Archivos) IniciarSubida(ctx context.Context, m dominio.MetaSubida) (string, error) {
	meta := map[string]any{"id": m.ID, "name": m.Nombre}
	if m.CarpetaID != "" {
		meta["parents"] = []string{m.CarpetaID}
	}
	if len(m.AppProperties) > 0 {
		meta["appProperties"] = m.AppProperties
	}
	b, err := json.Marshal(meta)
	if err != nil {
		return "", dominio.ErrRechazado
	}
	r, err := a.llamar(ctx, plazoPedido, http.MethodPost,
		a.c.api+"/upload/drive/v3/files?uploadType=resumable&fields="+url.QueryEscape(camposArchivo),
		map[string]string{
			"Content-Type":            "application/json; charset=UTF-8",
			"X-Upload-Content-Type":   "application/octet-stream",
			"X-Upload-Content-Length": strconv.FormatInt(m.Total, 10),
		}, b)
	if err != nil {
		return "", err
	}
	if !r.exito() {
		return "", errorDrive(r, time.Now())
	}
	sesion := r.h.Get("Location")
	if sesion == "" || !a.c.mismoHost(sesion) {
		return "", dominio.ErrRechazado
	}
	return sesion, nil
}

// rangoRecibido interpreta "bytes=0-N" de un 308 (sin Range: nada recibido).
func rangoRecibido(h http.Header) int64 {
	v := h.Get("Range")
	i := strings.LastIndex(v, "-")
	if !strings.HasPrefix(v, "bytes=") || i < 0 {
		return 0
	}
	n, err := strconv.ParseInt(v[i+1:], 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n + 1
}

// sesionPut envia un PUT a la URL de sesion y traduce la respuesta.
func (a *Archivos) sesionPut(ctx context.Context, plazo time.Duration, sesion, contentRange string,
	datos []byte, total int64) (dominio.ProgresoSubida, error) {
	if !a.c.mismoHost(sesion) {
		return dominio.ProgresoSubida{}, dominio.ErrRechazado
	}
	r, err := a.llamar(ctx, plazo, http.MethodPut, sesion, map[string]string{"Content-Range": contentRange}, datos)
	if err != nil {
		return dominio.ProgresoSubida{}, err
	}
	switch {
	case r.estado == 308:
		return dominio.ProgresoSubida{Recibido: rangoRecibido(r.h)}, nil
	case r.exito():
		arch, err := decodificarArchivo(r.cuerpo)
		if err != nil {
			return dominio.ProgresoSubida{}, err
		}
		return dominio.ProgresoSubida{Recibido: total, Archivo: &arch}, nil
	}
	return dominio.ProgresoSubida{}, errorDrive(r, time.Now())
}

func (a *Archivos) SubirTrozo(ctx context.Context, sesion string, desde int64, datos []byte, total int64) (dominio.ProgresoSubida, error) {
	if len(datos) == 0 {
		return dominio.ProgresoSubida{}, dominio.ErrRechazado
	}
	cr := fmt.Sprintf("bytes %d-%d/%d", desde, desde+int64(len(datos))-1, total)
	return a.sesionPut(ctx, plazoTrozo, sesion, cr, datos, total)
}

func (a *Archivos) ConsultarSubida(ctx context.Context, sesion string, total int64) (dominio.ProgresoSubida, error) {
	return a.sesionPut(ctx, plazoPedido, sesion, fmt.Sprintf("bytes */%d", total), nil, total)
}

var (
	_ dominio.ArchivosDrive     = (*Archivos)(nil)
	_ dominio.AutorizacionDrive = (*Autorizacion)(nil)
	_ dominio.FuenteToken       = (*FuenteToken)(nil)
)
