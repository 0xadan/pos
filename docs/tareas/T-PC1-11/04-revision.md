# Revisión — T-PC1-11

## Ronda 1 (2026-12-03)

| Revisor | Veredicto |
| :--- | :--- |
| revisor-seguridad | APROBADO |
| revisor-alcance | CAMBIOS REQUERIDOS |
| revisor-caja | CAMBIOS REQUERIDOS |

| # | Sev. | Origen | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- |
| 1 | BLOQUEANTE | caja | Cortar la ráfaga al cambiar de modo trunca lecturas que empiezan con letra: el resto puede entrar al ticket (RN-15). | Corregir (dev-frontend) con E2E `A123456` y `H123456`. |
| 2 | IMPORTANTE | caja | La ayuda no toma el foco: se escribe en el código oculto y no se puede desplazar. | Corregir (dev-frontend). |
| 3 | IMPORTANTE | caja | La Búsqueda pierde el foco tras un modal o al tocar el ticket. | Corregir (dev-frontend). |
| 4 | IMPORTANTE | alcance | `Alt+1…5` figuran como botones de genéricos; RF-63 dice que cambian de pestaña. | Corregido por el orquestador: `panel_pestana_1…5`, "Panel lateral, pestaña N". |
| 5 | IMPORTANTE | alcance | El aviso fuera del cobro difiere del texto literal de RN-15 y no hay propuesta. | Propuesta en `docs/propuestas/` (F6); la aprueba el Dueño en Parada 2. |
| 6 | IMPORTANTE | alcance + caja | La ayuda no muestra bloqueadas ni teclas fijas (hueco 15). | Corregir (dev-frontend). |
| 7 | IMPORTANTE | alcance | Desvíos visibles sin aprobar: aviso ámbar y texto "Esperá un momento y volvé a escanear." | Se presentan en Parada 2. |
| 8 | MENOR | alcance | "H Ayuda" en el encabezado y no en el pie. | Corregir. |
| 9 | MENOR | caja | El multiplicador se puede perder con lecturas encoladas. | Corregir. |
| 10 | MENOR | caja | Una lectura con foco en el `<select>` puede cambiar la categoría. | Corregir. |
| 11 | MENOR | caja | Lectura mientras se confirma el alta rápida se pierde sin aviso. | Corregir. |
| 12 | MENOR | alcance + caja | Faltan ADR 0013, CHANGELOG, tilde; anotar `testdata/README.md`. | F6/F7. |
| 13 | MENOR | seguridad | En T-PC1-19, excluir `type="password"` del detector. | Anotado en ADR 0013 (F6). |

## Ronda 2 (2026-12-03)

Correcciones de los hallazgos 1–4, 6 y 8–11 aplicadas (paso 4 de `03-implementacion.md`). `revisor-caja`: **APROBADO**, sin bloqueantes ni importantes.

Menores que quedan anotados (no se corrigen en esta tarea):
- Multiplicador con lecturas encoladas: una lectura sin `N*` toma el multiplicador vigente al enviarse (ventana de milisegundos con el backend local). Para T-PC1-12: encolar `{codigo, multiplicador}` siempre y consumirlo solo si la cola aceptó.
- Tocar zonas del ticket que no son filas (ítem destacado, total, encabezados) deja el foco fuera del campo; el lector sigue andando. Para T-PC1-12 (panel táctil).
- ADR 0013: un código que empieza con `H` en Escaneo abre la ayuda y el error queda tapado (suena igual); con `F` y sin turno queda abierto el fondo fijo. No entra ningún código truncado.
- `backend/server` (binario sin seguimiento, preexistente): fuera del commit.

Pendiente para Parada 2: hallazgos 5 (propuesta RN-15) y 7 (desvíos visibles).
