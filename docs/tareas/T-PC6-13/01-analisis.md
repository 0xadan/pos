# Análisis — T-PC6-13 Pendientes menores de PC-3, PC-4 y PC-5

## Tarea (del plan)
> Hallazgos MENOR de `AUDITORIA-PC-4.md` (H6–H8, H10–H14 —que trae PC-3 H4–H10, H12, H13, H15—) y `AUDITORIA-PC-5.md` (H4–H13, H17–H20, H22), más «Quitar fondo» solo Dueño y con tope diario (`docs/ideas.md`, 2026-12-15). Sin requisitos nuevos.
> *Acepta:* cada hallazgo corregido con su prueba o descartado con motivo anotado en la auditoría; «Quitar fondo» da 403 al Cajero y rechaza el uso que pasa el tope diario.

Marcas: ninguna (va antes de T-PC6-08; modo `backend`).

## En alcance (modo backend)
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-56 / RNF-06 | Foto de producto y quitar fondo con IA bajo demanda con tope | Pasar `POST /api/productos/{id}/foto/quitar-fondo` a solo Dueño + tope diario |
| RF-26 | Roles Dueño y Cajero con permisos restringidos | Cajero recibe 403 `sin_permiso` en quitar fondo; unificar rol/errores PIN (PC-4 H7) |
| RN-25 / RN-17 | Piso de margen y costo estimado en centavos | Unificar cálculo/redondeo entre `ofertas` y `shared/dinero` (PC-5 H4) |
| RN-04 / RN-16 / RN-19 | Política por pago, CUIT emisor, contingencia 24h/5d | Limpieza/contratos en `fiscal` y `conciliacion` (PC-3 H4–H9/H12/H13, PC-5 H19–H20) |
| RF-87 / RF-75 / RF-25 / RN-07 | Búsqueda, salud, backup Drive | Caché «más vendidos» (PC-5 H18), estados salud/Drive y sha256 (PC-4 H6/H8/H12a) |

