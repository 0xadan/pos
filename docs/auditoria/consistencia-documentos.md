# Auditoría transversal: lo escrito contra lo programado — 2026-12-26

Base: rama `frontend/desde-cero`, commit `ecad1889` más los cambios sin commitear. Maestro v3.37. Solo lectura; no se corrieron las suites (sí una prueba puntual, ver DOC-02).

## Resumen

No encontré ninguna regla de plata, facturación o caja que el código contradiga en lo que comprobé. Lo que hay es de prolijidad: opciones que no hacen nada, documentos atrasados y algún hueco de pruebas.

| Crítico | Alto | Medio | Bajo |
| :-- | :-- | :-- | :-- |
| 0 | 0 | 0 | 11 |

Ojo con el alcance: para las 26 RN ubiqué código y pruebas, pero el comportamiento lo comparé a fondo solo en algunas (ver «Revisado y bien»).

## Hallazgos

### DOC-01 — Varias opciones de `features.json` no hacen nada
- Gravedad: Bajo
- Módulo y archivos: `backend/internal/shared/flags/flags.go:78,89,100,103,104`; `shared/flags/catalogo.go:30,41,52,55,56`; `shared/usuarios/bloqueo.go:17`; `fiscal/dominio/contingencia.go:9`; `fiscal/dominio/alerta.go:21`; `fiscal/dominio/tope.go:69-90`
- Regla que rompe: maestro 10.5 («Todos los valores son configurables desde la pantalla Configuración»), RNF-10
- Qué pasa: `pin_intentos_max`, `pendiente_cae_alerta_horas`, `cert_arca_alerta_dias`, `monotributo_alerta_pct` y `multi_cuit_enabled` se leen del archivo pero nadie los usa. Ejemplo: poner `pin_intentos_max: 3` y el bloqueo sigue en 5. Los valores fijos del código coinciden hoy con los del archivo. Además, `politica_facturacion` y `arca_tope_consumidor_final_centavos` no se pueden cambiar desde la pantalla (solo en el archivo), aunque RN-01 y RN-09 dicen «configurable».
- Cómo se comprobó: lectura; `grep` de cada campo en `backend/internal` y `cmd` sin pruebas: cero usos fuera de `shared/flags`.
- Arreglo sugerido: usarlos o sacarlos de `features.json` y de 10.5 (propuesta); decir en 10.5 cuáles son solo de archivo.
- Esfuerzo: S

### DOC-02 — «Sin stock no se pone vencimiento» lo frena solo la pantalla
- Gravedad: Bajo
- Módulo y archivos: `backend/internal/catalogo/servicio/desactualizados.go:90-108`; `frontend/src/components/productos/Vencimiento.svelte:20,107`
- Regla que rompe: RF-36 (v3.37, propuesta 0149); CLAUDE.md, «el backend valida las reglas igual»
- Qué pasa: `PUT` del vencimiento en un producto que controla stock y no tiene nada se guarda igual por API (lo usa también el Cajero y, más adelante, la PWA).
- Cómo se comprobó: lectura (`CambiarVencimiento` no mira stock) y `go test ./internal/catalogo/servicio/ -run TestStock_AgotadoNoAvisaVencimiento` (pasa): pone la fecha antes de cargar stock y no da error.
- Arreglo sugerido: validar en `CambiarVencimiento`.
- Esfuerzo: S

### DOC-03 — El ajuste de stock «no pide motivo», pero la API lo exige
- Gravedad: Bajo
- Módulo y archivos: `backend/internal/catalogo/dominio/stock.go:52-58`; `frontend/src/lib/stock.ts:8-9`
- Regla que rompe: propuesta 0149 / RF-19 v3.37
- Qué pasa: la pantalla manda siempre «Conteo», así que anda. Pero movimientos y Auditoría muestran un motivo que nadie escribió, y la API sigue rechazando un ajuste sin motivo.
- Cómo se comprobó: lectura.
- Arreglo sugerido: aceptar motivo vacío en el backend, o dejar escrito en RF-19 / ADR que queda «Conteo».
- Esfuerzo: S

