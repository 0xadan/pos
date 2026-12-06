package servicio

// AccionCajonAbierto es la apertura del cajón sin venta (RN-21: PIN del Dueño
// y auditoría). En PC-1 la usa `pos-server prueba-impresora cajon`; la tecla
// G la reutiliza cuando se implemente.
const AccionCajonAbierto = "CAJON_ABIERTO"

// Acciones devuelve el catálogo de acciones de este módulo para auditoria.NuevoServicio.
func Acciones() []string {
	return []string{AccionCajonAbierto}
}
