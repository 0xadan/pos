// Package dominio tiene las entidades y reglas del catálogo (documento
// maestro 7.2: PRODUCTO, RUBRO, CATEGORIA, HISTORIAL_PRECIO). No importa
// infraestructura: ni base, ni HTTP, ni JSON (RNF-07).
package dominio

import "strconv"

// Error es un error del catálogo con código de API y mensaje para el cajero
// (rioplatense, corto y sin jerga). El detalle técnico va al log, no acá.
type Error struct {
	Codigo  string
	Mensaje string
}

func (e *Error) Error() string { return e.Codigo + ": " + e.Mensaje }

// Códigos de API (plan T-PC1-05, "API" y T-PC1-06).
const (
	CodigoDatosInvalidos   = "datos_invalidos"
	CodigoNoExiste         = "no_existe"
	CodigoPadreInactivo    = "padre_inactivo"
	CodigoArchivoMuyGrande = "archivo_muy_grande"
)

// Errores fijos del catálogo. Se comparan con errors.Is (identidad).
var (
	ErrNoExiste               = &Error{CodigoNoExiste, "Eso no existe."}
	ErrReferenciaRepetida     = &Error{"referencia_repetida", "Esa referencia ya la tiene otro producto."}
	ErrCodigoGenericoRepetido = &Error{"codigo_generico_repetido", "Ese código genérico ya lo tiene otro producto."}
	ErrPLURepetido            = &Error{"plu_repetido", "Ese PLU ya lo tiene otro producto."}
	ErrNombreRepetido         = &Error{"nombre_repetido", "Ya hay otro con ese nombre."}
	ErrSinonimoRepetido       = &Error{"sinonimo_repetido", "Ese sinónimo ya está cargado."}
	ErrTieneActivos           = &Error{"tiene_activos", "Todavía tiene cosas activas adentro: primero dalas de baja."}
	ErrRubroConProductos      = &Error{"tiene_activos", "Este rubro todavía tiene productos: movelos o dalos de baja."}
	ErrRubroEnCuenta          = &Error{"rubro_en_cuenta", "Una cuenta de cobro usa este rubro: cambiáselo en Configuración › Cuentas de cobro y probá de nuevo."}
	ErrRubroEnCuit            = &Error{"rubro_en_cuit", "Un CUIT tiene habilitado este rubro: sacalo en Configuración › ARCA y probá de nuevo."}
	ErrStockConMovimientos    = &Error{"stock_con_movimientos", "Este producto ya tiene movimientos de stock: corregilo con un ajuste."}
	ErrPadreInactivo          = &Error{CodigoPadreInactivo, "Está dentro de algo dado de baja: reactivalo primero."}
	ErrFaltaDueno             = &Error{"falta_dueno", "Primero configurá el PIN del Dueño."}
	ErrCodigoBarraRepetido    = &Error{"codigo_barra_repetido", "Ese código de barras ya está cargado."}
	ErrNumeroRepetido         = &Error{"numero_repetido", "Ya cargaste una compra de ese proveedor con ese número."}
	ErrBoletaYaCargada        = &Error{"boleta_ya_cargada", "Esa boleta ya se cargó como compra."}
	ErrPINIncorrecto          = &Error{"pin_incorrecto", "PIN incorrecto."}
	ErrPINFormato             = &Error{"pin_formato", "El PIN tiene que tener de 4 a 8 números."}
	// Pedidos al proveedor (T-PC6-02, RF-90).
	ErrPedidoNoEditable = &Error{"pedido_no_editable", "Ese pedido ya se envió y no se puede editar."}
	ErrPedidoYaEnviado  = &Error{"pedido_ya_enviado", "Ese pedido ya fue enviado."}
	// Agenda de proveedores (T-PC6-03, RF-90, RF-43).
	ErrSolicitudRepetida   = &Error{"clave_repetida", "Esa carga ya se hizo con otros datos. Actualizá la pantalla."}
	ErrPedidoNoEnviado     = &Error{"pedido_no_enviado", "Ese pedido todavía no se envió."}
	ErrPedidoCerrado       = &Error{"pedido_cerrado", "Ese pedido ya está cerrado."}
	ErrPedidoOtroProveedor = &Error{"pedido_otro_proveedor", "Ese pedido es de otro proveedor."}
	ErrPedidoAnulado       = &Error{"pedido_anulado", "Ese pedido está anulado."}
	ErrPedidoConCompras    = &Error{"pedido_con_compras", "Ese pedido ya tiene compras: marcalo como recibido."}
	// Aplicar los precios sugeridos de una compra (RF-72, RF-65).
	ErrProductoFueraDeCompra = &Error{"producto_fuera_de_compra", "Ese producto no es de esta compra."}
	ErrPreciosSinCambio      = &Error{"precios_sin_cambio", "Esos precios ya estaban así."}
	// ErrPreciosDeGrupoDistintos: en una compra se eligieron precios distintos para dos productos del mismo grupo.
	ErrPreciosDeGrupoDistintos = &Error{"precios_de_grupo_distintos", "Dos productos del mismo grupo de precio no pueden quedar con precios distintos."}
	// Variantes de padre_inactivo con mensaje propio (T-PC1-05 b).
	ErrProductoDeBaja  = &Error{CodigoPadreInactivo, "El producto está dado de baja."}
	ErrCompraAnulada   = &Error{"compra_anulada", "Esa compra ya está anulada."}
	ErrProveedorDeBaja = &Error{CodigoPadreInactivo, "El proveedor está dado de baja."}
	// Categoría de un sinónimo (T-PC5-11, textos aprobados por el Dueño el 2026-12-16).
	ErrCategoriaDeBaja   = &Error{CodigoPadreInactivo, "Esa categoría está dada de baja."}
	ErrCategoriaNoExiste = &Error{CodigoNoExiste, "Esa categoría ya no existe."}
)