### Backend — Clasificación de hallazgos
- **Corregir en código/pruebas/docs (PC-3 vía PC-4 H14):** H4 (`fiscal/servicio` → `cortes`), H5 (`Emisor.AdoptarEnTx`), H6 (`BloqueoNC`/emisión), H7 (contrato eventos outbox), H8 (comentarios, `_ronda1_test`, `caja_test.go:243`), H9 (log WSFE sin error crudo), H10 (textos ADR 0039/0047 y skills atrás del código), H12 (partir `contingencia.go`), H13 (`T-PC3-04` tope warn sin CUIT; `T-PC3-05` trigger `BEFORE INSERT` en `venta`, índice `cuit_rubro`, prueba `Condiciones.Disparar`; `T-PC3-11` D2; PC-2 H3 esqueleto cobro, H4 `limite()` en constructor, H6 `.py` de `T-PC2-02`, H8 guarda contra id de venta en `TerminalTarjeta`, H16 `configQR`).
- **Corregir en código/docs (PC-4):** H6 (estados `backups` → `contabilidad` + contrato), H7 (`RolCajero`, acciones auditoría, `usuarios.ErrorPIN`), H8 (bordes SQL/dominio/salud), H10 (comentarios viejos/código muerto), H12a (`sha256Checksum` en Drive), H13 (partir `clientes.go`, `ticket.go`, `main.go`, opcional `importador.go`).
- **Corregir en código/docs (PC-5):** H4 (piso/costo único en `shared/dinero`), H5 (textos cartel/publicación y `hasta` 00:00), H6 (cliente Gemini único), H7 (`shared/reloj.ZonaAR()` y `cargarJSON[T]`), H8a/b (contrato `T-PC5-10` sin `envia_costos` y `02-plan.md` mínimo de `T-PC5-05`), H10 (prueba `slog` PIN ofertas + guarda `CambiarEstado`), H12 (partir `rentabilidad.go`, `boleta.go`, etc.), H18 (vencimiento caché `masVendidos` fuera del mutex), H19a–d/f (conciliación: doble factura, CUIT cuenta, CUIT vacío, tope del mes, devolución previa), H20 (borde 24h en `conciliacion_test.go`). Nota: sumar revisión F4 de `T-PC5-05` y `T-PC5-07` pendiente de H3.
- **Propuestas al maestro (sin editar `analisis-funcional.md`):** PC-4 H11 (`dispositivo.operador_usuario_id` + PC-4 H4b `nota_turno`) y PC-5 H9 (`cobro_recibido.comision_real_centavos`, `merma_consumo` cols); más tabla si se persiste tope de «Quitar fondo».
- **Ya cubiertos:** PC-4 H9 (`CLAUDE.md` Red), PC-4 H11 propuesta 0036 y PC-5 H9 propuesta 0038 (aprobadas en maestro v3.10), PC-5 H8c (confirmado en ADR 0058 #5), PC-5 H11 (medido en `RENDIMIENTO-PC-5.md`), PC-5 H13b salvo visor (decidido 2026-12-15), PC-2 H8 Payway fuera (propuesta 0039; queda guarda en `cobro.go`).
- **Diferidos con condición / decisión del Dueño / descartados:** PC-5 H17 (índices conciliación → diferido en `ideas.md` R2, solo si > 2 s en local); PC-5 H19e (descartado por ADR 0056 #8 «sin período de gracia»); PC-4 H12b (Z con Drive desconectada → `PARA-EL-DUENO.md`); PC-2 H5 (`Point.Devolver` → anotar reservado en ADR 0034); PC-2 H11 (`Retry-After` 120 s vs 24 h → anotar/alinear con Dueño); PC-3 H14 / PC-4 H14 `[Persona]` y menores T-PC4-02/07 (quedan anotados para cierre/Dueño).

### Pantalla diferida (fuera de modo backend)
- `frontend/`: UI de «Quitar fondo» (ocultar/deshabilitar al Cajero y mostrar tope diario en entrada `T-PC5-04` de `FRONTEND-PENDIENTE.md`), partir `CajaPC.svelte` (PC-4 H13), pantallas pendientes PC-4 (6) y PC-5 (12).
- `frontend/e2e/`: PC-3 H15 (78 `waitForTimeout`) y PC-5 H22 (`caja-cobro.spec.ts:810` intermitente).

### Escenarios y CP / Reglas de CLAUDE.md
- Sin escenarios Gherkin nuevos ni CP del maestro (`trazabilidad.py`: 0/0); citas en pruebas a `RF-56`, `RF-26`, `RNF-06`, `RN-25`, `RN-17`, `RN-16`, `RN-19`, `RF-87`, `RF-75`, `RF-25`.
- Aplican: dinero `int64` y redondeo solo en `shared/dinero`; idempotencia; secretos (nada en logs, clave Gemini en header); permisos `Vedadas`/`Permitidas`; migraciones solo hacia adelante; `ZonaAR` / UTC; prohibido editar el maestro.

## Fuera de alcance (y quién lo hace)
- Pantallas y e2e diferidos → `modo: diseno` / `modo: frontend` (`FRONTEND-PENDIENTE.md`).
- Corridas reales `[Persona]` y medición en HDD del local → `T-PC3-10`, `T-PC4-06`, `T-PC6-12` y validación final.

## Dependencias
- Usa: `T-PC5-04`, `T-PC4-02`, auditorías PC-3/4/5 y cierres `backend-pc-4` / `backend-pc-5`.
- Prepara: limpieza estructural antes de `T-PC6-08` y cierre de etapa PC-6.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Tope diario de «Quitar fondo»: valor y config | a) `foto_quitar_fondo_por_dia` opcional en `config/ia.json` (defecto 30, 1–500) b) constante fija 30 | a (como boletas/asistente, no rompe prod) | no (delegable) |
| 2 | Dónde contar usos diarios de «Quitar fondo» (reset 00:00 AR) | a) tabla SQLite solo agregado (migración + propuesta) b) contador en memoria por día AR (sin migración) | a (resiste reinicio, igual RN-24) | no (delegable) |
| 3 | Qué intentos consumen tope y código HTTP al pasar | a) cuentan los que llegan al LLM; `429 tope_quitar_fondo` b) solo éxitos; `409` | a (consistente con boleta/asistente) | no (delegable) |
| 4 | ¿«Solo Dueño» en quitar fondo pide `DuenoVerificado` o alcanza `Vedadas`? | a) solo `Vedadas` (Cajero 403 `sin_permiso`) b) además `DuenoVerificado` | a (`Acepta` pide 403 Cajero; no es RN-21) | no (delegable) |
| 5 | PC-2 H11 (`Retry-After` 120 s ADR 0031 vs `CLAUDE.md`) y `T-PC4-02/07` menores | a) alinear `CLAUDE.md` a ADR 0031 o esperar al Dueño | a (conservar ADR 0031 y anotar) | no (delegable) |

## Riesgos
- **Riesgo ALTO** (§6): toca `shared/dinero` (PC-5 H4), `pos`/`pagos` (PC-2 H3/H4/H8), `fiscal` (PC-3 H4–H9/H12/H13, PC-5 H19–H20), `migraciones` (`venta` trigger + posible tabla tope) y seguridad/permisos (`shared/permisos`, Gemini, `slog`).
- Alcance amplio en un solo PR: partir F2/F3 en tandas claras por módulo para no romper contratos existentes.
