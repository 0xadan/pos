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

## Pantalla, tanda 3 — Banda en la caja (frontend)
- Nuevos: `stores/saludCaja.svelte.ts` (+ `.test.ts`, 6 casos: pide al cambiar de turno y no repite, sin turno, filtro `PENDIENTE_CAE`, falla, descarte por turno, respuesta vieja descartada) y `lib/modalesCaja.avisosSalud.test.ts` (3 casos). Modificados: `CajaAvisos.svelte` (props `avisosSalud`, `onVerAvisosSalud`, `onCerrarSalud`; `data-testid="aviso-salud"`, solo si `candidatos` está vacío, así que la nota del turno de T-PC4-08 y todo lo demás la tapan), `CajaPC.svelte` (efecto por `turnoId`, `ModalAvisos`, Esc y Enter la cierran; menú «Cierres»), `lib/modalesCaja.ts` (bandera opcional `avisosSalud`, modo Modal, lectura ignorada), `stores/modalesCaja.svelte.ts` (`abrirAvisosSalud`/`cerrarAvisosSalud`), `LineaAviso.svelte` (`alto="caja"`).
- E2E: `salud.spec.ts` suma «Aviso de backup fallido» (a), (b) y (c); (b) con backend real (frase por API, `chmod 0500` de `backups` con `finally` a `0700`, el Z deja el backup `FALLIDO` y cierra: no hizo falta tocar el backend), incluida la previa del Z del turno nuevo sin `route`. `salud-diseno.spec.ts` suma las capturas `CajaAvisoAdvertencia(1920)`, `CajaAvisoGrave`, `CajaAvisosVarios(1920)` y `AvisosLista`. `caja-diseno-estados.spec.ts`: el menú dice «Cierres».
- Desvíos: (1) `LineaAviso` en la caja usa `box-content` (3,25 em + borde = 54 px a 1366 y 67 a 1920, como el dibujo y los demás avisos de la caja); en el Z y en la lista sigue como en la tanda 2. (2) En (b), tras el segundo Z (con la carpeta ya escribible) el backup queda `CREADO`: la banda vuelve «en el próximo turno» solo con el certificado de la semilla. (3) El store de salud pide con un `$effect` de `CajaPC` por `turnoId` (no hay otro punto común a «cargar con turno» y «abrir con F»).
- Correcciones de la comparación (ronda 1): (1) «Ver los N» de `LineaAviso` = `h-[max(44px,2.75em)]` con relleno `0.9em`; (2) ✕ = `size-[max(44px,2.75em)]` a `1.1em`; (3) tilde «✓»: se probó `--font-tilde` con Adwaita Sans (la del dibujo) y se sacó: es una letra de la PC de desarrollo que la PC del local no tiene y ADR 0076 fija Inter; queda como diferencia deliberada (el glifo sale de la letra de respaldo); (4) el recuadro del resumen ya llevaba `tabular-nums`: la diferencia que queda (324 contra 333 px) es el ancho de los dígitos de Adwaita Sans, no de la clase; (5) fila elegida de «Cierres» con `border-2` hacia adentro (80 px, sin sobresalir). La 6 (renglón «Abrió…») queda como diferencia deliberada.
- Revisión F4: «Copiar» que falla suena a error (el diseño no dibuja un texto); «Abrir WhatsApp» apagado si la URL viene vacía.
