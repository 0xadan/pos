package diagnostico

import (
	"context"
	"time"
)

// Parametros de Diagnosticar.
type Parametros struct {
	Sis     Sistema
	Carga   Carga
	Rutas   Rutas
	Version string
	Ahora   time.Time // UTC; el texto lo muestra en hora de Buenos Aires
	Getenv  func(string) string
}

// Informe es el resultado completo. Los campos de cabecera salen en Texto.
type Informe struct {
	Version         string
	Ahora           time.Time
	UsuarioActual   string
	UsuarioServicio string
	SinUnidad       bool
	Datos           string
	Resultados      []Resultado
}

// Diagnosticar corre los 13 chequeos en orden fijo (esqueleto).
func Diagnosticar(ctx context.Context, e Parametros) Informe { return Informe{} }

// Texto es el stdout (cabecera, un renglón por resultado, resumen).
func (i Informe) Texto() string { return "" }

// Codigo: 0 sin Falla (Aviso no cuenta), 1 con alguna.
func (i Informe) Codigo() int { return -1 }
