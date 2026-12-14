# Relevamiento lado a lado — T-DIS-04 modales de la caja

Fecha: 2026-12-14. Comparador visual (Fable). Fuentes: las 21 `lado-*.png` y 4 `app-*.png` de `../pos-rediseno/t-dis-04/lado-a-lado/` (lienzo a la izquierda, app a la derecha, 1366×768), los `.dc.html` del lienzo (valores exactos en px), `frontend/src/components/Modal*.svelte`, `cobro/MarcoCobro.svelte`, `app.css` y los adaptadores HTTP del backend.

Criterio: decisiones 1–5 del Dueño en `ESTADO.md` (todo como el diseño, incluidas funciones nuevas y API chicas; teclado numérico en pantalla; PIN en ventanita aparte; Z y declaración por billete como el diseño; X aparte como arqueo ciego). **`02-plan.md` quedó viejo**: parte de los supuestos contrarios (solo marco, sin funciones nuevas) y hay que rehacerlo.

Marcas: **[VISUAL]** solo presentación · **[FUNCIÓN]** comportamiento o dato nuevo · **[REGLA]** choca con el maestro, `CLAUDE.md` o un ADR (se dice cuál y qué se hace en su lugar).

Notas de lectura de las capturas:
- En el lienzo, `{{t}}` es el teclado numérico sin expandir (plantilla `sc-for`): son 12 teclas reales. En `Espera`, `{{t.titulo}}` / `{{t.detalle}}` / `{{t.total}}` son las filas sin expandir.
- Tamaños de la app medidos sobre la captura (± 4 px).
- Los datos del lienzo («María Gómez», «0086», «$23.200») son de ejemplo: todo sale de la API.

---

## 0. Marco común

El marco del lienzo es **idéntico en los 19 modales** y es el mismo que ya implementa `cobro/MarcoCobro.svelte`. Hoy **ningún** modal de la caja lo usa: cada uno arma su velo y su caja.

| Pieza | Lienzo (px a 1366×768) | `MarcoCobro` hoy | Modales de la caja hoy |
| :--- | :--- | :--- | :--- |
| Velo | fondo plano `#8C8B87` (equivale a `--color-velo` sobre la caja) | `bg-velo`, `z-20`, `p-4` | `bg-slate-900/50`, azulado |
| Diálogo | radio 16, sombra `0 1px 2px .12 + 0 12px 32px .25`, blanco, `overflow: hidden`, **ancho y alto fijos** por modal, centrado | `rounded-modal shadow-modal`, `tamano` por prop (`h-[..em] max-w-[..em]`) | `rounded-xl`/`2xl`, `max-w-md`…`max-w-5xl`, alto según contenido, padding 24 en toda la caja |
| Cabecera | 72 px, borde inferior 1 px `#ECEAE4`, padding `0 16px 0 24px`; título 22/700 | igual (`4.5em + 1px`, `pl-1.5em pr-1em`, `1.375em bold`) | título 24/700 slate sin franja ni borde; a la derecha la línea «Enter … · Esc cerrar» en gris |
| ✕ | 48×48, radio 10, fondo `#F4F3EF`, 20 px, `aria-label="Volver a la caja"` | 48×48 (`2.4em` a 1.25em), radio 0.5em (= 10 px), `bg-fondo`; `aria-label="Cerrar"`; `<kbd>Esc</kbd>` al lado (visible con Alt) | no existe: botón «Cancelar (Esc)» / «Cerrar (Esc)» en el pie |
| Cuerpo | padding `20px 24px`, columna con `gap: 14px` | `px-1.5em py-1em` (16 px vertical, no 20) con scroll; `cuerpoLibre` usa `py-1.25em` (20) | padding general 24, `space-y-4` |
| Pie | 88 px, borde superior 1 px `#ECEAE4`, fondo `#FAF9F6`, padding `0 24px`, botones **a la derecha**, `gap: 12px` | igual (`5.5em + 1px`, `bg-suave`, `gap-0.75em`); la alineación la decide el snippet | sin franja: botones sueltos al final |
| Sin pie | el modal mide 88 px menos (Ventas 592, Precio 432, Ayuda 612) | `pie` opcional | — |
| Botón primario | 60 px, padding `0 26px`, radio 12, negro `#1B1D1F`, 20/700 (18/700 en Cliente y Cancelar) | lo arma `CobroPie` (verde: es cobrar) | 48 px, `bg-slate-900` azulado, 18/600, con «(Enter)» en el texto |
| Botón secundario | 56 px, padding `0 20px`, radio 10, borde 1 px `#D6D3CB`, blanco, 16/600 | — | texto sin borde «Cancelar (Esc)» |
| Botón de peligro | 60 px, radio 12, `#A4231C`, 18/700 (solo Cancelar ticket); variante clara: borde `#E3A39E`, texto `#A4231C` (Anular venta) | — | rojo `#c00` de Tailwind, dos renglones |
| **No hay «Cancelar» en el pie** | se cierra con la ✕ | ✕ + Esc | todos tienen «Cancelar/Cerrar/Volver (Esc)» |
| Etiqueta de campo | 13/700 mayúsculas, `letter-spacing .05em`, `#4A4D51`, 6 px sobre el campo | igual en `CobroPin` (`0.8125em bold uppercase tracking-[0.05em] text-tinta-2`) | 16–18/400 slate, sin mayúsculas |
| Campo grande | 72 px, radio 12, padding `0 18–20px`, cifra 40/800 a la derecha con el **`$` y los miles dentro** («$2.500», «250 g», «10 %») | `CampoMontoMedio` del cobro | 52 px, 24/400, número crudo («2500») y el importe formateado **debajo** como texto aparte |
| Campo chico | 56 px, radio 12, borde 1 px `#C9C5BB`, 20/400 | — | 44 px, radio 6–8 |
| Foco | borde 2,5 px `#1F4FA3` + halo `0 0 0 4px #C9D8F2` | regla `.marco-cobro :is(input,select,textarea):focus-visible` (1,5 + 5,5 px: mismo dibujo) | borde 2 px negro |
| Segmentado | `role="tablist"`, padding 4, radio 12, fondo `#ECEAE4`; pestaña 48 px, radio 9, 17 px; elegida blanca 700 con sombra `0 1px 2px .15`; resto transparente 600 `#3A3D40` | `CobroSelector` es otra cosa (lista de medios) | no existe (Informe usa botones sueltos negros) |
| Píldora | 48 px, padding `0 16px`, radio 999, 15/600; elegida borde 2 px `#1F4FA3`, fondo `#EEF3FC`, texto `#163A7A`; resto borde 1 px `#D6D3CB` | `cobrocc/ChipsCC.svelte` (parecida) | no existe |
| Atajo de valor | botón 56 px, radio 10, borde `#D6D3CB`, 16/600, en grilla de 3 o 4 columnas con `gap: 8px` | billetes de `PanelEfectivo` | no existe |
| Recuadro de resultado | fondo `#F4F3EF`, radio 12, padding `0 20px`; rótulo 16/600 `#4A4D51` + cifra 34–44/800 | `ResumenMedio` | texto suelto 22/700 a la derecha |
| Nota al pie del cuerpo | 15 px `#4A4D51`, empujada abajo con un espaciador | — | línea gris bajo el título |
| Teclado numérico | columna de **264 px** a la derecha del cuerpo, grilla 3×4 con `gap: 8px` y filas iguales que llenan el alto; tecla radio 10, borde `#D6D3CB`, fondo `#FAF9F6`, 26/700; orden `7 8 9 / 4 5 6 / 1 2 3 / 00 0 ⌫` | `PanelEfectivo` y `cobrocc/TecladoCC.svelte` ya lo dibujan con `lib/tecladoNumerico.ts` (`TECLAS_NUMERICAS`, `aplicarTeclaNumerica`) | no existe |
| Atajos de teclado | ninguno dibujado | `<kbd>` visibles solo con Alt (`crearTeclasVisibles`) | «(Esc)» y «(Enter)» escritos en los botones y línea de ayuda siempre visible |

**Diferencias del marco a resolver antes de repartir (tanda 0):**

