# Propuesta 0059 — Cinco detalles de flujo en la caja y el cobro

- Estado: aprobada y aplicada (2026-12-18, v3.15)
- Detectada en: análisis de pantallas y flujos pedido por el Dueño (2026-12-18)
- Sección del documento maestro: 5 (mapa de atajos, filas `P` y `Espacio`) y RF-47, solo por el punto 2; los demás no cambian el documento

Cada punto se puede aprobar o rechazar por separado.

## 1. Aviso al elegir un medio sin cuenta

### Motivo
En el cobro, tocar Transferencia (o QR, o Tarjeta) sin una cuenta cargada muestra «Todavía no está disponible.». Ese texto se escribió para las teclas de etapas que faltaban programar. Acá da a entender que la función no existe, cuando lo que falta es cargar una cuenta.

### Texto actual
Sección 5: «un medio no disponible avisa con sonido de error». El texto del aviso no está en el documento; hoy es `TXT_NO_DISPONIBLE` (`CajaPC.svelte:118`).

### Texto propuesto
Sin cambio en el documento. El aviso dice qué falta:
> «No hay una cuenta de Transferencia cargada. Se agrega en Configuración › Cuentas de cobro.»

(igual con QR y Tarjeta; para Fiado sin cliente: «Elegí un cliente para fiar (W).»). El sonido de error se mantiene. No lleva enlace: no se sale de un cobro abierto.

## 2. La tecla `P` hace dos cosas

### Motivo
`P` en la caja reimprime el último ticket, sin preguntar. `P` dentro del cobro confirma e imprime. Si el cajero aprieta `P` creyendo que el cobro está abierto, sale una reimpresión que nadie pidió. La propia ayuda `H` lo tiene que aclarar («F6 y P hacen una cosa en la caja y otra dentro del cobro»).

`F6` tiene el mismo doble uso (reimprimir cierres / billete de $2.000), pero los dos vienen de StarPOS y en la caja abre un modal que se cierra con `Esc`: no propongo tocarla.

### Texto actual
RF-47:
> […] en "Preguntar", "No imprimir" preseleccionado (`Enter`), `P` imprime. Reimprimir último ticket con `P` en modo Escaneo.

Sección 5:
> | `P` | Reimprimir último ticket | Nuevo |

### Texto propuesto
RF-47:
> […] en "Preguntar", "No imprimir" preseleccionado (`Enter`), `P` imprime. Reimprimir último ticket con `Alt+P` en modo Escaneo.

Sección 5:
> | `Alt+P` | Reimprimir último ticket | Nuevo |

y `P` pasa a la lista de teclas sin uso en modo Escaneo.

**Es el único punto de las siete propuestas que cambia un requisito.** `P` no viene de StarPOS (origen «Nuevo»), así que no rompe una costumbre vieja, pero sí la de quien ya use el sistema.

## 3. La pantalla «Sin turno abierto»

### Motivo
Antes de abrir el turno la caja muestra una tarjeta con «Abrir turno (F)» y el resto de la pantalla vacío. Es el momento en que el que abre tiene tiempo de enterarse de lo que quedó pendiente.

### Texto actual
RF-20: «No se puede vender sin turno abierto (la caja ofrece `F`).»

### Texto propuesto
Sin cambio en el documento. Debajo de «Abrir turno» se listan, solo si hay algo, con datos que la pantalla ya tiene cargados:
- notas del turno pendientes (RF-91);
- facturas pendientes de CAE (cantidad, con enlace a Facturación pendiente);
- cobros recibidos sin resolver (ya se muestra);
- para el Dueño: pagos a proveedores por vencer (RF-43).

Sin pendientes, la pantalla queda como hoy. No se agrega ninguna consulta nueva al backend.

## 4. «Dueño pide PIN» en la cabecera

### Motivo
El botón del operador dice «Dueño pide PIN». Se lee como una orden o como un error. Quiere decir que el operador es el Dueño pero todavía no puso el PIN en esta sesión.

### Texto propuesto
Sin cambio en el documento. «Dueño · sin verificar» y, verificado, «Dueño ✓» (`lib/operador.ts:31`). El color no es el único indicio: el texto cambia.

## 5. Encabezado del ticket

### Motivo
El encabezado del ticket pone el rótulo de la columna y el resumen en el mismo renglón y con la misma letra: se lee «CANT. 4 ARTÍCULOS · 0,250 KG» como una sola frase.

### Texto propuesto
Sin cambio en el documento (RF-68 pide unidades y totales a la vista, no dónde). El resumen «4 artículos · 0,250 kg» pasa al pie del ticket, junto a «Total», y el encabezado queda con los rótulos de columna «Cant.», «Producto» e «Importe».

## Impacto
- Requisitos / CP: solo el punto 2 (RF-47 y sección 5). Los demás, ninguno.
- Tareas del plan: los puntos 1 y 4 son cambios de texto. Los puntos 3 y 5 cambian la pantalla de caja y el punto 1 el cobro: los aprueba solo el Dueño y pasan por diseño.
- Código ya hecho:
  - Punto 1: `CajaPC.svelte` (`no_disponible`), `teclado/caja.ts` (hoy devuelve una sola acción para todos los medios: hay que distinguir cuál), `ModalCobro.svelte`.
  - Punto 2: `config/atajos.json` (`reimprimir_ultimo`), ayuda `H`, panel de teclas, `teclado/caja.ts`, CLAUDE.md (sección Hardware, «se reimprime con `P`»), y las e2e y Vitest que aprietan `P` en la caja. Zona `config-atajos`.
  - Punto 3: `CajaSinTurno.svelte` y los stores `notasTurno`, `facturacionPendiente`, `pagosAvisos`.
  - Punto 4: `lib/operador.ts`, `IndicadorOperador.svelte` y sus pruebas.
  - Punto 5: `CajaTicket.svelte`; e2e `caja-diseno-ticket`.
- Depende de: nada.

## Alternativas
- **Punto 2, B:** dejar `P` y pedir confirmación antes de reimprimir («¿Reimprimir el ticket 0004? Enter»). No cambia el documento, pero suma una tecla a una acción que hoy es de un toque.
- **Punto 2, C:** no cambiar nada. El daño de un error es un papel de más, marcado «REIMPRESIÓN».
- **Punto 5, B:** dejar el resumen arriba pero con otra letra y alineado a la derecha del rótulo.
