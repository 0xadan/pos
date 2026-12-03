// Package atajos es el mapa de teclas de la caja: catálogo fijo de acciones
// (documento maestro sección 5, RF-27, RF-63, RF-67), carga estricta de
// config/atajos.json y la ruta GET /api/caja/teclado. Qué hace cada acción
// lo decide el frontend; acá solo vive qué tecla la dispara. T-PC1-11.
package atajos

import "slices"

// Modo es el modo de teclado en el que vale una acción.
type Modo string

const (
	// ModoEscaneo: pantalla de venta; las letras son comandos.
	ModoEscaneo Modo = "escaneo"
	// ModoBusqueda: panel de búsqueda abierto; las letras escriben.
	ModoBusqueda Modo = "busqueda"
	// ModoCobro: modal de cobro.
	ModoCobro Modo = "cobro"
	// ModoGlobal vale en todos los modos (choca con todos).
	ModoGlobal Modo = "global"
)

// Accion es una entrada del catálogo con su tecla por defecto.
type Accion struct {
	ID          string // "retiro", "buscar_articulo", "panel_pestana_1"…
	Modo        Modo
	Descripcion string // texto de la ayuda H (sección 5)
	Etapa       string // etapa en la que la acción existe: "PC-1", "PC-3"…
	Tecla       string // tecla por defecto: "R", "F3", "Alt+W", "Espacio"…
}

// catalogo es el orden de la ayuda y de la respuesta HTTP. Tiene que
// coincidir con testdata/teclado/catalogo.json (vector compartido con Vitest).
var catalogo = []Accion{
	{"cobrar", ModoEscaneo, "Cobrar", "PC-1", "Espacio"},
	{"buscar_articulo", ModoEscaneo, "Buscar artículo (nombre o código)", "PC-1", "A"},
	{"buscar_nombre", ModoEscaneo, "Buscar por nombre", "PC-1", "M"},
	{"buscar_referencia", ModoEscaneo, "Buscar por código de referencia", "PC-1", "B"},
	{"asignar_cliente", ModoEscaneo, "Buscar / asignar cliente", "PC-1", "W"},
	{"alternar_factura", ModoEscaneo, "Alternar Ticket ↔ Factura", "PC-3", "C"},
	{"abrir_cajon", ModoEscaneo, "Abrir cajón sin venta", "PC-1", "G"},
	{"ver_espera", ModoEscaneo, "Ver tickets en espera", "PC-1", "Q"},
	{"enviar_espera", ModoEscaneo, "Enviar ticket a espera", "PC-1", "F3"},
	{"recargo", ModoEscaneo, "Recargo", "PC-1", "E"},
	{"descuento", ModoEscaneo, "Descuento", "PC-1", "D"},
	{"retiro", ModoEscaneo, "Retiro de valores (sangría)", "PC-1", "R"},
	{"pago_proveedores", ModoEscaneo, "Pago a proveedores", "PC-1", "Y"},
	{"fondo_fijo", ModoEscaneo, "Fondo fijo (apertura)", "PC-1", "F"},
	{"declaracion_caja", ModoEscaneo, "Declaración de caja (arqueo ciego)", "PC-1", "F2"},
	{"cierre_x", ModoEscaneo, "Cierre X (informe sin cerrar)", "PC-1", "X"},
	{"cierre_z", ModoEscaneo, "Cierre Z (cierre + backup)", "PC-1", "Z"},
	{"reimprimir_cierres", ModoEscaneo, "Reimpresión de cierres", "PC-1", "F6"},
	{"cancelar_ticket", ModoEscaneo, "Cancelar el ticket en curso", "PC-1", "F11"},
	{"cobro_cuenta_corriente", ModoEscaneo, "Cobro de cuenta corriente", "PC-1", "Alt+W"},
	{"etiquetas", ModoEscaneo, "Etiquetas", "PC-1", "Alt+E"},
	{"consultar_ventas", ModoEscaneo, "Consultar ventas (reimprimir, anular, NC)", "PC-1", "Alt+T"},
	{"reportes", ModoEscaneo, "Reportes y exportaciones", "PC-1", "Alt+Z"},
	{"ingreso_valores", ModoEscaneo, "Ingreso de valores", "PC-1", "Alt+I"},
	{"reimprimir_ultimo", ModoEscaneo, "Reimprimir último ticket", "PC-1", "P"},
	{"consultar_precio", ModoEscaneo, "Consultar precio sin sumar", "PC-1", "V"},
	{"cambiar_usuario", ModoEscaneo, "Cambiar usuario", "PC-4", "U"},
	{"ayuda", ModoEscaneo, "Ayuda con el mapa de teclas", "PC-1", "H"},
	{"borrar_item", ModoEscaneo, "Borrar el ítem seleccionado", "PC-1", "Supr"},
	{"linea_anterior", ModoEscaneo, "Seleccionar línea anterior", "PC-1", "↑"},
	{"linea_siguiente", ModoEscaneo, "Seleccionar línea siguiente", "PC-1", "↓"},
	// RF-63: panel de genéricos.
	{"panel_pestana_1", ModoEscaneo, "Panel lateral, pestaña 1", "PC-1", "Alt+1"},
	{"panel_pestana_2", ModoEscaneo, "Panel lateral, pestaña 2", "PC-1", "Alt+2"},
	{"panel_pestana_3", ModoEscaneo, "Panel lateral, pestaña 3", "PC-1", "Alt+3"},
	{"panel_pestana_4", ModoEscaneo, "Panel lateral, pestaña 4", "PC-1", "Alt+4"},
	{"panel_pestana_5", ModoEscaneo, "Panel lateral, pestaña 5", "PC-1", "Alt+5"},
	{"stock_articulo", ModoBusqueda, "Stock del artículo seleccionado", "PC-6", "Alt+S"},
	{"volver", ModoGlobal, "Volver a ventas / cancelar modal", "PC-1", "Alt+V"},
	// RF-67: billetes rápidos y Justo en el cobro.
	{"billete_1000", ModoCobro, "Billete de $1.000", "PC-1", "F5"},
	{"billete_2000", ModoCobro, "Billete de $2.000", "PC-1", "F6"},
	{"billete_10000", ModoCobro, "Billete de $10.000", "PC-1", "F7"},
	{"billete_20000", ModoCobro, "Billete de $20.000", "PC-1", "F8"},
	{"justo", ModoCobro, "Justo (efectivo exacto)", "PC-1", "J"},
	{"confirmar_imprimir", ModoCobro, "Confirmar e imprimir", "PC-1", "P"},
}

