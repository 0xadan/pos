package dominio

// HabilitaRubros dice si los rubros habilitados de un CUIT cubren los del ticket y cuáles faltan (RF-54, CP-28).
// Sin rubros habilitados se habilitan todos; el rubro 0 (sin rubro) se ignora.
func HabilitaRubros(habilitados, delTicket []int64) (bool, []int64) {
	if len(habilitados) == 0 {
		return true, nil
	}
	tengo := make(map[int64]bool, len(habilitados))
	for _, r := range habilitados {
		tengo[r] = true
	}
	var faltan []int64
	visto := map[int64]bool{}
	for _, r := range delTicket {
		if r == 0 || tengo[r] || visto[r] {
			continue
		}
		visto[r] = true
		faltan = append(faltan, r)
	}
	return len(faltan) == 0, faltan
}
