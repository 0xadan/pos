// Package sqlite persiste las columnas fiscales de cuit_monotributo, con los
// secretos cifrados (RNF-04). El alta, la baja y la razón social siguen en pagos.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// ServicioTA es el único servicio cuyo TA se guarda (ta_cifrado es una columna).
const ServicioTA = dominio.ServicioWSFE

// Repositorio implementa servicio.Repositorio.
type Repositorio struct {
	base *db.Base
	cif  *cifrado.Cifrador
}

var _ servicio.Repositorio = (*Repositorio)(nil)

// NuevoRepositorio arma el repositorio con el cifrador de la clave de datos.
func NuevoRepositorio(b *db.Base, c *cifrado.Cifrador) *Repositorio {
	return &Repositorio{base: b, cif: c}
}

// DuenoConPIN devuelve el ID del Dueño activo con PIN configurado.
func (*Repositorio) DuenoConPIN(ctx context.Context, q db.Ejecutor) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM usuario
		WHERE rol = 'DUENO' AND activo = 1 AND deleted_at IS NULL AND pin_hash IS NOT NULL
		ORDER BY id LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, dominio.ErrFaltaDueno
	}
	if err != nil {
		return 0, fmt.Errorf("fiscal: buscar Dueño: %w", err)
	}
	return id, nil
}

const columnasFiscal = `cuit, razon_social, activo, domicilio, inicio_actividades, iibb, punto_venta,
	categoria, cert_cifrado, cert_vence, cert_cargado_en, probado_en`

func (r *Repositorio) leerFiscal(scan func(...any) error) (dominio.CuitFiscal, error) {
	var (
		c                                       dominio.CuitFiscal
		activo                                  int
		dom, ini, iibb, cat, certCifrado, vence sql.NullString
		cargado, probado                        sql.NullString
		pv                                      sql.NullInt64
	)
	if err := scan(&c.CUIT, &c.RazonSocial, &activo, &dom, &ini, &iibb, &pv, &cat, &certCifrado, &vence, &cargado, &probado); err != nil {
		return dominio.CuitFiscal{}, err
	}
	c.Activo = activo == 1
	c.Domicilio, c.InicioActividades, c.IIBB, c.Categoria = dom.String, ini.String, iibb.String, cat.String
	if pv.Valid {
		n := int(pv.Int64)
		c.PuntoVenta = &n
	}
	if vence.Valid {
		t, err := db.LeerFecha(vence.String)
		if err != nil {
			return dominio.CuitFiscal{}, fmt.Errorf("fiscal: cert_vence de %s: %w", c.CUIT, err)
		}
		c.CertVence = t
	}
	if cargado.Valid {
		t, err := db.LeerFecha(cargado.String)
		if err != nil {
			return dominio.CuitFiscal{}, fmt.Errorf("fiscal: cert_cargado_en de %s: %w", c.CUIT, err)
		}
		c.CertCargadoEn = t
	}
	if probado.Valid {
		t, err := db.LeerFecha(probado.String)
		if err != nil {
			return dominio.CuitFiscal{}, fmt.Errorf("fiscal: probado_en de %s: %w", c.CUIT, err)
		}
		c.ProbadoEn = t
	}
	if certCifrado.Valid {
		plano, err := r.cif.Descifrar(certCifrado.String, PropositoCert(c.CUIT))
		if err != nil {
			// La lista no se cae por un certificado dañado: queda sin huella.
			slog.Warn("fiscal: no se pudo descifrar el certificado", "cuit", c.CUIT, "error", err.Error())
		} else {
			c.CertHuella = dominio.HuellaCertificado(plano)
		}
	}
	return c, nil
}

// ObtenerFiscal devuelve un CUIT (activo o de baja).
func (r *Repositorio) ObtenerFiscal(ctx context.Context, q db.Ejecutor, cuit string) (dominio.CuitFiscal, bool, error) {
	c, err := r.leerFiscal(q.QueryRowContext(ctx, `SELECT `+columnasFiscal+` FROM cuit_monotributo WHERE cuit = ?`, cuit).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.CuitFiscal{}, false, nil
	}
	if err != nil {
		return dominio.CuitFiscal{}, false, fmt.Errorf("fiscal: leer CUIT: %w", err)
	}
	return c, true, nil
}

