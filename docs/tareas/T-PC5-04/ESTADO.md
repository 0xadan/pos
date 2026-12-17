# Estado — T-PC5-04 Fotos de productos desde la PC

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — tanda 1 (pantalla-productos) |
| Próximo paso | tanda 1; la tanda 2 espera la zona caja (la tiene T-PC5-01) |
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
