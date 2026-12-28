package dominio

import (
	"errors"
	"fmt"
	"math/bits"
	"pos/backend/internal/shared/reloj"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Niveles y códigos de los avisos de salud (RF-75). Son estables: la API y la pantalla los usan.
const (
	NivelAdvertencia = "advertencia"
	NivelGrave       = "grave"

	CodigoBackupNoSubido        = "BACKUP_NO_SUBIDO"
	CodigoBackupNoCreado        = "BACKUP_NO_CREADO"
	CodigoDiscoCasiLleno        = "DISCO_CASI_LLENO"
	CodigoCertificadoPorVencer  = "CERTIFICADO_POR_VENCER"
	CodigoCertificadoVencido    = "CERTIFICADO_VENCIDO"
	CodigoPendienteCAE          = "PENDIENTE_CAE"
	CodigoRestauracionPrueba    = "RESTAURACION_SIN_PROBAR"
	CodigoImpresoraSinRespuesta = "IMPRESORA_SIN_RESPUESTA"
	CodigoTopeAnualAlto         = "TOPE_ANUAL_ALTO"
	CodigoFacturaRechazada      = "FACTURA_RECHAZADA"
	CodigoDeudaVencida          = "DEUDA_VENCIDA"
	CodigoCuentaMPRevisar       = "CUENTA_MP_REVISAR"    // Mercado Pago no acepta el token de una cuenta
	CodigoPrimerUsoPendiente    = "PRIMER_USO_PENDIENTE" // un paso de la primera vez que se saltó
	CodigoTurnoSinCerrar        = "TURNO_SIN_CERRAR"     // el turno lleva más de HorasTurnoSinCerrar abierto
	CodigoRelojSinConfirmar     = "RELOJ_SIN_CONFIRMAR"  // la hora no se confirmó por red o es anterior a lo último registrado
	// CodigoHoraPosteriorEnTurno: en el turno abierto hay algo anotado con una hora posterior a la de ahora.
	CodigoHoraPosteriorEnTurno = "HORA_POSTERIOR_EN_TURNO"
	CodigoTopeSinCargar        = "TOPE_SIN_CARGAR"
	CodigoAfueraSinCargar      = "FACTURADO_AFUERA_SIN_CARGAR"
	CodigoComisionDistinta     = "COMISION_DISTINTA"   // Mercado Pago cobra otra comisión que la cargada, o no hay cargada
	CodigoLotesSinControlar    = "LOTES_SIN_CONTROLAR" // lotes de la terminal a mano con más de ConfigSalud.LotesDias días (RN-22)
	CodigoPINBloqueado         = "PIN_BLOQUEADO"       // en las últimas HorasBloqueosPIN se bloqueó un PIN por intentos fallidos
)

// diasAlertaCertificado es el umbral de RF-09 (30 días o menos). Se repite acá para no importar fiscal.
const diasAlertaCertificado = 30

// HorasTurnoSinCerrar: pasadas estas horas, un turno abierto es un Cierre Z olvidado.
const HorasTurnoSinCerrar = 18

const formatoFecha = "2006-01-02T15:04:05.000Z"

// Aviso es un problema de salud del sistema que el Dueño tiene que ver.
type Aviso struct {
	Codigo string
	Nivel  string
	Texto  string
	Datos  map[string]any
}

// Estados de backup que contabilidad distingue (cmd/server los mapea desde backups; hay prueba de contrato).
const (
	BackupCreado   = "CREADO"
	BackupFallido  = "FALLIDO"
	BackupSinFrase = "SIN_FRASE"
)

// Estados de la subida a Drive que contabilidad distingue.
const (
	SubidaPendiente = "PENDIENTE"
	SubidaSubiendo  = "SUBIENDO"
	SubidaSubido    = "SUBIDO"
	SubidaError     = "ERROR"
)

// EstadoBackup es lo que contabilidad sabe de un backup (lo arma cmd/server desde backups).
type EstadoBackup struct {
	TurnoID      int64
	Estado       string // CREADO | FALLIDO | SIN_FRASE
	EstadoSubida string // PENDIENTE | SUBIENDO | SUBIDO | ERROR; vacío = sin cola
	Intentos     int
	Reautorizar  bool // conexión Drive en REAUTORIZAR
}

// subidaSinTerminar: la subida no llegó a Drive y hay motivo para avisar.
func (b *EstadoBackup) noSubido() bool {
	switch b.EstadoSubida {
	case SubidaError:
		return true
	case SubidaPendiente:
		return b.Intentos >= 1 || b.Reautorizar
	case SubidaSubiendo:
		return b.Reautorizar
	}
	return false
}

// AvisoBackup mira el último backup; nil = sin aviso (o sin backups).
func AvisoBackup(b *EstadoBackup) *Aviso {
	if b == nil {
		return nil
	}
	switch b.Estado {
	case BackupFallido:
		return &Aviso{CodigoBackupNoCreado, NivelGrave, "El último backup no se pudo crear.",
			map[string]any{"turno_id": b.TurnoID, "estado": b.Estado}}
	case BackupSinFrase:
		return &Aviso{CodigoBackupNoCreado, NivelGrave, "Falta cargar la contraseña de las copias.",
			map[string]any{"turno_id": b.TurnoID, "estado": b.Estado}}
	}
	if b.noSubido() {
		return &Aviso{CodigoBackupNoSubido, NivelAdvertencia, "El último backup no se subió a Drive.",
			map[string]any{"turno_id": b.TurnoID}}
	}
	return nil
}

// AvisoRestauracionPrueba avisa que toca la prueba mensual de restauración (RF-25). Sin un backup creado
// no hay nada que probar.
func AvisoRestauracionPrueba(ultimo *EstadoBackup, pendiente bool) *Aviso {
	if !pendiente || ultimo == nil || ultimo.Estado != BackupCreado {
		return nil
	}
	return &Aviso{CodigoRestauracionPrueba, NivelAdvertencia, "Toca probar que el backup se puede restaurar.",
		map[string]any{}}
}

// EstadoBackupResumen es el backup.estado del resumen diario.
func EstadoBackupResumen(b *EstadoBackup) string {
	switch {
	case b == nil:
		return "SIN_DATO"
	case b.Estado == BackupFallido:
		return "NO_CREADO"
	case b.Estado == BackupSinFrase:
		return "SIN_FRASE"
	case b.EstadoSubida == "":
		return "LOCAL"
	case b.EstadoSubida == SubidaSubido:
		return "SUBIDO"
	case b.noSubido():
		return "NO_SUBIDO"
	}
	return "PENDIENTE"
}

// TextoBackupResumen es la frase del renglón del backup en el resumen.
func TextoBackupResumen(estado string) string {
	switch estado {
	case "SUBIDO":
		return "Subido a Drive"
	case SubidaPendiente:
		return "Subida a Drive pendiente"
	case "NO_SUBIDO":
		return "No se subió a Drive"
	case "LOCAL":
		return "Copia local creada"
	case "NO_CREADO":
		return "No se pudo crear"
	case BackupSinFrase:
		return "No se hizo: faltó la contraseña de las copias"
	}
	return "Sin dato del backup"
}

// PorcentajeTexto muestra puntos básicos como porcentaje con 1 decimal truncado: 8050 → "80,5 %".
func PorcentajeTexto(pb int) string {
	if pb < 0 {
		pb = 0
	}
	ent, dec := pb/100, (pb%100)/10
	if dec == 0 {
		return strconv.Itoa(ent) + " %"
	}
	return fmt.Sprintf("%d,%d %%", ent, dec)
}

// AvisoDisco avisa si el espacio libre es menor que minPB (puntos básicos del total).
func AvisoDisco(libre, total uint64, minPB int) *Aviso {
	if total == 0 {
		return nil
	}
	hi, lo := bits.Mul64(libre, 10000)
	if hi >= total { // libre > total: dato absurdo, no avisa
		return nil
	}
	pb, _ := bits.Div64(hi, lo, total)
	if pb >= uint64(minPB) {
		return nil
	}
	return &Aviso{CodigoDiscoCasiLleno, NivelAdvertencia,
		fmt.Sprintf("Queda poco espacio en el disco (%s libre).", PorcentajeTexto(int(pb))),
		map[string]any{"libre_pb": int(pb), "libre_bytes": libre, "total_bytes": total}}
}

// CertificadoCUIT es el vencimiento del certificado de un CUIT activo.
type CertificadoCUIT struct {
	CUIT        string
	RazonSocial string
	Vence       time.Time
}

var zonaBuenosAires = reloj.ZonaAR()

// AvisoCertificado avisa a 30 días o menos del vencimiento y cuando ya venció; vence cero = sin certificado.
func AvisoCertificado(cuit, razon string, vence, ahora time.Time) *Aviso {
	if vence.IsZero() {
		return nil
	}
	venceStr := vence.UTC().Format(formatoFecha)
	if !vence.After(ahora) {
		return &Aviso{CodigoCertificadoVencido, NivelGrave,
			fmt.Sprintf("El certificado de ARCA de %s está vencido.", razon),
			map[string]any{"cuit": cuit, "vence": venceStr}}
	}
	v, a := vence.In(zonaBuenosAires), ahora.In(zonaBuenosAires)
	dv := time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, time.UTC)
	da := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	dias := int(dv.Sub(da) / (24 * time.Hour))
	if dias > diasAlertaCertificado {
		return nil
	}
	cuando := fmt.Sprintf("vence en %d días", dias)
	switch dias {
	case 0:
		cuando = "vence hoy"
	case 1:
		cuando = "vence en 1 día"
	}
	return &Aviso{CodigoCertificadoPorVencer, NivelAdvertencia,
		fmt.Sprintf("El certificado de ARCA de %s %s.", razon, cuando),
		map[string]any{"cuit": cuit, "vence": venceStr, "dias": dias}}
}