### DOC-04 — ADR 0118 quedó viejo: «Se acabó» ya no está en la caja
- Gravedad: Bajo
- Módulo y archivos: `docs/decisiones/0118-se-acabo.md` (Contexto y punto 7); `backend/internal/shared/permisos/rutas.go:215` («cualquier operador»)
- Regla que rompe: propuesta 0147 (maestro v3.35)
- Qué pasa: el ADR dice que la marca se pone «desde la búsqueda o la consulta de precio». Hoy se anota en Reposición, que es solo del Dueño. Las rutas del faltante siguen abiertas al Cajero aunque ya no tiene pantalla.
- Cómo se comprobó: lectura.
- Arreglo sugerido: nota «cambiado por 0147» en el ADR y decidir si las rutas pasan a solo Dueño.
- Esfuerzo: S

### DOC-05 — Frases repetidas en CLAUDE.md (y en AGENTS.md)
- Gravedad: Bajo
- Módulo y archivos: `CLAUDE.md:106` («o una espera de transferencia en un cobro de cuenta (ADR 0102)» dos veces seguidas); `CLAUDE.md:90` (la factura del cobro de cuenta en efectivo, ADR 0096, dicha dos veces en el mismo punto); `AGENTS.md:128`
- Regla que rompe: ninguna; ensucia el documento que leen todos los agentes.
- Cómo se comprobó: `grep -o`.
- Arreglo sugerido: borrar la copia y correr `scripts/agentes/generar.py`.
- Esfuerzo: S

### DOC-06 — RN-10 dice una cola por CUIT + Punto de Venta; el código la hace también por tipo
- Gravedad: Bajo
- Módulo y archivos: `docs/analisis-funcional.md:351,1378`; `backend/migrations/0019_comprobante_fiscal.sql` (índice `comprobante_fiscal_en_vuelo` sobre `cuit, punto_venta, tipo_cbte`)
- Regla que rompe: texto de RN-10. El código sigue a ADR 0039 y CLAUDE.md, que son lo correcto para ARCA (numera por tipo).
- Cómo se comprobó: lectura del índice.
- Arreglo sugerido: propuesta para corregir RN-10.
- Esfuerzo: S

### DOC-07 — El redondeo por defecto no coincide
- Gravedad: Bajo
- Módulo y archivos: `config/features.json` (`redondeo_precio_multiplo_centavos: 5000`); maestro 10.5 (`0`)
- Qué pasa: el JSON de ejemplo del maestro dice sin redondeo; la instalación trae múltiplos de $50.
- Cómo se comprobó: lectura.
- Arreglo sugerido: propuesta que actualice 10.5.
- Esfuerzo: S

### DOC-08 — CP-99 (tarjeta a mano sin lote ni cupón) sin prueba que lo cite
- Gravedad: Bajo
- Módulo y archivos: `backend/internal/pos/servicio/cobro.go:205`; `contabilidad/servicio/control_lote.go:34-41`
- Regla que rompe: CLAUDE.md, «cada requisito que se cierra tiene al menos una prueba que cita su ID»
- Qué pasa: con `controlar_lotes` apagado (es el valor por defecto) ninguna prueba de Go ejercita el camino: `ConControlarLotes` solo se llama en `cmd/server/main.go:615-616`, y sin conectarlo el servicio pide lotes. Hay algo de Vitest (`lib/cobro.test.ts`).
- Cómo se comprobó: `grep` de `CP-99` y de `ConControlarLotes` en todo el repo.
- Arreglo sugerido: prueba de servicio con la llave apagada (cobro sin lote y Cierre Z sin montos por lote).
- Esfuerzo: S

