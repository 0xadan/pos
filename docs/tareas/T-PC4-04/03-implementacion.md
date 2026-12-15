# Implementación — T-PC4-04 Resumen diario y avisos de salud

## Tanda 1 — pruebas Go (qa-pruebas), en rojo

Solo archivos de prueba; sin código de producción. Cada archivo lleva el contrato de firmas asumido en su cabecera (el plan nombra los tipos y los métodos; las firmas exactas las fijan las pruebas).

| Prueba | Cubre | Archivo |
| :--- | :--- | :--- |
| `TestAvisoBackup` (12 casos + textos; incluye `backup.estado` del resumen) | RF-75, CP-19, HU-19 | `backend/internal/contabilidad/dominio/salud_test.go` |
| `TestAvisoDisco`, `TestAvisoCertificado`, `TestAvisoPendienteCAE`, `TestConfigSalud`, `TestPorcentajeTexto`, `TestTextoResumen`, `TestEnlaceWhatsApp` | RF-75, RF-58, CP-09 | idem |
| `TestAvisos_SinProblemas`, `_OrdenGravesPrimero`, `_FuenteQueFallaSeOmite`, `_PendienteCAE`, `_SinSaludConectada` | RF-75 | `backend/internal/contabilidad/servicio/salud_test.go` |
| `TestCerrarZ_AvisoDelBackupAnterior` (4 casos, avisos antes del backup), `TestPreviaZ_TraeAvisos`, `TestCerrarZ_FalloDeAvisosNoFrenaCierre` | RF-75, RF-20, CP-19 | idem |
| `TestResumenDiario_TurnoCerrado`, `_BackupSinDato`, `_TurnoAbierto404`, `_NoEscribeNada` | RF-58, CP-09, CP-19 | idem |
| `TestRutaAvisos`, `TestCierreZ_RespuestaConAvisos`, `TestRutaResumenDiario` (200, 400, 404, 401) | contrato HTTP | `backend/internal/contabilidad/adaptadores/http/salud_test.go` |
| `TestArranque_SaludJSONInvalido`, `TestArranque_SaludSinArchivoMontaLaRuta` | hueco 1 | `backend/cmd/server/salud_test.go` |

## Estado del rojo
- `contabilidad/dominio`, `servicio` y `adaptadores/http`: **no compilan** (`undefined: dominio.EstadoBackup`, y luego `ConSalud`, `falso.DiscoFalso`, `Avisos`, etc.). Es el motivo correcto: faltan los tipos de `salud.go`.
- `cmd/server` compila y **falla por aserción**: `run arrancó … con configuración inválida` (hoy nadie lee `salud.json`).

## Notas para el orquestador
- El plan dice `404 cierre_no_existe`, pero `ErrCierreNoExiste` ya tiene código `no_existe` (igual que `reimprimir`). Las pruebas usan `no_existe` y el mensaje «Ese cierre no existe.»; avisar si se quiere otro código.
- El corte de 24 h de `PendienteCAE` (23 h no, 24 h sí) depende de `fiscal.Pendientes().Alerta`: no se prueba en `contabilidad` (la fuente falsa ya devuelve la cuenta filtrada). Queda para la prueba del adaptador de `cmd/server/salud.go` en la tanda de implementación.
- Los golden del Z no cambian (decisión 5): no se tocaron.
