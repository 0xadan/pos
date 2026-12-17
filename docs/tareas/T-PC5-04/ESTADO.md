# Estado — T-PC5-04 Fotos de productos desde la PC

| Campo | Valor |
| :--- | :--- |
| Fase actual | F4 — revisión (tandas 1 y 2 hechas) |
| Próximo paso | F4 (alcance, caja, pruebas, disenador), F5 (make test, lint, e2e de specs afectadas), CHANGELOG y cierre |
| Plan aprobado | sí (Dueño delegado, 2026-12-15, vuelta 2 con C1–C9); plan de pantalla sí (Dueño delegado, 2026-12-17, vuelta 1) |
| Commit base | 7924ead |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | frontend (nivel 4, carril c4); backend hecho en modo backend (carril c3) |
| Riesgo | alto en el backend (migración); la pantalla no es de riesgo alto |
| Diseño | aprobado (Dueño, 2026-12-16) — 13 artboards, ../pos-rediseno/bocetos/T-PC5-04/ |
| Revisores | revisor-alcance, revisor-datos, revisor-seguridad (revisor-pruebas pendiente para el cierre de etapa) |

## Diferencias con el lienzo (deliberadas, para el Dueño)
- Dif. 1: en `ProductoFotoCajero`/`ProductoFotoSinPermiso` el Cajero sigue viendo la ficha de solo lectura (T-PC4-02); solo la tarjeta Foto es operable.
- Dif. 5: en 1920 el precio del panel va en un renglón como el dibujo Almacén (la decisión 5 pedía dos); nunca se trunca.

## Notas de la tanda 1
- Capturas: `CAPTURAS_DIR` con ruta **absoluta** (`/home/arod/Projects/pos-rediseno/T-PC5-04/app`); con relativa se resuelve desde `frontend/`. Pares en `../pos-rediseno/T-PC5-04/pares/`.
- Comparación tanda 1: ronda 1 con 12 correcciones aplicadas; ronda 2 con 1 (círculo sin cámara) aplicada. OK salvo datos (el falso no quita el fondo).
- Decidido con el dibujo: `ModalQuitarFoto` sin «Cancelar» (solo ✕); foto con fondo `object-cover`, sin fondo `object-contain` sobre blanco con borde; 403 con el mensaje del backend tal cual.
- `AvisoGestion.svelte` suma la prop opcional `resto` (negrita solo en la primera oración); sin `resto`, igual que antes.
- Falta el CHANGELOG (al cierre).

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (Dueño delegado) H1–H9 de 01-analisis.md con la opción conservadora (ver 02-plan.md); OFF fuera, fotos fuera del backup, sin redimensionar, solo JPEG/PNG.
- (Dueño delegado + abogado del diablo) C1–C9 en 02-plan.md: no se borran archivos, 409 quitando_fondo / ya_sin_fondo, WithoutCancel, recodificar sin EXIF aplicando orientación, tope 4096×4096, modelo_imagen validado, fsync de carpeta.
- Para el Dueño: tope diario de IA y «quitar fondo solo Dueño» no entran (serían requisitos nuevos); respaldo OFF de RF-56 sin tarea.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c3, autónomo) | F0 | Inicio; rama tarea/T-PC5-04 desde main 7924ead |
| 2026-12-15 | analista-requisitos + investigador-apis | F1 | 01-analisis.md; hueco 4 (modelo de imagen) resuelto por la investigación |
| 2026-12-15 | arquitecto + Dueño delegado + abogado del diablo | F2 | Plan aprobado en la vuelta 2 (C1–C9). Riesgo alto |
| 2026-12-15 | carril c3 | F3–F7 | Implementación, revisión (3 revisores, 1 ronda), docs; integrada |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F2 | Retomada en modo frontend; rama tarea/T-PC5-04 desde main 6eedd0a1; arquitecto arma el plan de pantalla |
| 2026-12-17 | Claude Code (carril c4) | F2 | Plan de pantalla APROBADO (Dueño delegado, vuelta 1, 3 condiciones). Zona pantalla-productos tomada; caja la tiene T-PC5-01 |

| 2026-12-17 | Claude Code (carril c4, motor claude) | F3 | Tanda 1 verde: Vitest 4146, e2e fotos 10/10 y specs de ficha 62/62; comparación 2 rondas OK. Zona caja la tiene T-PC5-01: se espera |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F3 | main traído (conflicto en AvisoGestion resuelto: `resto` + `testidTexto`); zona caja tomada; tanda 2 (panel con fotos) verde: Vitest 4288, e2e caja-pesables-foto + caja-pesables + caja-diseno* 63/63 |