// AvisoPendienteCAE avisa si hay facturas trabadas: sin CAE y esperando al Dueño (detenidas, con la serie trabada,
// vencidas o con más de 24 h, RN-19). El texto no dice hace cuánto, porque no todas llevan un día.
func AvisoPendienteCAE(cantidad int) *Aviso {
	if cantidad <= 0 {
		return nil
	}
	texto := fmt.Sprintf("Hay %d facturas trabadas.", cantidad)
	if cantidad == 1 {
		texto = "Hay 1 factura trabada."
	}
	return &Aviso{CodigoPendienteCAE, NivelAdvertencia, texto, map[string]any{"cantidad": cantidad}}
}

// AvisoTurnoSinCerrar avisa que falta el Cierre Z: sin él no hay copia de seguridad (RN-07) ni facturas automáticas de
// los cobros recibidos (RN-23). nil = sin turno abierto.
func AvisoTurnoSinCerrar(t *Turno, ahora time.Time) *Aviso {
	if t == nil || ahora.Sub(t.Apertura) <= HorasTurnoSinCerrar*time.Hour {
		return nil
	}
	return &Aviso{CodigoTurnoSinCerrar, NivelAdvertencia,
		fmt.Sprintf("El turno lleva más de %d horas abierto: falta el Cierre Z.", HorasTurnoSinCerrar),
		map[string]any{"turno_id": t.ID, "apertura": t.Apertura.UTC().Format(formatoFecha)}}
}

