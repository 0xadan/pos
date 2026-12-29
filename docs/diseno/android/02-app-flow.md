# POS en el celular · Paso 2 · Flujo de pantallas (App Flow)

> Entregable 2 de `docs/diseno/CONTEXTO-ANDROID.md` (sección 7). Sin estética: solo qué pantallas hay, cómo se llega y cómo se vuelve.
> Los diagramas son Mermaid (se ven en GitHub y en cualquier visor de Markdown).
> `[P#]` y `[N#]` remiten a las propuestas `[Backend futuro]` de `01-alcance.md`.

## 0. Formas que se repiten

| Pieza | Para qué | Cómo se cierra |
|---|---|---|
| **Pantalla** | Un destino con su barra de arriba | Atrás vuelve a la anterior |
| **Hoja** (sube desde abajo) | Editar algo corto sin perder de vista lo de atrás: precio, cantidad, filtros, resultado del escaneo | Atrás, tocar afuera o bajarla con el dedo. Siempre con un botón «Cancelar» o una ✕ visible: el gesto nunca es el único camino |
| **Aviso con «Deshacer»** (abajo, 5 s) | Confirmar algo que se puede revertir: «Precio guardado · Deshacer» | Solo; o «Deshacer» |
| **Diálogo** | Solo para lo que no se deshace o pide PIN | Botón con el verbo de la acción, o «Cancelar» |
| **Franja de estado** | Arriba, en todas las pantallas: conexión, antigüedad de los datos y cambios por subir | No se cierra. Al día es una línea fina; con algo para mirar crece y al tocarla abre «Datos en el celular» |
| **Botón Escanear** | Flotante, abajo a la derecha, en Inicio, Productos y Compras. En Vender es la acción principal de la pantalla | — |

## 1. Mapa general

```mermaid
flowchart TD
  A0["Abrir la app"] --> A1{"¿Celular vinculado?"}
  A1 -- No --> V1["Vincular este celular [P2]"]
  V1 --> A2
  A1 -- Sí --> A2{"¿Hay operador?"}
  A2 -- No --> V2["¿Quién sos? + PIN"]
  V2 --> INI
  A2 -- Sí --> INI

  subgraph BARRA["Barra de abajo"]
    INI["Inicio"]
    PRO["Productos"]
    COM["Compras"]
    IMP["Imprimir"]
    MAS["Más"]
  end

  INI --> ASI["Asistente"]
  INI --> RES["Para resolver: cobros, etiquetas, deudores, avisos"]
  PRO --> FIC["Ficha de producto"]
  COM --> LIS["Lista de compras [P4]"]
  COM --> CAL["Calculadora de pack"]
  COM --> FAL["Faltantes"]
  COM --> BOL["Leer boleta"]
  COM --> PED["Pedidos"]
  IMP --> ETC["Etiquetas para imprimir"]
  IMP --> CAR["Carteles de oferta"]
  MAS --> VEN["Vender"] --> TIC["Ticket"] --> COB["Cobro"]
  MAS --> OFE["Ofertas y Publicar"]
  MAS --> CLI["Clientes y fiado"]
  MAS --> CRE["Cobros recibidos"]
  MAS --> AVI["Avisos"]
  MAS --> VTO["Por vencer"]
  MAS --> DAT["Datos en el celular [P3]"]
  MAS --> DIS["Dispositivos [P2]"]
  MAS --> AJU["Tema y sonidos"]

  ESC(["Escanear (botón flotante)"]) --> CAM["Cámara con modos"]
  CAM --> FIC
  CAM --> CAL
  CAM --> TIC
```

Qué ve cada rol en la barra:

| Rol | Inicio | Productos | Compras | Imprimir | Más |
|---|---|---|---|---|---|
| Dueño | Hoy + Para resolver + Asistente | Todo | Todo | Etiquetas y carteles | Todo (incluye Vender) |
| Cajero | Notas del turno + etiquetas + faltantes | Sin costos | Solo Faltantes | Etiquetas | Vender, Clientes, Cobros recibidos, Por vencer, Datos, Tema |
| Cajero que hace las compras `[N10]` | Lo del cajero + «Compra de hoy» | Sin ganancias; con último costo | Compra de hoy, Faltantes | Etiquetas | Igual que el cajero |

> Cambio del 2026-12-26 (segunda respuesta del Dueño): vender desde el celular va a ser raro, así que **Vender pasó a «Más»** y su lugar en la barra lo ocupa **Imprimir**, que es lo que más quiere hacer desde la góndola. Ver sección 14.

