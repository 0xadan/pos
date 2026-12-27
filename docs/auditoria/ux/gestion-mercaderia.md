# Evaluación de uso: lo que el Dueño hace con la mercadería (2026-12-26)

Área `gestion-mercaderia`: **Productos, Ofertas, Etiquetas y carteles, Compras**. Persona: el Dueño, sentado, con mouse y teclado.

**Cómo se hizo.** Backend propio en `127.0.0.1:7421`, compilado con `-tags e2e` desde una copia del árbol fuera del repo, datos temporales y todo falso (Mercado Pago, ARCA, códigos, Drive, IA, impresora). Playwright a 1920×1080, y las pantallas clave repetidas a 1366×768. El catálogo se cargó importando `testdata/starpos/ARTICULOS1.csv` por la pantalla (1.899 productos), así las listas se vieron llenas. No se abrió el lienzo. No se corrieron las suites. Al terminar se cerró el proceso propio por PID y los puertos 7421 y 7422 quedaron libres. Capturas en `capturas/gestion-mercaderia/` (ninguna muestra el PIN).

## Veredicto

- **¿Es tosca?** En general no: alta con código, compra a mano, aumento masivo, grupos, etiquetas y pedidos se hacen en pocos pasos y sin ventanas de más. Hay **tres lugares toscos de verdad**: cargar el costo en la ficha (rompe el margen y traba el guardado, o cambia el precio solo), la boleta leída con IA (hay que volver a tipear cantidad y costo de cada renglón) y el stock (tres niveles en tres pantallas para empezar a contar un producto).
- **¿Es redundante?** Poco. Lo que se repite es chico: «Vigentes» dos veces en Ofertas, la pregunta de la IA dos veces al importar, el aviso de costo en el renglón y en una franja, dos botones de cartel con distinto nombre.
- **¿Estorba a la vista?** Dos cosas: el cartel verde «guardado» que **empuja toda la ficha para abajo y no se va** (a los 10 s seguía), y los errores que salen arriba, de a uno, lejos del campo. Además hay avisos en naranja o rojo para cosas que no son problema («Cambió hoy» en los 1.899 productos recién importados, «Pendiente: oferta nueva», «0 ⚠»).
- **Teclado:** las búsquedas con más de un resultado no se pueden elegir con Enter ni con flecha; hay que ir con el mouse. Es lo que más se nota usando.
- **1366×768:** todo entra sin barra horizontal, pero la ficha del producto queda con la mitad abajo (hay que bajar para ver stock, historial y ventas) y los botones del encabezado de Productos pasan a un segundo renglón.

## Tareas

Conteo: «pasos» son acciones de la persona (un clic, un dato tipeado, un Enter). «Ventanas» son ventanas que se abren arriba de la pantalla.

### 1. Alta de un producto (con código y sin código)

```mermaid
flowchart TD
  A[Productos] -->|clic Producto nuevo| B[Ficha vacía, foco en Código]
  B -->|escanea| C{¿Lo conoce la fuente?}
  C -->|sí| D[Completa nombre y marca, muestra foto sugerida, foco en Precio]
  C -->|no| E[Escribe nombre a mano]
  D --> F[Tipea precio]
  E --> F
  F -->|Enter| G{¿Eligió categoría?}
  G -->|no| H[Cartel rojo arriba: Falta la categoría. Foco sigue en Precio]
  H -->|mouse a Categoría| I[Elige categoría]
  I --> J[Guardar]
  G -->|sí| J
  J --> K[Ficha guardada + cartel verde arriba]
```

- **Con código:** 5 pasos (Producto nuevo, escaneo, precio, categoría, Enter), 0 ventanas. **Sin código:** 6 pasos (hay que hacer clic en Nombre porque el foco arranca en Código).
- Muy bien: el foco arranca en el código, la fuente completa nombre y marca y el foco salta solo al precio (`01b-alta-con-codigo.png`). La vista de la etiqueta se arma mientras se escribe.
- **Dice que alcanza con nombre y precio, pero la categoría también es obligatoria.** El subtítulo es «Completá el nombre y el precio para guardarlo»; al guardar sale «Falta la categoría.» arriba, el campo no se marca y el foco queda en Precio (`01e-alta-enter-en-precio.png`). Ningún campo obligatorio está marcado.
- El cartel de error entra arriba y corre todo el formulario 70 px: Vencimiento se va de la pantalla.
- La fuente trae «300 g» pero lo pega en el nombre («Galletitas de agua 300 g») y deja **Contenido neto** vacío.
- El precio tipeado se ve «$1230» en la franja amarilla y «$1.230» en la etiqueta de al lado (`01e`).
- Después de guardar, la lista de la izquierda no marca ni muestra el producto nuevo (`01g-alta-guardada.png`). No dice si la etiqueta se imprimió («Imprimir la etiqueta al guardar» estaba tildado).
- «Almacén · Almacén» y «Fiambrería · Fiambrería» bajo el título cuando el rubro y la categoría se llaman igual (`01i-alta-sin-codigo-guardada.png`).
- Irse sin guardar: avisa con «Descartar / Seguir editando / Guardar y salir». Bien.

### 2. Encontrar un producto, cambiar el precio, cambiar el costo y ver el margen

```mermaid
flowchart TD
  A[Productos] -->|tipea en el buscador| B[Lista filtrada]
  B -->|Enter o flecha: no pasa nada| B
  B -->|clic en el renglón, o 10 Tab| C[Ficha]
  C -->|clic en la franja amarilla, tipea, Enter| D[Precio guardado, historial al día]
  C -->|tipea el costo| E{¿Qué pasa?}
  E -->|tipeando| F[Margen queda en un número absurdo, error rojo, no deja guardar]
  E -->|pegado de una| G[El precio de venta cambia solo]
```