// AvisoReloj avisa que la fecha de la PC puede estar mal (RNF-15): no se confirmó por red, o es anterior a lo último
// registrado (grave). Confirmada por red no avisa: si algo quedó con fecha posterior, la que estuvo mal fue aquella.
// sabe = false: no se pudo averiguar si está confirmada, y solo cuenta lo registrado.
func AvisoReloj(confirmada, sabe bool, ahora, ultimo time.Time) *Aviso {
	atrasada := ahora.Before(ultimo)
	if confirmada || (!sabe && !atrasada) {
		return nil
	}
	nivel, formato := NivelAdvertencia, "02/01, 15:04"
	if atrasada {
		nivel = NivelGrave
	}
	local := ahora.In(zonaBuenosAires)
	if !ultimo.IsZero() && ultimo.In(zonaBuenosAires).Year() != local.Year() {
		formato = "02/01/2006, 15:04"
	}
	return &Aviso{CodigoRelojSinConfirmar, nivel,
		fmt.Sprintf("La PC no pudo confirmar la hora. Dice %s %s. ¿Está bien?", diasSemana[local.Weekday()], local.Format(formato)),
		map[string]any{"hora": ahora.UTC().Format(formatoFecha)}}
}

// ToleranciaHoraPosterior es cuánto puede adelantarse lo anotado respecto de «ahora» sin avisar (ajustes chicos de la hora).
const ToleranciaHoraPosterior = time.Minute

