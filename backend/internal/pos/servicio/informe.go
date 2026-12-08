package servicio

import (
	"context"
	"time"
	_ "time/tzdata" // la zona de Argentina va dentro del binario

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
)

const maxDiasPeriodo = 366

// zonaInformes es America/Argentina/Buenos_Aires.
var zonaInformes = func() *time.Location {
	loc, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		return time.FixedZone("America/Argentina/Buenos_Aires", -3*60*60)
	}
	return loc
}()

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
	var datos dominio.DatosInforme
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		datos, err = s.repo.DatosInforme(ctx, q, *ini, *fin)
		return err
	})
	if err != nil {
		return dominio.Informe{}, err
	}
	datos.Zona = zonaInformes
	return dominio.ArmarInforme(datos)
}