- **Precio:** 4 pasos (buscar, clic en el renglón, tipear, Enter), 0 ventanas. Bien. El historial con barra y «Subió 20 %» se entiende.
- **Con el teclado no se llega al resultado:** en el buscador, Enter y flecha abajo no hacen nada (`02c-tras-enter.png`). Hay que dar 10 veces Tab o usar el mouse. Dentro de la lista las flechas sí andan.
- **Grave — tipear el costo rompe el margen y no deja guardar.** Ficha con precio $110: al tipear «70» en Costo, el Margen queda en «1471,4» (lo calcula con el primer dígito, el 7, y no lo vuelve a calcular), sale «El margen va de 0 a 1000 %.» y Guardar no guarda. Reproducido 3 veces, en fichas recién abiertas y con el precio recién cambiado (`02h-costo-cargado.png`, `02k-costo-en-ficha-fresca.png`, `02l-precio-a-mano-y-costo.png`). Para salir hay que borrar el margen a mano.
- **Grave — si el costo entra de una vez (pegado), el precio de venta cambia solo.** Producto a $70, costo 100: el precio pasó a $150 sin preguntar, y el campo Margen dice «-30» mientras el renglón de abajo dice «Ganás $50 (50 %)» (`02m-costo-pegado-cambia-precio.png`). Lo mismo con Chocolinas: de $180 bajó a $150 y así quedó guardado (se ve en la cola de etiquetas, `09a-etiquetas-cola.png`). El Dueño quería anotar un costo, no cambiar el precio.
- El campo Margen muestra a veces el margen de la categoría y no el real: costo $130, precio $150, Margen «30» y abajo «Ganás $20 (15,4 %)» (`90-1366-ficha.png`).
- La franja amarilla del precio no parece un campo editable hasta que se le hace clic.
- **El cartel verde «Cambios guardados.» queda arriba de la ficha**, corre todo 72 px y no se va (a los 10 s seguía). Con el stock prendido, los botones «Ajustar stock / Movimientos / Control» quedan cortados abajo (`06f-ficha-stock-bajo.png`).
- La lista viene en el orden en que se cargó, no alfabético, y no se puede ordenar. «Cambió hoy» en los 1.899 renglones después de importar no dice nada (`02a-productos-lista.png`). El pie usa dos renglones («494 de 1.901», «Marcar varios», «Ver más productos»).

### 3. Aumento masivo a una categoría, con redondeo

```mermaid
flowchart TD
  A[Productos › Aumentar precios] --> B[Elige rubro, categoría, marca o proveedor]
  B --> C[Tipea el % · redondeo ya viene en $50]
  C -->|Enter| D[Cómo quedan: antes, después, cambio]
  D -->|Aplicar el aumento| E[Ventana: cuántos cambian, etiquetas a la cola]
  E -->|Aplicar a los 17| F[Listo: 17 precios actualizados]
  F -.->|no hay botón| G[Etiquetas]
```

- 5 pasos, 1 ventana (bien puesta: no se deshace). Enter en el porcentaje arma la vista previa. Es de lo mejor del área (`03c-aumento-confirmar.png`).
- El rótulo «Redondear al más cerca…» sale **cortado** también a 1920 (`03a-aumento.png`): el panel izquierdo es angosto y el derecho está vacío.
- «Ver cómo quedan» es el paso principal y está dibujado como botón secundario.
- Con precios bajos el redondeo manda: pedí 12 % y salieron +5,3 %, +42,9 % y +50 %. La tabla lo muestra, pero nada lo resume («pediste 12 %, queda entre 5 % y 50 %»).
- Después de aplicar, la vista previa se borra y no hay un botón para ir a imprimir las etiquetas.

### 4. Grupo de precio y cambio de precio del grupo

```mermaid
flowchart TD
  A[Productos › Grupos de precio] --> B[Grupos sugeridos]
  B -->|Crear el grupo| C[Ventana: nombre, productos, cuál precio queda]
  C -->|Crear el grupo| D[Ficha del grupo]
  D -->|tipea precio, Enter| E[Ventana: antes y después de cada producto]
  E -->|Cambiar los 2| F[Guardado, etiquetas a la cola]
```

- Crear: 3 clics, 1 ventana. Cambiar el precio: 3 pasos, 1 ventana. Limpio (`04c-grupo-sugerido.png`, `04g-grupo-precio-guardado.png`).
- Los «Grupos sugeridos» ahorran todo el armado. Muy bien.
- En la ventana de crear, la columna **Código** sale con «—» aunque los productos tienen código (en la ficha del grupo sí se ven).
- En la ficha del grupo la columna **Stock** muestra «—» en todos cuando el stock no se controla: sobra.
- «Costo $0 · Ganás —» no dice nada cuando no hay costo.
- Acá «Guardar» queda azul después de guardar; en la ficha del producto queda apagado. Y el cartel «Cambios guardados.» va en letra común acá y en negrita allá.

### 5. Categorías, rubros, sinónimos, genéricos

- Categorías: 2 paneles, el alta y la edición van abajo en la misma pantalla. Se entiende (`05a-categorias.png`).
  - «Cambiar nombre» está arriba a la derecha de «Categorías de Almacén» y cambia el nombre **del rubro**; justo abajo está «Editar «General»». Se confunden.
  - Los cuatro «Borrar» punteados no borran (el rubro tiene productos). Cuatro botones que no hacen lo que dicen.
  - «2 categorías · con productos» repite lo que dice la columna Productos de al lado. «1902» va sin punto y la pestaña dice «1.901».
