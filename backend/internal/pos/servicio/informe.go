package servicio

import (
	"context"
	"pos/backend/internal/shared/reloj"
	"time"
	_ "time/tzdata" // la zona de Argentina va dentro del binario

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
)

const maxDiasPeriodo = 366

// DiasTramoInforme es cuántos días de ventas leen juntos el informe y la rentabilidad. Con un año entero, tenerlas
// todas en memoria pedía cientos de MB en una PC de 4 GB (auditoría 2026-12-26, B-016).
const DiasTramoInforme = 15

// porTramos llama a fn con cada tramo de [ini, fin), en orden.
func porTramos(ini, fin time.Time, fn func(desde, hasta time.Time) error) error {
	for desde := ini; desde.Before(fin); {
		hasta := desde.AddDate(0, 0, DiasTramoInforme)
		if hasta.After(fin) {
			hasta = fin
		}
		if err := fn(desde, hasta); err != nil {
			return err
		}
		desde = hasta
	}
	return nil
}

// zonaInformes es America/Argentina/Buenos_Aires.
var zonaInformes = reloj.ZonaAR()

// rangoDias convierte días locales "AAAA-MM-DD", ambos incluidos, en el rango
// [desde 00:00, hasta+1 00:00). Un extremo vacío queda sin límite (nil).
func rangoDias(desde, hasta string) (ini, fin *time.Time, err error) {
	leer := func(s string) (*time.Time, error) {
		if s == "" {
			return nil, nil
		}
		t, err := time.ParseInLocation(time.DateOnly, s, zonaInformes)
		if err != nil || t.Year() < 2000 || t.Year() > 9000 {
			return nil, dominio.DatosInvalidos("Esa fecha no es válida.")
		}
		return &t, nil
	}
	if ini, err = leer(desde); err != nil {
		return nil, nil, err
	}
	if fin, err = leer(hasta); err != nil {
		return nil, nil, err
	}
	if fin != nil {
		siguiente := fin.AddDate(0, 0, 1)
		fin = &siguiente
	}
	if ini != nil && fin != nil {
		if !ini.Before(*fin) {
			return nil, nil, dominio.DatosInvalidos("La fecha desde no puede ser posterior a la fecha hasta.")
		}
		if fin.After(ini.AddDate(0, 0, maxDiasPeriodo)) {
			return nil, nil, dominio.DatosInvalidos("Elegí un período de hasta un año.")
		}
	}
	return ini, fin, nil
}

// InformeVentas arma el informe de ventas de los días locales desde..hasta,
// ambos incluidos (RF-64). Solo lectura: no exige turno.
func (s *Servicio) InformeVentas(ctx context.Context, desde, hasta string) (dominio.Informe, error) {
	if _, err := dispositivoDe(ctx); err != nil {
		return dominio.Informe{}, err
	}
	ini, fin, err := rangoDias(desde, hasta)
	if err != nil {
		return dominio.Informe{}, err
	}
	if ini == nil || fin == nil {
		return dominio.Informe{}, dominio.DatosInvalidos("Elegí desde y hasta qué fecha.")
	}
	var acum *dominio.AcumuladorInforme
	// Toda la lectura va en una sola transacción: las ventas de cada tramo se suman y se sueltan.
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		resto, err := s.repo.DatosInformeSinVentas(ctx, q, *ini, *fin)
		if err != nil {
			return err
		}
		acum = dominio.NuevoAcumuladorInforme(zonaInformes, resto.Rubros)
		err = porTramos(*ini, *fin, func(desde, hasta time.Time) error {
			ventas, err := s.repo.VentasInforme(ctx, q, desde, hasta)
			if err != nil {
				return err
			}
			return acum.Ventas(ventas)
		})
		if err != nil {
			return err
		}
		acum.Devoluciones(resto.Devoluciones)
		return nil
	})
	if err != nil {
		return dominio.Informe{}, err
	}
	return acum.Cerrar()
}