// ListarFiscal devuelve los CUITs activos.
func (r *Repositorio) ListarFiscal(ctx context.Context, q db.Ejecutor) ([]dominio.CuitFiscal, error) {
	filas, err := q.QueryContext(ctx, `SELECT `+columnasFiscal+` FROM cuit_monotributo WHERE activo = 1 ORDER BY razon_social, cuit`)
	if err != nil {
		return nil, fmt.Errorf("fiscal: listar CUITs: %w", err)
	}
	defer filas.Close()
	var lista []dominio.CuitFiscal
	for filas.Next() {
		c, err := r.leerFiscal(filas.Scan)
		if err != nil {
			return nil, fmt.Errorf("fiscal: leer CUIT: %w", err)
		}
		lista = append(lista, c)
	}
	return lista, filas.Err()
}

func nulo(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// GuardarDatos actualiza solo las columnas fiscales de texto.
func (*Repositorio) GuardarDatos(ctx context.Context, tx db.Ejecutor, cuit string, d dominio.DatosFiscalesCuit, ahora time.Time) error {
	var pv any
	if d.PuntoVenta != nil {
		pv = *d.PuntoVenta
	}
	res, err := tx.ExecContext(ctx, `UPDATE cuit_monotributo
		SET domicilio = ?, inicio_actividades = ?, iibb = ?, punto_venta = ?, categoria = ?, updated_at = ?
		WHERE cuit = ?`, nulo(d.Domicilio), nulo(d.InicioActividades), nulo(d.IIBB), pv, nulo(d.Categoria), db.Fecha(ahora), cuit)
	if err != nil {
		return fmt.Errorf("fiscal: guardar datos: %w", err)
	}
	return exigirUnaFila(res)
}

func exigirUnaFila(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return dominio.ErrCuitNoExiste
	}
	return nil
}

// GuardarCertificado cifra y guarda el par y borra el TA guardado (era del certificado anterior).
func (r *Repositorio) GuardarCertificado(ctx context.Context, tx db.Ejecutor, cuit string, certPEM []byte, clave registro.Secreto, vence, ahora time.Time) error {
	cert, err := r.cif.Cifrar(certPEM, PropositoCert(cuit))
	if err != nil {
		return fmt.Errorf("fiscal: cifrar certificado: %w", err)
	}
	k, err := r.cif.Cifrar([]byte(clave), PropositoClave(cuit))
	if err != nil {
		return fmt.Errorf("fiscal: cifrar clave: %w", err)
	}
	res, err := tx.ExecContext(ctx, `UPDATE cuit_monotributo
		SET cert_cifrado = ?, clave_privada_cifrada = ?, cert_vence = ?, cert_cargado_en = ?, probado_en = NULL,
		ta_cifrado = NULL, updated_at = ? WHERE cuit = ?`,
		cert, k, db.Fecha(vence), db.Fecha(ahora), db.Fecha(ahora), cuit)
	if err != nil {
		return fmt.Errorf("fiscal: guardar certificado: %w", err)
	}
	return exigirUnaFila(res)
}

// LeerCredencial devuelve el par descifrado, o ok=false si no hay certificado.
func (r *Repositorio) LeerCredencial(ctx context.Context, q db.Ejecutor, cuit string) (dominio.Credencial, bool, error) {
	var cert, clave sql.NullString
	err := q.QueryRowContext(ctx, `SELECT cert_cifrado, clave_privada_cifrada FROM cuit_monotributo WHERE cuit = ?`, cuit).Scan(&cert, &clave)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && (!cert.Valid || !clave.Valid)) {
		return dominio.Credencial{}, false, nil
	}
	if err != nil {
		return dominio.Credencial{}, false, fmt.Errorf("fiscal: leer credencial: %w", err)
	}
	certPEM, err := r.cif.Descifrar(cert.String, PropositoCert(cuit))
	if err != nil {
		return dominio.Credencial{}, false, fmt.Errorf("fiscal: descifrar certificado: %w", err)
	}
	clavePEM, err := r.cif.Descifrar(clave.String, PropositoClave(cuit))
	if err != nil {
		return dominio.Credencial{}, false, fmt.Errorf("fiscal: descifrar clave: %w", err)
	}
	return dominio.Credencial{CertPEM: certPEM, ClavePEM: registro.Secreto(clavePEM), Huella: dominio.HuellaCertificado(certPEM)}, true, nil
}