- Sinónimos: un renglón, Enter agrega. Bien.
- Genéricos: lista y ficha al lado. Bien. «Genéricos» es también un filtro de la lista de productos (lo marca la auditoría de código, FUX-13): en pantalla no molesta, son dos cosas distintas (ver cuáles hay / configurarlos).

### 6. Stock: qué falta, ajustar, merma, vencimiento

```mermaid
flowchart TD
  A[Configuración › Fiado, precios y stock] -->|prende Controlar el stock, Guardar| B[Productos › ficha]
  B -->|Controlar el stock| C[Ventana: como la categoría / siempre / no]
  C -->|Controlar siempre, Guardar| D[Ficha con Stock, Avisar en]
  D -->|Ajustar stock| E[Ventana: Hay ahora, Contaste]
  E -->|número, Enter| F[Stock al día]
  F -.->|otra pantalla| G[Compras › Reposición: qué falta]
  F -.->|otra pantalla| H[Informes › Mermas: Dar de baja mercadería]
```

- Empezar a contar **un** producto: 9 pasos, 2 ventanas, 2 pantallas. El control tiene tres niveles (general, categoría, producto) y con el general prendido igual no se cuenta nada hasta tocar la categoría o el producto. Ninguno de los tres lugares dice dónde están los otros (lo marca FUX-26; lo confirmo: usándolo, no se sabe por qué la ficha no muestra el stock).
- Ajustar: 3 pasos, foco en «Contaste», Enter guarda. Bien (`06e-ajustar-stock.png`).
- **La lista de productos no muestra el stock** ni tiene «Stock bajo» en «Para revisar». Lo que falta se ve en Compras › Reposición (`13a-reposicion.png`), que está bien resuelta.
- **La merma no está donde uno la busca.** Está en Informes › Mermas («Dar de baja mercadería»). En la ficha del producto hay «Ajustar stock» y un botón rojo «Dar de baja el producto», que es otra cosa (dejar de venderlo). **«Dar de baja» quiere decir dos cosas.**
- La pantalla de mermas en sí es simple: producto, cantidad, motivo, y muestra «Queda» y «Se pierde» antes de confirmar (`06k-merma-lista.png`). 5 pasos.
- Vencimiento: un campo de fecha en la ficha y Guardar. Con stock prendido el bloque queda abajo de la pantalla (hay que bajar).

### 7. La ficha del producto: ¿se entiende de un vistazo?

- A 1920×1080, **sí**: tres columnas (Datos, Precio, Foto), el precio es lo que más se ve, todo a la vista y sin plegables (`02d-ficha.png`). No es una pared de campos.
- A 1366×768 queda **la mitad abajo**: stock, vencimiento, historial y ventas no se ven sin bajar, y «Dar de baja el producto» queda flotando arriba de «Ventas y compras» (`90-1366-ficha.png`).
- El orden cambia entre alta y ficha: en la alta va Costo y después Grupo de precio; en la ficha guardada, al revés (`01a-alta-vacia.png` contra `02d-ficha.png`).
- «Historial: Sin cambios todavía.» al lado de «Cambió hoy» en un producto recién creado.
- Con stock prendido aparecen tres botones juntos: «Ajustar stock», «Movimientos», «Control». «Control» solo no dice qué controla.

### 8. Ofertas: precio, cantidad, combo, de todo un grupo; ver, terminar

```mermaid
flowchart TD
  A[Ofertas] -->|Oferta nueva| B[Ficha, sin foco en ningún campo]
  B --> C[Título]
  C --> D[Tipo: Precio / Por cantidad / Combo / Venta cruzada]
  D --> E[Busca producto]
  E -->|un solo resultado: Enter| F[Producto sumado]
  E -->|varios: solo con mouse| F
  F --> G[Precio o Llevando + Precio por las N]
  G --> H[Hasta]
  H -->|Guardar y activar| I{¿Falta algo?}
  I -->|vigencia| J[Cartel rojo arriba]
  J --> H
  I -->|título| K[Otro cartel rojo arriba]
  K --> C
  I -->|nada| L[Oferta vigente · Imprimir cartel]
```

- Oferta de precio: 7 pasos, 0 ventanas. De todo un grupo: desde la ficha del grupo, «Armar oferta» trae título y «Todo el grupo (2 productos)»: 4 pasos. Bien.
- Al abrir «Oferta nueva» **ningún campo tiene el foco** y ya dice «● Sin guardar» con todo vacío (`08a-oferta-nueva.png`).
- **Los errores salen de a uno y arriba:** primero «La vigencia tiene que tener fecha de inicio y de fin.», y al corregir, «Poné un título.» (`08d-oferta-activar-sin-titulo.png`). Ni «Hasta» ni «Título» están marcados como obligatorios. El título lo podría proponer el sistema y «Hasta» podría venir con una fecha.
- **«¿Conviene?» dice «Poné el precio para ver cuánto ganás» con el precio ya puesto.** Lo que falta en realidad es la fecha «Hasta» (o el costo del producto). Recién al poner la fecha aparece la cuenta (`08d`, `08f-oferta-precio-activada.png`).
- **Buscar un producto con varios resultados:** ni Enter ni flecha lo eligen, solo el mouse (`08j-oferta-buscar-varios.png`). Con un solo resultado, Enter sí.
- Por cantidad: «Llevando 3» y «Precio por las 3». El 3×2 hay que calcularlo a mano (dos veces el precio). No hay «3×2», «2×1» ni «2.ª al 50 %».
- Un combo que **pierde plata** (−$44,62 por combo) se activó sin ninguna parada: solo el texto «No conviene» (`08l-ofertas-lista.png`, renglón «Mate completo»). Con el Dueño verificado no pide PIN, está bien, pero perder plata merece al menos una pregunta.
- La lista es clara: Tipo, Estado, Fechas, Ganás, Vendido. No sobra ninguna columna.
  - «Vigentes» está dos veces: tarjeta de arriba y botón «Vigentes» al lado del buscador.
  - «Vencen pronto · 3» filtra bien, pero dos de esos renglones dicen «Bajo tu margen» en Estado y no «vence»: el Estado muestra una sola cosa.
  - «Cartel» y «WhatsApp» se ven solo en el renglón elegido.
  - Para terminar una oferta hay que abrirla: «Terminar la oferta» → ventana → «Terminar oferta» (3 clics). La ventana está bien: no se deshace.