En tablet o con el celular acostado (ancho ≥ 600 px) la barra de abajo pasa a ser un riel a la izquierda y la ficha se abre al lado de la lista.

## 2. Vincular el celular (primera vez)

```mermaid
flowchart TD
  A["Abrir el enlace del POS en Chrome"] --> B["Vincular este celular"]
  B --> C["En la PC: Configuración > Dispositivos > Vincular un celular (PIN del Dueño)"]
  C --> D["La PC muestra un código de 6 números y un QR, vale 10 minutos"]
  D --> E{"¿Cómo lo cargo?"}
  E -- "Escanear el QR" --> F["Cámara"]
  E -- "Escribir el código" --> G["Campo numérico"]
  F --> H["Nombre del celular: «Celular de Adán»"]
  G --> H
  H --> I{"¿Código bueno?"}
  I -- No --> J["«Ese código no sirve o ya venció. Pedí otro en la PC.»"] --> B
  I -- Sí --> K["Instalar la app (invitación de Chrome)"]
  K --> L["¿Quién sos? + PIN"]
  L --> M["Primera copia de datos (barra de avance, se puede seguir usando)"]
  M --> N["Inicio"]
```

- El PIN del Dueño **no** se escribe en el celular para vincular: se pide en la PC. Así un celular perdido no sirve para vincular otro.
- 5 PIN malos en un celular bloquean a esa persona en los celulares, no en la caja (RNF-04, ADR 0143).

## 3. Escanear: una cámara, cinco modos (Consultar · Etiqueta · Mayorista · Foto · Control)

```mermaid
flowchart TD
  F(["Escanear"]) --> P{"¿Permiso de cámara?"}
  P -- "Primera vez" --> P1["Pantalla propia: para qué se usa + «Permitir cámara»"]
  P1 --> P
  P -- Negado --> P2["«Sin permiso de cámara» + «Escribir el código» + cómo darlo en Ajustes"]
  P -- Sí --> C["Visor a pantalla completa. Abajo: modos. Arriba: linterna, escribir código, cerrar"]

  C --> M{"Modo"}
  M -- Consultar --> R1["Hoja sobre el visor: nombre, PLACA DEL PRECIO, stock"]
  R1 --> R1a["Cambiar precio"]
  R1 --> R1b["Imprimir etiqueta"]
  R1 --> R1c["Abrir la ficha"]
  R1 --> C

  M -- Mayorista --> R2["Hoja: «Pack de __ a $ __» → costo por unidad vs último costo, precio sugerido"]
  R2 --> R2a["Guardar este costo [N1]"]
  R2 --> R2b["Tildar en la lista [P4]"]
  R2 --> C

  M -- Foto --> R3["Encuadre → sacar → ver → Quitar fondo → Guardar"]
  R3 --> C

  M -- Etiqueta --> R4["Suma a la cola de etiquetas; aviso «Yerba 1 kg · etiqueta agregada (7) · Deshacer»"]
  R4 --> C
  C --> R4b["Botón fijo abajo: «Imprimir 7 etiquetas»"]

  M -- "Control [N3]" --> R5["Hoja: «¿El cartel dice $4.850,00?» Sí / No"]
  R5 -- No --> R5a["Imprimir etiqueta"] --> C
  R5 -- Sí --> C

  C -- "Código que no existe" --> N0["Hoja: «No está cargado» + nombre sugerido"]
  N0 --> N1["Alta rápida"]
  N0 --> C
```

Reglas:

- El visor **no se cierra** después de cada lectura: la hoja sube, se resuelve y la cámara sigue. Para recorrer una góndola no hay que volver a abrirla.
- Cada lectura responde en el momento con sonido corto y vibración (se apagan en Tema y sonidos). Error = otro sonido + texto.
- El modo queda recordado. Entrando desde Compras arranca en Mayorista; desde Imprimir, en Etiqueta. La pantalla Vender tiene su propia cámara, que suma al ticket.
- **Atrás:** con una hoja abierta, la cierra y sigue la cámara. Sin hoja, sale de la cámara a la pantalla de la que se vino.
- Sin conexión: Consultar y Mayorista andan con la copia local y lo dicen en la hoja («Precio de la copia de las 08:10»). Foto, Etiqueta y Control dejan el cambio en la cola `[N2]`.

