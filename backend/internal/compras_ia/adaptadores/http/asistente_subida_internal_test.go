package http

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// RF-83 @AND-1: una foto que tarda más que el ReadTimeout del servidor (señal floja) llega entera.
func TestLeerMultipart_SubidaLenta(t *testing.T) {
	var recibidos int
	var errLeer error
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := leerMultipart(w, r)
		recibidos, errLeer = len(p.Foto), err
	}))
	srv.Config.ReadTimeout = 200 * time.Millisecond
	srv.Start()
	defer srv.Close()

	var cuerpo bytes.Buffer
	mw := multipart.NewWriter(&cuerpo)
	parte, err := mw.CreateFormFile("foto", "boleta.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parte.Write(make([]byte, 1000)); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	todo := cuerpo.Bytes()
	lector, escritor := io.Pipe()
	go func() {
		_, _ = escritor.Write(todo[:500])
		time.Sleep(600 * time.Millisecond)
		_, _ = escritor.Write(todo[500:])
		_ = escritor.Close()
	}()
	resp, err := http.Post(srv.URL, mw.FormDataContentType(), lector)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if errLeer != nil || recibidos != 1000 {
		t.Fatalf("llegaron %d bytes, err = %v; quiero 1000 sin error", recibidos, errLeer)
	}
}
