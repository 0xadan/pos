# Estado — T-DIS-12 Una sola versión de etiquetas, cobro de cuenta y cobros recibidos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 hecha, falta verificación final |
| Próximo paso | Verificación final (suites completas y e2e de las specs afectadas) y revisión de pagos y caja (zona cobro) |
| Plan aprobado | sí (propuestas 0058 y 0056 punto 3, aprobadas por el Dueño) |
| Etapa | DIS |
| Modo | frontend, zona `pantalla-gestion` y `cobro` (parte D, riesgo alto) |
| Motor | claude |

## Hecho
- A. Botón «Listas de corredores» en la cabecera de Compras; la miga de las listas y de «Subir lista» pasa a «Compras › Listas de corredores» y el botón de vuelta es «Volver a Compras». Con cinco acciones la cabecera entra (el título es `truncate` y las acciones envuelven); no hizo falta `MenuMas`.
- B. `components/ModalEtiquetas.svelte` es el único modal, con `variante` `caja` | `gestion`; se borró `components/productos/ModalEtiquetas.svelte`. Productos lo monta con `variante="gestion"` y el Dueño ve «Etiquetas y carteles» con la pestaña «Carteles» también ahí.
- C. `components/cobros/FilaCobroRecibido.svelte` (variantes `caja` y `pantalla`) la usan `PanelCobrosRecibidos` y `views/CobrosRecibidos.svelte`; `cobroComoFactura` pasó a `lib/cobrosRecibidos.ts`.
- D. `components/clientes/ModalCobroCuenta.svelte` es ahora un envoltorio de `ModalCobroCC` (el de Alt+W) con el cliente fijo, todos los medios, las teclas y la ventanita del PIN. «Cobrar» sin turno avisa «Abrí el turno para cobrar.».

## Diferencias deliberadas
- C: la lista no se unificó: el panel (tarjetas, con select de cuenta) y la pantalla (tabla con filtros) arman la lista distinto; solo la fila es compartida, con dos variantes.
- D: los medios digitales de Alt+W son Manual (se anotan a mano, sin consultar a Mercado Pago); no hay esperas de QR/Point en este modal, así que no se movió infraestructura de poller.
- D: los textos de la línea de saldo son los de la caja («Queda debiendo $3.000.»).

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code | F3 | Partes A a D; `make test-frontend` verde. E2E editadas sin correr (candado compartido). |
