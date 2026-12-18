# Estado — T-DIS-09 Navegación: Informes y Asistente en Gestión

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 hecha, falta verificación final |
| Próximo paso | Integrar con las otras tareas, correr `make test`, `make lint` y las e2e afectadas |
| Plan aprobado | sí (propuestas 0053, 0054, 0055 y 0056 puntos 1 y 2, aprobadas por el Dueño) |
| Etapa | DIS |
| Modo | frontend |
| Motor | claude |

## Hecho
- `#/informes/<pestaña>` (Ventas, Control, Rentabilidad, Mermas) y `#/asistente` en Gestión. Los cuerpos son los de los modales, con la prop `enPagina` y `MarcoPagina` (tarjeta sin velo ni ✕, `role="region"` con el título como nombre).
- El Cajero ve solo «Ventas»; `asistente` vedada al Cajero (`lib/gestion.ts`).
- Mermas › «Dar de baja»: `instalarLector` en la pantalla (RN-15); en las demás pestañas y en el Asistente la lectura suena error.
- Salen de la caja las banderas `informeControl`, `rentabilidad`, `asistente`, `mermas`, `mermaBaja` y el destino de lectura `mermaBaja`. `Alt+Z` sigue abriendo el informe de ventas como modal.
- Menú «Caja y cierres»: tres grupos, «Cierres anteriores» en Turno, Etiquetas e Informe de ventas en Ventas, sin «Ayuda» ni «Otros».
- Barra de Gestión en tres grupos con rótulo; menú «Gestión» de la caja desde `gruposNavGestionPara` (aparece Control; sin las dos pruebas).
- e2e editadas sin correr: asistente, asistente-borradores, asistente-diseno, control-diseno, informe-control, mermas, mermas-diseno, rentabilidad, stock, caja-diseno-estados, operador-cajero, gestion-marco, ayudas.ts; nueva `informes-gestion.spec.ts`.

## Diferencias deliberadas
- Ítems de la barra de 48 a 40 px (50 a ×1,25) para que las once pantallas y los tres rótulos entren sin desplazar a 1366×768.
- Los modales conservan sus nombres y se reusan con `enPagina` (no se duplicó nada).
- «Ver en etiquetas» del Asistente lleva a `#/productos/etiquetas`.

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code | F3 | `make test-frontend` verde; e2e sin correr (candado) |
