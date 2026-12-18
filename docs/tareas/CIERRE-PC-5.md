# Cierre de etapa PC-5 (2026-12-15) — modo backend

Aprobado por el **Dueño delegado** (modo autónomo). Falta el OK del Dueño real.

## Criterio de la sección 9 (PC-5)
«Una oferta creada, aplicada en caja y publicada en menos de 5 minutos desde la PC; ≥ 50% del monto vendido con costo real; la rentabilidad neta descuenta comisiones (con aviso para las cuentas sin comisión cargada).»
- ✅ Lo automatizable: las 12 tareas de PC-5 están `cerrada salvo [Frontend]`, con sus escenarios `@PC-5` en pruebas de Go. Oferta aplicada en caja (T-PC5-01) y publicación (T-PC5-02/03) por API; rentabilidad neta con comisiones y aviso de cuentas sin comisión (T-PC5-06, RN-26); porcentaje del monto vendido con costo real en la rentabilidad (RN-17).
- ⏳ [Frontend], no bloquea en modo backend: «en menos de 5 minutos desde la PC» se mide con las pantallas, que esperan `modo: diseno` y la aprobación del Dueño (`docs/tareas/FRONTEND-PENDIENTE.md`, 12 entradas).
- ⏳ Validación final (datos reales, no bloquea): «≥ 50% del monto vendido con costo real» depende de cargar costos y boletas en el local.

## Resultado
- Trazabilidad PC-5 (`trazabilidad.py --etapa PC-5`): 45/45 RF/RN cubiertos por pruebas de Go.
- En `cierre/PC-5-final` = `main` (`334734d`):
  - `make test` ✅ en 7 min 07 s (Go: 99 paquetes `ok`; Vitest 122 archivos / 3669 pruebas; instalación ok; kit de agentes 31 OK).
  - `make lint` ✅ (vet, staticcheck, eslint, svelte-check 924 archivos, 0 errores, 0 avisos).
  - `make test-e2e` ✅ **entera en una sola corrida**, 3 partes en paralelo: 179 + 133 + 151 = 463 pasadas, 0 fallas, 9 min 43 s (load 3–6). H22 (`caja-cobro.spec.ts:810`) no volvió.
- Auditoría (`AUDITORIA-PC-5.md`): 0 bloqueantes; importantes H1, H2, H14, H15, H16 y H21 corregidos y H3 hecho (revisión tardía de T-PC5-08 y T-PC5-11). Menores H4–H13, H17–H20 y H22 a la tarea «menores PC-5».
- Rendimiento (`RENDIMIENTO-PC-5.md`): 0 bloqueantes. Búsqueda tolerante 11–15 ms (H11 cumplido), escaneo 7 ms, conciliación con 3 años de historia 320 ms, reposo 29 MB, arranque 73 ms con base existente.
- Migraciones nuevas de la etapa: 0038, 0039 y 0041–0045 (la 0040 es de CIERRE-PC-4).

## Diferidos con condición (`docs/ideas.md`)
- R1 de PC-5 (M2): la primera búsqueda de cada turno recalcula «más vendidos» (44–46 ms contra 50 ms). Si en la PC del local pasa de 40 ms, calcularlo al abrir el turno en segundo plano antes de instalar.
- R2 de PC-5 (M1, H17): índices de la conciliación por fecha. Migración si en el local la conciliación pasa de 2 s.

