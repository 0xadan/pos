# F2 — Plan (arquitecto + qa-pruebas)

Parte de `.agents/ORQUESTADOR.md`; los § son los de su índice. Además: `delegar.md` (§3), `revisores.md` (§6) para los revisores y el riesgo, y `pantallas.md` (§11) si cambia algo visible.

Salida: `02-plan.md` (plantilla). Contenido mínimo:
- Archivos a crear/modificar, por módulo, con una línea de propósito.
- Puertos y adaptadores (real y falso) que aparecen.
- Migraciones nuevas (número y tablas).
- Plan de pruebas: cada prueba con su ID (`RF-xx`, `CP-xx`, escenario) y tipo (tabla, integración, golden, Vitest, Playwright), agrupadas por tanda de F3.
- Comandos para verificar y criterio manual para el Dueño.
- Decisiones técnicas que merecen ADR y propuestas de cambio al documento maestro.
- Si la tarea cambia algo visible: láminas del lienzo «POS desde cero» que aplican y, para lo que no tiene, la **lámina nueva** de `disenador`, que se muestra en la Parada 1 con el plan (§11, skill `diseno-pantallas`).
- Revisores previstos para F4 (matriz de la sección 6).
- Fuera de alcance explícito.

**🛑 PARADA 1 — Aprobación del plan.** Mostrar al Dueño el plan corto (no el archivo entero: un resumen de 10–25 líneas con archivos y pruebas) y preguntar: "¿Lo apruebo así o cambiamos algo?". Anotar en `ESTADO.md`: `fase: F2 — esperando aprobación`. No escribir código hasta el "sí".