// AvisoHoraPosterior avisa que en el turno abierto hay algo anotado con una hora posterior a la de ahora: la hora de
// la PC retrocedió (andaba adelantada y se corrigió). El cierre cuenta todo lo del turno igual; el aviso no frena.
// ultimo es lo más nuevo anotado en el turno; cero = nada.
func AvisoHoraPosterior(ahora, ultimo time.Time) *Aviso {
	if ultimo.IsZero() || ultimo.Sub(ahora) <= ToleranciaHoraPosterior {
		return nil
	}
	return &Aviso{CodigoHoraPosteriorEnTurno, NivelAdvertencia,
		"La hora de la PC se atrasó: hay ventas de este turno anotadas más tarde que ahora.",
		map[string]any{"hora": ahora.UTC().Format(formatoFecha), "ultimo": ultimo.UTC().Format(formatoFecha)}}
}

// HorasBloqueosPIN: cuánto tiempo se sigue avisando un bloqueo de PIN.
const HorasBloqueosPIN = 24

// AvisoBloqueosPIN avisa que hubo bloqueos de PIN por intentos fallidos (RN-21; auditoría 2026-12-26, B-022): cada
// rechazo ya queda en la auditoría, pero nadie la mira sin un aviso. nombres son los usuarios bloqueados, del más
// reciente al más viejo y sin repetir.
func AvisoBloqueosPIN(cantidad int, nombres []string) *Aviso {
	if cantidad <= 0 {
		return nil
	}
	texto := fmt.Sprintf("Hubo %d bloqueos de PIN en las últimas %d horas", cantidad, HorasBloqueosPIN)
	if cantidad == 1 {
		texto = fmt.Sprintf("Hubo 1 bloqueo de PIN en las últimas %d horas", HorasBloqueosPIN)
	}
	switch n := len(nombres); {
	case n == 1:
		texto += ": " + nombres[0]
	case n > 1:
		texto += ": " + strings.Join(nombres[:n-1], ", ") + " y " + nombres[n-1]
	}
	return &Aviso{CodigoPINBloqueado, NivelAdvertencia, texto + ".",
		map[string]any{"cantidad": cantidad, "usuarios": nombres}}
}

// AvisoImpresora avisa que la PC no puede usar la impresora.
func AvisoImpresora(falla bool) *Aviso {
	if !falla {
		return nil
	}
	return &Aviso{CodigoImpresoraSinRespuesta, NivelGrave, "La impresora no responde.", map[string]any{}}
}

// AvisoTope avisa cuando un CUIT está cerca de su tope anual (RN-02); nivel es el semáforo de fiscal.
func AvisoTope(t TopeCUIT) *Aviso {
	if t.PorcentajePB == nil {
		return nil
	}
	datos := map[string]any{"cuit": t.CUIT, "porcentaje_pb": *t.PorcentajePB, "nivel": t.Nivel}
	switch t.Nivel {
	case "amarilla", "roja":
		return &Aviso{CodigoTopeAnualAlto, NivelAdvertencia,
			fmt.Sprintf("%s va por el %s del tope anual.", t.RazonSocial, PorcentajeTexto(*t.PorcentajePB)), datos}
	case "superado":
		return &Aviso{CodigoTopeAnualAlto, NivelGrave, fmt.Sprintf("%s pasó el tope anual.", t.RazonSocial), datos}
	}
	return nil
}

// FacturaRechazada es un comprobante que ARCA rechazó y sigue sin resolver.
type FacturaRechazada struct {
	VentaID       int64 // 0 si no es de una venta
	NumeroTicket  int64 // 0 si no es de una venta
	MontoCentavos int64
}

// AvisoFacturasRechazadas resume las facturas rechazadas por ARCA.
func AvisoFacturasRechazadas(l []FacturaRechazada) *Aviso {
	if len(l) == 0 {
		return nil
	}
	texto := fmt.Sprintf("%d facturas rechazadas por ARCA.", len(l))
	if len(l) == 1 {
		texto = "1 factura rechazada por ARCA."
	}
	detalle := make([]map[string]any, 0, len(l))
	for _, f := range l {
		detalle = append(detalle, map[string]any{"venta_id": f.VentaID, "numero_ticket": f.NumeroTicket, "monto_centavos": f.MontoCentavos})
	}
	return &Aviso{CodigoFacturaRechazada, NivelGrave, texto, map[string]any{"cantidad": len(l), "facturas": detalle}}
}

