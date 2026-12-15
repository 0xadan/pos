# Análisis — T-PC4-08 Notas para el turno siguiente (modo backend)

## En alcance
- **RF-91** (Could, PC-4): notas de hasta 200 caracteres; aviso al abrir el turno que no bloquea; se marcan hechas con usuario y hora; las pendientes siguen apareciendo; nunca se borran; se consultan las hechas; sin internet.
- **CP-72** y escenario `@PC-4` «Nota para el turno siguiente» (HU-06).
- Depende de T-PC4-02 (operador real): ya integrada.

## Huecos resueltos (Dueño delegado, motivo A: opción conservadora)
1. «El Dueño o un operador» → cualquier usuario puede dejar y marcar notas, sin PIN (no figura en RN-21).
2. ¿Auditoría? RN-21 no lista las notas; la fila ya guarda usuario y hora de alta y de «hecha». Sin entrada en `LOG_AUDITORIA`.
3. ¿Se pueden dejar con el turno cerrado? Sí (se deja al cerrar para el turno siguiente).
4. Edición: no hay; el texto no cambia y una nota hecha no se desmarca.

## Fuera de alcance
La pantalla (aviso al abrir, lista, botón «hecho»), el tablero RF-46 (PC-6) y el cierre de turno no cambian.