- En la ficha, «Imprimir cartel» (en el cartel verde) y «Hacer el cartel» (en «Cómo le fue») hacen lo mismo con dos nombres.
- La oferta terminada sigue mostrando «No conviene. Queda menos que tu margen mínimo.» y los botones «Sacar».

### 9. Etiquetas de góndola de lo que cambió de precio

```mermaid
flowchart TD
  A[Etiquetas] --> B[Para imprimir · 20, todas tildadas, con el porqué y antes → después]
  B -->|Imprimir 20 etiquetas| C[Se imprimieron 20 etiquetas. Cola vacía]
```

- **2 clics.** La mejor pantalla del área: se ve qué entra, por qué, cómo sale y un solo botón grande (`09a-etiquetas-cola.png`). Las etiquetas entran solas al cambiar un precio, al aplicar un aumento o al cambiar un grupo. La importación no llenó la cola: bien.
- No hay casilla para marcar o desmarcar todas.
- «Por qué» repite «Cambió el precio» en los 20 renglones; sirve cuando hay mezcla, no molesta.

### 10. Armar e imprimir un cartel de oferta

```mermaid
flowchart TD
  A[Etiquetas › Carteles · 3] --> B[Ofertas vigentes tildadas, copias]
  B --> C[Dónde va · Modelo]
  C -->|Imprimir 3 carteles| D[Impreso · Ya impreso el 26/12]
```

- 2 o 3 clics. También se llega desde la oferta recién guardada («Imprimir cartel»). Bien (`10a-carteles.png`).
- «⚠ Pendiente: oferta nueva» va en naranja con triángulo en cada renglón: es una tarea, no un problema.
- La vista del cartel es chica (unos 215 px de ancho) dentro de un panel con medio alto vacío. Es lo que el Dueño quiere mirar.
- «Guardar como PDF» está apagado fuera de «Vidriera A4» y no dice por qué.
- El triángulo «⚠» al lado de «Ofertas» en el menú queda fijo mientras haya una oferta bajo el margen, en todas las pantallas.

### 11. Cargar una compra: a mano y leyendo la foto de una boleta

A mano:

```mermaid
flowchart TD
  A[Compras] -->|Cargar una compra| B[Proveedor · N.º de factura · Fecha de hoy]
  B --> C[Busca producto, Enter]
  C --> D[Cantidad, Tab, Costo, Enter]
  D -->|foco vuelve al buscador| C
  D --> E[Guardar la compra]
  E --> F[Compra guardada · Precios para revisar · ofertas bajo margen]
```

- Por renglón: 4 pasos, todo con teclado, el foco vuelve solo al buscador. **Muy bien.** Avisa en el renglón si el costo subió y si el margen queda bajo (`11g-compra-dos-lineas.png`). «Borrador guardado solo»: se puede cerrar y seguir después.
- El pago viene en «Ya la pagué» sin que nadie lo elija. Si era a pagar, queda como pagada y no entra en Pagos.
- El aviso de que subió el costo está dos veces: en el renglón («Subió 18 %») y en una franja abajo.
- Después de guardar, «Precios para revisar» propuso $150 para un producto que ya valía $150 y dice «Margen 15 % → 30 %» (`11h-compra-guardada.png`). El sugerido quedó igual por el redondeo: no hay nada para revisar y el 30 % no es cierto.
- El resumen muestra «Subtotal —, IVA —, Percepciones —»: tres renglones vacíos.
- Proveedor nuevo: el foco no arranca en Nombre (hay que hacer clic). Enter en Nombre guarda.

Con la foto de la boleta (IA falsa):

```mermaid
flowchart TD
  A[Compras] -->|Leer una boleta| B[Elige el archivo]
  B --> C[Elige proveedor · Leer la boleta apagado hasta elegirlo]
  C -->|Leer la boleta| D[Revisá lo que se leyó: foto al lado, renglones]
  D -->|Elegir el producto| E[Ventana: parecidos, buscar]
  E -->|clic| D
  D -->|Pasar a la compra| F[Cargar una compra: renglones Sin cargar, sin cantidad ni costo]
  F -->|clic en el nombre| G[Ventana Editar línea: Cantidad y Costo vacíos]
  G -->|tipea los dos, Listo| F
  F --> H[Guardar la compra]
```