## 4. Cambiar un precio y sacar la etiqueta (criterio de cierre de AND-1: menos de 3 s)

```mermaid
flowchart TD
  A["Ficha o hoja del escáner"] --> B["Tocar «Cambiar precio»"]
  B --> C["Hoja: precio actual, campo «Precio nuevo» con teclado numérico, costo y ganancia en vivo (Dueño)"]
  C --> D["Llave «Imprimir la etiqueta ahora» (prendida)"]
  D --> E["«Guardar precio»"]
  E --> F{"¿Pertenece a un grupo de precio?"}
  F -- Sí --> G["Diálogo: «Cambia también en 4 productos del grupo Gaseosas 2,25 L» · Cambiar los 5 / Cancelar"]
  G --> H
  F -- No --> H{"¿Guardó?"}
  H -- "Otro lo cambió antes [P7]" --> I["«Marta lo cambió recién a $4.900,00.» · Usar el mío / Dejar el de Marta"]
  H -- "Sin conexión" --> J["«Sin conexión con el local. El precio no se cambió.» · Reintentar"]
  H -- Sí --> K["Hoja se cierra. Aviso: «Precio guardado: $4.850,00 · Deshacer»"]
  K --> L{"¿Etiqueta?"}
  L -- "Imprimió" --> M["«Etiqueta impresa»"]
  L -- "Falló la impresora" --> N["«No se pudo imprimir. Quedó en la cola de etiquetas.» · Ver etiquetas"]
```

- Tres toques desde la ficha: Cambiar precio → escribir → Guardar. La etiqueta sale sola.
- El precio **nunca** se cambia sin conexión: toca plata y grupos de precio. Se dice claro y no se encola.
- «Deshacer» vuelve al precio anterior (es otro cambio de precio, queda en el historial) y descarta la etiqueta si todavía no salió.
- Si el Cajero no tiene permiso, el botón no aparece.

## 5. En el mayorista, sin conexión (AND-2)

```mermaid
flowchart TD
  A["Antes de salir, con Wi-Fi del local o Tailscale"] --> B["Copia automática. Franja: «Al día · datos de hace 2 min»"]
  B --> C["En el mayorista: franja «Sin conexión · datos de hoy 08:10»"]
  C --> D["Compras > Lista de compras"]
  D --> E["Renglón: producto, cuánto comprar, último costo"]
  E --> F["Tocar la casilla = tildado (queda guardado en el celular)"]
  E --> G["Escanear (modo Mayorista)"]
  G --> H["Hoja: Pack de 12 a $24.000,00 → $2.000,00 c/u · último costo $1.850,00 · +8,1 % · precio sugerido"]
  H --> I["«Guardar este costo» [N1]"]
  H --> J["«Tildar en la lista»"]
  I --> K["Franja: «Sin conexión · 3 cambios por subir»"]
  J --> K
  F --> K
  K --> L["De vuelta con conexión: sube solo. Aviso «3 cambios subidos»"]
  L --> M{"¿Alguno rechazado?"}
  M -- Sí --> N["Franja en ámbar: «1 cambio no se pudo subir» → hoja con el motivo y «Descartar» o «Reintentar»"]
  M -- No --> B
```

- Agregar a mano algo que no estaba en la lista: «Agregar a la lista» con buscador (anda con la copia local).
- Si la copia tiene más de 24 h, la franja lo dice en ámbar: «Datos de ayer 19:40. Los precios pueden haber cambiado.»
- Sin `[N2]` las tildes igual quedan en el celular (lo pide RF-78), pero no viajan a la PC.

## 6. Foto rápida (AND-3)

```mermaid
flowchart TD
  A["Escanear, modo Foto"] --> B["Lee el código: «Yerba Playadito 1 kg · sin foto»"]
  B --> C["Encuadre cuadrado con guía sobre el visor"]
  C --> D["Sacar"]
  D --> E["Vista previa"]
  E --> F["«Quitar fondo» (usa IA, necesita conexión)"]
  E --> G["«Guardar así»"]
  E --> H["«Sacar otra»"]
  F --> I{"¿Salió bien?"}
  I -- Sí --> J["Antes / después · «Guardar» o «Volver a la original»"]
  I -- "Falló o sin cupo" --> K["«No se pudo quitar el fondo. Se guarda la original.»"]
  J --> L["Aviso «Foto guardada» y vuelve al visor para el próximo producto"]
  G --> L
  K --> L
```

