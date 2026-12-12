# Revisión — T-PC3-11 (cerrada: ronda 1, ronda 2 y pruebas)

## revisor-caja (terminó; sin bloqueantes)
- IMPORTANTE C1 `CuentasCobro.svelte`: cuenta con rubro y facturación apagada figura «Pausada» (`cobrosFacturacion.ts:126-130`); confirmar que el backend distingue pausada de apagada. Checkbox deshabilitado y sin forma de apagar o cambiar rubro sin reanudar.
- IMPORTANTE C2 `CobrosRecibidos.svelte` ~343: el modal PIN de la NC no muestra monto ni número de factura (`comprobante.montoCentavos` disponible).
- IMPORTANTE C3 `CobrosRecibidos.svelte` ~343-351: si la NC falla por otro motivo el modal se cierra y el error queda arriba de la tabla, posiblemente fuera de vista.
- Menores C4–C10: «Pausar» envía el rubro del borrador sin guardar; `$effect` de `factDraft` pisa ediciones al cambiar `cuentas`; rubro dado de baja se ve como «Sin rubro»; `data-testid` por `includes('rubro')` frágil; «Facturar»/«No es venta» sin PIN (coherente con el plan); «Factura descartada: revisar a mano» en infinitivo; controles `size-5` algo chicos para táctil.

## Pendientes de la ronda 1
pruebas.

## revisor-alcance (terminó; sin bloqueantes; trazabilidad 6/6)
- IMPORTANTE A1: faltan ADR 0047 y 0048, línea en CLAUDE.md y CHANGELOG (F6; el código ya los cita).
- IMPORTANTE A2: confirmar en F6 que no hay atajo nuevo que deshabilitar en la ayuda H.
- Menores: tope RN-09 cableado desde `features` al arrancar (anotar en ADR 0047); NC parcial solo por API (anotar); falta `03-implementacion.md` (desvíos: falso/pagos.go, `QuitarMP` apaga facturación, nombre de test Vitest); confirmar con revisor-pruebas el trigger de NC y la carrera worker→venta mixta.

## revisor-datos (terminó; sin bloqueantes)
- IMPORTANTE D1 `pagos/adaptadores/sqlite/cobros_recibidos.go:18-26` (también `fiscal/adaptadores/sqlite/nota_credito.go:130`, `fiscal/servicio/facturacion_cobro.go:38`): los subselects sobre `comprobante_fiscal` por `cobro_recibido_id` no pueden usar el índice parcial (excluye `Descartado`) y recorren la tabla. Arreglo: índice `comprobante_fiscal_cobro (cobro_recibido_id) WHERE cobro_recibido_id IS NOT NULL` (migración 0031, aún sin mergear) y un solo subselect.
- Menores: D2 `ConfigurarFacturacionCobros` exige rubro nuevo aunque la cuenta ya tenga uno (`facturacion_cobros.go:100-110`); D3 prueba de que reconectar no reactiva; D4 `VincularCobroRecibido` AFacturar→AFacturar depende del trigger (comentario/prueba); D5 doble clic en Facturar: confirmar que el worker trata el choque del índice único como idempotente.

## revisor-seguridad (terminó; sin bloqueantes)
- IMPORTANTE S1 `pagos/servicio/facturacion_cobros.go:~218-224`: `COBRO_FACTURADO_MANUAL` se audita al encolar; si el worker omite (tope, rubro, cambio), el registro de solo agregado dice «facturado» sin factura. Marcar `pedido: true` en el detalle o auditar el resultado.
- IMPORTANTE S2 `pagos/servicio/servicio.go:169`: el PIN incorrecto de `ConfigurarFacturacionCobros` se audita con `AccionConfiguracionCambiada` en vez de `AccionFacturacionCobrosCambiada` (patrón de toda la capa de pagos; puede quedar como menor).
- Menores: S3 `actual.FacturarAutomatico` leído fuera de la tx; S4 «Volver a revisar» audita como `COBRO_NO_ES_VENTA` (confirmar); S5 tope desde `features` (ADR 0047); S6 falta prueba HTTP de que las rutas nuevas exigen sesión de dispositivo.

