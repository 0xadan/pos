# Auditoría del backend: huecos de catálogo, ofertas e IA

Fecha: 2026-12-26. Árbol de `frontend/desde-cero` tal como está, con cambios sin commitear. Completa `catalogo-ofertas-compras.md` y no repite IA-1, OFE-1, CAT-1 ni IA-2.

Las pruebas (`TestAud2_*`) corrieron en una copia temporal del backend, no en el repo. Las rutas son relativas a `backend/internal/`.

**Resumen:** nada crítico ni alto. Hay 2 hallazgos medios y 8 bajos. Lo que sale a Gemini coincide con CLAUDE.md y los ADR, salvo el matiz de IA2-3.

## Hallazgos

### CAT2-1 — Dos productos del mismo grupo con precios distintos en una compra: uno se pierde sin aviso
- Gravedad: Medio
- Módulo y archivos: `catalogo/servicio/compras_precios.go:24` (`AplicarPreciosCompra`)
- Regla que rompe: RF-93 (un grupo tiene un solo precio) y RF-72
- Qué pasa: Yogur Frutilla y Yogur Vainilla son del mismo grupo, a $1.200. En «Precios para revisar» se tildan los dos, con $1.500 y $1.400. Los dos quedan a $1.400, sin error. El historial de cada uno muestra $1.200 → $1.500 → $1.400 y la respuesta dice 4 precios cambiados, cuando son 2.
- Cómo se comprobó: prueba `TestAud2_HermanosDistintoPrecio`. El servicio controla productos repetidos, no grupos. La pantalla tampoco lo frena: `frontend/src/components/compras/AlertasCosto.svelte` muestra una fila editable por producto. La prueba existente `TestGrupo_Compra_DosHermanos_GanaElUltimo` fija ese criterio para el costo que trae la compra, no para el precio que escribe el Dueño.
- Arreglo sugerido: agrupar el pedido por grupo de precio antes de escribir. Con el mismo precio se aplica una vez; con precios distintos se rechaza y se nombran los productos.
- Esfuerzo: S

### OFE2-1 — El aviso de venta cruzada promete más ahorro que el real cuando se pisa con otra oferta
- Gravedad: Medio
- Módulo y archivos: `pos/dominio/ofertas.go:613,634` (`AvisoCruzada`); texto en `pos/servicio/ofertas.go:311`
- Regla que rompe: RF-84 («Entre varias, sale la que más ahorra») y RN-18 (las ofertas no se acumulan)
- Qué pasa, con pan a $1.000, 100 g de queso a $1.200 y una cruzada de $300:
  - Si el pan ya está en oferta a $800, el aviso dice «$300 menos», pero al sumar el queso el ahorro es de $100: la cruzada reemplaza la oferta del pan.
  - Si el queso tiene una oferta que descuenta $400, el aviso dice $300, el cliente ahorra $400 y la cruzada nunca se aplica.
- Cómo se comprobó: prueba `TestAud2_Cruzada`, que compara el total antes y después. Dos ofertas que se pisan se pueden guardar (`TestOfertas_SePisan`), así que el caso existe. El cobro es correcto; lo que está mal es el importe anunciado.
- Arreglo sugerido: calcular el ahorro como `AvisoFaltaUna` (`pos/dominio/ofertas_falta_una.go:46`), que prueba en una copia del ticket con todas las ofertas, y no avisar si la cruzada no entraría. Con eso también se elige bien entre las dos clases de aviso.
- Esfuerzo: M

### IA2-1 — Una boleta larga que llega cortada se informa como error genérico
- Gravedad: Bajo
- Módulo y archivos: `compras_ia/adaptadores/gemini/boleta.go` (`filasModelo`), `compras_ia/adaptadores/http/boleta.go:398`, `config/ia.json` (`max_output_tokens` 8192)
- Regla que rompe: consistencia con listas (`gemini/lista.go:83`), que sí avisa «es muy larga, subila por partes»
- Qué pasa: Gemini responde `status: "incomplete"`, la lectura cuenta para el tope diario y el Dueño no sabe que tiene que partir la boleta. Al reintentar pasa lo mismo.
- Cómo se comprobó: prueba `TestAud2_BoletaCortada`: devuelve «respuesta inválida» y no la marca como cortada. Un renglón típico ocupa unas 183 letras de JSON. Estimo que el tope se llena cerca de los 100 a 130 renglones, aunque el dominio acepta 200; esa cuenta no está medida contra Gemini.
- Arreglo sugerido: mover la detección de «cortada» a la función compartida, darle su mensaje a la boleta y revisar si le corresponde un tope propio, como a las listas.
- Esfuerzo: S