### DOC-09 — El plan y el registro de tareas quedaron atrás
- Gravedad: Bajo
- Módulo y archivos: `docs/PLAN_IMPLEMENTACION.md:343-376`; `docs/tareas/`
- Regla que rompe: CLAUDE.md, «lista de tareas en orden»
- Qué pasa: `T-CERO-01…10` y `T-NUE-01…13` figuran sin tildar aunque tienen commits. Las `T-NUE` posteriores (hasta la 152) solo se ven en git, CHANGELOG, ADR y propuestas: no hay carpeta en `docs/tareas/` para ninguna. No se puede saber desde el plan qué está cerrado.
- Cómo se comprobó: lectura, `git log --grep`, `ls docs/tareas`.
- Arreglo sugerido: tildar o marcar el plan como histórico y decir dónde se sigue.
- Esfuerzo: S

### DOC-10 — Falta en el CHANGELOG el «Guardar» único de Configuración
- Gravedad: Bajo
- Módulo y archivos: `CHANGELOG.md` («Sin publicar»); `docs/decisiones/0136-configuracion-al-instante.md` punto 4; `frontend/src/components/configuracion/GuardarPanel.svelte`
- Regla que rompe: CLAUDE.md, «anotar cada cambio visible»
- Qué pasa: está anotado que los cambios rigen al instante, pero no que cada sección tiene ahora un solo «Guardar» arriba a la derecha.
- Cómo se comprobó: `grep` en CHANGELOG.
- Arreglo sugerido: agregar el renglón antes del commit.
- Esfuerzo: S

### DOC-11 — La trazabilidad cuenta las copias de `.claude/worktrees/`
- Gravedad: Bajo
- Módulo y archivos: `scripts/agentes/trazabilidad.py`; `.claude/worktrees/` (sin seguimiento, no ignorada)
- Qué pasa: `--etapa PC-1` lista como evidencia archivos de `.claude/worktrees/agent-…`. Un ID podría figurar «con prueba» solo por una copia vieja. Además la carpeta aparece en `git status` y se puede commitear sin querer.
- Cómo se comprobó: corrida del script.
- Arreglo sugerido: excluir `.claude/` en el script y en `.gitignore`.
- Esfuerzo: S

## Las reglas de negocio, una por una

Rutas relativas a `backend/internal/`. Las 26 tienen código y pruebas que las citan.

| RN | Dónde | Resultado |
| :-- | :-- | :-- |
| 01 | `fiscal/dominio/politica.go:100` | Ubicada. Política no editable en pantalla (DOC-01) |
| 02 | `fiscal/dominio/tope.go:69,154` | 80/95 % coinciden; fijos en código (DOC-01) |
| 03 | `pagos/dominio/intento.go:72`; `contabilidad/adaptadores/sqlite/cobro_integrado.go:88` | Referencias coinciden |
| 04 | `backend/migrations/0118_refacturar_pago.sql:7` | Índice coincide: una factura sin anular por pago |
| 05 | `pos/servicio/stock.go:10` | Ubicada |
| 06 | `shared/dinero/dinero.go:87` | Ubicada |
| 07 | `backups/servicio/frase.go:99` | Ubicada |
| 08 | `shared/dinero/prorrateo.go:10` | Ubicada |
| 09 | `fiscal/dominio/receptor.go:16` | Ubicada. Tope solo por archivo (DOC-01) |
| 10 | `fiscal/servicio/emision.go:103` | Texto distinto (DOC-06) |
| 11 | `fiscal/dominio/receptor.go:30` | Ubicada |
| 12 | índices `pago_id_externo` y triggers de `0119` | Coincide, anulados incluidos |
| 13 | `contabilidad/servicio/eventos.go:15`; `hardware/servicio/manejadores.go:567` | Plazos y mensajes coinciden |
| 14 | `pos/servicio/cobro_point.go:421` | Ubicada |
| 15 | `frontend/src/teclado/modos.ts:35-43` | Avisos coinciden |
| 16 | `contabilidad/servicio/clientes.go:710` | Ubicada |
| 17 | `shared/dinero/dinero.go:152` | Ubicada |
| 18 | `pos/dominio/ofertas.go:523` | Ubicada |
| 19 | `fiscal/dominio/contingencia.go:9` | 24 h coincide (fijo, DOC-01) |
| 20 | `pos/servicio/ticket.go:110,198` | Ubicada |
| 21 | `shared/usuarios/servicio.go:347` y cada servicio | Códigos de la tabla presentes; PIN único igual que ADR 0133 |
| 22 | `contabilidad/dominio/cierre.go:29` | Fórmula coincide término por término |
| 23 | `pagos/servicio/facturas_cierre.go:44` | 7 días, 10 min, 10 %/$500 coinciden |
| 24 | `compras_ia/dominio/asistente.go:16` | 6 pasos, 90 s coinciden |
| 25 | `ofertas/dominio/piso.go:40` | Ubicada |
| 26 | `pagos/dominio/comision.go:42` | 30 días, 10 pagos, 10 pb coinciden en config |

