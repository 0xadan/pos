# Revisión T-PC3-05 — rondas 1 y 2 (cerradas)

## Alcance (recibido)
Sin bloqueantes. Trazabilidad 6/6 (RN-09, RF-54, RN-11, RN-16, CP-08, CP-28); maestro sin tocar.
- IMPORTANTE (F6, pendientes): ADR 0041, propuesta 0030, entrada en CHANGELOG, líneas de Red/Arquitectura en CLAUDE.md.
- MENOR: anotar en 03-implementacion.md los desvíos (RubrosCuit.svelte en vez de DatosFiscalesCuit.svelte; archivos extra cobroQR.ts, ticket.ts, CajaPC.svelte, aptitudApi.ts, fiscalApi.ts, dominio/errores.go y factura_manual.go).
- MENOR: la señal de refresco tras emitir (emision.go → Disparar) no tiene prueba propia (dec. 8).
- Comprobar que AUTONOMO.md tenga la nota de Alt+W (dec. 17): sí está en "Para revisar".

## Datos (recibido)
Sin bloqueantes.
- IMPORTANTE D1: rubro dado de baja (`rubro.deleted_at`) deja su fila en `cuit_rubro`; si era el único del CUIT, pasa de "factura todo" a "no factura nada" sin aviso. Corregir en servicio (`condiciones.go:161`, filtrar `rubro.deleted_at IS NULL`) sin migración nueva.
- MENOR: trigger `venta_receptor_forma` no cubre INSERT; sin índice `cuit_rubro(rubro_id)`; `RubrosHabilitados` lee `ObtenerFiscal` fuera de `tx` (rubros.go:50-70); confirmar prueba de EsperandoPago con receptor ya cargado.

## Seguridad (recibido)
Sin bloqueantes ni importantes.
- BAJO: `confirmo_rubro: true` saltea validación sin PIN ni rastro (validacion_fiscal.go:66, dec. 4 del plan); dejar rastro en el detalle de VentaConfirmada o anotar riesgo aceptado.
- BAJO: DNI/CUIT en claro en `venta.receptor_doc_nro` (necesario); no debe ir a logs ni auditoría (hoy no va).
- INFO: cablear `topeReceptor` en main.go (si falta, tope 0 = apagado): prueba de arranque.

## Dinero (recibido)
Sin críticos ni altos; tope `>=` con `tope>0` coherente en backend, frontend y worker.
- BAJO: `validacion_fiscal.go:218-221` ignora el error de `CalcularRecargoCuotas` (subestimaría el monto): propagarlo.
- BAJO: `cobro_parcial.go ~369` `confirmarIntegrado` no revalida el tope (supuesto frágil, anotar).
- DUDA: `ModalCobro.svelte:240` `montoDe(tramoEfectivo)` ¿neto de vuelto? Confirmar.
- Confirmar prueba de borde `monto == tope` y `tope-1` en `apertura_cobro_test.go`.

## Caja (recibido)
Sin bloqueantes. Tres medios (a corregir):
- C1: input `docNro` en ModalCobro.svelte (~1860) sin `data-texto-libre="true"`: una ráfaga del lector puede cargar un EAN-8 como DNI (CP-37/38).
- C2: `receptorForzado`/`receptorVisible` (~243, 262): con aptitud `null` (offline) y backend `falta_receptor` el bloque del receptor no aparece y el cobro queda trabado; además detecta por regex del mensaje: usar el código de error `falta_receptor`.
- C3: aviso «Cobrar igual / Elegir otra cuenta» sin foco automático ni mención en la ayuda H; Enter solo dispara falla.
Bajos: C4 `aplicarAptitud` pisa `cuentaId` tras carga async; C5 backend no debe confiar en el booleano `confirmo_rubro` global; C7 `GET /api/rubros` en serie (usar Promise.all); C8 `doc_tipo` desconocido descartado en silencio; C9 diálogo RubrosCuit sin trampa de foco.
Pruebas faltantes: Playwright para C1 y C2.

## Pagos (recibido)
Sin bloqueantes; validación dentro de la tx antes de llamar a MP; idempotencia y estados intactos.
- MEDIO P1: receptor guardado en EnCurso aunque no se necesite (tramo bajo el tope) → `ErrReceptorFijado` en el tramo 2 si cambia (validacion_fiscal.go:100-110,125-127). Guardar solo si `exige`; confirmar con dec. 11 del plan.
- BAJO P2: `ConfirmoRubro` sin rastro (igual que seguridad); P3: cuenta ausente en el mapa → CUIT "" saltea rubros (validacion_fiscal.go:238), cortar con `ok`; P4: aptitud y apertura leen tope en vivo distinto si no está congelado (el backend manda); P5: fijar con prueba que `parteSinPago==0` en confirmarIntegrado.