- Por renglón: elegir el producto (2 clics, 1 ventana) + abrir la línea (1 clic, 1 ventana) + **tipear cantidad y costo** + Listo. **Dos ventanas y dos datos a mano por renglón.** Con 20 renglones es más trabajo que cargarla a mano.
- **Lo que leyó la IA se pierde al pasar a la compra.** En la revisión se ve «24 u. · $266,67»; en la compra el renglón dice «Sin cargar — — —», y al abrirlo Cantidad y Costo están vacíos. La lectura queda solo como texto chico arriba («24» · «x12» · «$ 3.200») (`11k-boleta-revision.png`, `11l-boleta-pasar-sin-resolver.png`, `11q-compra-boleta-mas.png`). Con la IA falsa los tres renglones venían «para revisar»; no pude ver un renglón leído con seguridad, así que no sé si esos entran solos.
- En ese segundo paso **ya no se ve la foto**.
- El botón «+» de cada renglón está apagado y no dice por qué; lo que abre la línea es el nombre del producto, que no parece botón. «Guardar la compra» también apagado; la única pista es «Faltan revisar 3» en gris chico.
- «Leer la boleta» está apagado hasta elegir proveedor y no lo dice.
- «Revisá 3 renglones antes de guardar. **Los demás se leyeron bien.**» cuando son 3 en total: no hay «demás».
- «2,350 kg u.»: dos unidades. «Suma de los renglones $0» con cantidades y costos a la vista.
- En «Elegir producto», tipear y Enter no elige el primero: mouse.
- Bien: foto a la izquierda y renglones a la derecha, «Parecidos» ya ofrecidos, el cupo de lecturas a la vista.

### 12. Lista de precios de un corredor

```mermaid
flowchart TD
  A[Compras › Listas de precios] -->|Subir una lista| B[Archivo + proveedor]
  B -->|Leer la lista| C[Revisá lo que se leyó]
  C -->|Elegir el producto| D[Ventana]
  D --> C
  C -->|tildar el renglón| E[Guardar 1 cotización]
  E --> F[Quién vende más barato · Sumar al pedido]
```

- Igual que la boleta, y más corto porque no pide cantidades.
- **Después de elegir el producto hay que tildar además la casilla del renglón.** Sin tildar, el botón dice «Guardar 0 cotizaciones» apagado, con un renglón ya «Seguro» (`12d-lista-un-resuelto.png`). Un clic de más por renglón, y nada dice que falta.
- La comparación es clara: mejor precio, diferencia, «Sumar al pedido», y aclara que son precios de lista y no costos (`12e-listas-comparacion.png`). Con un solo proveedor cargado no pude ver una diferencia real.

### 13. Qué reponer, armar un pedido, agenda de pagos

```mermaid
flowchart TD
  A[Compras › Reposición] --> B[Por proveedor: vendido, quedan, mínimo, sugerido]
  A -->|Anotar un producto que falta| B
  B -->|Armar el pedido| C[Pedidos: borrador, cantidades, Así le llega]
  C -->|Copiar el texto / Marcar como enviado| D[Enviado]
```

- 3 clics desde Reposición hasta el texto listo para mandar. El panel «Así le llega» muestra el mensaje tal cual (`13d-pedido-armado.png`). Muy bien.
- «Anotar un producto que falta» toma solo el proveedor de la última compra. Bien.
- Sin ventas, Reposición no sugiere nada y lo dice.
- «Este proveedor no tiene WhatsApp… cargale el número» no lleva a la ficha del proveedor.
- Compras tiene arriba «Por pagar · Ver pagos» y «Productos para reponer · Ver qué reponer», que hacen lo mismo que las pestañas Pagos y Reposición de al lado (FUX-08). Lo confirmo, pero **en la práctica no molesta**: el número sirve, el botón es chico.
- Pagos: la pantalla se entiende («Lo que hay que pagar», «Pedidos por llegar», «Últimos pagados»), pero quedó vacía porque la compra entró como pagada. No recorrí «Anotar un pago».

### 14. Importar el catálogo de StarPOS

```mermaid
flowchart TD
  A[Productos › Balanza e importar] -->|Elegir el archivo| B[1 Archivo: pantalla entera, Así se lee]
  B -->|Seguir| C[2 Columnas: todas reconocidas + Opciones]
  C -->|Seguir| D[3 Revisar: vuelve a la pestaña, al lado de Exportar a la balanza]
  D -->|Importar 1.899 productos| E[4 Resumen: pantalla entera]
  E -->|Terminar| F[Productos]
```

- 5 clics para 1.899 productos, 7 segundos. Reconoce separador, letras y columnas solo. Los «Para revisar» van primero. Muy bien.
- **La pantalla cambia de forma entre pasos:** el 1, el 2 y el 4 ocupan todo y sacan las pestañas; el 3 vuelve a meterse en la pestaña, al lado de «Exportar a la balanza», con los pasos dibujados en otro lugar (`14b`, `14c`, `14d`, `14f`).
- **La IA se pregunta dos veces y se contradice:** en el paso 2, llave «Sugerir rubro, categoría y marca con la IA · Prendido»; en el paso 3, casilla «Sugerir la categoría con IA» sin tildar; y en el resumen, otra vez «Pedir sugerencias».
- «Importar 1.899 productos» es el botón principal y está dibujado como secundario (blanco).
- **«Códigos que cambiaron · 327»** muestra en «En el archivo» el código de barras (7791293041087) y dice «Chocaba con la balanza. Código nuevo: 50001». Lo que cambió es el código interno, no el de barras: leído así, parece que se cambiaron 327 códigos de barras.
- «Con problemas: no entraron · 0 ⚠» con triángulo rojo en cero.
- «Así se lee» arranca con la columna `id` (un código largo sin sentido para el Dueño).
- Con la clave de la IA sin cargar, «Pedir sugerencias» está prendido y arriba dice «Falta cargar la clave de la IA.».
- «Exportar a la balanza · Última exportación 26/12 · 16:09» con 0 productos pesables: esa exportación no existió.

### Listas largas, pestañas y formularios (lo que pidió el encargo)

