package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	backupsservicio "pos/backend/internal/backups/servicio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	hwdom "pos/backend/internal/hardware/dominio"
	hwservicio "pos/backend/internal/hardware/servicio"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagos "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/diagnostico"
	"pos/backend/internal/shared/diagnostico/adaptadores/linux"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

// diagnosticoPantalla sirve «Cómo está todo» (ADR 0092): solo lectura, sin salir a la red.
type diagnosticoPantalla struct {
	sis      diagnostico.Sistema
	rutas    diagnostico.Rutas
	modoARCA string
	backups  *backupsservicio.Servicio
	fiscal   *fiscalservicio.Servicio
	pagos    *pagos.Servicio
	limiteMP *pagos.ControlLimiteMP
	impresor *hwservicio.ImpresoraEtiquetas
	reloj    reloj.Reloj
	log      *slog.Logger

	celulares *entradaCelulares
}

func rutasDiagnostico(cfg config.Config) (diagnostico.Sistema, diagnostico.Rutas) {
	return linux.Nuevo(), diagnostico.Rutas{Datos: cfg.DirDatos, Config: cfg.DirConfig, Backups: cfg.DirBackups,
		Secretos: cfg.DirSecretos, Impresora: cfg.Impresora}
}

// Rutas registra los dos endpoints; solo el Dueño (shared/permisos).
func (d *diagnosticoPantalla) Rutas() servidor.Registrador {
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/diagnostico", d.ver)
		mux.HandleFunc("POST /api/diagnostico/imprimir", d.imprimir)
	}
}

// estado junta lo que el servidor ya sabe; lo que no se puede leer queda vacío y va al log.
func (d *diagnosticoPantalla) estado(ctx context.Context) diagnostico.EstadoServidor {
	var e diagnostico.EstadoServidor
	if mp, err := d.estadoMP(ctx); err != nil {
		d.log.Warn("diagnóstico: no se pudo leer Mercado Pago", "error", err)
	} else {
		e.MercadoPago = &mp
	}
	if a, err := d.estadoARCA(ctx); err != nil {
		d.log.Warn("diagnóstico: no se pudo leer la facturación", "error", err)
	} else {
		e.ARCA = &a
	}
	if drive, err := d.backups.Estado(ctx); err != nil {
		d.log.Warn("diagnóstico: no se pudo leer Drive", "error", err)
	} else {
		switch drive.Estado {
		case backupsservicio.ConexionConectada:
			e.Drive = diagnostico.DriveConectado
		case backupsservicio.ConexionReautorizar:
			e.Drive = diagnostico.DriveReautorizar
		default:
			e.Drive = diagnostico.DriveSinConectar
		}
	}
	return e
}

func (d *diagnosticoPantalla) estadoMP(ctx context.Context) (diagnostico.EstadoMP, error) {
	var e diagnostico.EstadoMP
	cuentas, err := d.pagos.ListarCuentas(ctx, false, "")
	if err != nil {
		return e, err
	}
	consultas, err := d.pagos.EstadosConsultaCobros(ctx)
	if err != nil {
		return e, err
	}
	mal := map[int64]bool{}
	for _, c := range consultas {
		mal[c.CuentaCobroID] = c.Estado != "" && c.Estado != pagosdominio.ConsultaCobrosOK
	}
	for _, c := range cuentas {
		if c.Tipo != pagosdominio.TipoCuentaMP {
			continue
		}
		e.Cuentas++
		if limitada, _, _ := d.limiteMP.Estado(c.ID, d.reloj.Ahora()); limitada || mal[c.ID] {
			e.ParaRevisar++
		}
	}
	return e, nil
}

func (d *diagnosticoPantalla) estadoARCA(ctx context.Context) (diagnostico.EstadoARCA, error) {
	e := diagnostico.EstadoARCA{Modo: d.modoARCA}
	cuits, err := d.fiscal.ListarFiscal(ctx)
	if err != nil {
		return e, err
	}
	for _, c := range fiscalservicio.CertificadosActivos(cuits) {
		e.Certificados++
		if e.PrimerVencimiento.IsZero() || c.CertVence.Before(e.PrimerVencimiento) {
			e.PrimerVencimiento = c.CertVence
		}
	}
	p, err := d.fiscal.Pendientes(ctx)
	if err != nil {
		return e, err
	}
	e.FacturasTrabadas = fiscalservicio.ContarAlertasCAE(p.Comprobantes)
	return e, nil
}

func (d *diagnosticoPantalla) renglones(ctx context.Context) []diagnostico.Renglon {
	estado := d.estado(ctx)
	acceso := d.celulares.acceso()
	estado.CelularesCaido = acceso.Estado == sesion.AccesoConProblema
	return diagnostico.Pantalla(ctx, diagnostico.ParametrosPantalla{Sis: d.sis, Rutas: d.rutas, Version: version,
		Ahora: d.reloj.Ahora(), Estado: estado, OrigenRemoto: d.celulares.cfg.OrigenRemoto,
		DireccionRemota: d.celulares.cfg.DireccionRemota})
}

func (d *diagnosticoPantalla) ver(w http.ResponseWriter, r *http.Request) {
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"renglones": d.renglones(r.Context())})
}

// imprimir manda la tabla en el momento, sin outbox.
func (d *diagnosticoPantalla) imprimir(w http.ResponseWriter, r *http.Request) {
	datos := hwdom.DatosDiagnostico{Impreso: d.reloj.Ahora().In(diagnostico.BuenosAires)}
	for _, f := range d.renglones(r.Context()) {
		datos.Filas = append(datos.Filas, hwdom.FilaDiagnostico{Nombre: diagnostico.NombreRenglon(f.Que),
			Estado: f.Estado, Detalle: f.Detalle})
	}
	err := d.impresor.ImprimirDiagnostico(r.Context(), datos)
	if err == nil {
		servidor.ResponderJSON(w, http.StatusAccepted, map[string]bool{"enviado": true})
		return
	}
	d.log.Warn("diagnóstico: no se pudo imprimir", "error", err)
	if errors.Is(err, hwservicio.ErrIncierto) {
		servidor.ResponderError(w, http.StatusBadGateway, "impresora_incierto",
			"La impresora recibió solo una parte. Revisá el papel y probá de nuevo.")
		return
	}
	servidor.ResponderError(w, http.StatusServiceUnavailable, "impresora_sin_respuesta",
		"La impresora no respondió. Revisá que esté prendida, conectada y con papel, y probá de nuevo.")
}