## Fiscal (recibido)
Sin bloqueantes; tope, recargo, C sin vuelto, congelado y sin ARCA al abrir: ok.
- IMPORTANTE F1: la `C` no tiene aviso de rubro con «Cobrar igual» ni preselección por rubro (validacion_fiscal.go:66,240; ModalCobro.svelte:213); efectivo con `C` y CUIT sin el rubro da error sin salida (RN-16 pide aviso y valor modificable). Mensaje cobro.ts:538 dice «cuenta», en `C` es CUIT.
- IMPORTANTE F2: `ConfirmoRubro` global saltea rubros de todos los comprobantes (incluida la `C`); debe llevar la lista de cuentas/CUIT confirmados (coincide con C5 y P2).
- MENOR: F3 comprobante no creado solo deja Warn (anotar para T-PC3-08 en ADR 0041); F4 precarga marca CUIL como tipo 80; F5 receptor viejo oculta el bloque (ModalCobro.svelte:250); F6 descripciones de condición IVA fijas (aptitud_cobro.go:40-43). Alt+W: confirmar nota en AUTONOMO.md (ya está) y en ADR 0041.

## Pruebas (recibido) — 11 mutantes, 3 sobrevivieron (todos en validacion_fiscal.go)
- BLOQUEANTE T1: `if guardado.Tope != nil` (~l.87) → `if false` no rompe nada: falta prueba que cambie el tope entre dos aperturas (ej. mixto de dos QR) y exija que la segunda use el congelado (dec. 12).
- IMPORTANTE T2: receptor fijado revalidado (~l.104): falta caso en EsperandoPago con receptor guardado cuya condición ya no está en la caché; debe abrir el tramo siguiente sin error.
- IMPORTANTE T3: longitud CUIT (`len != 11`→`<11`) y rango DNI (`7..8`→`6..9`) sobreviven: faltan bordes DNI 6 y 9 dígitos y CUIT de 12 (la copia en `pos` duplica `fiscal/dominio.ValidarReceptor`).
- MENOR: tope 0 (apagado) y "CUIT sin rubros" solo se prueban por HTTP; agregar prueba directa en pos/servicio. No revisados: Playwright, cobro.test.ts, worker/política, repartidor, sleeps/time.Now.

## Resumen de la ronda 1
8/8 revisores recibidos. Hay que corregir: T1 (bloqueante); IMPORTANTES: D1, F1, F2/C5/P2 (confirmo_rubro por cuenta), T2, T3; MEDIOS: C1, C2, C3, P1; y los bajos baratos (dinero: propagar error de CalcularRecargoCuotas; P3 ok explícito). Luego ronda 2 de revisores sobre lo corregido.

## Ronda 2 (cerrada)
Revisores: pruebas, fiscal+pagos y caja. 0 bloqueantes. Corregido en `59d92f7` (ronda 1) y `17f69c7` (ronda 2); detalle en `03-implementacion.md`.
- T1 (bloqueante): `Ronda1_*` en `apertura_cobro_ronda1_test.go` (tope vivo cambia entre aperturas). Mutante `if guardado.Tope != nil`→`if false` muerto.
- T2/T3: pruebas de receptor fijado fuera de caché y bordes DNI 6/7/8/9, CUIT de 10 y 12. `7..8`→`6..9` muerto; `len != 11`→`< 11` es equivalente (`cuit.Normalizar` ya lo rechaza).
- D1: `RubrosHabilitados` filtra `rubro.deleted_at IS NULL`, con prueba. F1/F2/C5/P2: confirmación por cuenta y por CUIT de la `C` (`rubros_confirmados`, `rubros_confirmados_c`, `rubro_no_habilitado_c`), auditada como `RUBRO_CONFIRMADO`; `Ronda2_ConfirmadosCHabilitaLaC` mata el mutante del case borrado.
- P1/P3/dinero: receptor guardado solo si exige (`exige || tope==0`, mutante muerto); cuenta ausente y error de recargo cortan con error.
- C1, C2, C4–C9: e2e `validacion-cobro` (8/8) y Vitest `rubrosConfirmados.test.ts`.
- C3 (importante de ronda 2): Enter sobre el aviso ahora activa el botón con foco; e2e `validacionCobro_C3`.
- M1 (`RUBRO_CONFIRMADO` se repite al reabrir un QR), M2 (la `C` sin preselección por rubro): aceptados, registrados en el ADR 0041. M4 (prueba HTTP): agregada (`cobro_rubros_confirmados_test.go`). M5 (sin e2e de la `C` con «Cobrar igual»): cubierto por backend y Vitest.

**Estado final: 0 bloqueantes, 0 importantes abiertos.**