// Stock opcional (T-PC6-04, RF-19, RN-05).
var (
	ErrStockNoControlado = &Error{"stock_no_controlado", "Este producto no controla stock. Activá el control primero."}
	ErrStockCambio       = &Error{"stock_cambio", "El stock cambió mientras lo editabas. Revisalo y probá de nuevo."}
	ErrDuenoSinVerificar = &Error{"dueno_sin_verificar", "Entrá como Dueño con tu PIN para ajustar el stock."}
	// ErrControlStockSinVerificar es ErrDuenoSinVerificar con el mensaje de cambiar el control de stock:
	// errors.Is lo reconoce como ErrDuenoSinVerificar y errors.As entrega el mensaje propio.
	ErrControlStockSinVerificar error = variante{
		&Error{"dueno_sin_verificar", "Entrá como Dueño con tu PIN para cambiar el control de stock."}, ErrDuenoSinVerificar}
	ErrControlStockSoloDueno = &Error{"sin_permiso", "El control de stock lo cambia solo el Dueño."}
)

// Grupos de precio (T-DIS-23, RF-93). Los que llevan un dato en el mensaje (ConfirmarGrupo, YaEnGrupo)
// son variantes: errors.Is reconoce el error fijo y errors.As entrega el mensaje propio.
var (
	ErrGrupoNoExiste     = &Error{CodigoNoExiste, "Ese grupo no existe."}
	ErrGrupoRepetido     = &Error{"grupo_repetido", "Ya hay un grupo con ese nombre."}
	ErrGrupoVacio        = &Error{"grupo_vacio", "El grupo no tiene productos: toma el precio del primero que sumes."}
	ErrGrupoConProductos = &Error{"grupo_con_productos", "Sacá los productos antes de borrar el grupo."}
	ErrPrecioDistinto    = &Error{"precio_distinto", "Este producto tiene otro precio o costo que el grupo: confirmá para que tome el del grupo."}
	ErrSoloNormales      = &Error{"solo_normales", "Los pesables y los de precio libre no van en grupos."}
	ErrYaEnGrupo         = &Error{"ya_en_grupo", "Este producto ya está en otro grupo. Sacalo primero."}
	ErrNoEstaEnGrupo     = &Error{"no_esta_en_grupo", "Ese producto no está en este grupo."}
	ErrProductoEnGrupo   = &Error{"producto_en_grupo", "Sacalo del grupo de precio antes de cambiarle el tipo."}
	ErrConfirmarGrupo    = &Error{"confirmar_grupo", "Confirmá el cambio de precio del grupo."}
	ErrPrecioBajoCosto   = &Error{"precio_bajo_costo", "El precio queda por debajo del costo. No se creó."}
	ErrPedidoNoExiste    = &Error{CodigoNoExiste, "Ese pedido no existe."}
	ErrExtrasSoloDueno   = &Error{"sin_permiso", "El IVA del costo y el grupo los carga solo el Dueño."}
	ErrGrupoSoloDueno    = &Error{"sin_permiso", "El precio del grupo lo cambia solo el Dueño."}
	ErrPackSoloDueno     = &Error{"sin_permiso", "El precio del pack lo cambia solo el Dueño."}
	// SIM-20261229 G1: categorizar productos y dar de baja o reactivar una categoría (RN-21, RF-62).
	ErrCategoriasSoloDueno = &Error{"sin_permiso", "Las categorías las cambia solo el Dueño."}
	ErrRubrosSoloDueno     = &Error{"sin_permiso", "Los rubros los da de baja y los reactiva solo el Dueño."}
	ErrReactivarSoloDueno  = &Error{"sin_permiso", "Un producto de baja lo reactiva solo el Dueño."}
)

// ConfirmarGrupo es ErrConfirmarGrupo con el nombre del grupo y la cantidad de productos que cambian.
func ConfirmarGrupo(nombre string, n int) error {
	return variante{&Error{ErrConfirmarGrupo.Codigo,
		"Este precio es del grupo «" + nombre + "»: confirmá el cambio de los " + itoa(n) + " productos."}, ErrConfirmarGrupo}
}

// YaEnGrupo es ErrYaEnGrupo con el nombre del grupo donde está el producto.
func YaEnGrupo(nombre string) error {
	return variante{&Error{ErrYaEnGrupo.Codigo,
		"Este producto ya está en el grupo «" + nombre + "». Sacalo primero."}, ErrYaEnGrupo}
}

// PreciosDeGrupoDistintos es ErrPreciosDeGrupoDistintos con los nombres de los dos productos.
func PreciosDeGrupoDistintos(uno, otro string) error {
	return variante{&Error{ErrPreciosDeGrupoDistintos.Codigo,
		"«" + uno + "» y «" + otro + "» son del mismo grupo de precio: poneles el mismo precio."}, ErrPreciosDeGrupoDistintos}
}

func itoa(n int) string { return strconv.Itoa(n) }

// DatosInvalidos devuelve un error datos_invalidos con un mensaje que dice
// qué corregir.
func DatosInvalidos(mensaje string) *Error {
	return &Error{CodigoDatosInvalidos, mensaje}
}

// variante es un error con mensaje propio que también es otro error fijo.
type variante struct{ visible, causa *Error }

func (v variante) Error() string   { return v.visible.Error() }
func (v variante) Unwrap() []error { return []error{v.visible, v.causa} }