### IA2-2 — `compras_resumen` pierde el total con muchos proveedores
- Gravedad: Bajo
- Módulo y archivos: `compras_ia/adaptadores/herramientas/compras.go:93`; recorte en `compras_ia/servicio/asistente.go:739,976`
- Regla que rompe: el mismo problema que B15, ya corregido en `ventas_resumen`
- Qué pasa: el resultado es un `map`, que se escribe en orden alfabético, así que `por_proveedor` y `total` van al final y son lo primero que se corta al pasar los 16 KiB. El modelo sabe que está recortado, pero no recibe el total.
- Cómo se comprobó: prueba `TestAud2_ComprasLargo` con 100 compras. Con 35 proveedores entra (16.078 bytes); con 40 se corta (16.598) y falta el total. Hace falta un período largo con muchos proveedores.
- Arreglo sugerido: usar un struct con los totales y `por_proveedor` primero y `compras` al final, y la misma prueba que ya tiene ventas.
- Esfuerzo: S

### IA2-3 — El filtro de documentos del asistente deja pasar un DNI con puntos y un teléfono con espacios
- Gravedad: Bajo
- Módulo y archivos: `compras_ia/servicio/asistente.go:457` (`validarTexto`)
- Regla que rompe: ADR 0058, punto 3 («rechaza DNI, CUIT, teléfonos»)
- Qué pasa: «el DNI 30.123.456 me debe» y «llamá al 11 5555-1234» se mandan a Gemini. «30123456» y «20-30123456-7» se rechazan.
- Cómo se comprobó: prueba `TestAud2_Documento`. Es discutible: el mismo ADR define el filtro como «corridas de 7 o más dígitos», y eso se cumple. El texto lo escribe el Dueño; el sistema nunca agrega documentos.
- Arreglo sugerido: contar los dígitos sin los puntos, espacios y guiones que haya entre ellos, y cuidar que «$1.500.000» siga pasando.
- Esfuerzo: S

### IA2-4 — Una compra anulada sigue ocupando su boleta
- Gravedad: Bajo
- Módulo y archivos: `compras_ia/servicio/boleta.go:572,583`; `catalogo/adaptadores/sqlite/compras.go:120`; `catalogo/servicio/compras.go:178`
- Regla que rompe: RF-65 (se anula una compra mal cargada para cargarla bien)
- Qué pasa: se confirma una boleta con un error y se anula la compra. Volver a confirmar esa lectura da «Esa boleta ya se cargó como compra», aun aceptando la repetida. Hay que leer la foto otra vez, lo que gasta un lugar del tope, y aceptar «boleta repetida».
- Cómo se comprobó: prueba `TestAud2_BoletaOtroProveedorYAnulada`, que anula con `AnularCompra`. La salida existe, por eso es bajo. El índice único de la migración 0044 obliga a que cada compra tenga su propio archivo.
- Arreglo sugerido: que la búsqueda por imagen no cuente las anuladas y que el mensaje diga que la compra anterior está anulada.
- Esfuerzo: S

### IA2-5 — El backend acepta confirmar una boleta con otro proveedor
- Gravedad: Bajo (pasa solo por la API)
- Módulo y archivos: `compras_ia/servicio/boleta.go:672` (`ConfirmarBoleta`)
- Regla que rompe: consistencia con listas, que devuelve `ErrListaOtroProveedor` (`compras_ia/servicio/lista.go:509`)
- Qué pasa: una boleta leída para el proveedor 1 se guarda como compra del 2, sin aviso.
- Cómo se comprobó: la misma prueba de IA2-4. La pantalla toma el proveedor de la lectura. Ningún ADR dice que se pueda cambiar.
- Arreglo sugerido: comparar con el proveedor de la lectura, igual que en listas.
- Esfuerzo: S

