# Comparación lado a lado — T-DIS-07 (tanda 4)

## disenador — T-DIS-07
Veredicto: CAMBIOS REQUERIDOS

Dibujos: `../pos-rediseno/almacen/render/*.png` (medidas de `project/*.dc.html`). App: `../pos-rediseno/t-dis-07/t4/`. Medido píxel a píxel a 1366×768 (y `Caja1920` a 1920×1080). No se cuentan: íconos por fotos (D4), «Oferta» azul, «Sin conexión con el sistema», datos de ejemplo, ±1–2 px de ancho de letra.

## General (todas las pantallas)
| # | Qué y dónde | Dibujo | App | Gravedad |
|---|---|---|---|---|
| G1 | Letra de **todos los modales** (Cobro, Ajuste, Pesable, Espera, Cancelar, PIN, Cobro de cuenta) y del aviso flotante rojo | Inter; importes en 800 | letra del sistema (tipo Arial/Liberation); importes en 700 | **corregir** [IMPORTANTE] (guía §2, ADR 0076). La caja, el menú Más y el panel de teclas sí salen en Inter |
| G2 | Capturas `04-caja-main` (1366 y 1920) | caja limpia | aviso rojo «Abrí la caja con F antes de escanear.» tapando la cabecera; en 1366 además sin «En espera 1» ni pie de pagos | **corregir** (rehacer la captura; revisar por qué salta el aviso) |
| G3 | Botón «Teclas» de la cabecera | 36×36 (en 1920, 36) | 44×44 (en 1920, 55) | para el Dueño: el dibujo queda bajo el mínimo táctil de 44 (CONTEXTO §4); recomiendo dejar 44 |
| G4 | Texto de ayuda del campo código | gris `#757575` (el del navegador) | `tinta-3` `#656B61` | deliberada (solo tokens) |
| G5 | Pie «Pagos que no pasaron por la caja» sin pagos nuevos (03-vuelto, 39 a 43) | siempre visible, en reposo | no aparece; queda el hueco | para el Dueño (recomiendo: siempre visible, como el dibujo) |

## Main ↔ 04-caja-main y 44-caja-cobros-iluminado
| # | Qué y dónde | Dibujo | App | Gravedad |
|---|---|---|---|---|
| M1 | Columna Cant., 1 unidad | «1» | vacío | para el Dueño (decisión anterior, sigue pendiente) |
| M2 | Columna Cant., más de 1 | número solo | «2×» | para el Dueño, junto con M1 |
| M3 | Segundo renglón del ítem (ticket) | arranca 20 px bajo el tope del nombre | 24 px (4 px más separado) | corregir |
| M4 | Línea punteada sobre el Total | y=528; bloque de 74 px | y=530; bloque de 72 px; «Total» e importe 1 px más abajo | corregir (menor) |
| M5 | Botón de producto: renglón de abajo y código | «Importe libre» y=314; código y=232 | y=311 (3 px arriba); código y=233 | corregir (menor: interlineado) |
| M6 | Precio del pesable en el botón | 167 px (cifras tabulares) | 162 px (cifras proporcionales) | corregir (menor) |
| M7 | Filtros | último termina en x=627 | x=633 (2–3 px más por píldora) | no cuenta (letra) |
| — | Pie iluminado (44) y en reposo (44b ↔ CajaVacia) | borde 2 px `foco`, fondo `info`, píldora | igual en posición, tamaño y color | sin diferencias |

## CajaVacia ↔ 03-caja-vacia-vuelto y 44b
| # | Qué y dónde | Dibujo | App | Gravedad |
|---|---|---|---|---|
| V1 | Botón «Factura» con ticket vacío | activo, blanco | apagado (fondo `#F9F6F1`, texto gris claro) | para el Dueño (cambia comportamiento) |
| — | Tarjeta de vuelto, «Reimprimir», leyenda, Total $0, Cobrar apagado | — | iguales (la tarjeta mide 6 px más por el importe más largo) | sin diferencias |

## Caja1920 ↔ 04-caja-main-1920x1080
Mismas M1 a M6 a escala 1,25 y G2, G3. Cabecera, campo, filtros, botones (368×155), ticket (685 px), Total, acciones y Cobrar coinciden a ±1 px. El ticket se llena desde arriba (decisión del Dueño ya tomada).

## CajaError ↔ 39
| # | Qué y dónde | Dibujo | App | Gravedad |
|---|---|---|---|---|
| E1 | Banda roja | 54 px de alto | 52 px; filtros y productos 2 px más arriba | corregir (menor) |
| E2 | «Crear producto» | 120×39 | 128×44 | deliberada (mínimo táctil); anotarla |

## CajaBusqueda ↔ 40
| # | Qué y dónde | Dibujo | App | Gravedad |
|---|---|---|---|---|
| B1 | Botón «Buscar» en modo Búsqueda | blanco | fondo `#EDE6D8` (apretado) | corregir |
| — | Chip BÚSQUEDA, campo crema con borde ámbar, lista (filas de 51 px), leyenda | — | iguales | sin diferencias |

## CajaMas ↔ 41
| # | Qué y dónde | Dibujo | App | Gravedad |
|---|---|---|---|---|
| A1 | Opciones del menú | Recargo, Descuento, Cancelar ticket | suma Seña, Envase y Devolver seña/envase (381 px de alto contra 202) | para el Dueño (funciones que existen y no tienen otro botón) |

Ancho (360), filas, «pide PIN» y Cancelar en rojo: iguales.

## CajaTeclas ↔ 42
| # | Qué y dónde | Dibujo | App | Gravedad |
|---|---|---|---|---|
| T1 | Panel «Teclas de la caja» | 744×185 (x 312–1054) | 704×189 (x 331–1035) | corregir |
| T2 | Tecla «Espacio» en Cobrar | amarilla `#FFE27A` | verde oscuro | corregir |
| T3 | Teclas de los filtros | 19 px de alto | 22 px; la fila termina 7 px después | corregir (menor) |
| T4 | Tecla «C» de Factura | tapada por el panel | asoma a la derecha | se va con T1 |
| T5 | «Supr» sobre el − | visible | no hay renglón elegido en la captura | corregir la captura |

## CajaSinRed ↔ 43
Cartel rojo de 44 px igual. Texto y falta del aviso ámbar «Se puede seguir vendiendo»: deliberadas (2). Sin otras diferencias.

## Cobro ↔ 06b-modal-cobro-efectivo
| # | Qué y dónde | Dibujo | App | Gravedad |
|---|---|---|---|---|
| C1 | Letra e importes (recibido, vuelto, botón final) | Inter 800: 37, 45 y 26 px de alto | sistema 700: 34, 40 y 22 px | corregir (es G1) |
| C2 | Botón final | «Cobrar $23.200» con un espacio | «Cobrar  $15.700» con ~12 px entre palabra e importe | corregir (menor) |
| C3 | Billetes, Justo y Borrar | radio 10 | radio 12 (aprox.) | corregir (menor) |
| C4 | Tecla de borrar | glifo ⌫ de contorno | ícono relleno | deliberada (7); anotarla |
| C5 | Notas de medios | no dibujadas | «Sin cuenta» y «(Sin cliente asignado)», una con paréntesis y otra sin | para el Dueño (unificar) |

Marco (1040×688, radio 20), cabecera, medios, teclado y pie: iguales.

Verificado sin hallazgos: colores de `marca`, `cobrar`, tintes de rubro y bordes; radios 16/12/píldora de la caja; tamaños y pesos de letra de la caja; ancho del ticket; pie de pagos en sus dos estados.