1. [VISUAL] Ningún modal usa el marco. Extraer `MarcoCobro` a un marco general (`components/marco/MarcoModal.svelte`, mismas props + `testidCerrar`), dejando `MarcoCobro` como envoltorio para no mover el cobro. La regla `.marco-cobro` de `app.css` (foco y halo) pasa a valer para los dos.
2. [VISUAL] `aria-label` de la ✕: el lienzo dice «Volver a la caja», `MarcoCobro` dice «Cerrar». En los modales de la caja va el del lienzo; el del cobro no se toca en esta tarea (anotarlo como pendiente de T-DIS-05 si se quiere igualar).
3. [VISUAL] Padding vertical del cuerpo: 20 px en el lienzo, 16 px en `MarcoCobro` con scroll. El marco general usa 20 (`py-[1.25em]`) y `gap` 14 (`0.875em`).
4. [VISUAL] Tamaño: el lienzo fija ancho **y alto**. Pasar los dos por `tamano` en `em` (px ÷ 16) con `max-h-full`; el cuerpo hace scroll si el contenido real no entra (lotes de tarjeta, muchos clientes).
5. [VISUAL] Componentes de presentación que faltan y que usan varios carriles: `TecladoNumerico` (hoy hay dos copias, `PanelEfectivo` y `TecladoCC`: sacar una sola), `Segmentado`, `Pildoras`, `CampoGrande`/`CampoChico`, y clases `.boton-primario`, `.boton-secundario`, `.boton-peligro`, `.etiqueta-campo`, `.nota-modal`, `.recuadro-resultado`. Sin `style=` (CSP): todo en clases.
6. [FUNCIÓN] Teclado en pantalla (decisión 2): cada tecla con `tabindex="-1"` y `onmousedown` con `preventDefault` para no sacar el foco del campo (RN-15 y la guarda de ráfaga no cambian). El teclado escribe sobre el campo enfocado; con dos campos (Proveedor: Importe y Factura) solo actúa sobre el de importe.
7. [FUNCIÓN] Campo grande con formato dentro («$2.500», «250 g», «10 %»): hoy el `input` muestra el número crudo. Reutilizar `lib/montoEntrada.ts` (`entradaDesdeTexto`), que ya lo hace en el cobro.
8. [VISUAL] Sin «Cancelar (Esc)» en el pie y sin «(Enter)» en los botones: cambia el nombre accesible que buscan las specs (≈ 27 usos en ≈ 10 specs). Constantes en `e2e/ayudas.ts`, definidas en la tanda 0 para que los carriles no la editen.
9. [FUNCIÓN] `VentanaPin` (decisión 3), ver §19: componente compartido por Ajuste, Abrir cajón, Devolución y Seña/Envase. Va en la tanda 0.
10. [VISUAL] Tokens: todos los colores del lienzo ya existen en `app.css` (`fondo`, `suave`, `superficie-2`, `borde`, `borde-fuerte`, `tinta`, `tinta-2`, `foco`, `foco-halo`, `seleccion`, `info-texto`, `aviso-*`, `exito-*`, `error`, `error-borde`). Falta solo `#3A3D40` (texto de pestaña no elegida y notas): agregar `--color-tinta-suave` o usar `tinta-2`.

---

## 1. Pesable — `ModalPesable.svelte` (lienzo 860×600; app ≈ 448×362)

1. [VISUAL] Tamaño y marco: 860×600 con cabecera, ✕ y pie; hoy caja chica de 448 px sin franjas.
2. [VISUAL] Título: solo el nombre («Jamón cocido»). Sobra la insignia «PLU 101» de la cabecera.
3. [VISUAL] Subtítulo «$12.000 el kilo» (18 px, `#4A4D51`) dentro del cuerpo. Hoy «$12.000/kg · $1.200 / 100 g»: sobra el `$/100 g` y cambia la redacción.
4. [FUNCIÓN] Segmentado **Por peso / Por importe**: hoy los dos campos (Gramos e Importe) se ven a la vez. Con pestañas se ve un solo campo grande; el envío es el mismo (RN-06: manda el último editado). `← →` o `Tab` para cambiar de pestaña, a definir en el plan.
5. [VISUAL] Campo «Gramos» grande (72 px, 40/800) con la unidad «g» (22 px) dentro del campo. Hoy 52 px, 24/400, sin unidad.
6. [FUNCIÓN] Atajos **100 g, 250 g, 500 g, 1 kg** (4 botones de 56 px). No existen. Valores fijos en el frontend (constante), no necesitan API. En «Por importe» el lienzo no dibuja atajos: proponer los mismos de Genérico ($500, $1.000, $2.000) o ninguno; preguntar.
7. [VISUAL] Recuadro «Importe $3.000» (rótulo 16/600 + cifra 44/800, fondo `#F4F3EF`, ocupa el alto restante). Hoy «0,250 kg · $3.000» en 22/700 a la derecha. En «Por importe» el recuadro muestra los gramos que salen.
8. [FUNCIÓN] Teclado numérico de 264 px a la derecha.
9. [VISUAL] Pie: un solo botón «Agregar» (negro 60 px). Sobran «Cancelar (Esc)» y «Confirmar (Enter)».
10. [REGLA] RN-15: en el recuadro de pesable la lectura del lector se ignora con sonido de error. Se mantiene igual; el teclado y los atajos no deben cambiar el tipo `pesable` de `lib/modalesCaja.ts`.

API: no.

## 2. Genérico — `ModalGenericoImporte.svelte` (lienzo 820×500; app ≈ 448×330)

1. [VISUAL] Tamaño y marco: 820×500.
2. [VISUAL] Título «Fiambres · importe libre». Hoy «01 — Fiambres» (código y raya).
3. [REGLA] El multiplicador `N*` (maestro §5, teclas fijas): hoy el título lleva «×N» cuando hay multiplicador. El lienzo no lo dibuja; se conserva como sufijo del título («Fiambres · importe libre · ×3»), porque sin eso el cajero no ve que el importe se multiplica.
4. [VISUAL] Campo «Importe» grande con «$2.500» adentro. Hoy «2500» crudo y «$2.500» debajo como texto aparte: sobra ese renglón.
5. [FUNCIÓN] Atajos **$500, $1.000, $2.000** (3 botones de 56 px). No existen; constante en el frontend.
6. [FUNCIÓN] Teclado numérico de 264 px.
7. [VISUAL] Pie: «Agregar». Sobran «Cancelar (Esc)» y «Confirmar (Enter)».

API: no.

## 3. Producto rápido — `ModalProductoRapido.svelte` (lienzo 860×600; app ≈ 512×510)

1. [VISUAL] Tamaño y marco: 860×600.
2. [VISUAL] Título «Producto nuevo» (hoy «Crear producto ahora», 7 usos en specs).
3. [REGLA] Banda «Código leído 7790000000001» (fondo `#F4F3EF`, radio 12, rótulo 15 px + código 20/700). En el lienzo es texto fijo; hoy es un `input` editable. RN-15 (`CLAUDE.md`, «en un modal con campo de código la lectura llena ese campo») y el tipo `campo_codigo` de `lib/modalesCaja.ts` exigen que siga siendo un campo: se dibuja como la banda del lienzo pero es un `input` sin borde, editable y que una lectura reemplaza.
4. [VISUAL] «Nombre» (campo chico 56 px, 20/400) y «Precio» (56 px, a la derecha, ancho fijo 260 px) **en la misma fila** (`grid 1fr 260px`, `gap 16`). Hoy uno por renglón; el rótulo es «Precio de venta».
5. [VISUAL] Precio con «$1.850» dentro del campo; sobra el «$1.850» chico de abajo.
6. [FUNCIÓN] **Rubro en píldoras** (Almacén, Bebidas, Limpieza, Perfumería, Fiambrería, Verdulería). Hoy un `<select>` de **Categoría** («General») y el rubro sale de la categoría. `GET /api/rubros` ya existe. **API a confirmar:** `POST /api/caja/ticket/producto-rapido` hoy recibe la categoría; hace falta que acepte `rubro_id` (y use la categoría por defecto de ese rubro) o que el frontend elija la primera categoría activa del rubro con `GET /api/categorias`. Recomendación: resolverlo en el backend (dato chico).
7. [VISUAL] Sobran «Marca (opcional)» y «Costo (opcional)»: el lienzo los manda a la ficha («El resto de la ficha se completa después en Productos.»).
8. [REGLA] ADR 0021 (Open Food Facts): cuando el nombre viene de OFF, la atribución es obligación de la licencia y el aviso de EAN es parte de RF-12. No están en el lienzo; se conservan como una línea chica (15 px, `#4A4D51`) bajo el campo Nombre, solo cuando corresponde. La marca que trae OFF se guarda igual aunque no se muestre el campo.
9. [VISUAL] Nota «El resto de la ficha se completa después en Productos.» (15 px, abajo del cuerpo).
10. [VISUAL] Pie: «Crear y agregar al ticket» (hoy «Confirmar (Enter)»); sobra «Cancelar (Esc)».
11. [VISUAL] Sin teclado numérico en este modal (el lienzo no lo dibuja).

API: quizá (rubro en el alta rápida).

## 4. Cliente — `ModalAsignarCliente.svelte` (lienzo 840×640; app ≈ 672×555)

1. [VISUAL] Tamaño y marco: 840×640.
2. [VISUAL] Título «Cliente de la venta» (hoy «Asignar cliente», 10 usos en specs).
3. [VISUAL] Buscador de 64 px con lupa (22 px), texto 22 px, sin rótulo arriba, placeholder «Buscá por nombre o teléfono». Hoy rótulo «Buscar cliente» + campo de 52 px sin lupa.
4. [VISUAL] Filas de 72 px separadas (`gap 6`), cada una con borde 1 px y radio 12; la elegida con borde 2,5 px azul y fondo `#EEF3FC`. Hoy lista pegada con divisores y fila elegida amarilla (`destacado`).
5. [FUNCIÓN] Avatar de iniciales (círculo 44 px, 800; elegido azul con texto blanco, resto `#ECEAE4`). No existe. Iniciales calculadas en el frontend (función pura con Vitest: «Gómez Hnos.» → GH).
6. [VISUAL] Segundo renglón: «Límite de fiado $50.000» (14 px). Hoy el segundo renglón es el **teléfono** y el límite va a la derecha («Límite $30.000»). Sobra el teléfono en la fila.
7. [REGLA] «Sin fiado» del lienzo contra «Sin tope» de hoy: no son lo mismo. Hoy un cliente sin límite cargado **puede fiar sin tope** (RN del fiado; `limite_centavos` nulo). El texto tiene que decir lo que pasa: «Fiado sin tope». «Sin fiado» solo si el fiado está apagado (`fiado_enabled=false`).
8. [VISUAL] Insignia de estado a la derecha (padding `6px 12px`, radio 8, 15/700): «Debe $12.500» ámbar (`#FCEFD9` / `#7A4200`) o «✓ Al día» verde (`#E3F2EA` / `#0A5640`). Hoy el saldo como cifra suelta roja («$12.500») o «$0».
9. [VISUAL] Orden: el lienzo pone primero a los que deben; hoy es alfabético. Es orden del backend (`ORDER BY nombre`): dejar alfabético salvo que el Dueño pida lo otro (preguntar).
10. [FUNCIÓN] «+ Nuevo cliente» (botón de 56 px con borde punteado, al final de la lista). Hoy «Administrar clientes» (link a Gestión), que sobra. `POST /api/clientes` ya existe: falta un mini formulario (nombre y teléfono) dentro del modal, que al guardar deja al cliente elegido.
11. [VISUAL] Pie a dos puntas: izquierda «Vender sin cliente» (texto subrayado, 56 px; hoy «Quitar cliente» con borde), derecha «Asignar a María Gómez» (18/700, con el nombre del elegido; hoy «Asignar (Enter)»). Sobra «Cancelar (Esc)».
12. [VISUAL] Sobra la línea «↑ ↓ elegir · Enter asignar · Esc cerrar».

