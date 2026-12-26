// RF-75 RF-58 RF-20 CP-19 CP-09 @PC-4 HU-19 "Aviso de backup fallido" y "Resumen diario por
// WhatsApp" (T-PC4-04, tanda integración): avisos de salud y resumen del turno con SQLite
// temporal, reloj falso y fuentes falsas (contabilidad no importa fiscal ni backups).
//
// Contrato que asumen estas pruebas (servicio/salud.go, dominio/salud.go, adaptadores/falso/disco.go;
// el plan nombra los puertos y sus métodos, las firmas exactas son las de este archivo):
//
//	type Disco interface { Espacio(ruta string) (libre, total uint64, err error) }
//	type FuenteBackups interface {
//		Ultimo(ctx) (*dominio.EstadoBackup, error)            // nil = no hay backups
//		DeTurno(ctx, turnoID int64) (*dominio.EstadoBackup, error) // nil = sin dato
//	}
//	type FuenteFiscal interface {
//		Certificados(ctx) ([]dominio.CertificadoCUIT, error) // solo CUIT activos con certificado
//		PendientesCAE(ctx) (int, error)                      // ya filtrados a más de 24 h (Alerta)
//		Topes(ctx) ([]dominio.TopeCUIT, error)
//	}
//	func (s *Servicio) ConSalud(d Disco, rutaDatos string, b FuenteBackups, f FuenteFiscal, cfg dominio.ConfigSalud) *Servicio
//	func (s *Servicio) Avisos(ctx) ([]dominio.Aviso, error)                 // graves primero, luego por código; nunca nil
//	func (s *Servicio) ResumenDiario(ctx, turnoID int64) (dominio.ResumenDiario, error) // ErrCierreNoExiste
//	dominio.CertificadoCUIT{CUIT, RazonSocial string; Vence time.Time}
//	dominio.ResumenDiario{TurnoID int64; Cierre time.Time; VentasPorMedio []VentasMedio;
//	    DiferenciaCentavos dinero.Centavos; Topes []TopeCUIT; Backup BackupResumen{Estado, Texto string};
//	    Texto, URLWhatsApp string}
//	dominio.ResultadoCierreZ.Avisos / dominio.PreviaCierre.Avisos []dominio.Aviso
//	falso.DiscoFalso{Libre, Total uint64; Err error}
//
// El filtro de 24 h de PendienteCAE (23 h no, 24 h sí) vive en la fuente fiscal de cmd/server
// (fiscal.Pendientes().Alerta); acá se prueba solo lo que la fuente cuenta.
package servicio_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/falso"
	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/registro"
)

type fuenteBackupsFalsa struct {
	ultimo     *dominio.EstadoBackup
	porTurno   map[int64]*dominio.EstadoBackup
	err        error
	consultado int
}

func (f *fuenteBackupsFalsa) Ultimo(context.Context) (*dominio.EstadoBackup, error) {
	f.consultado++
	return f.ultimo, f.err
}

func (f *fuenteBackupsFalsa) DeTurno(_ context.Context, id int64) (*dominio.EstadoBackup, error) {
	return f.porTurno[id], f.err
}

type fuenteFiscalFalsa struct {
	certs    []dominio.CertificadoCUIT
	pend     int
	topes    []dominio.TopeCUIT
	errCerts error
	errPend  error
	errTopes error
	rech     []dominio.FacturaRechazada
}

func (f *fuenteFiscalFalsa) Rechazadas(context.Context) ([]dominio.FacturaRechazada, error) {
	return f.rech, nil
}

func (f *fuenteFiscalFalsa) Certificados(context.Context) ([]dominio.CertificadoCUIT, error) {
	return f.certs, f.errCerts
}
func (f *fuenteFiscalFalsa) PendientesCAE(context.Context) (int, error) { return f.pend, f.errPend }
func (f *fuenteFiscalFalsa) Topes(context.Context) ([]dominio.TopeCUIT, error) {
	return f.topes, f.errTopes
}

