# Sistema de diseño · POS desde cero (dirección A1, azul y amarillo)

Borrador de la fase 2. Se completa al final con lo que salga de cada tanda de pantallas.

## Colores

| Nombre | Valor | Uso |
|---|---|---|
| Azul | `#13315C` | Menú, botón principal, encabezados de sección y de tabla, foco |
| Azul oscuro | `#0E2647` | Texto sobre amarillo, borde de ventanas |
| Amarillo | `#FFC627` | El importe que se dice en voz alta ahora (uno por pantalla: el total, lo que se cobra, el precio de venta en la ficha) y la sección activa del menú |
| Amarillo claro | `#FFF3C7` | Reservado: fondo de un precio recién cambiado |
| Azul claro | `#E3ECF8` | Renglón elegido o último escaneado (con borde azul y negrita) |
| Azul muy claro | `#F2F6FC` | Fondo de avisos informativos y del mouse encima |
| Fondo | `#EEF1F5` | Detrás de los paneles |
| Superficie | `#FFFFFF` | Paneles, tablas, campos |
| Línea | `#D3DAE3` | Borde de paneles; renglones `#E6EAF0` |
| Borde de control | `#8793A3` | Campos y botones (3:1 sobre blanco) |
| Tinta / Tinta suave | `#14202E` / `#4A5766` | Texto principal / secundario |
| Listo | `#1B6E3C` | Cobrado, guardado, facturado |
| Atención | `#8A4B00` | Sin facturar, en trámite, por vencer |
| Error | `#B3261E` | Falló, rechazado, dar de baja |
| Apagado | `#5B6573` | Sin internet, función apagada |
| Rubros | Almacén `#1E5AA8`, Verdulería `#2E7D32`, Fiambrería `#A1283B`, Panadería `#9A5B00` | Cuadrado con la letra; solo en ticket y productos rápidos |

Reglas: un solo modo (claro); sin sombras ni desenfoques, los paneles se separan con línea; el amarillo nunca va en botones ni avisos; ningún estado se comunica solo con color (siempre ícono y palabra).

## Letra

Inter (ADR 0076), números tabulares. Escala en px / peso: total 44/900, precio 32/900, título de pantalla 19/800, título de panel 16/800, texto 14/400–700, control 13,5/600, rótulo y detalle 12,5/400–600, encabezado de tabla 11,5/700. Interletra −0,03em en total y precio, −0,01em en títulos.

## Medidas

- Espacios: 4, 8, 12, 16, 24, 32.
- Esquinas: 4 etiqueta, 6 control, 8 panel, 10 ventana.
- Alturas: 28 control dentro de un renglón, 34 campo, 36 botón, 40 campo de código, 62 cobrar. Renglón de tabla 36–38; ítem de lista 46.
- Menú izquierdo: 148 px (124 a 1024 de ancho). Encabezado de pantalla: 52.
- Foco: contorno de 2 px a 2 px del borde, azul sobre claro y amarillo sobre azul. Siempre visible.
- Movimiento: 120–160 ms, solo color y opacidad; nada si el sistema pide reducir movimiento.

## Componentes

- **Botón**: principal (azul lleno, uno por pantalla o ventana), secundario (borde), fantasma (sin borde), peligro (texto rojo). Estados: normal, mouse encima, foco, deshabilitado. Cobrar es el único grande. Los de solo ícono llevan nombre al pasar el mouse. «Agregar a una lista» va con borde azul lleno, fondo transparente y texto azul en negrita, pegado a la lista. El borde punteado quiere decir solo «apagado».
- **Campo**: rótulo arriba siempre visible; foco con borde azul de 2 px; error con borde rojo, ícono y una frase que dice cómo arreglarlo; unidad a la derecha. Especiales: código de la caja, buscador, lista para elegir, PIN (con teclado físico).
- **Elegir**: fila de botones (una entre pocas), círculos (una entre varias con detalle), casilla (sí o no), llave con la palabra «prendido/apagado».
- **Tabla**: encabezado azul que ordena al tocarlo, números a la derecha, selección múltiple con casilla, renglón elegido con fondo, borde y negrita.
- **Lista**: nombre y un detalle, importe a la derecha; abre la ficha al lado.
- **Ficha**: todo a la vista, sin plegables; bloques con título de texto sobre una línea; el precio de venta es el único dato en amarillo.
- **Ventana**: encabezado azul con título que dice qué pasa, consecuencia en una frase, botón con el mismo verbo; Esc cierra; el foco vuelve al campo de código.
- **Menú**: solo para acciones poco frecuentes; borde sin sombra.
- **Aviso**: informativo, listo, atención, error, sin internet; ícono, qué pasó y qué hacer; en la caja, de a uno.
- **Estado vacío**: qué falta y cómo empezar; sin dibujos.
- **Etiquetas**: rubro, modo del teclado, contador, estado, «NUEVO» (solo en el lienzo), tecla.

## Navegación

