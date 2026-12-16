# Diseño — T-PC5-03 Carteles de ofertas (todos los formatos, ADR 0068)

15 bocetos en `../pos-rediseno/bocetos/T-PC5-03/project/<Nombre>.dc.html`; PNG en `…/render/` (1366×768). Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC5-03 PANTALLAS="OfertasSeleccion OfertaGuardada CartelMostrador CartelImpreso CartelEnCola CartelGondola CartelGondolaSinNeto CartelEstante CartelVidriera CartelFiambre CartelLote CartelLista CartelCargando CartelNoExiste CartelError"`. Tercera vuelta; reemplaza al modal sobre `CartelImprimir`. **Aprobado por el Dueño (2026-12-16).**

| Artboard | Estado | Carteles copiados del lienzo |
| :--- | :--- | :--- |
| `OfertasSeleccion` | Lista con casillas y barra «3 elegidas» | base `Ofertas` (T-PC5-01), casilla de `Etiquetas` |
| `OfertaGuardada` | Ficha vigente: «Oferta guardada.» + «Imprimir cartel» | base `OfertaConVentas`; aviso guía 3.9 |
| `CartelMostrador` | Mostrador, oferta de precio, «Precio gigante» | `Cartel80Vertical2` |
| `CartelImpreso`, `CartelEnCola` | Después de «Imprimir»: salió / no salió | ídem |
| `CartelGondola`, `CartelGondolaSinNeto` | Góndola, «Estrella», con y sin «Precio por kilo» | `Cartel80Horizontal2` |
| `CartelEstante` | Estante, 2x1 | `Cartel80Horizontal2` (tira) |
| `CartelVidriera` | Vidriera, por cantidad, 2 por hoja | `CartelA4H` ×2 + corte de `CartelA4x2` |
| `CartelFiambre` | Vidriera, combo de fiambrería | `FiambreA4`, `CartelA4x2` |
| `CartelLote` | Tres ofertas a la vez | `Cartel80Vertical`, `Cartel80Vertical2` |
| `CartelLista` | Ticket «Lista de ofertas» | `Cartel80Vertical2` |
| `CartelCargando`, `CartelNoExiste`, `CartelError` | Cargando, 404, 500 | `CobroQR`, `PublicarNoCarga` |

Marco: modal de 1240×700 (guía 2.3), tarjetas y chips de `CartelImprimir`, contador − 1 + de `Devolucion`, segmentado 3.2. **Los carteles son los SVG del lienzo sin tocar: por eso cada miniatura muestra el producto de ejemplo del lienzo. En la app, todas muestran la oferta abierta.**

## Textos fijados
- Contrato: «Esa oferta no existe.», «Algo falló. Probá de nuevo.». Pedido del Dueño: «Dónde va», «Modelo», «Destacar», «Copias», «Guardar PDF», «Imprimir», «Oferta guardada.», «Imprimir cartel», «Imprimir carteles», «Lista de ofertas». Lienzo: nombres de los modelos, «Vertical», «Horizontal». Maestro (RF-16): no dicta textos.
- Propios: «Góndola / Epson · horizontal», «Mostrador / Epson · vertical», «Estante / Epson · tira», «Vidriera / Hoja A4», «Por hoja» (1 · 2 · 4), «Cinta», «De la semana», «2x1», «Por cantidad», «Fiambrería», «Combo», «3 elegidas», «Carteles · 3 ofertas», «Imprimir 3 carteles», «✓ Impreso», «! En cola», «La impresora no responde.», «Cargando…», «Reintentar», «Cartel» (botón de fila y ficha).

## Decisiones
1. **Tres columnas en una pantalla:** «Dónde va» (tarjetas a la izquierda, como `CartelImprimir`), «Modelo» (galería) y la vista previa. «Mostrador o heladera» quedó en «Mostrador». Con Vidriera, «Por hoja» y la orientación aparecen debajo de las tarjetas.
2. **Galería:** solo los modelos que sirven al tipo y al medio. Si hay uno solo (2x1 en Estante), se muestra igual, ya elegido.
3. **«Destacar» solo en Vidriera** (moldes A4). En los de 80 mm lo que se destaca es el modelo (Estrella = ahorro, Cinta = %). **«Copias» solo en la Epson.** «Guardar PDF» solo en Vidriera.
4. **Orientación:** de a 2 siempre horizontal y fiambrería siempre vertical; la otra opción se ve apagada. **Contenido neto:** sin el dato, el cartel sale sin «Precio por kilo»; no hay aviso.
5. **Después de imprimir** el modal queda abierto: «✓ Impreso» a la izquierda del pie; si la impresora falla, «! En cola» + «La impresora no responde.» (sale sola por la cola de etiquetas).
6. **Lote:** un solo «Dónde va» y «Copias» para todas; cada oferta sale con su modelo (el último usado para su tipo). No se cambia desde ahí.
7. **Lista de ofertas:** sin modelo que elegir (cuáles ofertas: ver «Aprobado»). **Barra de selección** azul (familia info) entre los filtros y la tabla, con ✕ para soltar la selección.
8. **Lista:** casilla de 44 a la izquierda; el título más largo se corta con «…». Errores con los botones del pie apagados.
9. Sin dibujar: 4 por hoja, venta cruzada, «Recuerda la última elección», 1920. Combinaciones nuevas: galería de miniaturas-botón; barra de selección; estado en el pie.

## Aprobado por el Dueño (2026-12-16), con dos ajustes ya aplicados
1. **Fiambrería:** el molde sale sin «— oferta de la semana —» (ese dato no existe en la oferta).
2. **«Lista de ofertas»:** botón fijo en la cabecera de Ofertas (todas las vigentes); el de la barra imprime solo las elegidas.
3. **Venta cruzada:** Góndola, Mostrador y Estante apagados; en un lote se saltea y el botón dice cuántos salen («Imprimir 2 carteles»).
4. En 80 mm lo destacado lo decide el modelo. El nombre del comercio sale de `nombre_fantasia`; sin él no va la línea. Sin tecla.