## Para la validación final (en la PC del local)
- Medir la primera búsqueda del turno, la conciliación y la rentabilidad con la historia real, más lo heredado de PC-4 (COMMIT en HDD, RSS con ticket de 50 ítems, deudores, build).
- «Oferta en menos de 5 minutos» con las pantallas; «≥ 50% con costo real» con datos del local.
- Decisiones del Dueño (2026-12-15): AD-2 y AD-4 confirmadas (ADR 0054); costos y márgenes salen a Gemini (ADR 0058 #5); propuestas 0036 y 0038 aprobadas y aplicadas (maestro v3.10); el visor usa la sesión de la caja, sin dispositivo VISOR propio hasta la fase Android (T-PC5-05); «Quitar fondo» solo para el Dueño y con tope diario, y la tarea T-PC6-13 junta los menores de PC-3, PC-4 y PC-5. Sigue abierto: el formato de Interactions con function calling (ADR 0059) se comprueba en la primera consulta real.

## Confirmación del Dueño delegado
**VEREDICTO: APROBADO** (Dueño delegado, 2026-12-15). Comprobó por su cuenta la trazabilidad (45/45), las pruebas de H1, H14, H15 y H16, `guardarrailes.py --todo` (0 errores) y que el maestro no se tocó desde `backend-pc-4`. R1 tiene poco margen: medirlo sí o sí en la PC del local antes de instalar. Tag `backend-pc-5` sobre el commit de este cierre. Falta el OK del Dueño real.


---

# Cierre completo de PC-5 con pantallas (2026-12-18)

## En corto
- Las 12 pantallas de PC-5 están programadas: ofertas, mermas, rentabilidad, visor, conciliación, boletas con IA, fotos, sinónimos y asistente. El cierre se rehízo entero (auditoría, cajero simulado, rendimiento, `make test`, `make lint` y la e2e entera).
- Sin bloqueantes. El único hallazgo importante de la auditoría (H23: las decisiones sueltas de las pantallas) se corrigió: están en `PARA-EL-DUENO.md` → «PC-5 con pantallas». También quedaron al día los ADR 0053–0061 y FRONTEND-PENDIENTE (H24, H25).
- Para vos (cobro y caja): el PIN del fiado sobre el límite sin teclado en pantalla (viene de PC-4); la cabecera del ticket cuenta las líneas de oferta como artículos; la decisión 9 («Precio de oferta» en la línea) sigue sin cumplirse sin `oferta_tipo` en el ítem.
- **Sin tag `etapa-pc-5`:** el CI de GitHub no arranca por facturación de la cuenta («recent account payments have failed»), no por código. Por tu orden no se pone el tag sin CI. Con el CI andando: `git tag -a etapa-pc-5 -m "Cierre de PC-5"` sobre el commit de este cierre.
- Siguen tuyos los pasos [Persona]: T-PC5-03 (primera impresión real del cartel en la TM-T20II) y Tauri (portapapeles, WhatsApp Web, webcam).

## Resultado
- Trazabilidad PC-5: 45/45 RF/RN cubiertos. Tareas: 11/12 tildadas (T-PC5-03 `cerrada salvo [Persona]`).
- `make test` ✅ (Go 104 paquetes `ok`; Vitest 266 archivos / 5996 pruebas; instalación y kit de agentes ok), `make lint` ✅ (svelte-check 1390 archivos, 0 errores, 0 avisos), `guardarrailes.py --todo` 0 errores.
- `make test-e2e` entera en una corrida, 3 partes: 301 + 268 + 285 = **854 pasadas, 0 fallas** (781 s).
- Auditoría con pantallas (`AUDITORIA-PC-5.md`, H23–H32): 0 bloqueantes; H23 importante corregido, H24 y H25 corregidos; H26–H32 menores (duplicación en el frontend, archivos grandes, código muerto) a `docs/ideas.md`.
- Cajero simulado: 0 bloqueantes ni importantes nuevos; menores anotados en la auditoría; los de caja, cobro y ofertas los decide el Dueño.
- Rendimiento (`RENDIMIENTO-PC-5.md` → «Con pantallas»): sin bloqueantes; reposo 33 MB, `dist` 3,78 MB, JS 481 kB gzip (+5 kB sobre PC-4). Importante P1 (un solo chunk con las 13 vistas, sin carga diferida) diferido con condición a `docs/ideas.md`; P2 (RSS de la interfaz) se mide en la PC del local.

## Confirmación del Dueño delegado

**VEREDICTO: APROBADO** (Dueño delegado, 2026-12-18, ronda 2, `23bc7b37`). Corrió `TestDevolucion_ConAjusteDeOferta` (CRUZADA: pan o hamburguesa solos dan 409 `oferta_incompleta`), la trazabilidad (45/45) y los guardarraíles (0 errores). Sin tag `etapa-pc-5` hasta tener CI en verde (facturación de GitHub). Falta el OK del Dueño sobre caja, cobro y ofertas (`PARA-EL-DUENO.md`) y los pasos [Persona] de T-PC5-03 y Tauri.
