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
	Tema        Tema   // columna de la ayuda H (T-DIS-04, lienzo Ayuda)
	Corto       string // texto corto de la ayuda H (lienzo Ayuda)
}

// Tema es la columna de la ayuda H en la que va la acción (T-DIS-04).
type Tema string

// Temas del lienzo Ayuda, en el orden de sus columnas.
const (
	TemaVenta       Tema = "venta"        // «Venta»
	TemaCobroPanel  Tema = "cobro_panel"  // «Cobro y panel»
	TemaTurnoDinero Tema = "turno_dinero" // «Turno y dinero»
	TemaOtros       Tema = "otros"        // «Otros»
)

var temas = []Tema{TemaVenta, TemaCobroPanel, TemaTurnoDinero, TemaOtros}

// Temas devuelve los temas permitidos, en el orden de las columnas.
func Temas() []Tema { return slices.Clone(temas) }

// Valido dice si el tema es uno de los del lienzo Ayuda.
func (t Tema) Valido() bool { return slices.Contains(temas, t) }

// catalogo es el orden de la ayuda y de la respuesta HTTP. Tiene que
// coincidir con testdata/teclado/catalogo.json (vector compartido con Vitest).
var catalogo = []Accion{
	{"cobrar", ModoEscaneo, "Cobrar", "PC-1", "Espacio", TemaVenta, "Cobrar"},
	{"buscar_articulo", ModoEscaneo, "Buscar artículo (nombre o código)", "PC-1", "A", TemaVenta, "Buscar por código"},
	{"buscar_nombre", ModoEscaneo, "Buscar por nombre", "PC-1", "M", TemaVenta, "Buscar por nombre"},
	{"buscar_referencia", ModoEscaneo, "Buscar por código de referencia", "PC-1", "B", TemaVenta, "Buscar por referencia"},
	{"asignar_cliente", ModoEscaneo, "Buscar / asignar cliente", "PC-1", "W", TemaVenta, "Cliente"},
	{"alternar_factura", ModoEscaneo, "Alternar Ticket ↔ Factura", "PC-3", "C", TemaVenta, "Factura"},
	{"abrir_cajon", ModoEscaneo, "Abrir cajón sin venta", "PC-1", "G", TemaTurnoDinero, "Abrir cajón"},
	{"ver_espera", ModoEscaneo, "Ver tickets en espera", "PC-1", "Q", TemaVenta, "Ver en espera"},
	{"enviar_espera", ModoEscaneo, "Enviar ticket a espera", "PC-1", "F3", TemaVenta, "Enviar a espera"},
	{"recargo", ModoEscaneo, "Recargo", "PC-1", "E", TemaVenta, "Recargo"},
	{"descuento", ModoEscaneo, "Descuento", "PC-1", "D", TemaVenta, "Descuento"},
	{"retiro", ModoEscaneo, "Retiro de valores (sangría)", "PC-1", "R", TemaTurnoDinero, "Retiro"},
	{"pago_proveedores", ModoEscaneo, "Pago a proveedores", "PC-1", "Y", TemaTurnoDinero, "Pago a proveedor"},
	{"fondo_fijo", ModoEscaneo, "Fondo fijo (apertura)", "PC-1", "F", TemaTurnoDinero, "Fondo fijo"},
	{"declaracion_caja", ModoEscaneo, "Declaración de caja (arqueo ciego)", "PC-1", "F2", TemaTurnoDinero, "Declaración"},
	{"cierre_x", ModoEscaneo, "Cierre X (informe sin cerrar)", "PC-1", "X", TemaTurnoDinero, "Cierre X"},
	{"cierre_z", ModoEscaneo, "Cierre Z", "PC-1", "Z", TemaTurnoDinero, "Cierre Z"},
	{"reimprimir_cierres", ModoEscaneo, "Reimpresión de cierres", "PC-1", "F6", TemaTurnoDinero, "Reimprimir cierres"},
	{"cancelar_ticket", ModoEscaneo, "Cancelar el ticket en curso", "PC-1", "F11", TemaVenta, "Cancelar ticket"},
	{"cobro_cuenta_corriente", ModoEscaneo, "Cobro de cuenta corriente", "PC-1", "Alt+W", TemaOtros, "Cobro de cuenta"},
	{"etiquetas", ModoEscaneo, "Etiquetas", "PC-1", "Alt+E", TemaOtros, "Etiquetas"},
	{"consultar_ventas", ModoEscaneo, "Consultar ventas (reimprimir, anular, NC)", "PC-1", "Alt+T", TemaOtros, "Consultar ventas"},
	{"reportes", ModoEscaneo, "Reportes y exportaciones", "PC-1", "Alt+Z", TemaOtros, "Informe"},
	{"ingreso_valores", ModoEscaneo, "Ingreso de valores", "PC-1", "Alt+I", TemaTurnoDinero, "Ingreso"},
	{"reimprimir_ultimo", ModoEscaneo, "Reimprimir último ticket", "PC-1", "Alt+P", TemaOtros, "Reimprimir último"},
	{"consultar_precio", ModoEscaneo, "Consultar precio sin sumar", "PC-1", "V", TemaOtros, "Consultar precio"},
	{"cambiar_usuario", ModoEscaneo, "Cambiar usuario", "PC-4", "U", TemaOtros, "Cambiar usuario"},
	{"ayuda", ModoEscaneo, "Ayuda con el mapa de teclas", "PC-1", "H", TemaOtros, "Ayuda"},
	{"borrar_item", ModoEscaneo, "Borrar el ítem seleccionado", "PC-1", "Supr", TemaVenta, "Quitar línea"},
	{"sumar_uno", ModoEscaneo, "Sumar uno al ítem seleccionado", "PC-1", "+", TemaVenta, "Sumar uno"},
	{"restar_uno", ModoEscaneo, "Restar uno al ítem seleccionado", "PC-1", "-", TemaVenta, "Restar uno"},
	{"linea_anterior", ModoEscaneo, "Seleccionar línea anterior", "PC-1", "↑", TemaVenta, "Moverse por las líneas"},
	{"linea_siguiente", ModoEscaneo, "Seleccionar línea siguiente", "PC-1", "↓", TemaVenta, "Moverse por las líneas"},
	// RF-63: panel de genéricos.
	{"panel_pestana_1", ModoEscaneo, "Panel lateral, pestaña 1", "PC-1", "Alt+1", TemaCobroPanel, "Pestañas del panel"},
	{"panel_pestana_2", ModoEscaneo, "Panel lateral, pestaña 2", "PC-1", "Alt+2", TemaCobroPanel, "Pestañas del panel"},
	{"panel_pestana_3", ModoEscaneo, "Panel lateral, pestaña 3", "PC-1", "Alt+3", TemaCobroPanel, "Pestañas del panel"},
	{"panel_pestana_4", ModoEscaneo, "Panel lateral, pestaña 4", "PC-1", "Alt+4", TemaCobroPanel, "Pestañas del panel"},
	{"panel_pestana_5", ModoEscaneo, "Panel lateral, pestaña 5", "PC-1", "Alt+5", TemaCobroPanel, "Pestañas del panel"},
	{"stock_articulo", ModoBusqueda, "Stock del artículo seleccionado", "PC-6", "Alt+S", TemaOtros, "Stock"},
	{"volver", ModoGlobal, "Volver a ventas / cancelar modal", "PC-1", "Alt+V", TemaOtros, "Volver"},
	// RF-67: billetes rápidos y «Agregar» en el cobro (el id sigue siendo «justo»: ya está en los atajos.json instalados).
	{"billete_1000", ModoCobro, "Billete de $1.000", "PC-1", "F5", TemaCobroPanel, "Billete $1.000"},
	{"billete_2000", ModoCobro, "Billete de $2.000", "PC-1", "F6", TemaCobroPanel, "Billete $2.000"},
	{"billete_10000", ModoCobro, "Billete de $10.000", "PC-1", "F7", TemaCobroPanel, "Billete $10.000"},
	{"billete_20000", ModoCobro, "Billete de $20.000", "PC-1", "F8", TemaCobroPanel, "Billete $20.000"},
	{"justo", ModoCobro, "Agregar este pago y seguir con otro medio", "PC-1", "J", TemaCobroPanel, "Agregar pago"},
	{"confirmar_imprimir", ModoCobro, "Confirmar e imprimir", "PC-1", "P", TemaCobroPanel, "Cobrar e imprimir"},
	// RF-06, propuesta 0037: medio de pago en el cobro.
	{"medio_efectivo", ModoCobro, "Cobrar con efectivo", "PC-1", "Alt+1", TemaCobroPanel, "Medio de pago"},
	{"medio_transferencia", ModoCobro, "Cobrar con transferencia", "PC-1", "Alt+2", TemaCobroPanel, "Medio de pago"},
	{"medio_qr", ModoCobro, "Cobrar con QR", "PC-1", "Alt+3", TemaCobroPanel, "Medio de pago"},
	{"medio_tarjeta", ModoCobro, "Cobrar con tarjeta", "PC-1", "Alt+4", TemaCobroPanel, "Medio de pago"},
	{"medio_fiado", ModoCobro, "Cobrar con fiado", "PC-1", "Alt+5", TemaCobroPanel, "Medio de pago"},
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
