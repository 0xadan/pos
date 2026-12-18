# Estado — T-DIS-15 La caja sin depender del cursor y Gestión directa

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 hecha, falta verificación final |
| Próximo paso | Correr `make test`, `make lint` y las e2e afectadas (`e2e/caja-foco.spec.ts` nueva y las editadas) |
| Plan aprobado | sí (decisión del Dueño) |
| Etapa | DIS |
| Modo | frontend |
| Motor | claude |

## Hecho
- `teclado/focoCaja.ts` (lógica pura, con Vitest) y `focoCajaDom.ts`: el foco vuelve a Código (o al buscador) al soltar el puntero en una zona sin función, en `focusout` sin destino y al volver a la ventana; una tecla imprimible con el foco fuera de un campo lleva el foco al campo antes de actuar (no se reenvía: un solo evento). Apagado con modal, menú, cobro, espera, PIN o turno cerrado.
- Botón «Gestión» de la cabecera: entra directo a la última pantalla de Gestión visitada (`lib/ultimaGestion.ts`, `localStorage`; por defecto Productos; respeta lo vedado al Cajero). Se sacó el panel y `gruposGestion`.
- La caja sin turno carga los pagos por vencer una vez, solo con el Dueño (`pagosAvisos.cargarUnaVez`).
- Barra de Gestión: ítems de 48 px (≥ 44, RNF-10); la lista se desplaza sola si no entra y «Volver a la caja» y la sesión quedan fijas.
- e2e: `caja-foco.spec.ts` nueva; editadas las que abrían el menú Gestión (`ayudas.irAGestion`, conciliacion-caja, caja-diseno, caja-diseno-estados, compras-listas, productos-etiquetas, ofertas, operador-cajero, gestion-marco). Sin correr.

## Diferencias deliberadas
- Los enlaces «Prueba de memoria» y «Prueba de teclas» salían solo del panel de Gestión: quedan accesibles por la URL (`#/prueba-ram`, `#/prueba-teclas`).
- En esta base los ítems de la barra ya medían 48 px (no 40): solo se agregó la lista desplazable y la comprobación en `gestion-marco`.

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code | F3 | `make test-frontend` verde; e2e sin correr |