- **Productos:** buscador, 4 filtros de tipo, 3 listas (Rubro, Marca, Proveedor) y 4 «Para revisar». Se entiende. Falta orden alfabético y stock. Los renglones no tienen acciones (se abre la ficha): está bien.
- **Ofertas:** ver tarea 8. **Compras:** Fecha, Proveedor, Factura, Pago, Total; no sobra nada (`90-1366-compras.png`).
- **Pestañas:** las de Productos (7) se entienden y no se pisan; «Balanza e importar» junta dos cosas que no tienen que ver. Las de Compras (6) también; «Pedidos» y «Pagos» tienen la dirección bajo «reposición», pero eso no se ve. Etiquetas (3): bien. «Título | primera pestaña» repetido (FUX-21): se ve, y **no molesta**.
- **Formularios largos:** Guardar siempre arriba a la derecha (bien, y siempre en el mismo lugar). Enter en un campo guarda. Lo que falla es común a todos: **obligatorios sin marcar, errores arriba y de a uno, y el cartel de resultado que empuja el formulario.**
- **Irse sin guardar:** avisa en producto, oferta y grupo. En producto ofrece 3 salidas («Guardar y salir»); en oferta, 2.

## Evaluación heurística

Gravedad: 0 no es problema · 1 cosmético · 2 menor · 3 mayor · 4 grave.

| Pantalla | Heurística | Problema | Grav. | Captura | Qué haría |
|---|---|---|---|---|---|
| Ficha de producto | 5 Prevención | Tipear el costo deja el margen absurdo y traba el guardado | 4 | `02k` | Recalcular el margen con el costo entero, no con el primer dígito |
| Ficha de producto | 3 Control / 5 | Cargar el costo cambia el precio de venta sin preguntar | 4 | `02m` | En un producto guardado, proponer el precio y que el Dueño lo acepte |
| Ficha de producto | 1 Estado | El campo Margen no coincide con «Ganás … %» | 3 | `02m`, `90-1366-ficha` | Un solo margen, el real |
| Ficha y alta | 8 Minimalista | Cartel verde «guardado» empuja la ficha y no se va | 3 | `06f` | Decirlo al lado de Guardar, sin ocupar lugar |
| Alta de producto | 5 / 9 Errores | «Nombre y precio» pero también pide categoría; error arriba, foco en otro campo | 3 | `01e` | Marcar obligatorios; error junto al campo y foco ahí |
| Lista de productos | 7 Eficiencia | Enter y flecha no eligen desde el buscador | 3 | `02c` | Flecha abajo pasa a la lista; Enter abre el primero |
| Lista de productos | 8 / 1 | «Cambió hoy» en todo tras importar; sin orden ni stock | 2 | `02a` | No contar la importación como cambio; orden alfabético |
| Ficha a 1366 | 8 / 6 | Media ficha abajo; «Dar de baja» tapa «Ventas y compras» | 2 | `90-1366-ficha` | Subir stock y vencimiento; el botón rojo al final del contenido |
| Aumentar precios | 4 Consistencia | Rótulo cortado; paso principal dibujado como secundario | 2 | `03a` | Rótulo corto («Redondear de a»); botón principal |
| Aumentar precios | 6 Reconocer | Tras aplicar no hay camino a las etiquetas | 2 | — | Botón «Imprimir las etiquetas» en el aviso |
| Grupos de precio | 8 | Columnas Código «—» y Stock «—» | 1 | `04c`, `04g` | Mostrar el código; sacar Stock si no se controla |
| Categorías y rubros | 2 Lenguaje / 4 | «Cambiar nombre» ambiguo; «Borrar» que no borra | 2 | `05a` | «Cambiar nombre del rubro»; mostrar Borrar solo si se puede |
| Stock | 6 Reconocer | Tres niveles en tres pantallas, sin decir dónde está el otro | 3 | `06c` | Un renglón en cada uno que lleve al otro |
| Ficha / Mermas | 2 Lenguaje | «Dar de baja» es merma y también dejar de vender | 3 | `06k`, `02d` | Merma desde la ficha; el rojo, «Dejar de vender» |
| Oferta nueva | 9 Errores | Errores de a uno y arriba; obligatorios sin marcar | 3 | `08d` | Todos juntos y al lado del campo; título y «Hasta» propuestos |
| Oferta nueva | 1 Estado | «¿Conviene?» pide el precio cuando falta la fecha | 3 | `08d` | Que diga lo que falta de verdad |
| Oferta nueva | 7 Eficiencia | Con varios resultados, solo mouse; sin foco al abrir | 3 | `08j`, `08a` | Flecha y Enter; foco en Título |
| Oferta nueva | 5 Prevención | Un combo que pierde plata se activa sin parada | 2 | `08l` | Una pregunta cuando la ganancia es negativa |
| Lista de ofertas | 8 | «Vigentes» en tarjeta y en botón; Estado muestra una sola cosa | 1 | `08l` | Sacar el botón «Vigentes» |
| Etiquetas | 7 | No hay marcar o desmarcar todas | 1 | `09a` | Casilla en el encabezado |
| Carteles | 8 / escala | «Pendiente» como advertencia; vista chica; PDF apagado sin motivo | 2 | `10a` | Sin triángulo; vista más grande; decir «solo en A4» |
| Compra a mano | 5 Prevención | «Ya la pagué» viene elegido | 2 | `11g` | Sin elegir, o recordar lo último de ese proveedor |
| Detalle de compra | 1 Estado | Sugiere el mismo precio y promete un margen falso | 2 | `11h` | No listar si el sugerido es igual al actual |
| Boleta con IA | 7 / 6 | Cantidad y costo leídos se pierden; dos ventanas por renglón; sin foto en el 2.º paso | 3 | `11q` | Traer lo leído ya cargado en la línea |
| Boleta con IA | 1 / 9 | «+», «Leer la boleta» y «Guardar» apagados sin decir por qué; «Los demás se leyeron bien»; «kg u.»; «$0» | 2 | `11k`, `11l` | Decir qué falta al lado del botón; corregir textos |
| Lista de corredor | 7 | Hay que tildar además de elegir el producto | 2 | `12d` | Tildar solo al elegir |
| Pedidos | 6 | «Cargale el número» sin enlace al proveedor | 1 | `13d` | Enlace a la ficha |
| Importar StarPOS | 4 Consistencia | La pantalla cambia de forma entre pasos | 2 | `14c`, `14d` | Los 4 pasos con la misma forma |
| Importar StarPOS | 2 / 8 | IA preguntada dos veces; «Códigos que cambiaron» confunde | 2 | `14d`, `14f` | Una sola pregunta; columna «Código interno» |
| Proveedor nuevo | 7 | El foco no arranca en Nombre | 1 | `11b` | Foco en Nombre |
| Reposición, Pedidos, Mermas, Sinónimos, Genéricos | — | Sin problemas de gravedad 2 o más | 0 | `13a`, `13d` | No tocar |
| Ayuda (10) | 10 Ayuda | No hay ayuda propia en estas pantallas; los textos cortos al pie de cada panel alcanzan | 1 | — | Nada |