## revisor-dinero (terminó; sin bloqueantes; `>=` del tope, NC e índices bien)
- IMPORTANTE M1: los códigos de motivo no coinciden. Backend emite `tope`, `vencido`, `tipo`, `cuenta_apagada`, `antes_de_activar`, `vinculado` (`pagos/dominio/facturacion_cobro.go:24-31`); el frontend solo acepta `MONTO_DESDE_TOPE | MAS_DE_5_DIAS | RUBRO_NO_HABILITADO` (`cobrosFacturacion.ts:74-76`) y da `null` para el resto: un cobro a revisar por tope no explica nada en pantalla (RN-23). Ninguna prueba cruza ambos lados. Unificar y probar el contrato.
- IMPORTANTE M2: `completarMotivos` (`pagos/servicio/cobros_recibidos.go:~640-653`) no emite motivo de rubro no habilitado (`ElegibleRN23` no evalúa rubro; el worker sí manda a ARevisar).
- Menores: M3 «Facturar a mano» sobre el tope no avisa (el worker lo deja ARevisar sin error); M4 tope leído al arrancar (documentar en ADR 0047); M5 comentario: tope 0 en `publicarFacturacionNuevos` = «no mirar»; M6 NC por API sin monto = total.

## revisor-pagos (terminó; sin bloqueantes; idempotencia, outbox y trigger de NC sin hallazgos)
- IMPORTANTE P1: devolver una venta cuyo pago se vinculó a un cobro ya facturado (`AFacturar`): `LeerNC` (`fiscal/adaptadores/sqlite/nota_credito.go:21-26`) busca por `venta_id` y no ve la factura del cobro (`venta_id`/`pago_id` NULL); `LeerNCCobro` (`:117-140`) tampoco la devuelve como `FacturaDeVenta`. Se devuelve la plata sin NC y la Factura C queda sin anular. Sumar esas facturas a `LeerNC` o bloquear la devolución con mensaje claro; prueba de integración cobro facturado → vínculo → devolución.
- IMPORTANTE P2: `ConfigurarFacturacionCobros` decide «activar y no estaba activo» con `actual` leído fuera de la tx de escritura: dos dispositivos pueden reiniciar `facturar_desde` (RN-23.2). Releer dentro de la tx (coincide con S3 y D2).
- Menores: P3 el manejador cierra sin facturar si entre la lectura y `Aplicar` el estado pasa a `CobroFacturar` (reintentar); P4 factura a mano sobre tope/ilegible no avisa (= M3); P5 doble clic ok; P6 el worker no mira `rubro.deleted_at`; P7 receptor del cobro vs. receptor de la venta al vincular (explicitar en ADR).

## revisor-fiscal (terminó; veredicto CAMBIOS; sin bloqueantes; una factura vigente por cobro, NC, CUIT y emisión verificados)
- IMPORTANTE F1 = M1/M2: contrato de motivos distinto entre backend y frontend, sin motivo de rubro; `completarMotivos` recalcula con la config de hoy, no con lo ocurrido.
- IMPORTANTE F2 = M3/P4: `FacturarCobroAMano` no rechaza al pedir cuando `tope > 0 && monto >= tope` o el tope es ilegible; el botón queda habilitado (`cobrosFacturacion.ts:118`). Validar al pedir (ADR 0041) y deshabilitar.
- IMPORTANTE F3 = A1: ADR 0047/0048 y línea de CLAUDE.md (tercer evento `CobroRecibidoFacturacionPedida`, `AFacturar` final, pausa, tope congelado) — F6.
- Menores: F4 el frontend lee `nc_pendiente` que el backend no manda; F5 NC parcial sin pantalla; F6 rubro dado de baja (= P6); F7 la baja de la cuenta (`CambiarEstadoCuenta`) no apaga `facturar_automatico` y al reactivar vuelve sola con el `facturar_desde` viejo (RN-23.2) — apagarla como `QuitarMP`; F8 el CUIT emisor se lee al emitir, no al recibir (congelar en el evento o bloquear cambio de CUIT con facturación activa); F9 sin marca visible si falta PV o certificado (hueco 14) y plazo de 5 días duplicado en dos dominios.

## Correcciones de ronda 1
- Frontend `0ddefb6` y backend `04bc15f`: M1/M2/F1, F2/M3/P4, S1, P1, P2/S3, D1 (migración 0032), F7, C2, C3, F4. Sin hacer: S2 (patrón de toda la capa de pagos; queda menor). A1/F3 (ADR 0047/0048, CLAUDE.md, CHANGELOG) en `50ad9eb`.

