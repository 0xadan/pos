package servicio

// Elegir al ganador, una sola vez por elección, y marcar el premio retirado (RN-32, RN-21, RF-51, CP-141, CP-142).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// huellaLista es el SHA-256 de los números en orden, uno por renglón (fila 77).
func huellaLista(numeros []NumeroSorteo) string {
	s := make([]string, len(numeros))
	for i, n := range numeros {
		s[i] = strconv.Itoa(n.Numero)
	}
	h := sha256.Sum256([]byte(strings.Join(s, "\n")))
	return hex.EncodeToString(h[:])
}

func errYaHayGanador(numero int) error {
	return dominio.NuevoError(codigoYaHayGanador, fmt.Sprintf("Ya hay un ganador: el %04d.", numero))
}

var errYaRetirado = dominio.NuevoError(codigoYaRetirado, "El premio ya se retiró.")

// ElegirGanador sortea entre los números válidos. Pide SIEMPRE el PIN del Dueño (fila 66). reemplazaA es el resultado
// vigente cuando se elige otro (0 = el primero). La misma clave devuelve el mismo ganador.
func (s *Sorteos) ElegirGanador(ctx context.Context, sorteoID int64, clave string, reemplazaA int64, pin registro.Secreto) (ResultadoSorteo, error) {
	var vacio, out ResultadoSorteo
	quien, err := quienDe(ctx)
	if err != nil {
		return vacio, err
	}
	if clave == "" {
		return vacio, dominio.DatosInvalidos("Falta la clave del pedido.")
	}
	if err := s.lector(ctx, func(q db.Ejecutor) error { _, err := s.leer(ctx, q, sorteoID); return err }); err != nil {
		return vacio, err
	}
	if strings.TrimSpace(string(pin)) == "" {
		return vacio, errSorteoPIN
	}
	dueno, err := s.d.PIN.VerificarSorteo(ctx, AccionSorteoGanador, quien.usuario, quien.dispositivo, pin, true)
	if err != nil {
		return vacio, err
	}
	err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		so, err := s.leer(ctx, tx, sorteoID)
		if err != nil {
			return err
		}
		rs, err := s.d.Repo.Resultados(ctx, tx, sorteoID)
		if err != nil {
			return err
		}
		if i := slices.IndexFunc(rs, func(r ResultadoSorteo) bool { return r.Clave == clave }); i >= 0 {
			out = rs[i]
			return nil
		}
		if so.Estado != dominio.SorteoActivo {
			return errSorteoNoEnMarcha
		}
		ahora := s.ahora()
		if dominio.DiaAR(ahora) < so.Datos.FechaSorteo {
			d, _ := dominio.LeerDia(so.Datos.FechaSorteo)
			return dominio.NuevoError(codigoTodaviaNo, "Se elige desde el "+d.Format("02/01")+".")
		}
		if g := vigente(rs); g != nil {
			if g.Retiro != nil {
				return errYaRetirado
			}
			if reemplazaA != g.ID || !dominio.PuedeElegirOtro(*ganadorDe(g), ahora) {
				return errYaHayGanador(g.Numero)
			}
		}
		validos, err := s.d.Repo.NumerosValidos(ctx, tx, sorteoID)
		if err != nil {
			return err
		}
		// Los que ya ganaron quedan afuera.
		validos = slices.DeleteFunc(validos, func(n NumeroSorteo) bool {
			return slices.ContainsFunc(rs, func(r ResultadoSorteo) bool { return r.NumeroID == n.ID })
		})
		if len(validos) == 0 {
			return dominio.NuevoError(codigoSinNumeros, "No hay números para sortear.")
		}
		conteos, err := s.d.Repo.Conteos(ctx, tx, sorteoID)
		if err != nil {
			return err
		}
		i, err := s.d.Azar.Indice(len(validos))
		if err != nil {
			return fmt.Errorf("sortear: %w", err)
		}
		if i < 0 || i >= len(validos) {
			return fmt.Errorf("sortear: índice %d fuera de %d", i, len(validos))
		}
		gratis := 0
		for _, n := range validos {
			if n.Gratis {
				gratis++
			}
		}
		out = ResultadoSorteo{SorteoID: sorteoID, NumeroID: validos[i].ID, Numero: validos[i].Numero, Orden: len(rs) + 1,
			ElegidoEn: ahora, RetiraHasta: dominio.RetiraHasta(so.Datos.FechaSorteo, ahora, so.Datos.PlazoDias),
			UsuarioID: quien.usuario, AutorizadoPor: dueno, Clave: clave, EnJuego: len(validos), Gratis: gratis,
			Anulados: conteos.Anulados, Indice: i, ListaSHA256: huellaLista(validos)}
		if out.ID, err = s.d.Repo.InsertarResultado(ctx, tx, out); err != nil {
			return err
		}
		return s.auditar(ctx, tx, quien, &dueno, AccionSorteoGanador, sorteoID, map[string]any{"numero": out.Numero,
			"orden": out.Orden, "en_juego": out.EnJuego, "gratis": out.Gratis, "anulados": out.Anulados})
	})
	if err != nil {
		return vacio, err
	}
	return out, nil
}

// Retirar marca el premio entregado y lo saca del stock como consumo interno, una sola vez. No pide PIN.
func (s *Sorteos) Retirar(ctx context.Context, sorteoID int64, clave string, resultadoID int64) (RetiroSorteo, error) {
	var out RetiroSorteo
	quien, err := quienDe(ctx)
	if err != nil {
		return out, err
	}
	if clave == "" {
		return out, dominio.DatosInvalidos("Falta la clave del pedido.")
	}
	err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.leer(ctx, tx, sorteoID); err != nil {
			return err
		}
		rs, err := s.d.Repo.Resultados(ctx, tx, sorteoID)
		if err != nil {
			return err
		}
		for _, r := range rs {
			if r.Retiro != nil && r.Retiro.Clave == clave {
				out = *r.Retiro
				return nil
			}
		}
		g := vigente(rs)
		switch {
		case g == nil:
			return dominio.NuevoError(codigoSinNumeros, "Todavía no hay un ganador.")
		case g.ID != resultadoID:
			return errYaHayGanador(g.Numero)
		case g.Retiro != nil:
			return errYaRetirado
		case !g.AnuladoEn.IsZero():
			return dominio.NuevoError(codigoNumeroAnulado, "Ese número quedó anulado: elegí otro ganador.")
		}
		out = RetiroSorteo{ResultadoID: g.ID, RetiradoEn: s.ahora(), UsuarioID: quien.usuario, Clave: clave}
		if err := s.d.Repo.InsertarRetiro(ctx, tx, out); err != nil {
			return err
		}
		premio, err := s.d.Repo.Premio(ctx, tx, sorteoID)
		if err != nil {
			return err
		}
		for _, p := range premio {
			if err := s.d.Consumo.RegistrarConsumoTx(ctx, tx, p.ProductoID, p.CantidadMilesimas, MotivoPremioSorteo); err != nil {
				return err
			}
		}
		return s.auditar(ctx, tx, quien, nil, AccionSorteoPremioRetirado, sorteoID, map[string]any{"numero": g.Numero})
	})
	if err != nil {
		return RetiroSorteo{}, err
	}
	// El nombre de quien entregó sale del mismo lugar que en la ficha.
	err = s.lector(ctx, func(q db.Ejecutor) error {
		rs, err := s.d.Repo.Resultados(ctx, q, sorteoID)
		for _, r := range rs {
			if r.Retiro != nil && r.Retiro.Clave == clave {
				out = *r.Retiro
			}
		}
		return err
	})
	return out, err
}
