package dominio

// CopiasLocalesAConservar es el tope de copias que quedan en la carpeta de backups de esta PC (auditoría 2026-12-26,
// decisión D13). El número está solo acá.
const CopiasLocalesAConservar = 30

// SePuedeBorrarLocal dice si el archivo de una copia que quedó fuera de las últimas se puede borrar: nunca la previa a
// una actualización (la usa volver-atras.sh, RF-74) ni una con la subida a Drive sin terminar (pendiente, subiendo o con
// error, que se puede reintentar).
func SePuedeBorrarLocal(b Backup) bool {
	return b.Origen != OrigenActualizacion && (b.Subida == nil || b.Subida.Estado == SubidaSubida)
}
