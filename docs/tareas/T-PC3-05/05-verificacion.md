# Verificación — T-PC3-05 Validaciones al abrir el cobro

Commit base: `8afc8a7` · Verificado sobre: `17f69c7` (árbol con 1 cambio sin commitear: `docs/tareas/AUTONOMO.md`, bitácora) · Fecha: 2026-12-11

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 79 paquetes ok, 0 fallas · Vitest: 55 archivos, 1756/1756 · `medir-ram` y `instalacion_test` ok · exit 0 |
| `make lint` | ✅ go vet (ambos tags), staticcheck, build sin CGO, eslint 0 · svelte-check 669 archivos, 0 errores, 0 avisos · exit 0 |
| `make test-e2e` | ✅ 191 passed (13.0 min), 0 fallas · `validacion-cobro.spec.ts` 8/8 · exit 0 · puertos 7171/7272 libres antes y después |
| `guardarrailes.py --base 8afc8a7` | ✅ 73 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC3-05` | ✅ Cubiertos 6/6: RN-09, RF-54, RN-11, RN-16, CP-08, CP-28 |
Archivos que citan IDs: RN-09 15 · RF-54 16 · RN-11 19 · RN-16 23 · CP-08 11 · CP-28 10. `Test*` nuevos: 58. Revisión ronda 2: 0 bloqueantes/importantes abiertos.

## Definición de terminado
**Requisitos**
- [x] Acepta CP-08 y CP-28: `frontend/e2e/validacion-cobro.spec.ts:111` (CP28), `:187` (CP08) ✅ y pruebas Go de `apertura_cobro_test.go`.
- [N/A] Gherkin de la etapa: no hay `.feature` con `@PC-3` en el repo.
**Pruebas**
- [x] Dominio de tabla y adaptador falso: `fiscal/dominio/receptor_test.go`, `politica_receptor_test.go`, `cuit_rubro_receptor_test.go`; 44 archivos de `pos`/`fiscal` usan falso.
- [x] `make test` / `make lint` / `make test-e2e` en verde (tabla de arriba).
- [x] Sin ARCA prod ni MP real en tests nuevos (0 referencias a `servicios1.afip`/`api.mercadopago`).
**Reglas**
- [x] Centavos `int64`: 0 `float` en código de producción nuevo; los `float64` del diff están en helpers de test (`apertura_cobro_test.go`, `repartidor_tope_test.go`).
- [x] Idempotencia: revisión de pagos ronda 2 sin hallazgos (`04-revision.md`).
- [N/A] Outbox: la tarea no agrega efectos posteriores (validación en la tx del cobro).
- [x] Sin internet: rubros y tope son locales; condiciones IVA con respaldo fijo (e2e C2 «sin aptitud» ✅).
- [N/A] RN-21: la confirmación de rubro no está en la lista de RN-21 (`02-plan.md`, hueco 4).
- [x] Secretos: sin hallazgos en el diff (grep de tokens/contraseñas); el PIN de `GuardarRubros` se pide, no se guarda.
- [x] Tablas de registro solo agregado (migración 0021 solo agrega).
- [x] Backend en `127.0.0.1` (sin listeners nuevos); `guardarrailes.py` sin errores.
**Documentación**
- [x] Ayuda `H`: aviso de rubro cubierto en `frontend/src/teclado/mapa.ts:113` (Enter activa el botón con foco).
- [x] `CHANGELOG.md` con la entrada de T-PC3-05: hecho en F6 (verificado que el archivo/entrada existe).
- [x] ADR 0041 (`docs/decisiones/0041-cuit-rubro-receptor.md`): hecho en F6 (verificado que el archivo/entrada existe).
- [x] `CLAUDE.md` (Red): hecho en F6 (verificado que el archivo/entrada existe).
- [x] Propuesta 0030 (`docs/propuestas/0030-receptor-venta.md`): hecho en F6 (verificado que el archivo/entrada existe).
- [x] Documento maestro sin cambios.
- [x] Registro `docs/tareas/T-PC3-05/` completo: hecho en F6 (verificado que el archivo/entrada existe).

## Criterio *Acepta* — prueba manual para el Dueño
Opcional (el e2e ya cubre el Acepta). Con `make dev`, en http://127.0.0.1:5173/:
1. Configuración → Datos fiscales: dejar un CUIT con solo «Almacén»; cargar un ticket con un ítem de «Verdulería» y cobrar con transferencia. Debería ver que no se preselecciona esa cuenta y, si la elegís, el aviso «Cobrar igual / Elegir otra cuenta»; Enter activa el botón con foco.
2. Con un ticket igual o por encima del tope de Consumidor Final, al cobrar debería pedir DNI, CUIT o CUIL antes de cobrar. Debajo del tope no lo pide. (Confirmar dónde se configura el tope; no lo verifiqué a mano.)
3. Con el lector en el campo de documento, una ráfaga de código de barras no debería cargarse como DNI.

## [Persona] pendiente
- (ninguno; el plan no marca [Persona] en T-PC3-05)

## Veredicto
**LISTO PARA CERRAR**: pruebas, lint, e2e (191), guardarraíles y trazabilidad en verde sobre `17f69c7`; entregables de F6 (ADR 0041, propuesta 0030, CLAUDE.md, CHANGELOG, `06-cierre.md`) hechos.