### OFE2-2 — Una oferta con ventas y un producto de baja no admite cambios de título ni de fecha
- Gravedad: Bajo
- Módulo y archivos: `ofertas/servicio/ofertas.go` (`Modificar`, que llama a `armar` antes de mirar si tiene ventas)
- Regla que rompe: AD-5 (con ventas se puede cambiar el título y acortar la vigencia)
- Qué pasa: un combo de hamburguesa y pan ya vendido, con el pan dado de baja. Acortar la vigencia o cambiar solo el título responde «Ese producto no existe o está dado de baja.».
- Cómo se comprobó: prueba `TestAud2_BajaYAcortar`. «Terminar» funciona, y ese combo ya no se puede armar en la caja, así que el efecto es chico.
- Arreglo sugerido: con ventas, comparar contra lo guardado y no exigir que los productos sigan activos.
- Esfuerzo: S

### CAT2-2 — En el alta se pierde la foto del supermercado si nadie conoce el nombre
- Gravedad: Bajo
- Módulo y archivos: `catalogo/servicio/ean.go:124` (`ConsultarEAN`)
- Regla que rompe: ADR 0135, punto 3 (en el alta, las fuentes de foto se consultan a la vez que la cadena)
- Qué pasa: Carrefour tiene la foto, pero Open Food Facts y Precios Claros no conocen el código. La respuesta es `no_encontrado` sin foto, aunque la foto quedó en `cache_ean`. La segunda consulta da lo mismo.
- Cómo se comprobó: prueba `TestAud2_FotoSinDatos`. La pantalla ya toma la foto en cualquier estado (`frontend/src/lib/consultaEAN.svelte.ts`). Con el producto guardado, la foto se puede pedir desde la ficha.
- Arreglo sugerido: devolver la foto también con `no_encontrado` y con `sin_conexion`.
- Esfuerzo: S

### CAT2-3 — Código que solo usan las pruebas (sigue B13)
- Gravedad: Bajo
- Módulo y archivos, además de lo que ya lista ARQ-10:
  - Sin ningún uso: `ContarModelosSubidosActivos` (`catalogo/adaptadores/sqlite/modelos_etiqueta.go:92` y su puerto en `catalogo/servicio/servicio.go:296`).
  - Solo en pruebas: `CambiarPrecios` (`catalogo/servicio/productos.go:298`), `CrearProductoConCodigo` (`productos.go:743`), `FijarConsultorEAN` (`catalogo/servicio/ean.go:39`), `HostsAPI` (`catalogo/adaptadores/openfoodfacts/cliente.go:67`), `Simular` (`ofertas/servicio/ofertas.go:553`) y `EncolarEImprimir` (`ofertas/servicio/cola_cartel.go:237`).
- Regla que rompe: sin código muerto
- Qué pasa: esas pruebas cubren caminos que el programa no usa. `CambiarPrecios` y `Simular` parecen la entrada vigente y no lo son.
- Cómo se comprobó: búsqueda de cada nombre en todo el código que no es de prueba. No se cuentan los ajustes de prueba (`FijarPlazoCadenaEAN`, `FijarRedondeoPrecio`) ni los adaptadores falsos.
- Arreglo sugerido: pasar las pruebas al camino real y borrar las funciones.
- Esfuerzo: M

## Las 9 sospechas del informe anterior

| # | Resultado |
|---|---|
| 1. Hermanos de grupo con precios distintos | Confirmada: CAT2-1 |
| 2. Huella del aumento en pesos | Cierta, sin efecto en pantalla. Sin múltiplo da $3.312,34 y con el configurado $3.350, con la misma huella (`TestAud2_HuellaMultiplo`). La pantalla aplica el mismo pedido que mostró (`AumentoMasivo.svelte`, `pedidoVista`); solo pasa armando el pedido a mano por la API. Conviene sumar a la huella si el múltiplo vino en el pedido |
| 3. Foto sin datos | Confirmada: CAT2-2 |
| 4. Acortar vigencia con producto de baja | Confirmada: OFE2-2 |
| 5. Oferta de grupo en dos transacciones | Sigue como sospecha, abajo |
| 6. Aviso de cruzada con otra oferta mejor | Confirmada, y más amplia: OFE2-1 |
| 7. Proveedor de la boleta | Confirmada: IA2-5 |
| 8. Boleta de una compra anulada | Confirmada: IA2-4 |
| 9. `compras_resumen` cortado | Confirmada desde unos 40 proveedores: IA2-2 |