- Pensado en tanda: 20 productos seguidos sin salir de la cámara. Un contador arriba dice «7 fotos en esta tanda».
- Productos › filtro «Sin foto» arma la lista de lo que falta.
- Sin conexión: la foto queda en la cola `[N2]` y el fondo se quita después, desde la ficha.

## 7. Vender desde el celular

```mermaid
flowchart TD
  A["Vender"] --> B{"¿Hay turno abierto en la caja?"}
  B -- No --> C["«La caja está cerrada. Se abre desde la PC.»"]
  B -- Sí --> D["Ticket vacío: «Escaneá o buscá un producto»"]
  D --> E["Escanear (modo Vender) o Buscar"]
  E --> F{"¿Pesable o precio libre?"}
  F -- Sí --> G["Hoja: gramos o importe"]
  F -- No --> H["Renglón en el ticket; total abajo, fijo"]
  G --> H
  H --> I["Tocar un renglón: hoja con cantidad + / − y «Quitar»"]
  H --> J["«Cobrar $12.350,00»"]
  J --> K["Cobro: Efectivo · Transferencia · QR · Fiado"]
  K -- Efectivo --> L["Paga con: billetes rápidos o importe → vuelto"]
  K -- Transferencia --> M["Esperando la transferencia… · «La vi, confirmar a mano»"]
  K -- QR --> N{"¿El QR de la caja está libre?"}
  N -- No --> N1["«La caja está cobrando otro QR. Esperá o elegí otro medio.»"]
  N -- Sí --> M
  K -- Fiado --> O["Elegir cliente, ver deuda y límite"]
  L --> P["Venta hecha · «Otra venta»"]
  M --> P
  O --> P
```

- Tarjeta con Point y pagos mixtos quedan en la PC: desde el celular, un medio por venta. (Decisión de diseño para no llevar al celular el flujo más delicado; se puede revisar.)
- **Vender necesita conexión con el local.** Sin conexión la pestaña lo dice y ofrece «Consultar precios», que sí anda.
- Cajón y ticket impreso: por defecto no abre el cajón ni imprime `[N9]`; «Imprimir ticket» queda como botón en «Venta hecha».
- Atrás desde el cobro vuelve al ticket sin perderlo. Salir de Vender con un ticket empezado lo deja ahí: el ticket es de este celular.

## 8. Publicar una oferta (AND-3)

```mermaid
flowchart TD
  A["Más > Ofertas"] --> B["Ofertas vigentes"]
  B --> C["Elegir de 1 a 6"]
  C --> D["«Publicar»"]
  D --> E["Vista previa de la imagen 1080×1350 · deslizar o tocar flechas para cambiar de diseño"]
  E --> F{"¿Falta la foto de algún producto?"}
  F -- Sí --> G["«Tomar foto ahora» o «Usar diseño sin foto»"]
  G --> E
  F -- No --> H["Texto: «Proponer con IA» o escribirlo"]
  H --> I["«Compartir»"]
  I --> J{"¿El celular puede compartir?"}
  J -- Sí --> K["Hoja de Android: WhatsApp, Estados, Instagram…"]
  J -- No --> L["«Guardar la imagen» + «Copiar el texto»"]
  K --> M["Vuelve a la app: «¿La publicaste?» Sí / Todavía no"]
```

- Cambiar de diseño se puede deslizando, pero también con dos flechas visibles.
- «Proponer con IA» gasta cupo del asistente y lo dice («Te quedan 27 de 30 hoy»).

## 9. Inicio del Dueño y asistente

```mermaid
flowchart TD
  A["Inicio"] --> B["Hoy: vendido, cantidad de ventas, quién abrió la caja"]
  A --> C["Para resolver (solo lo que tiene algo)"]
  C --> C1["Cobros a revisar → Cobros recibidos"]
  C --> C2["Etiquetas sin imprimir → Etiquetas"]
  C --> C3["Facturas en trámite → detalle (resolver, en la PC)"]
  C --> C4["Clientes que deben → Clientes"]
  C --> C5["Avisos de salud → Avisos"]
  A --> D["Tocar «Hoy» → Detalle del día: por medio de pago, diferencia del último cierre, tope por CUIT"]
  A --> E["«Preguntale al asistente»"]
  E --> F["Conversación: pregunta escrita o sugerida"]
  F --> G["Respuesta + «Datos usados»"]
  F --> H["Adjuntar foto de boleta → «Cargala» → borrador → confirmar"]
```