type saludTest struct {
	*entornoCaja
	disco *falso.DiscoFalso
	bk    *fuenteBackupsFalsa
	fis   *fuenteFiscalFalsa
}

// nuevaSalud: disco con 50 % libre, sin backups, sin certificados ni pendientes.
func nuevaSalud(t *testing.T) *saludTest {
	t.Helper()
	e := nuevaCaja(t)
	s := &saludTest{
		entornoCaja: e,
		disco:       &falso.DiscoFalso{Libre: 500, Total: 1000},
		bk:          &fuenteBackupsFalsa{porTurno: map[int64]*dominio.EstadoBackup{}},
		fis:         &fuenteFiscalFalsa{},
	}
	e.svc.ConSalud(s.disco, t.TempDir(), s.bk, s.fis, dominio.ConfigSalud{DiscoLibreMinPB: 1000})
	return s
}

func codigos(av []dominio.Aviso) []string {
	out := []string{}
	for _, a := range av {
		out = append(out, a.Codigo)
	}
	return out
}

// RF-75: sin problemas, la lista es vacía (no nil: la API devuelve []).
func TestAvisos_SinProblemas(t *testing.T) {
	s := nuevaSalud(t)
	av, err := s.svc.Avisos(conCaja(t))
	if err != nil || av == nil || len(av) != 0 {
		t.Fatalf("Avisos = %v, %v; quiero lista vacía no nil", av, err)
	}
}

// RF-75: los cuatro avisos juntos; graves primero y después por código.
func TestAvisos_OrdenGravesPrimero(t *testing.T) {
	s := nuevaSalud(t)
	s.disco.Libre = 50 // 5 % libre
	s.bk.ultimo = &dominio.EstadoBackup{TurnoID: 3, Estado: "CREADO", EstadoSubida: "ERROR", Intentos: 4}
	s.fis.pend = 2
	ahora := s.reloj.Ahora()
	s.fis.certs = []dominio.CertificadoCUIT{
		{CUIT: "20111111112", RazonSocial: "Don Pepe", Vence: ahora.AddDate(0, 0, 10)},
		{CUIT: "27222222223", RazonSocial: "Doña Rosa", Vence: ahora.Add(-time.Hour)},
	}
	av, err := s.svc.Avisos(conCaja(t))
	if err != nil {
		t.Fatal(err)
	}
	// graves primero (CERTIFICADO_VENCIDO), después alfabético por código.
	quiero := []string{"CERTIFICADO_VENCIDO", "BACKUP_NO_SUBIDO", "CERTIFICADO_POR_VENCER", "DISCO_CASI_LLENO", "PENDIENTE_CAE"}
	if got := codigos(av); strings.Join(got, ",") != strings.Join(quiero, ",") {
		t.Errorf("orden = %v; quiero %v", got, quiero)
	}
}

// RF-75 (decisión 5 del plan): una fuente que falla se omite; la ruta no falla ni se queda sin los otros avisos.
func TestAvisos_FuenteQueFallaSeOmite(t *testing.T) {
	s := nuevaSalud(t)
	s.disco.Libre = 50
	s.bk.err = errors.New("no se pudo leer backups")
	s.fis.errCerts = errors.New("no se pudo leer certificados")
	s.fis.pend = 1
	av, err := s.svc.Avisos(conCaja(t))
	if err != nil {
		t.Fatalf("Avisos devolvió error %v; una fuente caída se omite", err)
	}
	if got := strings.Join(codigos(av), ","); got != "DISCO_CASI_LLENO,PENDIENTE_CAE" {
		t.Errorf("avisos = %s; quiero DISCO_CASI_LLENO,PENDIENTE_CAE", got)
	}
	s.disco.Err = errors.New("statfs")
	if av, err = s.svc.Avisos(conCaja(t)); err != nil || strings.Join(codigos(av), ",") != "PENDIENTE_CAE" {
		t.Errorf("sin disco: %v, %v; quiero solo PENDIENTE_CAE", codigos(av), err)
	}
}