- Menú izquierdo fijo con doce secciones en cinco grupos: Caja, Hoy · Productos, Ofertas, Etiquetas · Clientes, Compras · Cobros, Facturas, Informes · Asistente, Configuración.
- Encabezado de cada pantalla: título, pestañas y acciones a la derecha (la principal, última).
- Los atajos no se escriben en los botones: aparecen al mantener Alt y en «Teclas» (H). No cambia ninguna tecla de `config/atajos.json`.
- El modo del teclado (Escaneo, Búsqueda, ventana abierta) se ve siempre en el encabezado de la caja.
- Orden del foco en la caja: código, acciones del ticket, ticket, cobrar, productos rápidos, menú.
- Avisos: número o ícono en el menú; lo que traba una venta, en el encabezado de la caja; sugerencias de ofertas, sobre el total.

## Cierre (2026-12-22)

### Tamaño de trabajo
- Todas las pantallas se dibujan a **1920×1080** (1536×864 lógicos con `zoom: 1.25`). De la caja queda además «Venta» a 1366 y 1024 como referencia por si cambia el monitor.
- Controles de 32–40 px lógicos; solo el total y «Cobrar» son más grandes.

### Foco y selección
- Foco de teclado: anillo de 2 px `#13315C` separado 2 px del control, con un borde blanco por fuera para que se vea también sobre botones azules. Regla única `:focus-visible`; los campos lo muestran en su recuadro (`label:focus-within`).
- Fila elegida: fondo `#E3ECF8` con trazo interior. **Pendiente de programación:** que el foco de teclado sobre una fila se distinga de la fila elegida (anillo por fuera).
- En toda ventana el foco arranca en el primer campo; Enter confirma, Esc cierra.

### Piezas de gestión
- **Lista + ficha:** productos, clientes, proveedores, cuentas de cobro y negocios que facturan.
- **Tarjetas de número** arriba de cada pantalla de consulta: un número grande, su rótulo y, si hace falta, un estado con ícono.
- **Avisos:** rojo = hay que resolver; ámbar = para tener en cuenta; azul = información; gris = apagado o sin conexión. Siempre con ícono y frase, y con un botón que dice a dónde lleva («Ir a Facturas»), nunca «Ver» solo.
- **Insignia NUEVO:** marca lo que hoy no existe en el sistema (lista en `FUNCIONES-NUEVAS.md`).
- **Configuración:** lista fija de secciones a la izquierda con marca en las que tienen algo para resolver.
- **Pantallas sin riel:** primer arranque, primeros pasos y emparejar.

### Textos
- Botones con verbo y objeto («Quitar la foto», «Cargar el certificado y la clave»).
- Un error dice qué pasó y qué hacer.
- Estados nunca solo por color: ícono + palabra («Vencido 15/12»).

### Para programar (salió de la auditoría, no cambia el dibujo)
- Roles y estados accesibles en radios, casillas, pestañas, combos y ventanas (`role`, `aria-checked`, `aria-selected`, `aria-modal`, nombre del campo y no su valor).
- Un `h1` por pantalla, `h2` por panel, `main` para el contenido.
- La letra de la insignia de rubro, 11 px lógicos como mínimo.
- Contraste AA verificado en todos los pares del sistema; el único por debajo es el texto de un control deshabilitado.

## Después de la crítica formal (2026-12-22)

- **Amarillo:** uno por pantalla, el importe que se dice en voz alta. Cualquier otro número importante va en tarjeta blanca con número grande.
- **Bandas azules llenas:** solo el título de una ventana y el encabezado de una tabla. Los títulos de bloque son texto 12,5/700 azul sobre una línea.
- **Fila elegida y foco:** la fila elegida lleva fondo `#E3ECF8` y barra azul de 4 px a la izquierda; el anillo de 2 px queda solo para el foco del teclado.
- **Letra:** 12 · 12,5 · 13,5 · 16 · 19 · 22 · 26 · 32 · 40 · 44, más los números de pantalla (54, 62, 76). Piso de 12. Las miniaturas de etiquetas y carteles no cuentan: son imágenes.
- **Rubros:** Almacén `#1E5AA8`, Verdulería `#00707A`, Fiambrería `#7B2D8E`, Panadería `#6D4C2F`. Ninguno usa rojo, ámbar ni verde, que son de estado.
- **Íconos de estado:** reloj solo para tiempo (esperando, pendiente); círculo tachado para apagado, no, de baja, anulada o terminada; el triángulo nunca acompaña una buena noticia.
- **Peligro:** lo irreversible confirma con botón rojo; un solo botón principal por pantalla.
- **PIN:** un campo enmascarado de largo libre (4 a 8 números), no casilleros.
- **Menú del cajero:** Caja, Productos, Etiquetas, Clientes, Cobros, Facturas e Informes. El resto no se le muestra.
- **Notas de diseño:** van en violeta, en cursiva y con el rótulo «Nota de diseño · no va en la pantalla». Todo lo demás que se lee en una lámina es interfaz real.
- **Letra Inter:** las maquetas la cargan de internet; en el producto va embebida (ADR 0076).
