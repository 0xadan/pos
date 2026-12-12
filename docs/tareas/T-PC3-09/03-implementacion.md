# Implementación — T-PC3-09

## Tanda 1 — dominio (backend)
- Rojo → verde: `TestMultiplicarDividirHaciaArriba`, `TestProporcionPB` (`shared/dinero`); `TestEstadoTope` (CP-09), `TestProyeccionTope`, `TestElegirSugerido`, `TestVentanaTope`, `TestTopeVigente`, `TestNormalizarCategoria`, `TestRecordatorio` (`fiscal/dominio/tope.go`).
- Desvío: un caso de `TestElegirSugerido` («no rojo antes que rojo») tenía mal los números (el candidato «rojo» estaba al 48 %); se corrigió a 960M/1000M.

## Tanda 2 — integración (backend)
- Migración `0029_tope_monotributo.sql`; `FacturadoPorCuit`, servicio de topes (PIN + `CONFIGURACION_CAMBIADA` en la misma transacción), rutas `/api/fiscal/tope` y `/api/fiscal/topes`, `aptitud-cobro` con `cuit_sugerido`, `topes_monotributo` y `cuentas[].cuit`.
- Desvíos: `Repositorio` suma `ObtenerTope` (no estaba en el plan); factura `PendienteCAE` sin número cuenta 1 día en la proyección.
- Arreglos de pruebas (armado, no de la lógica): `ConCertificado` en vez de `Sembrar` (sin certificado el CUIT no entra en `CuitsParaFacturar`); `desde` exclusivo en la ventana corta; `tope_monotributo` en `esquema_test.go`; `fiscalservicio.Acciones()` en el entorno de `pos/servicio/cobro_test.go`.

## Tanda 3 — pantalla (frontend)
- Vitest en verde (1924): `topeVista`, `topeApi`, `preseleccionarCuenta` (CP-09, CP-28).
- Componentes: `TopeAnual.svelte` (en `Cuits.svelte`), `AvisoTope.svelte` (en `CajaPC.svelte`), aviso por CUIT en `ModalCobro.svelte`, selector de la `C` desde el sugerido.
- Decisiones del dev: clave de descarte sin turno = turno 0 + fecha de vencimiento; el aviso carga al montar la caja; «Entendido» con `tabindex=-1` como los otros avisos de caja.
- `make test` completo en verde al cerrar la tanda 2. `e2e/fiscal-tope.spec.ts` sin correr todavía (F5).