## Ronda 2 (diff `230db50..HEAD`)
- **fiscal + pagos:** APROBADO, 0 bloqueantes, 0 importantes. Cerrados M1/F1, M2, F2/M3/P4, S1, P2/S3/D2, P1, F7, F3/A1, F4, D1, C2. Menores: R2-1 ADR 0047 redactaba el tope al revés (corregido), R2-2 ADR 0048 decía que el error de NC queda en el modal (corregido), R2-3 tope de pantalla vs. tope leído al arrancar (anotado en ADR 0047), R2-4 `nota_credito.go:23-29` `OR` sin índice (solo al devolver; `UNION ALL` si crece), R2-5 prueba de P1 con `UPDATE` y `ReservarNCEnTx` directo (falta e2e de servicio por la devolución real), R2-6 motivo de rubro vacío si `RubroHabilitado` falla.
- **datos + seguridad + dinero:** 0 bloqueantes, 0 importantes. Cerrados D1 (0032 nueva, 0031 intacta), P2/S3, S1, F7, F2, F1, P1. Menores: mismo `OR` de `nota_credito.go`; auditoría de un cambio sin efecto si otro dispositivo ganó; falta test «desactivar con rubro dado de baja».
- **caja:** 0 bloqueantes. Cerrados C1 (Pausar/Reanudar usan el rubro guardado), C2, M1, F4, tope en pantalla. **IMPORTANTE C3 parcial:** si la NC falla por algo que no es el PIN, el modal se cierra y el error queda en un aviso `sticky top-2` arriba de la tabla (visible con scroll), no dentro del modal. Menores: `ModalPIN` muestra `error || aviso` (tras PIN malo se pierde el «NC por $X»); si falla `GET /api/configuracion` «Facturar» queda deshabilitado sin reintento; checkbox `size-5` compensado por `min-h-11`.
- **Abiertos de ronda 1 fuera del diff (menores, sin cambio):** S2, S4, S5, S6, F5, F8, F9, P3, P6/F6.

## Decisión sobre C3 (Dueño delegado, 2026-12-12)
APROBADO opción (a): C3 pasa a MENOR. El aviso es `sticky` con `role="alert"`, persiste hasta la próxima acción y el modal ya está cerrado cuando aparece; RN-21 intacta. Anotado en `docs/ideas.md` (error dentro del modal y e2e de `error-accion-cobro`). El Dueño real puede revertirlo.

## revisor-pruebas (toda la tarea, mutación en /tmp/mut-pc3-11-r3*)
37 mutantes (30 Go, 7 Vitest), 7 vivos. 0 bloqueantes. Higiene ok (sin skip/only/Sleep/time.Now).
- IMPORTANTE T1 (M16) `fiscal/.../nota_credito_cobro.go:~72`: falta prueba de NC de cobro bloqueada por otra NC del mismo cobro en `RechazadaARCA` (`ErrComprobanteRechazado`).
- IMPORTANTE T2 (M20) `fiscal/adaptadores/sqlite/nota_credito.go:~52` (P1): falta prueba de devolución de venta bloqueada por NC del cobro vinculado en `PendienteCAE` (`ErrNCPendiente`) y en `RechazadaARCA`.
- IMPORTANTE T3 (M24) `pagos/servicio/facturacion_cobros.go:~125`: falta prueba de la relectura en tx (cambio intercalado no reinicia `facturar_desde`, RN-23.2).
- IMPORTANTE T4 (M28) `pagos/servicio/cobros_recibidos.go:~627`: falta prueba de que un cobro nuevo ya vencido se encola y el worker lo pasa a `ARevisar` (`vencido`).
- Menores: T5 (M11) unidad de `EvaluarCobroRecibido` con `TieneComprobante`; T6 (M9) `pasarCobro` no mueve `AFacturar`; T7 Vitest `accionesCobro` con `AFacturar` sin comprobante; T8 (M23) prueba dedicada de `ErrCobroEstado`; T9 contrato de motivos en dos listas a mano; M27 equivalente.
- e2e entero (F5, 1.ª corrida): 212/214; `cobro-qr-serie` intermitente (pasó en 3 reintentos) y `cobros-recibidos-facturacion` esperaba el texto viejo del aviso del PIN (C2): spec corregida, 3/3 en 3 corridas.
- **Corrección (solo pruebas, qa-pruebas):** T1, T2, T3, T4 (encolado), T5, T7, T8 agregadas; cada una falla con su mutante y pasa sin él. Sin bugs de producción. T6 y T9 quedan menores sin cambio.