«Ubicada» = hay código y pruebas; no comparé cada frase de la regla.

## Revisado y bien

- **Stack:** versiones de `go.mod`, `package.json`, `Cargo.toml`, pnpm y Node coinciden con CLAUDE.md.
- **Stack:** URLs de Mercado Pago, WSAA, WSFEv1, QR de ARCA, fuentes de códigos y Gemini; nombres de las variables `POS_*`; AAD de MP, ARCA, Drive y backup; 16 funciones del asistente.
- **Plazos:** CAE 8 s y 9 s, espera del ticket 10 s, ventanas 60/120 s, espera 429 (2–120 s; 4, 8, 16, 30), OFF 3 s y cadena 5 s, fotos cada 3 s.
- **Reglas que no se rompen:** dinero sin `float` en importes (los `float64` que hay son geometría de SVG, azar de reintentos y lectura de JSON de la IA); índices de clave de solicitud; cupón de tarjeta anulado; índices de factura por pago, venta y cobro recibido.
- **Red:** `ValidarDireccion` exige `127.0.0.1` (`shared/config/config.go:167`).
- **ADR 0100–0136:** todos aceptados y en el índice; `AplicaInstante` (0136) y PIN una vez (0133) coinciden con el código. Sin números de migración repetidos.
- **Atajos:** todas las teclas de la sección 5 están en `config/atajos.json` con la misma tecla y todas las acciones del archivo se usan en el frontend. `Alt+1…5` del panel sale de RF-63. La acción `justo` conserva el nombre viejo pero hace «Agregar».
- **RF:** los RF sin prueba que encontré son de la fase Android (23, 42, 78, 79) o el opcional descartado (61). CP sin prueba: Android o diferidos (03, 14, 18, 27), más CP-99 (DOC-08).
- **Tareas abiertas:** las `FIX-…`, `CIERRE-PC-6-final` y las `T-PC`/`T-DIS` figuran cerradas en su `ESTADO.md`. Quedan pasos [Persona] (impresión real de carteles y etiquetas, Google Cloud).

## Sospechas sin comprobar

- RN-21 pide PIN para «cambio de configuración». `PUT /api/catalogo/impuestos-compra`, `PUT /api/proveedores/{id}/impuestos` y los sinónimos son solo del Dueño; no verifiqué si además piden PIN ni si cuentan como configuración. Para quien revise seguridad.
- CIERRE-PC-6-final anota que el CI de GitHub no corría por facturación (2026-12-18). No verifiqué si hoy corre.

## Para otros

- `docs/auditoria/PROMPT_BACKEND.md` dice «200 migraciones»; son 128 `.sql` (el resto de la carpeta son pruebas).

## No revisado

- No corrí `make test`, `make lint` ni e2e, así que no sé si las pruebas citadas pasan.
- Las secciones 2, 6, 7 y 8 del maestro frase por frase (RF y CP solo por cita de ID, no por contenido).
- ADR 0001–0099, salvo lo que cruzó con los puntos de arriba.
- CHANGELOG: miré «Sin publicar» y busqué por tema algunas tareas recientes, no todos los commits.
- El modelo de datos de 7.2 y los diagramas de estado 7.4 contra las migraciones.