## Revisado y bien

**Qué sale a Gemini**
- Hay un solo camino de envío: `POST`, clave solo en `x-goog-api-key`, sin redirecciones ni reintentos, `store:false` en todos los pedidos y tope de tamaño en la respuesta. Los errores no llevan el cuerpo ni la dirección al registro.
- Categorías: nombre, marca, categoría y rubros. Fondo, boleta y lista: el archivo y una instrucción fija. Combos: solo nombres. Ofertas: además, precio de venta y vigencia, sin costos.
- Asistente: cada función arma su salida con una lista cerrada de campos. `cobros_recibidos` no lleva quién pagó, identificadores ni comisión; las ventas no llevan fiado; los renglones de texto libre se juntan en «Sin producto / varios». Los costos salen solo donde lo permite ADR 0058.
- La foto adjunta no va al modelo que conversa: solo una marca. `cargar_boleta` devuelve cantidades.

**Límites del asistente**
- El Dueño verificado se comprueba en cada paso. El catálogo es cerrado, de 16 funciones; una función o un argumento desconocidos se rechazan.
- 6 pasos, 90 segundos y un pedido por vez. El cupo se registra antes de llamar y cuenta aunque falle, así que no se saltea con errores ni con dos pedidos juntos.
- Los borradores y su paso se guardan en la misma transacción, siempre como borrador.

**Topes y archivos**
- Boleta, lista y fondo cuentan y anotan en la misma transacción, antes de llamar. La boleta leída desde el asistente usa el mismo tope.
- Fotos hasta 10 MiB, con el tipo comprobado por contenido. Nombres por UUID, carpetas 0700 y archivos 0600. La purga borra solo pendientes vencidos y sin compra.
- Texto malicioso dentro de una boleta o lista: el modelo no tiene funciones en esas lecturas, devuelve texto y Go lo valida. Nada se guarda sin revisión.

**Catálogo**
- Etiqueta de balanza: dígito verificador, el código exacto gana, PLU 100 a 399 y el importe tal cual, en enteros.
- Exportación de PLU: archivo atómico, pedido por outbox en la transacción del cambio. El importador también: las altas son siempre productos comunes y los cambios de un pesable pasan por `cambiarPreciosTx`.
- Modelos de etiqueta y cartel: SVG con lista blanca, sin enlaces ni entidades, se guarda la versión limpia, con topes de tamaño.
- Faltantes, sinónimos y búsqueda: conformes. El texto se escapa en las consultas y los resultados tienen tope.
- Las rutas con costos, IA o configuración están vedadas al Cajero.

## Sospechas sin comprobar

1. `ofertas/servicio/ofertas.go` (`Crear` y `Modificar` de un grupo): los productos se leen en una transacción y se guardan en otra. Un producto sumado al grupo justo en el medio no entraría en la oferta, porque los triggers de la migración 0128 solo miran ofertas ya guardadas. Haría falta otra pantalla actuando en ese instante; no lo reproduje.
2. `GET /api/productos?buscar=` no parece limitar el largo del texto, y la caja sí (100). No medí el costo de un texto muy largo.
3. El `endpoint` de `config/ia.json` acepta cualquier dirección `https://`. Quien pueda editar ese archivo en la PC podría mandar la clave a otro lado. No comprobé qué permisos deja el instalador.

## Para otros

Nada confirmado de otro tema.

## No revisado

- `compras_ia/adaptadores/falso`, solo por encima.
- `compras_ia/dominio/texto_oferta.go` (control de cifras inventadas), solo en parte.
- Nada se probó contra Gemini real ni con una balanza, y no corrí las suites completas, como pide el encargo.