// RF-75: el aviso de pendientes cuenta lo que dice la fuente.
func TestAvisos_PendienteCAE(t *testing.T) {
	s := nuevaSalud(t)
	s.fis.pend = 4
	av, err := s.svc.Avisos(conCaja(t))
	if err != nil || len(av) != 1 || av[0].Texto != "Hay 4 facturas trabadas hace más de 24 h." {
		t.Fatalf("Avisos = %+v, %v", av, err)
	}
}

// Sin salud conectada (otros tests y arranques previos): avisos vacíos.
func TestAvisos_SinSaludConectada(t *testing.T) {
	e := nuevaCaja(t)
	av, err := e.svc.Avisos(conCaja(t))
	if err != nil || av == nil || len(av) != 0 {
		t.Fatalf("Avisos sin ConSalud = %v, %v; quiero lista vacía", av, err)
	}
}

// RF-75 CP-19 @PC-4 HU-19 "Aviso de backup fallido": el aviso del Z habla del Z ANTERIOR y se
// calcula después del commit y antes de crear el backup del Z actual.
func TestCerrarZ_AvisoDelBackupAnterior(t *testing.T) {
	casos := []struct {
		nombre string
		z1     dominio.EstadoBackup
		quiero string // "" = sin aviso de backup
	}{
		{"subida en ERROR", dominio.EstadoBackup{TurnoID: 1, Estado: "CREADO", EstadoSubida: "ERROR", Intentos: 5}, "BACKUP_NO_SUBIDO"},
		{"PENDIENTE con intentos fallidos", dominio.EstadoBackup{TurnoID: 1, Estado: "CREADO", EstadoSubida: "PENDIENTE", Intentos: 2}, "BACKUP_NO_SUBIDO"},
		{"PENDIENTE con 0 intentos", dominio.EstadoBackup{TurnoID: 1, Estado: "CREADO", EstadoSubida: "PENDIENTE"}, ""},
		{"FALLIDO", dominio.EstadoBackup{TurnoID: 1, Estado: "FALLIDO"}, "BACKUP_NO_CREADO"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := nuevaSalud(t)
			z1 := c.z1
			s.bk.ultimo = &z1
			llamadasAlBackup := 0
			consultasAntes := -1
			s.svc.ConBackup(func(context.Context, int64, registro.Secreto) (bool, error) {
				llamadasAlBackup++
				consultasAntes = s.bk.consultado
				return false, nil
			})
			s.abrir(2_000_000)
			res, err := s.svc.CerrarZConLotesFrase(conCaja(t), 2_000_000, 2_000_000, nil, "frase")
			if err != nil {
				t.Fatal(err)
			}
			if llamadasAlBackup != 1 || consultasAntes < 1 {
				t.Errorf("backup llamado %d veces, con %d consultas de salud antes; quiero 1 y ≥ 1 (avisos antes del backup)", llamadasAlBackup, consultasAntes)
			}
			var hay string
			for _, a := range res.Avisos {
				if strings.HasPrefix(a.Codigo, "BACKUP_") {
					hay = a.Codigo
				}
			}
			if hay != c.quiero {
				t.Errorf("aviso de backup en el Z = %q (avisos %v); quiero %q", hay, codigos(res.Avisos), c.quiero)
			}
			if res.Avisos == nil {
				t.Error("Avisos del Z es nil; quiero lista (vacía si no hay)")
			}
		})
	}
}