// ConfigSalud es config/salud.json.
type ConfigSalud struct {
	DiscoLibreMinPB int
	LotesDias       int // con más de estos días sin controlar, un lote de tarjeta avisa en Hoy
}

// ConfigSaludPorDefecto es lo que rige sin archivo.
func ConfigSaludPorDefecto() ConfigSalud { return ConfigSalud{DiscoLibreMinPB: 1000, LotesDias: 3} }

// ParsearConfigSalud decodifica salud.json; vacío = defecto. disco_libre_min_pb es obligatorio (1 a 5000); lotes_dias (1 a 60)
// puede faltar en una copia vieja y vale 3. Campo desconocido, repetido o fuera de rango: error.
// El dominio no importa encoding/json: el archivo es un objeto plano de enteros.
func ParsearConfigSalud(datos []byte) (ConfigSalud, error) {
	cfg := ConfigSaludPorDefecto()
	t := strings.TrimSpace(string(datos))
	if t == "" {
		return cfg, nil
	}
	if len(t) < 2 || t[0] != '{' || t[len(t)-1] != '}' {
		return ConfigSalud{}, errors.New("salud.json inválido: tiene que ser {\"disco_libre_min_pb\": número, \"lotes_dias\": número}")
	}
	vistos := map[string]bool{}
	if cuerpo := strings.TrimSpace(t[1 : len(t)-1]); cuerpo != "" {
		for _, par := range strings.Split(cuerpo, ",") {
			clave, valor, _ := strings.Cut(par, ":")
			clave = strings.TrimSpace(clave)
			destino, maximo := &cfg.DiscoLibreMinPB, 5000
			switch {
			case vistos[clave]:
				return ConfigSalud{}, fmt.Errorf("salud.json: %s está repetido", clave)
			case clave == `"lotes_dias"`:
				destino, maximo = &cfg.LotesDias, 60
			case clave != `"disco_libre_min_pb"`:
				return ConfigSalud{}, errors.New("salud.json: solo se admiten disco_libre_min_pb y lotes_dias")
			}
			vistos[clave] = true
			v := strings.TrimSpace(valor)
			n, err := strconv.Atoi(v)
			if err != nil || strings.TrimLeft(v, "0123456789") != "" { // JSON no admite el signo +
				return ConfigSalud{}, fmt.Errorf("salud.json: %s tiene que ser un número entero", clave)
			}
			if n < 1 || n > maximo {
				return ConfigSalud{}, fmt.Errorf("salud.json: %s tiene que estar entre 1 y %d", clave, maximo)
			}
			*destino = n
		}
	}
	if !vistos[`"disco_libre_min_pb"`] {
		return ConfigSalud{}, errors.New("salud.json: falta disco_libre_min_pb")
	}
	return cfg, nil
}

// TopeCUIT es el porcentaje del tope anual de un CUIT; PorcentajePB nil = sin tope cargado.
type TopeCUIT struct {
	CUIT         string
	RazonSocial  string
	PorcentajePB *int
	Nivel        string // semáforo de fiscal (RN-02): normal, amarilla, roja, superado o sin_tope
}

// BackupResumen es el estado del backup del turno en el resumen.
type BackupResumen struct {
	Estado string
	Texto  string
}

// ResumenDiario es el resumen del turno cerrado, con el texto y el enlace listos.
type ResumenDiario struct {
	TurnoID            int64
	Cierre             time.Time
	VentasPorMedio     []VentasMedio
	DiferenciaCentavos dinero.Centavos
	Topes              []TopeCUIT
	Backup             BackupResumen
	Texto              string
	URLWhatsApp        string
}

// DatosResumen es lo que necesita TextoResumen.
type DatosResumen struct {
	Comercio           string // nombre de fantasía; vacío = «Resumen del día»
	Cierre             time.Time
	CantidadVentas     int
	VentasPorMedio     []VentasMedio
	DiferenciaCentavos dinero.Centavos
	Topes              []TopeCUIT
	EstadoBackup       string
}

