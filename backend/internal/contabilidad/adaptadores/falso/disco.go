package falso

// DiscoFalso es el Disco de las pruebas: devuelve lo que se le cargue.
type DiscoFalso struct {
	Libre, Total uint64
	Err          error
}

// Espacio devuelve el espacio cargado o el error.
func (d *DiscoFalso) Espacio(string) (libre, total uint64, err error) {
	return d.Libre, d.Total, d.Err
}