- «Para resolver» nunca muestra renglones en cero. Si no hay nada: «Nada pendiente. Todo al día.»
- Lo que solo se resuelve en la PC lleva la leyenda «Se resuelve en la PC» y no ofrece un botón que no va a funcionar.
- Bajar con el dedo actualiza; además hay «Actualizar» en el menú de la barra.

## 10. Sin conexión: estados y qué anda

```mermaid
stateDiagram-v2
  [*] --> AlDia
  AlDia: Al día · datos de hace N min
  SinRed: Sin conexión · datos de HH.MM
  Viejo: Sin conexión · datos de ayer (ámbar)
  Subiendo: Subiendo N cambios…
  Rechazo: N cambios no se pudieron subir (ámbar)

  AlDia --> SinRed: se corta
  SinRed --> Viejo: pasan 24 h
  SinRed --> Subiendo: vuelve la conexión con cambios
  Viejo --> Subiendo: vuelve la conexión con cambios
  SinRed --> AlDia: vuelve sin cambios
  Viejo --> AlDia: vuelve sin cambios
  Subiendo --> AlDia: todo subió
  Subiendo --> Rechazo: alguno falló
  Rechazo --> AlDia: descartar o reintentar
```

| Función | Sin conexión | Qué dice |
|---|---|---|
| Buscar y consultar productos | Sí, con la copia | «Precio de la copia de las 08:10» |
| Calculadora de pack | Sí | — |
| Lista de compras y tildes | Sí | «Se sube cuando vuelva la conexión» |
| Faltantes, costo visto, vencimiento, foto, nota | Sí, a la cola `[N2]` | Suma a «cambios por subir» |
| Cambiar precio, alta de producto | No | «Sin conexión con el local. El precio no se cambió.» |
| Etiquetas | No se imprime; se puede dejar pedida `[N2]` | «Queda pedida; sale cuando vuelva la conexión» |
| Vender y cobrar deudas | No | «Para vender hace falta conexión con el local.» |
| Tablero, cobros recibidos, asistente | No; muestra lo último visto con su hora | «Lo último que se vio, 08:10» |

Regla: lo que **toca plata** (precios, ventas, cobros) nunca se guarda para después. Lo que es **anotación** (tildes, faltantes, costos vistos, fotos, notas) sí.

## 11. Botón y gesto Atrás

| Estoy en | Atrás hace |
|---|---|
| Una hoja abierta | Cierra la hoja |
| Un diálogo | Lo cancela (igual que «Cancelar») |
| Teclado abierto | Baja el teclado |
| Cámara con hoja de resultado | Cierra la hoja; la cámara sigue |
| Cámara sin hoja | Sale de la cámara |
| Pantalla interior (Ficha, Etiquetas, Cobro…) | Vuelve a la anterior |
| Hoja o pantalla con cambios sin guardar | Pregunta «¿Salir sin guardar?» · Seguir editando / Salir |
| Una pestaña de la barra que no es Inicio | Va a Inicio |
| Inicio | Sale de la app |
| Esperando un cobro (transferencia o QR) | **No** cancela el cobro: pregunta «¿Cancelar el cobro?» |

Cada pestaña recuerda dónde estaba: si estoy en la ficha de un producto, voy a Compras y vuelvo, sigo en la ficha. Tocar la pestaña activa vuelve a su raíz.

## 12. Revisión rápida contra las 10 heurísticas (sobre el flujo, antes de dibujar)

| # | Heurística | Cómo la cubre el flujo | Riesgo abierto |
|---|---|---|---|
| 1 | Estado visible | Franja de estado en todas las pantallas; aviso tras cada acción | Que la franja se vuelva paisaje: en «Al día» va chica y sin color |
| 2 | Lenguaje del usuario | «Se acabó», «Para resolver», «Costo visto», «Por subir» | Probar «Vincular» contra «Emparejar» (la PC dice «Emparejar») |
| 3 | Control y libertad | «Deshacer» en precio, tilde, ítem del ticket; Atrás definido | Deshacer un precio con etiqueta ya impresa deja una etiqueta vieja en la góndola: avisarlo |
| 4 | Consistencia | Mismas palabras y colores que la PC; mismo lugar para la acción principal (abajo) | — |
| 5 | Prevención | Precio y venta no se encolan sin conexión; aviso de grupo de precio antes de guardar | Teclado numérico: validar coma y punto |
| 6 | Reconocer | Modos de la cámara con nombre a la vista; «Para resolver» en vez de menús | 5 modos pueden ser muchos: Control aparece solo si se aprueba N3 |
| 7 | Eficiencia | Cámara que no se cierra; modo recordado; 3 toques para cambiar un precio | — |
| 8 | Minimalismo | Inicio solo muestra lo que tiene algo | «Más» puede crecer: agrupar en 3 bloques |
| 9 | Errores | Cada error dice qué pasó y qué hacer | — |
| 10 | Ayuda | Pantalla de permiso de cámara; estados vacíos que enseñan | Falta decidir si hay una ayuda corta en «Más» |