func etiquetaMedio(m string) string {
	switch m {
	case "EFECTIVO":
		return "Efectivo"
	case "TRANSFERENCIA":
		return "Transferencia"
	case "QR":
		return "QR"
	case "TARJETA":
		return "Tarjeta"
	case "FIADO":
		return "Fiado"
	}
	return m
}

var diasSemana = [...]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}

func copiaResumen(estado string) string {
	switch estado {
	case "SUBIDO", "LOCAL":
		return "hecha"
	case SubidaPendiente:
		return "hecha, falta subirla a Drive"
	case "NO_SUBIDO":
		return "hecha, no se subió a Drive"
	case "NO_CREADO":
		return "no se pudo hacer"
	case BackupSinFrase:
		return "no se hizo, falta la contraseña de las copias"
	}
	return "sin datos"
}

// TextoResumen arma el mensaje corto del resumen del día (RF-58). Sin datos de clientes ni secretos.
func TextoResumen(d DatosResumen) string {
	cierre := d.Cierre.In(zonaBuenosAires)
	comercio := d.Comercio
	if comercio == "" {
		comercio = "Resumen del día"
	}
	lineas := []string{comercio + " · " + diasSemana[cierre.Weekday()] + " " + cierre.Format("02/01")}

	montos := map[string]dinero.Centavos{}
	var total dinero.Centavos
	for _, v := range d.VentasPorMedio {
		montos[v.Medio] += v.MontoCentavos
		total += v.MontoCentavos
	}
	switch d.CantidadVentas {
	case 0:
		lineas = append(lineas, "Vendido: sin ventas")
	case 1:
		lineas = append(lineas, "Vendido: "+dinero.FormatearPantalla(total)+" en 1 venta")
	default:
		lineas = append(lineas, "Vendido: "+dinero.FormatearPantalla(total)+" en "+strconv.Itoa(d.CantidadVentas)+" ventas")
	}
	for _, grupo := range [][]string{{"EFECTIVO", "TRANSFERENCIA"}, {"QR", "TARJETA", "FIADO"}} {
		var partes []string
		for _, m := range grupo {
			if montos[m] != 0 {
				partes = append(partes, etiquetaMedio(m)+" "+dinero.FormatearPantalla(montos[m]))
			}
		}
		if len(partes) > 0 {
			lineas = append(lineas, strings.Join(partes, " · "))
		}
	}
	switch {
	case d.DiferenciaCentavos > 0:
		lineas = append(lineas, "Efectivo: sobraron "+dinero.FormatearPantalla(d.DiferenciaCentavos))
	case d.DiferenciaCentavos < 0:
		lineas = append(lineas, "Efectivo: faltaron "+dinero.FormatearPantalla(-d.DiferenciaCentavos))
	default:
		lineas = append(lineas, "Efectivo: sin diferencia")
	}
	if len(d.Topes) > 0 {
		partes := make([]string, 0, len(d.Topes))
		for _, t := range d.Topes {
			pct := "sin tope cargado"
			if t.PorcentajePB != nil {
				pct = PorcentajeTexto(*t.PorcentajePB)
			}
			nombre := t.RazonSocial
			if nombre == "" {
				nombre = cuitConGuiones(t.CUIT)
			}
			partes = append(partes, nombre+" "+pct)
		}
		lineas = append(lineas, "Tope anual: "+strings.Join(partes, " · "))
	}
	lineas = append(lineas, "Copia de seguridad: "+copiaResumen(d.EstadoBackup))
	return strings.Join(lineas, "\n")
}

// cuitConGuiones muestra 11 dígitos como 27-30000002-4; cualquier otro valor queda tal cual.
func cuitConGuiones(c string) string {
	if len(c) != 11 {
		return c
	}
	for i := 0; i < len(c); i++ {
		if c[i] < '0' || c[i] > '9' {
			return c
		}
	}
	return c[:2] + "-" + c[2:10] + "-" + c[10:]
}

// EnlaceWhatsApp arma https://wa.me/?text=<texto>, sin teléfono: codificación porcentual de los bytes UTF-8
// (espacio = %20, nunca +).
func EnlaceWhatsApp(texto string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	b.WriteString("https://wa.me/?text=")
	for i := 0; i < len(texto); i++ {
		c := texto[i]
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}
