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

## Tanda 2 — implementación (verde)
- Código en `contabilidad` (dominio `salud.go`, servicio `salud.go`, `ConSalud`, avisos en previa y Z después del commit y antes del backup), adaptadores `disco` (Statfs) y `falso/disco.go`, rutas `GET /api/salud/avisos` y `GET /api/caja/cierres/{id}/resumen-diario`, cableado en `cmd/server/salud.go` y `main.go`, `config/salud.json`.
- Desvíos del plan (Dueño delegado): el 404 usa el código `no_existe` (el de `ErrCierreNoExiste` ya existente), no `cierre_no_existe`; `TestAvisos_PendienteCAE` usa fuente falsa y el corte de 24 h lo da `fiscal.Pendientes().Alerta` (la cuenta del adaptador se prueba en `cmd/server/salud_test.go`).
- Ronda 1 de revisión aplicada: el log de una fuente omitida ya no escribe el texto del error; `ParsearConfigSalud` rechaza `+5`; pruebas nuevas de config (texto, decimal, signo, saltos de línea, dos objetos) y de las reglas de los adaptadores (`TestSaludAdaptadores_Reglas`).

## Pantalla, tanda 2 — Lib, componentes, Z y «Cierres» (frontend)
- Nuevos: `lib/saludApi.ts`, `lib/salud.ts` (+ pruebas), `components/salud/{LineaAviso,ModalAvisos,ModalResumen}.svelte`, `e2e/salud.spec.ts`, `e2e/salud-diseno.spec.ts`. Modificados: `ModalDeclaracion` (línea de avisos, paso `cerrado`), `ModalReimprimirCierre` (título «Cierres», «Enviar resumen», `volver()`), `ResumenCierre` (prop `compacto`), `e2e/ayudas.ts` (`emparejar`/`abrirEmparejada` con `{saludReal}` y ruta por defecto de avisos; `terminarZ`; «Cierres»), `caja-cierre` y `modales-diseno-c`. Zona `caja` sin tocar.
- Desvío: con la línea de avisos la previa del Z desbordaba 2 px en el cuerpo; `ResumenCierre` suelta el alto mínimo de las tarjetas (`compacto`) y el renglón «Abrió…» baja el interlineado solo en ese caso. Sin avisos, igual que antes.
- El menú «Caja y cierres» sigue diciendo «Reimprimir cierre» (está en `CajaPC.svelte`, zona `caja`): decidir en la tanda 3.