## 13. La compra en el mayorista hecha por un empleado (ver `01-alcance.md` §8)

Reemplaza a la «Lista de compras» de la sección 5 cuando quien compra no es el Dueño. Si compra el Dueño, es el mismo flujo sin el paso de mandar.

```mermaid
flowchart TD
  subgraph DUENO["Dueño (PC o celular)"]
    D1["Compras > Lista sugerida del mayorista"] --> D2["Ajusta cantidades. Cada renglón trae su motivo [N12]"]
    D2 --> D3["Tope de gasto, efectivo entregado, «consultame si sube más de 10 %» [N13]"]
    D3 --> D4["«Mandar al celular de Marta» [N11]"]
  end

  D4 --> E1
  subgraph EMPLEADO["Empleado, en el mayorista, sin conexión"]
    E1["Inicio: «Compra en Maxiconsumo · 38 productos · hasta $250.000,00»"] --> E2["Compra de hoy: por rubro. Arriba fijo: «Llevás $0,00 de $250.000,00»"]
    E2 --> E3["Tocar un renglón o escanear el producto"]
    E3 --> E4["Hoja: «2 bultos de 12» · último costo $2.410,00 · campo «¿Cuánto sale hoy el bulto?»"]
    E4 --> E5{"¿Cuánto más caro?"}
    E5 -- "Igual o menos" --> E6["«Lo llevé»"]
    E5 -- "Hasta el tope" --> E6
    E5 -- "Más que el tope" --> E7["«18 % más caro · consultá antes de llevar» · Avisarle al Dueño (WhatsApp) / Lo llevo igual / No lo llevo"]
    E4 --> E8["«Llevé menos» · «No había» · «Llevé otro» (escanear el reemplazo)"]
    E6 --> E2
    E7 --> E2
    E8 --> E2
    E2 --> E9["«Vi una oferta»: escanear algo que no estaba, cargar precio, Avisarle al Dueño [N1]"]
    E9 --> E2
    E2 --> E10["«Terminar la compra»"]
    E10 --> E11{"¿Quedó algo sin responder?"}
    E11 -- Sí --> E12["«Faltan 4 productos sin marcar» · Verlos / Marcar como «No había»"]
    E12 --> E2
    E11 -- No --> E13["Foto de la boleta (una o varias hojas)"]
    E13 --> E14["Resumen: gastaste $241.850,00 · te dieron $250.000,00 · devolvés $8.150,00"]
  end

  E14 --> S1["Sube solo al volver la conexión [N2]"]
  S1 --> P1["Dueño, en la PC: compra armada con la boleta leída y las diferencias con lo marcado"]
  P1 --> P2["Confirma costos y precios (el empleado nunca los cambia)"]
```

- En la lista, las fichas de arriba filtran: «Todo» · «Falta comprar» · «Solo lo que se acabó».
- Cada respuesta se puede cambiar tocando de nuevo el renglón; «Deshacer» aparece 5 s después de cada una.
- Si el pedido cambia en la PC mientras el empleado está comprando, al recuperar conexión la app avisa «El Dueño cambió el pedido: 2 productos nuevos» y los suma sin borrar lo ya respondido.
- Atrás desde «Compra de hoy» no pierde nada: todo queda guardado en el celular renglón por renglón.

## 14. Imprimir desde el celular (lo que más pidió el Dueño)

Tres casos: un producto en la góndola **sin precio a la vista**, un producto **recién cargado** desde el celular, y **el cartel de una oferta**. Todo sale por la Epson de la caja; las rutas ya existen (`/api/etiquetas`, `/api/carteles/imprimir`).