// RF-75: la previa trae los mismos avisos y no cierra nada.
func TestPreviaZ_TraeAvisos(t *testing.T) {
	s := nuevaSalud(t)
	s.fis.pend = 1
	s.abrir(2_000_000)
	p, err := s.svc.PreviaZ(conCaja(t), 2_000_000)
	if err != nil || strings.Join(codigos(p.Avisos), ",") != "PENDIENTE_CAE" {
		t.Fatalf("PreviaZ.Avisos = %v, %v; quiero PENDIENTE_CAE", codigos(p.Avisos), err)
	}
	if s.contar("SELECT count(*) FROM caja_turno WHERE estado = 'ABIERTO'") != 1 {
		t.Error("la previa cerró el turno")
	}
}

// RF-20 RF-75: si los avisos fallan (fuentes caídas, disco), el Z se cierra igual.
func TestCerrarZ_FalloDeAvisosNoFrenaCierre(t *testing.T) {
	s := nuevaSalud(t)
	s.bk.err = errors.New("boom")
	s.fis.errCerts, s.fis.errPend, s.fis.errTopes = errors.New("boom"), errors.New("boom"), errors.New("boom")
	s.disco.Err = errors.New("boom")
	tu := s.abrir(2_000_000)
	res, err := s.svc.CerrarZ(conCaja(t), 2_000_000, 2_000_000)
	if err != nil {
		t.Fatalf("CerrarZ = %v; un fallo de avisos nunca frena el cierre", err)
	}
	if len(res.Avisos) != 0 || s.turno(tu.ID).Estado != "CERRADO" {
		t.Errorf("avisos = %v, estado %s; quiero [] y CERRADO", res.Avisos, s.turno(tu.ID).Estado)
	}
}

// RF-58 CP-09 CP-19 @PC-4 HU-19 "Resumen diario por WhatsApp": medios, diferencia (−$500),
// % de tope (80,5 %), backup, texto y enlace wa.me.
func TestResumenDiario_TurnoCerrado(t *testing.T) {
	s := nuevaSalud(t)
	pb := 8050
	s.fis.topes = []dominio.TopeCUIT{
		{CUIT: "20111111112", RazonSocial: "Don Pepe", PorcentajePB: &pb},
		{CUIT: "27222222223", RazonSocial: "Doña Rosa"},
	}
	tu := s.abrir(2_000_000)
	s.ventaEfectivo(tu.ID, 1_000_000, 0) // esperado = 2.000.000 + 1.000.000
	if _, err := s.svc.CerrarZ(conCaja(t), 2_950_000, 3_000_000); err != nil {
		t.Fatal(err)
	}
	s.bk.porTurno[tu.ID] = &dominio.EstadoBackup{TurnoID: tu.ID, Estado: "CREADO", EstadoSubida: "SUBIDO"}

	r, err := s.svc.ResumenDiario(conCaja(t), tu.ID)
	if err != nil {
		t.Fatal(err)
	}
	if r.TurnoID != tu.ID || r.DiferenciaCentavos != -50_000 {
		t.Errorf("turno %d, diferencia %d; quiero %d y -50000", r.TurnoID, r.DiferenciaCentavos, tu.ID)
	}
	if len(r.VentasPorMedio) != 1 || r.VentasPorMedio[0].Medio != "EFECTIVO" || r.VentasPorMedio[0].MontoCentavos != 1_000_000 {
		t.Errorf("ventas por medio = %+v; quiero EFECTIVO 1000000", r.VentasPorMedio)
	}
	if len(r.Topes) != 2 || r.Topes[0].PorcentajePB == nil || *r.Topes[0].PorcentajePB != 8050 || r.Topes[1].PorcentajePB != nil {
		t.Errorf("topes = %+v; quiero 8050 y sin tope", r.Topes)
	}
	if r.Backup.Estado != "SUBIDO" || r.Backup.Texto == "" {
		t.Errorf("backup = %+v; quiero SUBIDO con texto", r.Backup)
	}
	for _, parte := range []string{"80,5 %", "Doña Rosa", "sin tope cargado", "Efectivo: faltaron $500", "Don Pepe 80,5 %", "Copia de seguridad: hecha"} {
		if !strings.Contains(r.Texto, parte) {
			t.Errorf("el texto no contiene %q:\n%s", parte, r.Texto)
		}
	}
	if !strings.HasPrefix(r.URLWhatsApp, "https://wa.me/?text=") {
		t.Errorf("url = %q", r.URLWhatsApp)
	}
	if r.Cierre.IsZero() {
		t.Error("falta la fecha del cierre")
	}
}