API: no (la búsqueda por teléfono ya está: `GET /api/clientes?q=` busca en nombre, DNI/CUIT y teléfono).

## 5. Espera — `ModalEspera.svelte` (lienzo 780×520; app ≈ 896×381)

1. [VISUAL] Tamaño y marco: 780×520 (hoy más ancho, 896).
2. [VISUAL] Sobra el **panel de detalle** de la derecha (ítems del ticket elegido): el lienzo es una sola columna.
3. [VISUAL] Filas de 80 px, radio 12, borde 1 px `#D6D3CB`, fondo `#FAF9F6`, `gap 8`. Hoy filas pegadas con la elegida amarilla.
4. [VISUAL] Contenido de la fila: título = **hora** («13:20», 18/700); detalle «4 artículos · Rexona, Coca-Cola y 2 más» (14 px); total 24/800. Hoy «#6 10:59 · 3 unidades · $5.200» y debajo la lista entera de nombres. Cambia «unidades» por «artículos» y el resumen «y N más» (función pura).
5. [FUNCIÓN] Botón **«Retomar» en cada fila** (negro, 56 px, radio 10, 16/700). Hoy un solo «Retomar (Enter)» en el pie para la fila elegida. `Enter` sigue retomando la fila con foco y `↑ ↓` siguen moviendo (la fila con foco necesita su marca: borde azul, como en Cliente).
6. [VISUAL] Nota en recuadro (`#F4F3EF`, radio 12, 15 px): «Al retomar uno, el ticket que tenés abierto pasa a espera.» Es cierta (el backend pausa el que está en curso).
7. [FUNCIÓN] Pie: **«Guardar el actual en espera»** (secundario 56 px). Hoy eso es solo `F3` en la caja. Llama a `POST /api/caja/ticket/espera` (existe). Deshabilitado con el ticket vacío.
8. [VISUAL] Sobran «Cerrar (Esc)», «Retomar (Enter)» del pie y la línea de ayuda.
9. [VISUAL] El número de ticket («#6») no está en el lienzo. Se puede perder; si el Dueño lo quiere, va chico junto a la hora.

API: no.

## 6. Cancelar — `ModalCancelarTicket.svelte` (lienzo 640×460; app ≈ 448×302)

1. [VISUAL] Tamaño y marco: 640×460.
2. [VISUAL] Título «¿Cancelar el ticket?» (hoy «Cancelar ticket», 4 usos).
3. [FUNCIÓN] Frase «Se borran los 9 artículos ($23.200).» (20/700) con la cantidad y el total reales del ticket. Hoy «El ticket tiene ítems cargados. Indicá el motivo para registrarlo.» Los datos ya están en el ticket de la caja (prop nueva).
4. [FUNCIÓN] Motivo en **píldoras**: rótulo «¿Por qué?» y «El cliente no lo lleva / Error de carga / Otro». Hoy campo de texto libre obligatorio «Motivo de cancelación». El backend recibe `motivo_cancelacion` como texto: la píldora manda su texto, sin API.
5. [REGLA] RN-21 / maestro (cancelación con motivo obligatorio, 1–500 caracteres, queda en `LOG_AUDITORIA`): con «Otro» el motivo no puede quedar en «Otro» a secas. Al elegir «Otro» aparece el campo chico (56 px) para escribirlo y es obligatorio. Ninguna píldora elegida al abrir: el botón rojo queda deshabilitado hasta elegir (el lienzo muestra la primera elegida solo como ejemplo; preguntar si se quiere preelegida).
6. [VISUAL] Nota «Queda registrado con el motivo.» (15 px, abajo).
7. [VISUAL] Pie: un botón rojo «Cancelar ticket» (`#A4231C`, 60 px, 18/700, un renglón). Hoy «Confirmar cancelación (Enter)» en dos renglones con rojo `#c00`, y «Volver (Esc)», que sobra.

API: no.

## 7. Ajuste — `ModalAjuste.svelte` (lienzo 860×600; app descuento ≈ 512×521, recargo ≈ 512×427) — capturas `lado-Ajuste` y `lado-Ajuste-2`

1. [VISUAL] Tamaño y marco: 860×600.
2. [VISUAL] Título único «Ajuste del ticket». Hoy «Aplicar descuento» / «Aplicar recargo» según la tecla.
3. [FUNCIÓN] Segmentado **Recargo / Descuento**: hoy el tipo lo fija la tecla (`E` / `D`) y el componente se recrea con `{#key}` en `CajaPC.svelte`. Pasa a un solo modal con `tipoInicial` (E abre en Recargo, D en Descuento) y la pestaña lo cambia adentro. Cambiar de pestaña cambia si se pide PIN.
4. [VISUAL] **Porcentaje / Importe** en píldoras. Hoy `<select>` «Modo» (las specs usan `selectOption`).
5. [REGLA] Sobra el `<select>` «Alcance» (Total del ticket / Ítem seleccionado). El ajuste por ítem es un requisito vigente del maestro (ajustes por ítem y por total, prorrateo RN-08) y lo usan las specs (`selectOption('ITEM')`). El lienzo solo dibuja el ajuste del ticket. No se borra la función: cuando hay una línea elegida en el ticket, se agrega un tercer grupo de píldoras «Todo el ticket / Solo la línea elegida» con el estilo del lienzo; sin línea elegida no aparece. Anotar como desvío declarado.
6. [VISUAL] Campo «Cuánto» grande (72 px, 40/800) con la unidad adentro («10 %» o «$2.320»). Hoy «Valor», 52 px, número crudo.
7. [REGLA] Recuadro «$23.200 − $2.320 / **Nuevo total $20.880**» (16 px + 34/800). Cifra nueva. `CLAUDE.md`: el redondeo vive solo en `shared/dinero` y el prorrateo es del backend (RN-08); calcularlo en la plantilla puede no coincidir. Para el ajuste sobre el total alcanza con una función pura en centavos con los mismos vectores de prueba que Go (`lib/dinero.ts` ya comparte vectores); si no se quiere duplicar la regla, **API chica**: `POST /api/caja/ticket/ajustes/previa` que devuelva `ajuste_centavos` y `total_nuevo_centavos` sin aplicar. Recomendación: la previa del backend.
8. [VISUAL] Sobra «Descripción (Opcional)». El backend la acepta como opcional: se deja de mandar.
9. [FUNCIÓN] Sobra el campo «PIN del Dueño» dentro del modal: pasa a la ventanita (§19), que se abre al apretar «Aplicar descuento». Nota fija «El descuento pide el PIN del Dueño.» (15 px) solo en la pestaña Descuento.
10. [FUNCIÓN] Teclado numérico de 264 px.
11. [VISUAL] Pie: «Aplicar descuento» / «Aplicar recargo» según la pestaña (60 px). Hoy «Aplicar (Enter)» + «Cancelar (Esc)».
12. [REGLA] RN-21: descuento con PIN y auditoría, recargo sin PIN. No cambia: la ventanita manda el mismo `pin` en el mismo pedido; el error de PIN vuelve a la ventanita (hoy `r.foco === 'pin'`).

API: quizá (previa del ajuste).

## 8. Movimiento — `ModalMovimientoCaja.svelte` (lienzo 860×620; app ≈ 512×339) — capturas `lado-Movimiento` y `lado-Movimiento-2`

1. [VISUAL] Tamaño y marco: 860×620.
2. [VISUAL] Título único «Movimiento de caja». Hoy «Retiro de caja» / «Ingreso a caja».
3. [FUNCIÓN] Segmentado **Retiro / Ingreso**: hoy el tipo lo fija la tecla (`R` / `Alt+I`). Igual que Ajuste: un modal con `tipoInicial`.
4. [VISUAL] Campo «Importe» grande con «$5.000» adentro. Hoy «Monto», número crudo.
5. [FUNCIÓN] «Motivo» en píldoras: **Pago de un servicio / Cambio / Otro**. Hoy «Concepto», texto libre. El backend recibe `concepto` como texto (opcional en retiro): la píldora manda su texto, sin API. Con «Otro» aparece el campo chico para escribirlo.
6. [REGLA] Las píldoras del lienzo son motivos de **retiro**. Para el ingreso el lienzo no dibuja lista y en el maestro el concepto del ingreso es obligatorio (RN-22, verificar en la validación de `POST /api/caja/movimientos`). Propuesta para Ingreso: «Cambio / Aporte del Dueño / Otro»; es texto nuevo que el Dueño tiene que aprobar (preguntar). Ninguna píldora manda un concepto vacío donde hoy es obligatorio.
7. [VISUAL] Nota «Se abre el cajón al registrarlo.» (cierta para retiro e ingreso: propuesta 0009, ADR 0019).
8. [FUNCIÓN] Teclado numérico de 264 px.
9. [VISUAL] Pie: «Retirar $5.000» / «Ingresar $5.000» con el importe en el botón. Hoy «Registrar (Enter)» + «Cancelar (Esc)».

API: no.

## 9. Proveedor — `ModalPagoProveedor.svelte` (lienzo 860×620; app ≈ 672×337)

1. [VISUAL] Tamaño y marco: 860×620.
2. [FUNCIÓN] **Un solo paso**: hoy son tres (buscar → alta → monto). El lienzo muestra el proveedor ya elegido. Queda: al abrir sin proveedor, el mismo cuerpo con la lista de búsqueda en el lugar del botón azul; al elegir, pasa a lo que dibuja el lienzo. «Cambiar» vuelve a la lista sin perder el importe.
3. [VISUAL] Proveedor elegido como botón azul de 56 px (borde 2 px `#1F4FA3`, fondo `#EEF3FC`, 17/700) con «Cambiar» adentro a la derecha (14/600), bajo el rótulo «PROVEEDOR». Hoy recuadro gris con «Cambiar» como link.
4. [VISUAL] «+ Nuevo» (secundario 56 px) al lado del proveedor. Hoy «Nuevo proveedor» en el pie.
5. [VISUAL] Campo «Importe» grande con «$45.000». Hoy «Monto», media columna, número crudo.
6. [FUNCIÓN] Campo chico «Factura del proveedor (opcional)» en lugar de «Concepto». El movimiento no tiene ese dato: se manda como `concepto` («Factura A-0003-00012345»), sin API. Si el Dueño quiere el número como dato propio (para cruzarlo con Compras, `compra.numero_comprobante`), es una columna nueva y migración: fuera de «API chica», va a `docs/ideas.md`.
7. [FUNCIÓN] Teclado numérico de 264 px (escribe en Importe, no en Factura).
8. [VISUAL] Pie: «Pagar $45.000». Hoy «Registrar (Enter)» + «Cancelar (Esc)».
9. [VISUAL] Falta en el lienzo la nota del cajón; el pago a proveedor también lo abre (ADR 0019). Agregar la misma nota de Movimiento («Se abre el cajón al registrarlo.») por coherencia; es texto cierto.

API: no.

## 10. Fondo fijo — `ModalFondoFijo.svelte` (lienzo 820×600; app ≈ 448×330)

1. [VISUAL] Tamaño y marco: 820×600.
2. [VISUAL] Título «Abrí el turno para vender» (hoy «Abrir turno», 5 usos).
3. [FUNCIÓN] Línea «El último turno cerró ayer a las 21:10.» (15 px). No se muestra hoy. El dato sale de `GET /api/caja/cierres?limite=1` (campo `cierre`), que ya existe: **verificar que responda sin turno abierto**; si pide turno, es el único cambio de backend. Formato «ayer a las / hoy a las / el 12/12 a las» con función pura. Sin cierres previos, la línea no se muestra.
4. [VISUAL] Rótulo «¿Con cuánto efectivo arranca el cajón?» (hoy «Fondo fijo»). El nombre accesible del campo cambia (specs).
5. [VISUAL] Campo grande con «$20.000» adentro; sobra el «$20.000» de abajo.
6. [FUNCIÓN] Píldoras **$10.000 / $20.000 / $30.000**; la que coincide con el campo se ve elegida. Valores fijos (constante). Si el Dueño quiere otros, a `config/` en otra tarea.
7. [FUNCIÓN] Teclado numérico de 264 px.
8. [VISUAL] Pie: «Abrir turno con $20.000». Hoy «Confirmar (Enter)» + «Cancelar (Esc)».
9. [REGLA] Riesgo del análisis §7 (F4 ronda 1 de T-PC1-09): tocar el modal no puede sacar el foco del campo. La ✕, las píldoras y el teclado van con `tabindex="-1"` y `preventDefault` en `mousedown`. Además, sin turno abierto la ✕ «Volver a la caja» deja la pantalla «Sin turno abierto» (hoy Esc hace eso): se mantiene.

API: quizá (cierres sin turno).

## 11. Declaración — `ModalDeclaracion.svelte`, `modo='declaracion'` (lienzo 860×680; app ≈ 576×250)

1. [VISUAL] Tamaño y marco: 860×680 (casi todo el alto: cuerpo con scroll si hiciera falta).
2. [VISUAL] Título «Contá el efectivo del cajón» (hoy «Declaración de caja»).
3. [FUNCIÓN] **Conteo por billete**: frase «Anotá cuántos billetes hay de cada uno.» y tabla con borde y radio 12, filas de 52 px en grilla `1fr 120px 140px`: denominación (18/600), cantidad (campo de 44 px, radio 8, 20/700 a la derecha; con foco, borde 2,5 px azul) y subtotal (18 px, `#4A4D51`). Filas: **$20.000, $10.000, $2.000, $1.000, $500, Monedas**. Hoy un solo campo «Efectivo contado».
4. [REGLA] Denominaciones: el lienzo no trae $5.000, $200 ni $100, que circulan. El arqueo tiene que poder dar el total exacto: agregar esas filas (la tabla entra: 9 filas × 52 = 468 px en un cuerpo de ≈ 480) o confirmar con el Dueño que se cuentan en «Monedas». Preguntar.
5. [FUNCIÓN] La fila «Monedas» es un **importe**, no una cantidad (lleva `$`). Subtotal = lo escrito.
6. [FUNCIÓN] Pie de la tabla «Contado $112.000» (18/700 + 32/800): suma en centavos enteros (cantidad × denominación), función pura con Vitest. El backend sigue recibiendo solo el total contado (`contado_centavos`): **sin API**; el detalle por billete no se guarda (si se quisiera guardar, es modelo nuevo: fuera de alcance).
7. [REGLA] Maestro §10 (arqueo ciego): la declaración no muestra esperado ni diferencia. El lienzo coincide; hoy, después de «Seguir», la app muestra el resumen con esperado y diferencia. En `modo='declaracion'` el flujo termina en «Declarar» sin esa pantalla, salvo que el maestro pida mostrar la diferencia después de declarar (verificar RF-20/RN-22 antes de quitarla).
8. [VISUAL] Pie: «Declarar» (negro 60 px). Hoy «Seguir (Enter)» + «Cancelar (Esc)».
9. [FUNCIÓN] Teclado: `Enter` / `↓` pasa a la fila siguiente, `↑` a la anterior; `Enter` en la última declara. Sin teclado en pantalla en este modal (el lienzo no lo dibuja y no entra).

API: no.

## 12. Cierre Z — `ModalDeclaracion.svelte`, `modo='cierre_z'` + `ResumenCierre.svelte` (lienzo 980×660; app ≈ 576×250 en el primer paso)

1. [VISUAL] Tamaño y marco: 980×660.
2. [VISUAL] Título «Cierre del turno» (hoy «Cierre Z»).
3. [FUNCIÓN] **Una sola pantalla** con el resumen. Hoy tres pasos: contado → resumen → confirmar, y la captura muestra el primero (campo «Efectivo contado»). El lienzo ya trae «Declarado $112.000»: el conteo se hace antes, con la pantalla de Declaración (§11) como primer paso de `Z`, y después esta. Flujo: `Z` → conteo por billete («Seguir») → pantalla del lienzo (`POST /api/caja/turno/cierre-z/previa`, existe) → «Cerrar turno (cierre Z)».
4. [VISUAL] Dos tarjetas a la par (`gap 16`, radio 12, fondo `#FAF9F6`, borde `#D6D3CB`, padding `16px 20px`), rótulo 13/700 mayúsculas, filas de 16 px con importe a la derecha y la última en negrita:
   - **Ventas por medio**: Efectivo, Transferencia, QR, Tarjeta, Fiado, «Total vendido · 87 ventas».
   - **Efectivo en el cajón**: Fondo fijo, Efectivo de ventas, Retiros (con «− $»), Pagos a proveedores (con «− $»), Ingresos, «Debería haber».
   Hoy `ResumenCierre` es una lista única de 14 filas (ver `app-CierreX.png`).
5. [REGLA] Decisión 4 del Dueño y RF-20: se mantienen aunque el lienzo no los dibuje la **conciliación de lotes de tarjeta**, el **aviso de tickets en espera** que pasan al turno siguiente, y las filas que hoy entran en el esperado: cobros de cuenta corriente en efectivo y devoluciones en efectivo. Sin ellas «Debería haber» no cierra con la suma que se ve. Van dentro de la tarjeta «Efectivo en el cajón» (cobros de cuenta, devoluciones) y como bloques debajo de las tarjetas (lotes, ventas por cuenta, aviso de espera), con scroll del cuerpo. Apertura, Hasta y Operador pasan a una línea chica bajo las tarjetas.
6. [VISUAL] Recuadros «Declarado $112.000» (fondo `#F4F3EF`) y «! Diferencia / Faltan $300» (fondo `#FCEFD9`, texto `#7A4200`), cifra 30/800. «Faltan / Sobran» ya sale de `textoDiferencia`. Con diferencia cero: recuadro verde «✓ Sin diferencia» (el lienzo no dibuja ese estado; usar `exito-fondo`).
7. [VISUAL] Nota «Cerrar el turno no se puede deshacer.» (15 px).
8. [REGLA] Pie: «Solo imprimir (cierre X)» (secundario) y «Cerrar turno (cierre Z)» (negro 60 px). Maestro §10: el X es arqueo ciego y por decisión 4 sigue como modal aparte (`X`). El botón del lienzo se puede dejar porque **solo imprime** (`POST /api/caja/turno/cierre-x` con `imprimir: true`, existe) y no cambia lo que el X muestra; pero esta pantalla ya muestra «Debería haber», así que el botón no agrega ceguera ni la quita. Alternativa si el Dueño prefiere no mezclar: sacar el botón. Preguntar; por defecto se deja como el lienzo.
9. [VISUAL] Sobran «Cancelar (Esc)», «Seguir (Enter)» y la línea de ayuda.
10. [VISUAL] Signo de los egresos: «− $5.000» con el menos tipográfico y espacio (formato nuevo de presentación; hoy «$0» sin signo).

API: no.

## 13. Informe — `ModalInformeVentas.svelte` (lienzo 960×660; app ≈ 896×486)

1. [VISUAL] Tamaño y marco: 960×660.
2. [VISUAL] Segmentado de 4 pestañas a todo el ancho: **Por día / Por medio / Por producto / Por rubro**. Hoy cuatro botones sueltos «Día, Medio, Producto, Rubro» con el elegido negro.
3. [FUNCIÓN] Tres cifras en recuadros (`#F4F3EF`, radio 12, rótulo 14 px + cifra 28/800): **Vendido hoy**, **Ventas**, **Ticket promedio**. Hoy «Neto · 4 tickets $23.800» arriba a la derecha. «Vendido» = neto y «Ventas» = tickets ya llegan.
4. [REGLA] «Ticket promedio» es una división con redondeo. `CLAUDE.md`: el redondeo (mitad lejos de cero) vive solo en `shared/dinero`. **API chica**: agregar `ticket_promedio_centavos` a `GET /api/informes/ventas` (`backend/internal/pos/adaptadores/http/informe.go`), calculado en el backend; con 0 tickets, 0.
5. [FUNCIÓN] **Barras horizontales** por medio: filas de 48 px en grilla `140px 1fr 110px` (nombre 16/600, barra de 20 px radio 4 con fondo `#ECEAE4` y relleno `#1F4FA3`, importe 16/700), dentro de un recuadro con borde. Hoy tabla. **CSP**: no se puede `style="width: 59%"`; usar `<progress max value>` estilado o una escala de clases fijas. Aplicar el mismo dibujo a «Por producto» y «Por rubro»; «Por día» queda como tabla (Fecha, Tickets, Ventas, Devoluciones, Neto) con el estilo de tabla del lienzo de Ventas.
6. [REGLA] Sobra el filtro «Desde / Hasta» (`FiltroPeriodo`): el lienzo solo muestra «Vendido hoy». El informe por período es requisito (el CSV y `GET /api/informes/ventas?desde&hasta` existen por eso). No se pierde: se reemplaza por las píldoras del lienzo de Ventas («Hoy / Ayer / Esta semana») arriba a la derecha del segmentado o en una fila propia, y el rótulo pasa a «Vendido hoy / ayer / esta semana». Un rango libre queda en Gestión (preguntar si alcanza).
7. [FUNCIÓN] Pie: **«Imprimir»** (secundario 56 px). No existe. **API nueva**: `POST /api/informes/ventas/imprimir` (`desde`, `hasta`, `vista`) que arme el ESC/POS con la misma `POS_IMPRESORA`, sin pulso de cajón, con golden en `testdata/escpos/`. Es lo más grande del modal.
8. [REGLA] Sobra «Descargar CSV». El CSV es una función cerrada del informe (`GET /api/informes/ventas.csv`, spec `informe-ventas`). Se conserva como segundo botón secundario del pie («Descargar CSV»), a la izquierda de «Imprimir». Desvío declarado.
9. [VISUAL] Sobran «Cerrar (Esc)» y la línea «← → cambiar vista · Esc cerrar» (las flechas siguen funcionando).

API: sí (`ticket_promedio_centavos`; imprimir el informe).

## 14. Ventas — `ModalConsultarVentas.svelte` + `ConsultarListaVentas.svelte` + `ComprobantesVenta.svelte` (lienzo 1240×592 sin pie; app ≈ 1024×706)

1. [VISUAL] Tamaño y marco: 1240×592, **sin pie**. Hoy 1024×706 con pie («Facturación pendiente», «Cerrar (Esc)»).
2. [FUNCIÓN] Buscador único de 56 px «Número o importe» (18 px, foco al abrir). Hoy «Buscar Nº de ticket» + botón «Buscar». **API**: `GET /api/ventas` filtra por `numero_ticket`, `desde`, `hasta`, `limite`; falta el filtro por importe (`total_centavos` exacto). Regla de interpretación: un texto con `$`, coma o punto es importe; un entero busca por número **y** por importe.
3. [FUNCIÓN] Píldoras **Hoy / Ayer / Esta semana** en lugar de «Desde / Hasta» (`FiltroPeriodo`). Las fechas las calcula el frontend en hora de Buenos Aires y usa los `desde` / `hasta` que ya existen. Se pierde el rango libre (preguntar si alcanza con Gestión).
4. [FUNCIÓN] Tabla con cabecera 13/700 mayúsculas y filas de 52 px en grilla `64px 64px 1fr 100px 150px`: **Nº** («0087», 4 dígitos), **Hora**, **Medio** («Efectivo», «Efectivo y QR»), **Total** (a la derecha), **Factura** (insignia). Hoy tarjetas «Ticket #4 / fecha y hora / Confirmada / $8.800». **API**: `VentaResumen` (`backend/internal/pos/adaptadores/http/devoluciones.go`, listado de `GET /api/ventas`) no trae medios ni estado fiscal. Faltan `medios: string[]` y `factura: 'SIN' | 'FACTURADA' | 'EN_TRAMITE' | 'REINTENTANDO' | 'RECHAZADA'` (derivado de los comprobantes de la venta).
5. [VISUAL] Fila elegida: fondo `#EEF3FC` + barra azul de 4 px a la izquierda (`inset 4px 0 0`). Hoy amarilla.
6. [VISUAL] Insignias (padding `4px 10px`, radio 8, 14/700): «✓ Facturada» verde, «… En trámite» azul (`info`), «! Reintentando» ámbar, «Sin factura» gris. Siempre ícono + texto.
7. [REGLA] El estado de la venta (hoy insignia «Confirmada», y existen «Devuelta», «Devolución parcial») no está en el lienzo. Una venta devuelta o anulada tiene que distinguirse (no se puede devolver dos veces): se muestra como insignia extra en la columna Medio o tachando el total, solo cuando no es «Confirmada». El comprobante rechazado o con incidente (ADR 0039, 0045) necesita su insignia roja «✕ Rechazada», que el lienzo no dibuja.
8. [VISUAL] Panel derecho de **340 px** (fondo `#FAF9F6`, borde, radio 12, padding 16): «Venta 0086» (20/700) y total (24/800), «3 artículos», insignia «✓ Factura C 0001-00000412», lista de ítems «Yerba Playadito 1 kg · $4.500» (15 px), y abajo tres botones de 56 px a lo ancho. Hoy panel ancho con «Ticket #4», fecha, «Confirmada», recuadro Total venta / Remanente / Pagos, Teléfono y el bloque Facturas.
9. [FUNCIÓN] Ítems de la venta en el panel: `GET /api/ventas/{id}` ya los trae (hoy solo se muestran en la devolución).
10. [VISUAL] Botón «Reimprimir ticket y factura» (hoy «Reimprimir (P)» arriba a la derecha). Mismo `POST /api/ventas/{id}/reimprimir`.
11. [FUNCIÓN] Botón «Devolver productos»: abre la ventana de Devolución (§15). Hoy la devolución es un panel del mismo modal.
12. [FUNCIÓN] Botón **«Anular venta»** (borde `#E3A39E`, texto `#A4231C`). Hoy es la casilla «Devolución total (anular venta)» dentro de la devolución. Abre la misma ventana de Devolución con todo al máximo (o directo la ventanita de PIN con el resumen): mismo `POST /api/ventas/{id}/devoluciones`, mismas reglas.
13. [REGLA] Sobran en el lienzo, pero son requisitos cerrados y se conservan dentro del panel (con scroll), debajo de los ítems: el bloque de **entrega de la factura** (RF-55, ADR 0043: «Imprimir factura», teléfono / «Sin teléfono», «No la quiere»), **reintentar factura** y **«Hacer nota de crédito»** (ADR 0044, 0045), una fila por comprobante en ventas mixtas (RN-04), y «Remanente» cuando hubo devoluciones. Se compactan al estilo del lienzo (insignia por comprobante + botones secundarios de 48 px).
14. [REGLA] «Facturación pendiente» (acceso del pie) no está en el lienzo y el modal no tiene pie. No se pierde el acceso (ADR 0045, contingencia): pasa a un link chico en la cabecera del panel o en la fila de píldoras, a la derecha.
15. [VISUAL] Sobran «Cerrar (Esc)» y «Esc cerrar».
16. [VISUAL] `ModalConsultarVentas.svelte` tiene 907 líneas: partirlo en presentación (`consultar/TablaVentas`, `consultar/PanelVenta`) sin mover lógica.

API: sí (`medios` y `factura` en el listado; filtro por importe).

## 15. Devolución — hoy panel `panel-devolucion` dentro de `ModalConsultarVentas` (lienzo 900×620, ventana propia)

1. [FUNCIÓN] **Ventana propia** (nuevo `ModalDevolucion.svelte`, 900×620) con título «Devolver de la venta 0086». Hoy «Registrar devolución» dentro del panel derecho de Ventas. Al cerrar con ✕ vuelve a Ventas con la misma venta elegida.
2. [VISUAL] Frase «Elegí cuántas unidades vuelven de cada producto.» (16 px).
3. [VISUAL] Filas de 64 px en grilla `1fr 176px 110px` dentro de un recuadro con borde: nombre (17 px) con «Compró 1 · $4.500» debajo (14 px), control de cantidad y subtotal a la derecha (17/700, vacío si es 0). Hoy tabla Ítem / Disp. / Valor / Devolver.
4. [FUNCIÓN] Control **− / +** (botones de 48×48, radio 10) con la cantidad en el medio (56 px, 20/800). Hoy un `input` numérico. Topes: no baja de 0 ni pasa de lo disponible (comprado − ya devuelto); el rótulo dice «Compró 1» pero el tope es «Disp.» (cuando ya hubo devoluciones: «Compró 2 · quedan 1»). Función pura con Vitest. Pesables: el − / + no sirve para milésimas; para un pesable el control es «Devolver todo / nada» o un campo (preguntar; por defecto, todo o nada).
5. [VISUAL] El lienzo pinta todas las filas con fondo `#EEF3FC`; parece un descuido del generador. Usar ese fondo solo en las filas con cantidad > 0.
6. [REGLA] Resumen «Se devuelven **$4.500 por QR** a la cuenta del cliente.» Decisión 1 y análisis §4.17: el sistema **no reintegra solo** un pago digital (la devolución no llama a Mercado Pago). Texto en su lugar: «Se devuelven $4.500. La venta se cobró por QR: devolvé la plata al cliente a mano.» (redacción a aprobar), o «en efectivo» cuando corresponde.
7. [REGLA] «Sale la **Nota de Crédito C** por $4.500 contra la factura 0001-00000412.» ADR 0044: con varios comprobantes hay que **elegir contra qué factura** va la NC (`nc-eleccion-*`, «Sin nota de crédito») y hay casos que bloquean (factura en trámite o rechazada, NC pendiente, falta el PV). Con una sola factura posible, la frase del lienzo tal cual; con varias, la elección por píldoras dentro del mismo recuadro; con bloqueo, recuadro de aviso y botón deshabilitado.
8. [REGLA] Sobra el campo «Motivo». La devolución lo manda al backend (`motivo` en `POST /api/ventas/{id}/devoluciones`) y queda en la auditoría (RN-21). Si es obligatorio, se conserva como píldoras al estilo de Cancelar («Producto fallado / Se arrepintió / Otro», texto a aprobar) o como campo chico; verificar la validación antes de quitarlo.
9. [FUNCIÓN] Sobra el campo «PIN del Dueño»: pasa a la ventanita (§19). Pie: «Devolver $4.500 · PIN» (negro 60 px) con el importe; hoy «Confirmar devolución».
10. [VISUAL] Sobra la casilla «Devolución total (anular venta)»: es el botón «Anular venta» de Ventas (§14.12).

API: no (usa `GET /api/ventas/{id}` y `POST /api/ventas/{id}/devoluciones`).

## 16. Precio — `ModalConsultor.svelte` (lienzo 760×432 sin pie; app ≈ 512×453)

1. [VISUAL] Tamaño y marco: 760×432, **sin pie**. Sobran «Cerrar (Esc)» y «Consultar (Enter)» (Enter sigue consultando).
2. [VISUAL] Sobra el subtítulo «Escaneá o escribí el código. No se suma al ticket.»: la frase «No se suma al ticket.» va dentro del recuadro.
3. [FUNCIÓN] Campo «Código o nombre» (56 px, 24/400). Hoy «Código» y solo busca por código (`GET /api/caja/consultor/{codigo}`). Por nombre: `GET /api/caja/busqueda` existe pero **responde 409 `sin_turno` sin turno abierto**, y el consultor funciona sin turno. Opciones: (a) el consultor por nombre solo con turno abierto; (b) **API chica**: que el consultor acepte texto (`GET /api/caja/consultor?q=`) y devuelva una lista corta. Con varios resultados hace falta una lista para elegir, que el lienzo no dibuja (filas como las de Cliente). Recomendación: (b).
4. [VISUAL] Recuadro de resultado centrado (fondo `#F4F3EF`, radio 14, ocupa el resto): nombre 22/700, precio **64/800** (`letter-spacing -0.02em`), «No se suma al ticket.» 15 px. Hoy alineado a la izquierda con precio de 28 px.
5. [REGLA] Sobra «Almacén · General · 7793704000928» (rubro, categoría, código). Se puede sacar. Pero para un **pesable** el precio es por kilo (RN-06) y para un pack hay precio por unidad: debajo del precio grande va la unidad («el kilo» / «$1.200 los 100 g» / «pack ×6»). Mostrar «$12.000» a secas para un jamón engaña.
6. [REGLA] RN-15: el consultor es un modal con campo de código (tipo `consultor`: la lectura llena el campo y consulta). Se mantiene; el texto seleccionado tras consultar (se ve en la captura) también, para que la lectura siguiente lo reemplace.
7. [VISUAL] Estado vacío y «no existe»: el lienzo no los dibuja. Recuadro con texto gris («Escaneá o escribí un producto») y recuadro de error con ícono.

API: quizá (consultor por nombre).

## 17. Etiquetas — `ModalEtiquetas.svelte` + `productos/ColaEtiquetas.svelte` (lienzo 820×560; app ≈ 768×546)

1. [VISUAL] Tamaño y marco: 820×560.
2. [VISUAL] Título «Etiquetas pendientes» (hoy «Etiquetas»).
3. [VISUAL] Frase «Productos con precio nuevo. Elegí cuáles imprimir para la góndola.» (16 px). Hoy «Escaneá un producto para sumarlo. Con el campo vacío: Enter imprime las tildadas, Supr descarta.»
4. [REGLA] Sobra el bloque «Agregar producto» (campo de código + «Agregar»). RN-15 nombra este modal entre los que tienen campo de código (la lectura llena el campo) y agregar a mano es parte de RF-15 (motivo «Agregada a mano», visible en la captura). Se conserva como un campo chico de 56 px arriba de la lista («Sumar un producto: escaneá o escribí el código»), con el estilo del lienzo. Desvío declarado.
5. [VISUAL] Filas de 60 px con borde inferior: casilla de 24 px (`accent-color` tinta), nombre 17 px, precio anterior tachado (14 px, `#4A4D51`) y precio nuevo (18/700, columna de 100 px a la derecha). Hoy filas de ≈ 44 px con casilla chica, nombre, motivo «Agregada a mano» y botón «Descartar» por fila.
6. [FUNCIÓN] **Precio anterior tachado y precio nuevo**: `Etiqueta` (`GET /api/etiquetas`, `backend/internal/catalogo/adaptadores/http/etiquetas.go`) trae solo `nombre`, `motivo`, `estado`. **API**: agregar `precio_centavos` y `precio_anterior_centavos` (nulo si la etiqueta se agregó a mano o no hubo cambio; sale del historial de precios del producto). Pesables: el nombre lleva «(por kilo)».
7. [VISUAL] Sobra el motivo «Agregada a mano» por fila; sin precio anterior, simplemente no hay tachado.
8. [FUNCIÓN] Pie: «Quitar de la lista» (secundario) actúa sobre **las tildadas**; hoy «Descartar» es por fila. Usa `POST /api/etiquetas/{id}/descartar` por cada una (existe). «Imprimir 3 etiquetas» (negro 60 px, con la cuenta; singular «Imprimir 1 etiqueta») en lugar de «Imprimir tildadas (5)».
9. [REGLA] `ColaEtiquetas` es compartido con `views/Productos.svelte` (Gestión, fuera de esta tarea): el estilo nuevo entra por prop `variante="caja"` y Productos queda idéntico (captura de Gestión como guarda).
10. [VISUAL] Estado de falla de impresión (la etiqueta queda pendiente, ADR 0021): el lienzo no lo dibuja; recuadro de aviso ámbar sobre la lista.
11. [VISUAL] Sobra «Cerrar (Esc)».

API: sí (precios en la cola de etiquetas).

## 18. Ayuda — `ModalAyuda.svelte` (lienzo 1240×612 sin pie; app ≈ 768×736 con scroll)

1. [VISUAL] Tamaño y marco: 1240×612, sin pie y **sin scroll**. Hoy 768 de ancho y una lista larga que se corta.
2. [VISUAL] Título «Teclas de la caja» (hoy «Ayuda de teclas», 7 usos). Sobra «H o Esc para cerrar» (H y Esc siguen cerrando).
3. [VISUAL] Frase «Son atajos: todo se puede hacer tocando la pantalla. Mantené Alt para verlas sobre cada botón. F6 y P hacen una cosa en la caja y otra dentro del cobro.» (15 px).
4. [FUNCIÓN] **Cuatro columnas por tema** (`gap 24`): **Venta**, **Cobro y panel**, **Turno y dinero**, **Otros**. Hoy agrupada **por modo** (Teclas fijas, Caja (Escaneo), Búsqueda, Dentro del cobro, En todas las pantallas…) leyendo `config/atajos.json`. Falta la clasificación por tema.
5. [REGLA] RN-15 y `CLAUDE.md`: el mapa de atajos vive en `config/atajos.json` y la ayuda no se escribe a mano. La clasificación va como campo nuevo `tema` en cada atajo de `config/atajos.json` (dato de presentación; no cambia teclas) y viaja por `GET /api/caja/teclado`. Es un cambio de configuración, no del maestro; si el maestro §5 fija el formato del archivo, hace falta propuesta. Verificar.
6. [VISUAL] Fila de 32 px: descripción a la izquierda (15 px), `<kbd>` a la derecha (monoespaciada 13/600, padding `2px 7px`, radio 5, borde `#C9C5BB` con borde inferior de 2 px). Hoy `<kbd>` a la izquierda y descripción a la derecha, con línea divisoria negra.
7. [REGLA] Las descripciones del lienzo son más cortas («Cliente», «Factura», «Justo») que las de hoy («Buscar / asignar cliente», «Alternar Ticket ↔ Factura»). Salen de `config/atajos.json`: o se agrega un campo `corto`, o se acortan las descripciones del archivo. Y el lienzo trae teclas que hay que cotejar con el mapa real antes de dibujarlas («Reimprimir cierres F6», «Pestañas del panel Alt+1…5», «Buscar por código A»); manda el archivo, no el lienzo.
8. [REGLA] Sobran en el lienzo las «teclas fijas» (`N*` multiplicador, `01…09 + Enter`, `Enter`, `Esc`, `, .`, `↑ ↓` y `0…9` del cobro). Son parte del mapa (maestro §5) y la ayuda las tiene que mostrar: van en la columna «Venta» (`N*`, genéricos) y «Cobro y panel» (resto), o en una quinta franja chica abajo. Con 4 columnas de ≈ 13 filas hay lugar (el cuerpo tiene ≈ 440 px = 13 filas de 32).
9. [VISUAL] Teclas de etapas posteriores en gris con la etapa: «Cambiar usuario · PC-4», «Stock · PC-6» (texto `tinta-3`, `<kbd>` atenuado). Hoy van en grupos aparte «reservadas / bloqueadas / eliminadas». `CLAUDE.md`: «las teclas de etapas posteriores se muestran deshabilitadas en la ayuda `H`»: coincide.

API: sí, chica (campo `tema` y, si se quiere, `corto` en `config/atajos.json` y en `GET /api/caja/teclado`).

## 19. PIN — sin componente en la caja (lienzo 440×640) — captura `lado-PIN`

Hoy el PIN es un campo `type="password"` dentro de Ajuste (descuento), Abrir cajón, Devolución y la devolución de Seña/Envase.

1. [FUNCIÓN] **Ventanita aparte** de 440×640 (nuevo `components/marco/VentanaPin.svelte`), encima del modal que la pide (velo propio, `z` mayor), que se abre al apretar el botón de confirmar. Título «PIN del Dueño», ✕.
2. [FUNCIÓN] Texto centrado en dos renglones: «Para hacer un» (15 px, `#4A4D51`) / «**descuento al ticket**» (20/700). Un texto por acción: «Para abrir el cajón», «Para devolver $4.500», «Para devolver la seña». Textos nuevos a aprobar.
3. [REGLA] **Cuatro puntos** de progreso (20 px, llenos `#1B1D1F`, vacíos con borde 2 px `#8C8B87`). El PIN admite **de 4 a 8 dígitos** (`shared/usuarios/pin.go`, `ValidarFormatoPIN`; ADR 0006). Cuatro puntos fijos revelan un largo falso y no alcanzan. En su lugar: un punto lleno por dígito escrito, sin puntos vacíos (o 4 vacíos de guía que se extienden hasta 8), y **nada se envía solo** al llegar a 4: se confirma con «Aceptar» o `Enter`.
4. [FUNCIÓN] Teclado de 12 teclas que llena el cuerpo (grilla 3×4, `gap 8`, tecla radio 12, 28/700), orden **`1 2 3 / 4 5 6 / 7 8 9 / (vacía) 0 ⌫`**: distinto del teclado de importes (`7 8 9…` con `00`). `lib/tecladoNumerico.ts` necesita una segunda lista (`TECLAS_PIN`) y la tecla vacía no se dibuja como botón.
5. [VISUAL] Pie: «Aceptar» a todo el ancho (negro 60 px).
6. [REGLA] RN-21 y skill de seguridad: sin eco del PIN, sin autocompletar, nada en logs ni en el DOM como texto. Debajo de los puntos sigue habiendo un `input type="password" inputmode="numeric" autocomplete="off"` real (invisible pero enfocado, con `aria-label="PIN del Dueño"`), así el teclado físico y `getByLabel('PIN del Dueño')` de las specs siguen andando. Mismo pedido y misma auditoría que hoy: la ventanita solo junta el PIN y llama al `onConfirmar` del modal.
7. [FUNCIÓN] Errores: PIN incorrecto → mensaje rojo bajo los puntos, se borra lo escrito y la ventanita queda abierta (hoy `r.foco === 'pin'`); error de otro campo → se cierra y vuelve al modal con el foco donde corresponde. ✕ o `Esc` cierran solo la ventanita. Bloqueo por intentos, si existe, se muestra acá.
8. [REGLA] RN-15: una lectura del lector dentro de la ventanita se ignora con sonido de error (tipo `ignorar` en `lib/modalesCaja.ts`); no puede escribir dígitos en el PIN. La guarda de ráfaga tiene que cubrir el `input` invisible.
9. [VISUAL] `cobro/CobroPin.svelte` (fiado sobre el límite, ya cerrado en T-DIS-03/05) queda como está; unificarlo con `VentanaPin` es otra tarea (anotar en `docs/ideas.md`).

API: no.

---

## 20. Modales sin par en el lienzo: cómo aplicarles el marco común

### 20.1 Cierre X — `ModalCierreX.svelte` (`app-CierreX.png`; hoy ≈ 576×736, se corta)

- Marco: mismo tamaño que el Z (**980×660**), título «Cierre X», ✕, pie con «Imprimir» (negro 60 px). Sin «Cerrar (Esc)» ni línea de ayuda.
- Cuerpo: las dos tarjetas del Z con `ResumenCierre` (variante `ciego`): **Ventas por medio** igual que el Z; **Movimientos del turno** con Fondo fijo, Cobros de cuenta, Ingresos, Retiros, Pagos a proveedores, Devoluciones en efectivo.
- [REGLA] Maestro §10 y decisión 4: arqueo ciego. **No** lleva «Debería haber», «Declarado» ni «Diferencia». Hoy el X lista «Fondo fijo» y «Ventas en efectivo» por separado (se ven en la captura), que es lo de hoy y se mantiene; lo que no puede aparecer es la suma.
- Debajo de las tarjetas, como bloques con scroll: Ventas por cuenta, Lotes de tarjeta y la línea Apertura / Hasta / Operador.
- Nota al pie del cuerpo: «No cierra el turno.»

### 20.2 Reimprimir cierre — `ModalReimprimirCierre.svelte` (`app-ReimprimirCierre.png`; hoy ≈ 576×242)

- Marco tipo Espera (**780×520**), título «Reimprimir cierre», ✕.
- Lista con filas de 80 px como las de Espera: título = fecha y hora del cierre (18/700), detalle «Abrió 10:59 · Diferencia: faltan $300» (14 px; la diferencia con insignia ámbar o verde), y botón **«Reimprimir»** por fila (negro 56 px). `Enter` reimprime la fila con foco, `↑ ↓` mueven.
- Estado vacío: recuadro `#F4F3EF` centrado «Todavía no hay cierres.» Sin pie (592 − 88: el modal baja a 432 px) o pie vacío; recomendación: sin pie.
- Sobran «Cerrar (Esc)», «Reimprimir (Enter)» y la línea de ayuda.

### 20.3 Abrir cajón — `ModalAbrirCajon.svelte` (`app-AbrirCajon.png`; hoy ≈ 448×246)

- Con la decisión 3 este modal **desaparece como formulario**: `G` abre directo la `VentanaPin` (440×640) con el texto «Para abrir el cajón» y «Aceptar». Mismo `POST /api/caja/cajon/abrir`, misma auditoría `CAJON_ABIERTO` (RN-21).
- `ModalAbrirCajon.svelte` queda como envoltorio fino de `VentanaPin` (conserva testid y manejo de errores) o se borra y `CajaPC.svelte` monta `VentanaPin`; lo que dé menos código.
- Mensaje de resultado (cajón abierto / impresora sin respuesta) sigue saliendo en los avisos de la caja.

### 20.4 Seña / Envase — `ModalSenaEnvase.svelte` (`app-SenaEnvase.png`; hoy ≈ 512×434)

- Marco tipo Movimiento (**860×620**), título «Seña o envase».
- Segmentado **Agregar / Devolver** (hoy son modos del mismo componente) y, debajo, píldoras **Seña / Envase** en lugar del `<select>` «Tipo» (las specs usan `selectOption`: cambian a clic en píldora).
- Columna izquierda: campo grande «Importe» (72 px, con `$`), «Cantidad» como control − / + de 48 px (igual que Devolución) con el 1 por defecto, y «Descripción (opcional)» en campo chico de 56 px. Columna derecha: teclado numérico de 264 px.
- Pie: «Agregar seña de $2.000» / «Devolver $2.000 · PIN» (negro 60 px). En Devolver, el PIN sale a la `VentanaPin` («Para devolver la seña»), con `POST /api/caja/senas-envases/devolucion` como hoy.
- Nota en Devolver: «Se abre el cajón al registrarlo.» solo si es cierto (verificar; si no abre, no va).
- RN-15: tipo `ignorar`, sin cambios.

---

## 21. Tabla resumen

| Modal | [VISUAL] | [FUNCIÓN] | [REGLA] | API | Tamaño |
| :--- | ---: | ---: | ---: | :--- | :---: |
| Marco común (tanda 0) | 7 | 3 | 0 | no | L |
| 1. Pesable | 6 | 3 | 1 | no | M |
| 2. Genérico | 4 | 2 | 1 | no | S |
| 3. Producto rápido | 8 | 1 | 2 | quizá: `rubro_id` en `POST /api/caja/ticket/producto-rapido` | M |
| 4. Cliente | 9 | 2 | 1 | no (`POST /api/clientes` y búsqueda por teléfono ya están) | M |
| 5. Espera | 7 | 2 | 0 | no | S |
| 6. Cancelar | 4 | 2 | 1 | no | S |
| 7. Ajuste | 6 | 3 | 3 | quizá: `POST /api/caja/ticket/ajustes/previa` | L |
| 8. Movimiento | 5 | 3 | 1 | no | M |
| 9. Proveedor | 6 | 3 | 0 | no | M |
| 10. Fondo fijo | 5 | 3 | 1 | quizá: `GET /api/caja/cierres` sin turno | S |
| 11. Declaración | 3 | 4 | 2 | no | M |
| 12. Cierre Z | 7 | 1 | 2 | no | L |
| 13. Informe | 3 | 3 | 3 | **sí**: `ticket_promedio_centavos`; `POST /api/informes/ventas/imprimir` | L |
| 14. Ventas | 7 | 6 | 3 | **sí**: `medios` y `factura` en `GET /api/ventas`; filtro por importe | L |
| 15. Devolución | 4 | 3 | 3 | no | L |
| 16. Precio | 4 | 1 | 2 | quizá: consultor por nombre (`GET /api/caja/consultor?q=`) | S |
| 17. Etiquetas | 7 | 2 | 2 | **sí**: `precio_centavos` y `precio_anterior_centavos` en `GET /api/etiquetas` | M |
| 18. Ayuda | 5 | 1 | 3 | **sí, chica**: `tema` (y `corto`) en `config/atajos.json` y `GET /api/caja/teclado` | M |
| 19. PIN | 2 | 4 | 3 | no | M |
| 20.1 Cierre X | marco | — | 1 | no | S |
| 20.2 Reimprimir cierre | marco | — | 0 | no | S |
| 20.3 Abrir cajón | marco | 1 (pasa a `VentanaPin`) | 0 | no | S |
| 20.4 Seña / Envase | marco | 2 (teclado, PIN aparte) | 0 | no | M |

Totales de los 19 con par: 102 [VISUAL], 49 [FUNCIÓN], 34 [REGLA]. API segura en 4 modales (Informe, Ventas, Etiquetas, Ayuda) y a confirmar en 5 (Producto rápido, Ajuste, Fondo fijo, Precio, y el motivo de la devolución).

**Preguntas para el Dueño que salen del relevamiento** (no bloquean la tanda 0):
1. Denominaciones de la declaración: ¿se agregan $5.000, $200 y $100?
2. Motivos de Ingreso y de Devolución (textos de las píldoras).
3. ¿Píldora de motivo preelegida en Cancelar y Movimiento, o hay que elegir?
4. Rango de fechas libre en Informe y Ventas: ¿alcanza con Hoy / Ayer / Esta semana?
5. «Solo imprimir (cierre X)» dentro del Z: ¿se deja como el lienzo?
6. Orden de la lista de clientes (deudores primero o alfabético).
7. Devolución de pesables: ¿todo o nada?
8. Textos de la ventanita de PIN por acción y el texto que reemplaza «a la cuenta del cliente».

---

## 22. Propuesta de carriles

**Tanda 0, en serie, antes de repartir** (toca lo compartido para que después nadie lo toque):

- `components/marco/MarcoModal.svelte` (nuevo), `cobro/MarcoCobro.svelte` (envoltorio), `app.css` (clases y regla de foco).
- `components/marco/TecladoNumerico.svelte`, `Segmentado.svelte`, `Pildoras.svelte`, `CampoGrande.svelte`, `VentanaPin.svelte` (nuevos); `lib/tecladoNumerico.ts` (+ `TECLAS_PIN`).
- `lib/modalesCaja.ts` (tipos de los modales nuevos: `VentanaPin`, `ModalDevolucion`) y `teclado/caja.ts` si hace falta registrar la ventanita.
- **`views/CajaPC.svelte`**: todo lo que cambia el montaje se hace acá de una vez: Ajuste y Movimiento con `tipoInicial` en lugar de `{#key}` por tecla, `G` → `VentanaPin`, montaje de `ModalDevolucion`, props nuevas (ticket para Cancelar y Espera). Después de la tanda 0, **ningún carril edita `CajaPC.svelte`**: si un carril necesita otra prop, la pide al integrador.
- **`e2e/ayudas.ts`**: constantes de nombres de botones y títulos nuevos (todos los del lienzo, de una vez) y el ayudante `ingresarPin(page, pin)` para la ventanita. Después, solo lectura para los carriles.
- `e2e/modales-diseno.spec.ts` (nuevo): un `describe` por carril, cada carril edita solo el suyo; mejor aún, un archivo por carril (`modales-diseno-a.spec.ts`…).

**Carriles en paralelo (worktrees), sin archivos en común:**

| Carril | Modales | Archivos que toca | Specs propias |
| :--- | :--- | :--- | :--- |
| **A. Venta en curso** (M) | Pesable, Genérico, Producto rápido, Cliente, Espera, Cancelar | `ModalPesable`, `ModalGenericoImporte`, `ModalProductoRapido`, `ModalAsignarCliente`, `ModalEspera`, `ModalCancelarTicket`; `lib/espera.ts`, `lib/clientesApi.ts`; nuevos `lib/iniciales.ts`, `lib/atajosValores.ts`; backend solo si entra `rubro_id` (`pos/adaptadores/http` del alta rápida) | `caja-pesables`, `caja-balanza`, `caja-busqueda`, `caja-clientes`, `caja-espera`, `caja-ticket`, `caracterizacion-lectura`, `modales-diseno-a` |
| **B. Dinero y PIN** (M-L) | Ajuste, Movimiento, Proveedor, Fondo fijo, Abrir cajón, Seña/Envase | `ModalAjuste`, `ModalMovimientoCaja`, `ModalPagoProveedor`, `ModalFondoFijo`, `ModalAbrirCajon`, `ModalSenaEnvase`; `lib/cajaApi.ts` **solo** las funciones de movimientos; backend si entra la previa del ajuste (`pos/adaptadores/http/ticket.go`) y cierres sin turno | `caja-apertura`, `compras`, `caja-diseno-estados`, `ajustes-devoluciones` (dueño del archivo), `modales-diseno-b` |
| **C. Cierres e informe** (L) | Declaración, Cierre Z, Cierre X, Reimprimir cierre, Informe | `ModalDeclaracion`, `ModalCierreX`, `ModalReimprimirCierre`, `ModalInformeVentas`, **`ResumenCierre.svelte`**, **`FiltroPeriodo.svelte`** (o su reemplazo `PildorasPeriodo`), `lib/cierre.ts`, `lib/informesApi.ts`; nuevo `lib/conteoBilletes.ts`; backend `pos/adaptadores/http/informe.go` + servicio de impresión del informe + golden en `testdata/escpos/` | `caja-cierre` (dueño), `informe-ventas`, `offline`, `modales-diseno-c` |
| **D. Consultas y ayuda** (L) | Ventas, Devolución, Precio, Etiquetas, Ayuda | `ModalConsultarVentas`, `ConsultarListaVentas`, `ComprobantesVenta`, nuevo `ModalDevolucion` y `components/consultar/*`, `ModalConsultor`, `ModalEtiquetas`, **`productos/ColaEtiquetas.svelte`** (prop `variante`), `ModalAyuda`, `lib/devolucionesApi.ts`, `lib/devolucionForm.ts`, `lib/etiquetasApi.ts`, **`config/atajos.json`**; backend `pos/adaptadores/http/devoluciones.go` (listado y filtro), `catalogo/adaptadores/http/etiquetas.go`, consultor por nombre | `consultar-ventas`, `consultar-ventas-factura`, `nota-credito`, `caracterizacion-devolucion-errores`, `facturacion-pendiente`, `productos-etiquetas`, `caracterizacion-atajos`, `teclas`, `modales-diseno-d` |

**Cuidados con lo compartido:**

- `FiltroPeriodo.svelte` lo usan Informe (C) y Ventas (D). El lienzo lo saca de los dos. C es el dueño: crea `components/marco/PildorasPeriodo.svelte` **en la tanda 0** (así C y D lo importan sin tocarlo) y `FiltroPeriodo` se borra al final, cuando ya nadie lo importa (lo hace el integrador).
- `ResumenCierre.svelte` lo usan X y Z: los dos van en C.
- `ColaEtiquetas.svelte` lo usa Productos (Gestión): solo D, por prop, con la captura de Gestión idéntica.
- `teclado/caja.ts` y `lib/modalesCaja.ts`: solo tanda 0. Si un carril descubre que falta un caso, lo anota y lo aplica el integrador.
- `views/CajaPC.svelte` y `e2e/ayudas.ts`: solo tanda 0 (ver arriba).
- `lib/cajaApi.ts` lo leen B y C (movimientos y cierres en el mismo archivo): B toca solo movimientos y C solo cierres; si se pisan, se parte en la tanda 0 (`lib/movimientosApi.ts`, `lib/cierresApi.ts`).
- Specs compartidas entre carriles: `ajustes-devoluciones.spec.ts` (ajustes y seña son de B; las devoluciones que rompa D las arregla B al integrar D), `caja-cierre` (retiros de B; dueño C), `caja-modos`, `caja-cobro`, `caracterizacion-modales`, `caracterizacion-rafaga`, `caracterizacion-latencia`: **no las edita ningún carril**; corren en la integración y las ajusta el integrador con las constantes de `e2e/ayudas.ts`.
- Migraciones, ADR y propuestas: números con `scripts/agentes/reservar.py`. No se espera ninguna migración (todo lo pedido sale de datos que ya existen); si el número de factura del proveedor o el detalle por billete se quisieran guardar, es otra tarea.
- Orden de integración sugerido: A → B → C → D (D es el más grande y el que más specs comparte); `make test-e2e` completo al final y `make capturas-diseno` para rehacer el lado a lado.
