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
