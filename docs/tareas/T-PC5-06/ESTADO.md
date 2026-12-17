# Estado — T-PC5-06 Ranking, rentabilidad neta y mapa de productos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | ninguno |
| Plan aprobado | sí (backend: Dueño delegado 2026-12-15) · plan de pantalla: APROBADO (Dueño delegado 2026-12-17; abogado del diablo: 13 de 18 objeciones como condiciones, ver plan v2) · Cierre de pantalla: APROBADO (Dueño delegado, 2026-12-17) |
| Commit base | 14243c6 |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | frontend (nivel 4, carril c4, motor claude); backend hecho en modo backend (carril c3) |
| Riesgo | alto (migración y dinero en el backend; la pantalla muestra dinero) |
| Diseño | aprobado (Dueño, 2026-12-16) — 17 artboards, ../pos-rediseno/bocetos/T-PC5-06/ |
| Revisores | backend: pruebas, datos · pantalla: alcance, dinero, pruebas (6 mutaciones), caja, disenador (2 rondas); Dueño delegado en el cierre |

## Diferencias para el Dueño (pantalla)
- Artboard `Rentabilidad` (vitrina «B · Rentabilidad», panel verde y lista con barras) choca con sus 5 hermanos y las decisiones 2 y 4: se programó como los hermanos.
- Negativos con «− » (U+2212); margen exacto hasta 2 decimales; leyenda «≈ Estimada» solo si hay algún «≈».
- Ícono de calendario nativo de Chromium en las fechas; PIN compartido (tecla borrar rellena, texto «Guardar 0,99 % para QR en … desde hoy.», condición 2 del plan).
- Menores de la ronda 2 del comparador: foco en Comisión en Comisiones/Historial, anillo del marco en `ComisionesErrorFecha`, columnas de Historial 7–10 px corridas y «Cargada» en gris, fechas 6 px a la derecha.
- Configuración › Cuentas de cobro (pantalla existente): línea bajo el título, «Comercio» resaltado, sin «Probar» en cuentas manuales y el marco viejo de Gestión.

## Preguntas abiertas
- (ninguna)

## Diferencias con el lienzo
- Con el foco en un campo de fecha, una ráfaga del lector hace que Chromium dispare `change` por tecla: salen GET de rentabilidad intermedios (solo lectura) y el período vuelve solo al final; no se filtra en `PildorasPeriodo` (compartido).
- `Rentabilidad` (almacén) es la vitrina «B · Rentabilidad» (lista con barras, sin tabla): se programa como sus hermanos (`RentabilidadRubro`, `RentabilidadAvisos`) y las decisiones 2 y 4 (Dueño delegado). Para que lo vea el Dueño.

## Decisiones tomadas en la tarea
- (ninguna)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | carril c3 autónomo | F0 | Inicio; rama tarea/T-PC5-06 desde main |
| 2026-12-15 | carril c3 | F1–F2 | 01-analisis.md y 02-plan.md aprobados con cambios (PIN+auditoría RN-21, costo por margen, devolución proporcional, vigencia retroactiva inicial). Bloqueada: el runner no admite huecos y 0039 (T-PC5-01) y 0040 (CIERRE-PC-4-H4) no están en main. |
| 2026-12-15 | carril c3 | F3–F7 | Implementado (dominio, SQL, servicio, HTTP, config, ADR 0055); revisión ronda 1 aplicada; make test y make lint verdes |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F2 | Retomada en modo frontend. Zonas tomadas: pantalla-configuracion, pantalla-rentabilidad; caja la tiene T-PC5-01 (tanda 3 espera). Plan de pantalla escrito (arquitecto) |
| 2026-12-17 | Claude Code (carril c4) | F2–F3 | Plan de pantalla APROBADO (Dueño delegado); plan v2 con el abogado del diablo. Tanda 0 verde: texto «La comisión va de 0 % a 100 %.» (go test ./internal/pagos/... ok); zona cobro tomada para eso |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F3 | Tanda 2 retomada de una sesión cortada: ModalComisiones, comisiones(.ts/Api), botón en CuentasCobro; make test-frontend verde (161 archivos, 4211 pruebas). e2e: 11/12 verdes; el del lector usaba «04» (< 4 caracteres, LARGO_MINIMO_LECTURA): pasa a «0412» |
| 2026-12-17 | Claude Code (carril c4) | F3 | Tanda 2 verde: e2e/comisiones.spec.ts 11 pasan, 1 de capturas saltada (corre con el comparador); el tono de error son 2 osciladores (`OSC_POR_SONIDO`) |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F3 | Zona caja tomada; main traído; tanda 3: ítem «Rentabilidad» en Caja y cierres (Vitest 4438 verdes), e2e/rentabilidad.spec.ts 12 verdes + 1 de capturas; specs de caja/menú 63/63; «≈ » con espacio corregido |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F4–F6 | Revisores alcance, dinero, pruebas, caja, disenador (2 rondas): correcciones aplicadas; make test (Go 105, Vitest 4526, kit 77) y lint verdes; e2e entera 602 pasan, 3 fallas ajenas que pasan solas (18/18) |
| 2026-12-17 | Dueño delegado (fable) | F7 | Cierre APROBADO (2 correcciones de documentación aplicadas); revisor-pagos P12 corregido y re-aprobado; tilde en el plan |