// fijas son las teclas del campo de código (cantidad, multiplicador,
// decimales, confirmar y cancelar): no se reasignan.
var fijas = []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "*", ",", ".", "Enter", "Esc"}

// eliminadas respecto de StarPOS (sección 5).
var eliminadas = []string{"N", "L", "F9", "F4", "F12", "I"}

// reservadas para el futuro (sección 5: K, peso por puerto serie).
var reservadas = []string{"K"}

// bloqueadas son atajos del navegador o del escritorio que la caja anula
// (sección 5, RNF-16; misma lista que frontend/src/teclado/teclasVerificar.ts).
// F5 no está: en el cobro es el billete de $1.000 (RF-67) y la interfaz ya
// la captura.
var bloqueadas = []string{
	"F12", "Alt",
	"Ctrl+R", "Ctrl+W", "Ctrl+Q", "Ctrl+P", "Ctrl+F", "Ctrl++", "Ctrl+-", "Ctrl+Tab",
	"Ctrl+1", "Ctrl+2", "Ctrl+3", "Ctrl+4", "Ctrl+5", "Ctrl+6", "Ctrl+7", "Ctrl+8", "Ctrl+9",
	"Ctrl+0", "Ctrl+L", "Ctrl+T", "Ctrl+N", "Ctrl+U",
	"Ctrl+Shift+Supr", "Shift+F10",
}

// Catalogo devuelve una copia del catálogo, en orden.
func Catalogo() []Accion { return slices.Clone(catalogo) }

// Fijas devuelve las teclas fijas (no reasignables).
func Fijas() []string { return slices.Clone(fijas) }

// Eliminadas devuelve las teclas de StarPOS que ya no existen.
func Eliminadas() []string { return slices.Clone(eliminadas) }

// Reservadas devuelve las teclas reservadas para el futuro.
func Reservadas() []string { return slices.Clone(reservadas) }

// Bloqueadas devuelve los atajos del navegador o del escritorio anulados.
func Bloqueadas() []string { return slices.Clone(bloqueadas) }
