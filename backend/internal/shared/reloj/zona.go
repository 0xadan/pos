package reloj

import (
	"sync"
	"time"
	_ "time/tzdata" // la PC del local puede no tener la base de zonas (PC-5 H7)
)

// NombreZonaAR es la zona en la que se muestran e informan las fechas
// (CLAUDE.md «Fechas»; ARCA usa la hora de Buenos Aires).
const NombreZonaAR = "America/Argentina/Buenos_Aires"

var (
	zonaAROnce sync.Once
	zonaAR     *time.Location
)

// ZonaAR devuelve la zona de Buenos Aires. Si no se pudiera cargar (no debería:
// la base va embebida con time/tzdata), cae en UTC−3 fijo, que es la hora
// argentina sin horario de verano. Es la única fuente de la zona del sistema
// (PC-5 H7).
func ZonaAR() *time.Location {
	zonaAROnce.Do(func() {
		loc, err := time.LoadLocation(NombreZonaAR)
		if err != nil {
			loc = time.FixedZone("ART", -3*60*60)
		}
		zonaAR = loc
	})
	return zonaAR
}
