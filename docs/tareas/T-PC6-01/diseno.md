# Diseño — T-PC6-01 Listas de corredores con IA

Bocetos en `../pos-rediseno/bocetos/T-PC6-01/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC6-01/render/<Nombre>.png` (1366×768). Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC6-01 PANTALLAS="…"`. **Para aprobar** (29 artboards; nada aprobado todavía).

| Artboard | Estado |
| :--- | :--- |
| `ProveedoresListas` | Entrada: secundario «Listas de corredores» en Compras › Proveedores |
| `Listas` · `ListasHayMas` · `ListasBusqueda` | Comparación: con datos · con `hay_mas` · buscando «yerba» |
| `ListasVacia` · `ListasSinResultados` · `ListasNoCarga` | Sin listas · búsqueda sin resultados · error al cargar |
| `ListaSubir` · `ListaSubirArchivo` · `ListaLeyendo` | Proveedor + archivo: vacía · lista para leer · espera |
| `ListaErrorArchivo` · `ListaErrorPesado` · `ListaErrorTope` · `ListaErrorIADesactivada` · `ListaErrorSinClave` · `ListaErrorSinConexion` | Errores al leer: 400 · 413 · 429 · 409 · 409 · 503 |
| `ListaRevision` · `ListaMotivos` · `ListaDescartadas` · `ListaYaCargada` | Revisión: 3 buenas, 3 dudosas, 2 bloqueadas · los 9 motivos · renglones sin leer · `ya_cargada` |
| `ListaEditarLinea` | Modal: producto, pack y costo |
| `ListaGuardar` · `ListaGuardarErrorFecha` · `ListaRepetida` | Confirmar con vigencia · fecha inválida · 409 `lista_repetida` con «Guardar igual» |
| `ListaVencida` · `ListaErrorYaGuardada` · `ListaErrorCentavo` | 410 · 409 `lista_ya_cargada` · 400 costo menor a un centavo |
| `ListasGuardada` · `ListasGuardadaAvisoArchivo` | Guardada: vuelve a la comparación · con `aviso_archivo` |

Base: `Boleta*` (T-PC5-09, aprobados: subir, leyendo, revisión, editar línea, repetida, errores), `Proveedores` (T-DIS-06), `Reposicion*` (T-PC6-02: vacío y error de carga), `Rentabilidad` («≈ Estimado»). Guía: 2.1, 2.3, 3.1, 3.4, 3.5, 3.8, 3.9, 3.10, §7 «Desplegable» y «Subpágina». «Elegir producto» usa `BoletaElegirProducto` tal cual (no se redibujó).

## Decisiones
1. Entra por Compras › Proveedores (secundario «Listas de corredores»): son precios de proveedores y la cabecera de Compras queda con sus tres secundarios.
2. La sección abre en la comparación (lo que anda sin internet ni IA); «+ Subir lista» es la primaria. Subir y revisar son subpáginas con la misma miga.
3. Comparación: una fila por producto y adentro una línea por cotización, la mejor primero en negrita con «✓ Mejor»; «Desde» es la `vigencia_desde`. Con un solo proveedor, o `diferencia_max_pb` nulo, la diferencia es «—». «≈» marca el costo actual estimado.
4. Sin internet la comparación se ve igual que `Listas`, sin aviso; la falta de conexión aparece recién al leer (`ListaErrorSinConexion`). Por eso no hay artboard aparte.
5. Subir: un solo botón «Elegir archivo» (sin webcam) y, a la derecha, nombre y peso del archivo elegido; no se muestra el contenido.
6. Revisión: la tabla de `BoletaRevision` sin cantidad ni total. «Por unidad» lleva debajo «Actual $…» (`costo_vigente`) y «Otro proveedor» es `mejor_otra_cotizacion` con proveedor y fecha. El proveedor va en el `h1` y no se cambia (el contrato lo toma de la lectura).
7. Confirmar: «Guardar lista» abre un modal con «Vigente desde» (hoy por defecto) y la frase de la cotización; el botón dice «Guardar 3 cotizaciones». Al guardar vuelve a la comparación con el aviso.
8. Motivos: los ocho aprobados en boletas, más «Muy distinto del costo actual.» para `variacion_grande` (el contrato no da el porcentaje, así que no hay chip «Subió X%»).
9. Tope, IA desactivada y sin clave: aviso ámbar sin botón y «Leer lista» deshabilitado. 503 y archivo inválido: aviso rojo, y se reintenta con el mismo «Leer lista».
10. Combinaciones nuevas: fila de tabla con varias líneas por producto; aviso azul de una línea (`ListasHayMas`).

## Preguntas
1. ¿Entrada por Proveedores (decisión 1)? Alternativa: cuarto secundario en Compras (entra justo, queda apretado). Sugerencia: Proveedores.
2. ¿Hace falta «Sacar con la webcam» como en boletas? Sugerencia: no; las listas llegan en PDF.
3. `pack_invalido` también cubre un pack fuera de 1 a 9999 y solo dibujé «Un pesable no va por pack.». Sugerencia: sumar «El pack no es válido.» para ese caso.
4. La API no da la fecha de carga de `ya_cargada` ni hay historial: el aviso no tiene botón. ¿Alcanza? Sugerencia: sí.
5. Tras guardar no se puede filtrar la comparación por lo recién guardado (el lote de `producto_id` es interno). Sugerencia: dejarlo así.
6. ¿Una cotización vieja se marca distinto? El contrato no fija antigüedad máxima. Sugerencia: no, solo la fecha.
7. Textos míos, ¿van?: «Hay más productos. Buscá por nombre para verlos.», «Todavía no hay listas.», «Ninguna cotización de «oreo».», «3 cotizaciones guardadas.», «Es una cotización. No cambia costos ni precios.», «Este archivo ya se guardó como lista.», «Puede tardar un minuto.», «Leer lista manda el archivo a Google.», «PDF, JPG o PNG de hasta 10 MB.».