## Las auditorías hechas leyendo código: qué se confirma en pantalla

- **FUX-08** (pagos y reposición con varias entradas): se ve, **no molesta**.
- **FUX-13** («Genéricos» filtro y pestaña; el nombre tres veces en la ficha): se ve, **no molesta**; coincido en no tocar.
- **FUX-21** (título y primera pestaña iguales): se ve en las cuatro pantallas, **no molesta**.
- **FUX-22** (título de la oferta dos veces): **confirmado**; lo de las ventas por día no lo pude ver sin ventas. Sumo los dos botones de cartel con distinto nombre.
- **FUX-26** (stock en tres lugares): **confirmado y más grave usándolo** que leyéndolo: sin una pista no se llega.
- **FCON-09** (el error tiene tres formas): **confirmado**: debajo del campo en el margen, cartel arriba en producto y oferta.
- **FCON-10 / FCON-12** («Volver/Cancelar», «Borrar/Quitar/Sacar»): **confirmado** en mi área (Borrar en rubros, Quitar en etiquetas y sinónimos, Sacar en grupos y ofertas, «×» en compras). Molesta poco.
- **FCON-16** (dos «Dar de baja»): **confirmado**, y el problema de fondo es que nombran dos cosas distintas.
- **FCON-01** (Enter no confirma en dos ventanas): en las de mi área (ajustar stock, cambiar precio del grupo, alta de producto, proveedor) Enter sí confirma.

## Qué sacaría, qué juntaría, qué movería

Ordenado por lo que más alivia con el cambio más chico. Ninguno es un rediseño.

