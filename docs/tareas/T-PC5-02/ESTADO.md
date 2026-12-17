# Estado — T-PC5-02 Diseñador de imagen

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | ninguno |
| Plan aprobado | sí (Dueño delegado, 2026-12-15); plan de pantalla: sí (Dueño delegado, 2026-12-17) |
| Commit base | pantalla: 6eedd0a1; backend: 91ca488 (merge de main con T-PC5-01; el registro F1 nació sobre 7924ead) |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | frontend (nivel 4, carril c1) |
| Riesgo | normal |
| Diseño | aprobado (Dueño, 2026-12-15) — 18 artboards en ../pos-rediseno/bocetos/T-PC5-02/ |
| Revisores | revisor-alcance, revisor-datos, revisor-dinero, revisor-seguridad (1 ronda, 0 bloqueantes, 0 importantes), verificador; pantalla: alcance, caja, dinero, seguridad, disenador (2 rondas, 1 bloqueante y 6 importantes corregidos), verificador |

## Preguntas abiertas
- Motivo B: la parte de backend (datos para dibujar, texto propuesto, registrar `publicada_en`) lee y escribe la oferta de T-PC5-01, que todavía no tiene código ni migración reservada. Opciones: (a) esperar a T-PC5-01 y seguir (la que tomo); (b) inventar un esquema propio (descartada: chocaría con su migración).

## Decisiones tomadas en la tarea
- (Dueño delegado, 2026-12-17) Diferencias deliberadas para el Dueño: colores fijos de la pieza en `lib/publicar/paleta.ts` (excepción a «solo tokens»: es la imagen exportada); combo/grilla con producto sin foto → nombre en el círculo; combo de 3+ en fila con círculo achicado; «No se pudo copiar el texto.», POST fallido sin aviso ni insignia y «cargando» sin dibujo. Resto en 02-plan.md → «Elecciones del Dueño delegado».
- (Dueño delegado) Hueco 4: se puede marcar como publicada una oferta en BORRADOR o ACTIVA; FINALIZADA → 409 `oferta_finalizada` (trigger de 0039). Notas F3: probar BORRADOR explícito (estado y updated_at intactos); el aviso de BORRADOR/no vigente va a FRONTEND-PENDIENTE como sujeto a diseño.
- Huecos del análisis con la opción conservadora (a confirmar por el Dueño delegado en F2): texto por plantilla sin IA (la IA es T-PC6-09); `imagen_path` NULL (la imagen se dibuja en el frontend y no se sube); se registra la publicación con un POST explícito, sin PIN; logo de `config/comercio.json` o sin logo.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c3, autónomo) | F0 | Inicio. `backend/internal/ofertas` vacío y sin tabla `oferta`: la hace T-PC5-01 (carril c2, en curso). |
| 2026-12-15 | analista-requisitos | F1 | 01-analisis.md: backend chico (GET datos de publicación, POST publicada); necesita la tabla `oferta` de T-PC5-01 → bloqueo motivo B. |
| 2026-12-15 | Claude Code (carril c1, autónomo) | F1→F2 | T-PC5-01 integrada en main: `git merge main` sin conflictos y `cola.py desbloquear`. Ojo: el trigger `oferta_estados` aborta cualquier UPDATE sobre una oferta FINALIZADA (afecta registrar `publicada_en`). |
| 2026-12-15 | arquitecto | F2 | 02-plan.md: GET /api/ofertas/{id}/publicacion y POST /api/ofertas/{id}/publicada, sin migración, archivos nuevos publicacion.go. |
| 2026-12-15 | Dueño delegado | Parada 1 | APROBADO. |
| 2026-12-15 | qa-pruebas | F3 | Pruebas rojas: dominio, servicio, permisos y cmd/server (03-pruebas.md). |
| 2026-12-15 | dev-backend | F3 | Implementación en verde: make test (Go 83 ok) y make lint en verde. Commit 94c8752. |
| 2026-12-15 | revisores (alcance, datos, dinero, seguridad) | F4 | Ronda 1: solo menores; corregidos truncado a ms y RowsAffected == 1 (04-revision.md). |
| 2026-12-15 | verificador | F5 | make test (Go 96 ok, Vitest 3669) y make lint verdes; trazabilidad 4/4. |
| 2026-12-15 | documentador | F6 | CHANGELOG, marca en el plan y 06-cierre.md. |
| 2026-12-15 | Dueño delegado | Parada 2 | APROBADO (corrió las 6 pruebas de la tarea). |
| 2026-12-17 | Claude Code (carril c1, autónomo, motor claude) | F0→F2 | Modo frontend. Diseño aprobado; comparar contra ../pos-rediseno/almacen/project/Publicar*/Pieza*. Zona `pantalla-ofertas` la tiene T-PC5-01 (c3): plan en dos tandas. |
| 2026-12-17 | arquitecto | F2 | Plan de pantalla en dos tandas (A sin zona, con el modal en components/publicar/; B botones en Ofertas + e2e). |
| 2026-12-17 | Dueño delegado | Parada 1 | APROBADO con dos notas (ruta de comparación, diferencias en ESTADO), aplicadas. |
| 2026-12-17 | qa-pruebas | F3 | Pruebas rojas tanda A: Go (3 pruebas al texto nuevo) y Vitest (65 en 6 archivos + fixture). |
| 2026-12-17 | dev-backend + dev-frontend | F3 | Tanda A en verde: `texto_propuesto` = «¡Oferta! <título>\n<vigencia>»; lib/publicacionApi.ts, lib/publicar/* (pieza como lista de operaciones, lienzo, portapapeles, control del modal) y components/publicar/ModalPublicar.svelte. make test-frontend verde (Vitest 4159, eslint y svelte-check 0). Sin probar en navegador: lienzo, portapapeles y WhatsApp (e2e de la tanda B); medir textos largos y «Ahorrás» con Inter real en la captura. |
| 2026-12-17 | Claude Code (carril c1, motor claude) | F3 | Zona `pantalla-ofertas` tomada por T-PC5-01 (salida 3) → `cola.py esperar-zona`. |
| 2026-12-17 | Claude Code (carril c1, motor claude) | F3 | T-PC5-01 integrada: `git merge main` sin conflictos, zona `pantalla-ofertas` tomada. |
| 2026-12-17 | dev-frontend | F3 | Tanda B: «Publicar» en filas Vigente (ListaOfertas) y en la cabecera de la ficha activa; `e2e/publicar.spec.ts` 5/5; make test-frontend verde (Vitest 4283). Commit 2ed4a1eb. |
| 2026-12-17 | revisores (alcance, caja, dinero, seguridad, disenador) | F4 | Pantalla, ronda 1: 1 bloqueante (el lector no sonaba error con el modal de la lista) y 6 importantes, corregidos en 3a49c1ed. Ronda 2 de disenador: aprobado con 2 menores, corregidos a mano (ver 04-revision.md). |
| 2026-12-17 | verificador | F5 | make test verde (Go 105 paquetes ok, kit 77, Vitest 4289); make lint verde; make test-e2e suite entera 575 pasadas, sin fallas reales; trazabilidad 4/4. |
| 2026-12-17 | documentador | F6 | CHANGELOG, «Programada» en FRONTEND-PENDIENTE, plan tildado y 06-cierre.md. Sin teclas nuevas. |