```mermaid
flowchart TD
  A["Imprimir (barra de abajo)"] --> B["Etiquetas para imprimir: la cola, con casilla por renglón"]
  A --> C["Carteles de oferta"]

  B --> B1["«Escanear para agregar» → cámara en modo Etiqueta"]
  B1 --> B2["Cada lectura suma una etiqueta. No se cierra la cámara"]
  B2 --> B3["«Imprimir 7 etiquetas»"]
  B --> B3
  B3 --> B4{"¿Imprimió?"}
  B4 -- Sí --> B5["«7 etiquetas impresas»"]
  B4 -- "Falló en la 4" --> B6["«Salieron 3. La impresora se frenó: revisá el papel.» · Reintentar las 4 que faltan"]
  B4 -- "Sin conexión" --> B7["«Quedan pedidas. Salen cuando vuelva la conexión.» [N2]"]

  D["Alta rápida de un producto (cámara: código que no existe)"] --> D1["Nombre sugerido, precio, rubro"]
  D1 --> D2["Llave «Imprimir la etiqueta ahora» (prendida)"]
  D2 --> D3["«Guardar producto»"] --> B4

  E["Ficha de producto o hoja del escáner"] --> E1["«Imprimir etiqueta» (un toque)"] --> B4

  C --> C1["Ofertas vigentes, con casilla"]
  C1 --> C2["Elegir modelo de cartel (los que ya existen en la PC)"]
  C2 --> C3["Vista previa"]
  C3 --> C4["«Imprimir 2 carteles»"] --> B4
  C3 --> C5["«Compartir» → ver sección 8"]
```

- **Un toque** desde la ficha o desde la hoja del escáner: no pregunta nada, imprime y avisa. Si el producto es pesable, la etiqueta sale con precio por kilo y por 100 g.
- **Modo Etiqueta** de la cámara: para recorrer una góndola entera. Cada lectura vibra y suma; abajo queda fijo «Imprimir 7 etiquetas». «Deshacer» saca la última.
- Mientras imprime, el botón dice «Imprimiendo 3 de 7…». La Epson está lejos: el celular tiene que decir qué pasó sin ir a mirar.
- La cola es la misma que ve la PC (`Alt+E`).
- El cartel de oferta usa los modelos ya cargados en la PC; desde el celular no se editan.

## 15. Vender desde el celular: qué pasa si se corta la luz

Vender quedó en «Más» porque se va a usar poco. Un aviso que cambia para qué sirve:

- **Sin luz, la PC se apaga, y con ella el sistema y la impresora.** El celular no tiene a quién venderle: «Vender» necesita el servidor prendido. Solo anda si la PC y el router están en una UPS.
- Para ese caso se propone **«Sumar precios»** (Más › Vender, cuando no hay conexión): escaneás lo que lleva el cliente, usa los precios de la copia guardada y te da el total para cobrar. **No registra la venta**: es una calculadora. Al final muestra la lista para pasarla a la caja cuando vuelva la luz. No necesita backend.
- Guardar ventas hechas sin conexión para subirlas después **no se recomienda**: toca plata, stock y facturación, y un error ahí es caro.

## 16. Vender sin sistema y pasar las ventas a la caja (N15, 2026-12-27)

Reemplaza el último punto del §15: guardar ventas sin sistema **sí** se propone, con estas defensas. Análisis en `01-alcance.md` §10.

```mermaid
flowchart TD
  A[Más › Vender] --> B{¿Hay sistema?}
  B -- Sí --> C[Vender normal]
  B -- No --> D[Vender sin sistema: precios de la copia, con su hora]
  D --> E[Escanear o buscar · peso a mano]
  E --> F[Cobrar: efectivo, transferencia, QR o fiado]
  F --> G[Venta guardada en el celular]
  G --> D
  G --> H{¿Volvió el sistema?}
  H -- Sí --> I[Pasar a la caja: resumen por medio]
  I --> J[Cruce de cada pago digital con los cobros recibidos]
  J --> K[Pasar N ventas · PIN si es cajero]
  K --> L[Stock descontado · facturas de lo que coincide]
  J --> M[No aparece: entra sin facturar hasta decidir]
```

- Atrás en «Vender sin sistema» con renglones cargados pregunta antes de descartar.
- Las ventas guardadas no se pueden borrar desde el celular sin PIN; se ven en la lista de arriba a la derecha.
- Si dos celulares vendieron, cada uno pasa las suyas; la clave única evita duplicados.
