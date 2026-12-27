package main

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"strings"
	"testing"
)

// RNF-04 (auditoría 2026-12-26, B-028): lo que los módulos escriben con el registro global (slog.Warn y parecidos)
// sale por el mismo registro del servidor: con el filtro de secretos y en el formato configurado. El servidor le
// entrega su registro a quien lo arranca; main lo pone como global. Las pruebas no lo ponen (levantan varios
// servidores a la vez).
func TestServidor_EntregaSuRegistroParaElGlobal_B028(t *testing.T) {
	ocupado, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ocupado.Close()
	dir := t.TempDir()
	entorno := map[string]string{
		"POS_DIR_DATOS": dir, "POS_DIR_CONFIG": dir, "POS_DIR_SECRETOS": dir, "POS_DIR_BACKUPS": dir,
		"POS_DIRECCION": ocupado.Addr().String(), "POS_LOG_FORMATO": "json",
		"POS_IMPRESORA": "falso", "POS_EAN": "falso", "POS_MP": "falso", "POS_ARCA": "falso", "POS_DRIVE": "falso", "POS_LLM": "falso",
	}
	var stderr bytes.Buffer
	var global *slog.Logger
	// El puerto está ocupado: el servidor corta apenas armó su registro, sin abrir la base.
	err = run(context.Background(), func(k string) string { return entorno[k] }, &stderr, nil, func(l *slog.Logger) { global = l })
	if err == nil {
		t.Fatal("arrancó con el puerto ocupado")
	}
	if global == nil {
		t.Fatal("el servidor no entregó su registro para ponerlo como global")
	}
	stderr.Reset()
	global.Warn("wsaa: prueba", "token", "s3creto-que-no-sale", "servicio", "wsfe")
	salida := stderr.String()
	if strings.Contains(salida, "s3creto-que-no-sale") {
		t.Errorf("el registro global dejó pasar un secreto: %s", salida)
	}
	if !strings.HasPrefix(strings.TrimSpace(salida), "{") || !strings.Contains(salida, `"servicio":"wsfe"`) {
		t.Errorf("el registro global no sale en el formato configurado (json): %s", salida)
	}
}