// RF-58: Z viejo sin dato de backup = SIN_DATO (se pide DeTurno; más viejo que 100 = sin dato).
func TestResumenDiario_BackupSinDato(t *testing.T) {
	s := nuevaSalud(t)
	tu := s.abrir(2_000_000)
	if _, err := s.svc.CerrarZ(conCaja(t), 2_000_000, 2_000_000); err != nil {
		t.Fatal(err)
	}
	r, err := s.svc.ResumenDiario(conCaja(t), tu.ID)
	if err != nil || r.Backup.Estado != "SIN_DATO" {
		t.Errorf("backup = %+v, %v; quiero SIN_DATO", r.Backup, err)
	}
}

// RF-58: turno abierto o inexistente = ErrCierreNoExiste (404 cierre_no_existe).
func TestResumenDiario_TurnoAbierto404(t *testing.T) {
	s := nuevaSalud(t)
	tu := s.abrir(2_000_000)
	for _, id := range []int64{tu.ID, 9999} {
		if _, err := s.svc.ResumenDiario(conCaja(t), id); !errors.Is(err, dominio.ErrCierreNoExiste) {
			t.Errorf("ResumenDiario(%d) = %v; quiero ErrCierreNoExiste", id, err)
		}
	}
}

// RF-58 RF-75: solo lectura; no audita ni deja eventos en el outbox.
func TestResumenDiario_NoEscribeNada(t *testing.T) {
	s := nuevaSalud(t)
	tu := s.abrir(2_000_000)
	if _, err := s.svc.CerrarZ(conCaja(t), 2_000_000, 2_000_000); err != nil {
		t.Fatal(err)
	}
	antes := s.totalFilas()
	nAud := s.contar("SELECT count(*) FROM log_auditoria")
	if _, err := s.svc.ResumenDiario(conCaja(t), tu.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.svc.Avisos(conCaja(t)); err != nil {
		t.Fatal(err)
	}
	if s.totalFilas() != antes || s.contar("SELECT count(*) FROM log_auditoria") != nAud {
		t.Error("el resumen o los avisos escribieron filas")
	}
}

type impresoraFalsa bool

func (i impresoraFalsa) Falla() bool { return bool(i) }

// RF-75, RN-02 (T-NUE-22): impresora, tope anual y facturas rechazadas salen como avisos.
func TestAvisos_ImpresoraTopeYRechazadas(t *testing.T) {
	s := nuevaSalud(t)
	alto, bajo := 9200, 3100
	s.fis.topes = []dominio.TopeCUIT{
		{CUIT: "27300000024", RazonSocial: "El Molino", PorcentajePB: &alto, Nivel: "roja"},
		{CUIT: "20123456786", RazonSocial: "Verdulería", PorcentajePB: &bajo, Nivel: "normal"},
	}
	s.fis.rech = []dominio.FacturaRechazada{{MontoCentavos: 1_530_000}}
	s.svc.ConImpresora(impresoraFalsa(true))
	av, err := s.svc.Avisos(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var codigos []string
	for _, a := range av {
		codigos = append(codigos, a.Codigo+"/"+a.Nivel)
	}
	quiero := []string{"FACTURA_RECHAZADA/grave", "IMPRESORA_SIN_RESPUESTA/grave", "TOPE_ANUAL_ALTO/advertencia"}
	if !slices.Equal(codigos, quiero) || av[2].Texto != "El Molino va por el 92 % del tope anual." {
		t.Fatalf("avisos = %v (%+v)", codigos, av)
	}
}