| # | Dónde | Antes → después | Esf. | Riesgo |
|---|---|---|---|---|
| 1 | `frontend/src/components/productos/BloquePrecioProducto.svelte:88-99` y `:137` | El margen se calcula con el primer dígito del costo y traba el guardado → se recalcula con el costo completo | S | Medio (toca precios: con prueba) |
| 2 | `BloquePrecioProducto.svelte:129-135` | Cargar el costo en un producto guardado cambia el precio solo → lo propone («Sugerido $150 · Usar») y el campo Margen muestra el real | M | Medio |
| 3 | `components/productos/FormProducto.svelte:308` (y el aviso de `FichaOferta.svelte:770`, ficha de grupo) | Cartel verde que empuja la ficha y queda → «✓ Guardado» al lado del botón Guardar, que se va solo | S | Bajo |
| 4 | `components/ofertas/BuscarProductoOferta.svelte:83`, buscador de `components/productos/ListaProductos.svelte:403`, `components/compras/ModalElegirProducto.svelte` | Con varios resultados solo anda el mouse → flecha abajo recorre y Enter elige el primero | M | Bajo |
| 5 | `FormProducto.svelte:536` y `lib/formProducto.ts:190` | «Completá el nombre y el precio» y después «Falta la categoría.» arriba → «nombre, precio y categoría», error bajo el campo y foco ahí | S | Bajo |
| 6 | `components/ofertas/Simulador.svelte:43` | «Poné el precio…» con el precio puesto → decir lo que falta («Falta la fecha de fin», «Falta el costo de …») | S | Bajo |
| 7 | `components/ofertas/FichaOferta.svelte:747` y validación al guardar | Errores de a uno; título y «Hasta» obligatorios sin marcar; «Sin guardar» en vacío → todos los errores juntos, título propuesto con el producto, «Hasta» con una fecha, foco en Título | S | Bajo |
| 8 | `components/compras/ModalEditarLineaBoleta.svelte:124` | Cantidad y Costo vacíos → vienen con lo que se leyó, para confirmar con Enter | S | Medio (costos: que quede claro que es lo leído) |
| 9 | `components/compras/CompraDeBoleta.svelte:259` y `LeerBoleta.svelte:493` | Botones apagados sin motivo → una línea al lado («Elegí el proveedor», «Falta la cantidad y el costo») | S | Bajo |
| 10 | `components/compras/SubirLista.svelte:219` (casilla en `RevisionLista.svelte`) | Elegir el producto y además tildar → al elegir queda tildado | S | Bajo |
| 11 | `components/compras/RevisionBoleta.svelte:132` y `:229` | «Los demás se leyeron bien» sin demás; «kg u.»; «Suma $0» → texto según el caso; una sola unidad; sumar lo leído | S | Bajo |
| 12 | `components/productos/importador/Importador.svelte:330` y `:406` | La IA preguntada en el paso 2 y en el 3 → una sola vez | S | Bajo |
| 13 | `Importador.svelte:496-506` | «En el archivo» muestra el código de barras → columna «Código interno: antes → ahora» | S | Bajo |
| 14 | `components/productos/CamposPanelProducto.svelte:347` y `components/mermas/ModalMermaBaja.svelte:274` | «Dar de baja el producto» y «Dar de baja mercadería» → el rojo pasa a «Dejar de vender»; al lado de «Ajustar stock», un botón «Anotar una merma» que lleva a Mermas con el producto elegido | S | Bajo (es un cambio de palabra: preguntarle al Dueño) |
| 15 | `components/configuracion/PreciosStock.svelte:221`, ventana de `ModalControlStock.svelte`, `RubrosCategorias.svelte` | Tres niveles sin pista → en cada uno, un renglón con enlace al otro | S | Bajo |
| 16 | `components/ofertas/ListaOfertas.svelte:191` | «Vigentes» en tarjeta y en botón → queda la tarjeta | S | Bajo |
| 17 | `components/productos/AumentoMasivo.svelte:257` y `:275` | Rótulo cortado; sin salida a etiquetas → «Redondear de a»; botón «Imprimir las etiquetas» en el aviso de listo | S | Bajo |
| 18 | `components/etiquetas/PestanaCarteles.svelte:91` | «⚠ Pendiente: oferta nueva» en naranja → «Sin imprimir», sin triángulo | S | Bajo |
| 19 | `components/productos/RubrosCategorias.svelte:240` y `:245` | «· con productos» y «Borrar» punteado → sacar el texto; mostrar Borrar solo en rubros vacíos | S | Bajo |
| 20 | `components/compras/DetalleCompra.svelte` («Precios para revisar») | Sugiere el mismo precio con un margen que no es → no listar si sugerido = precio de hoy | S | Bajo |
| 21 | `components/compras/FormCompra.svelte` (pago) | «Ya la pagué» elegido de entrada → recordar lo último usado con ese proveedor | S | Medio (cambia un valor por defecto) |
| 22 | `components/productos/ListaProductos.svelte:478` y renglón | «Cambió hoy» en todo tras importar; pie de dos renglones → no marcar la importación; pie en un renglón | S | Bajo |
| 23 | `views/Productos.svelte:343` | A 1366 los botones del encabezado bajan a otro renglón → «Buscar fotos» solo con ícono, o dentro de la barra de filtros | S | Bajo |
| 24 | `components/ofertas/FichaOferta.svelte:733` y `:770` | «Imprimir cartel» y «Hacer el cartel» → un solo nombre | S | Bajo |
| 25 | `components/productos/ExportarPLU.svelte:82` | «Última exportación» con 0 productos → «Todavía no se exportó» | S | Bajo |

## Lo que está bien y no hay que tocar

- **Alta con código:** foco en el código, la fuente completa, el foco salta al precio, la etiqueta se ve armarse.
- **Compra a mano:** buscar, Enter, cantidad, Tab, costo, Enter, y de vuelta al buscador. Borrador guardado solo. Avisos de costo en el renglón.
- **Etiquetas:** la cola se arma sola, dice por qué entró cada una y se imprime con un botón.
- **Aumento masivo:** vista previa con antes, después y cambio; confirmación con cuántos cambian.
- **Grupos de precio:** los sugeridos, la ventana para elegir qué precio queda y la confirmación con antes y después.
- **Reposición y pedidos:** de lo que falta al mensaje listo en 3 clics; «Así le llega».
- **Lista de ofertas:** columnas justas, estado con palabra además del color.
- **Ficha del producto a 1920:** tres columnas, todo a la vista, sin plegables, precio como lo más grande.
- **Avisos al irse sin guardar** y **confirmaciones solo donde no se puede deshacer** (aumento, grupo, terminar oferta).
- **Guardar siempre arriba a la derecha**, y Enter guarda desde cualquier campo.
- Los textos: cortos, en rioplatense, con palabras de almacén.

## Para otros

- Configuración › «Controlar el stock · Prendido» sigue mostrando abajo «Apagado, no se descuenta ni se avisa de faltantes.».
- El triángulo de «Ofertas» en el menú lateral queda en todas las pantallas, también en la caja.
- «Falta cargar la clave de la IA.» sale con `POS_LLM=falso` hasta que se carga una clave cualquiera.

## Lo que no pude recorrer

- **Impresión real**, cámara y WhatsApp (todo falso).
- **Pesables, balanza y PLU**, packs y «Agregar código o pack», «Precio libre».
- **«Buscar fotos»**, quitar fondo, «Mis modelos» de etiquetas y carteles.
- **Venta cruzada** e «Ideas: se llevan juntos» (no hay ventas en los datos).
- **Sugerir categorías con IA** (solo vi el aviso de la clave) y «Marcar varios».
- **Agenda de pagos con datos**: «Anotar un pago», pagar una compra, vencidos. Pedido recibido contra una compra. Corregir y anular una compra.
- **Un renglón de boleta leído «seguro»**: la IA falsa devuelve los tres para revisar.
- **Comparación de listas con dos proveedores.**
- La vista del **Cajero** de estas pantallas (el encargo es solo el Dueño).
- El **sonido** y los tiempos de espera reales de la IA.
