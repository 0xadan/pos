# Análisis — T-PC4-01 Etiquetas de balanza y exportación de PLU

## Tarea (del plan)
> Lectura de EAN-13 configurable (`balanza_ean`) y archivo de PLU para iTegra/Qendra (RF-03, 10.4). *Acepta:* escenario `@PC-4` de HU-02.

Marcas: ninguna ([Persona] / [Bloquea] no figuran en la entrada). La balanza etiquetadora se compra "cuando se encare la PC-4" (10.4): no hay equipo real para probar.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-03 | Leer etiquetas EAN-13 de balanza (importe o peso embebido, formato en `balanza_ean`). Peso en vivo serie: fuera, detrás de `balanza_serie_enabled` | total (solo la lectura de etiqueta) |
| 10.4 | Exportar a una carpeta un archivo de PLU (PLU, nombre, precio por kg, tipo) cada vez que cambia un precio de pesable; iTegra (texto) o Qendra (CSV en carpeta); el PLU de la balanza = el del sistema (100–199 fiambrería, 200–299 panadería, 300–399 verdulería) | total |
| RN-20 | Lectura del lector: EAN-13 con prefijo de `balanza_ean.prefijos` = etiqueta de balanza; si no, `CODIGO_BARRA` | parte 1 ("desde PC-4") |
| RN-06 | Etiqueta con importe: se toma el importe tal cual; la cantidad se deriva `importe×1000/precio_kg` al gramo y es informativa | cómo se aplica a la etiqueta |
| RN-17 | Pesable con costo real por kg usa costo real; sin costo, estimado | solo se cita en el escenario ("su costo real por kg") |
| RF-63 / RF-59 | Panel de pesables y PLU 100–399 (PC-1, ya hecho); "los PLU son los mismos que en el panel" (S2) | contexto: no se tocan |
| RN-15 | Lectura en modal de cobro/pesable se ignora con sonido; en Escaneo/Búsqueda agrega; en modal con código llena el campo | la etiqueta de balanza hereda estas reglas |
| 10.5 | `balanza_ean` ya existe en `config/features.json` (prefijos ["20"], plu_digitos 5, valor "importe", valor_digitos 5, decimales 0) | usarlo; no agregar flags nuevos sin aprobación |

### Escenarios de la etapa en curso
- `@PC-4` HU-02 "Etiqueta de balanza con importe embebido": EAN-13 prefijo "20", PLU 5 dígitos, importe 5 dígitos; al escanear "Jamón Cocido" se agrega con el importe de la etiqueta, la cantidad derivada del precio por kg y su costo real por kg.

### Casos de prueba del criterio *Acepta*
- Ningún CP del documento cita la etiqueta de balanza (CP-03 es serie, diferido; CP-40 es pesable por importe, PC-1). Las pruebas salen del escenario y de RN-06/RN-20; el CP-64 solo pide que un EAN normal se busque igual.

### Reglas de CLAUDE.md que aplican
- Dinero en centavos `int64`, cantidades en milésimas (1 g = 1); sin float; cálculo de cantidad con enteros (`shared/dinero`).
- Teclado/lector RN-15 (destino de la lectura según el foco); "Nunca reintentar a ciegas" no aplica.
- Offline primero: lectura y exportación sin internet.
- Pruebas citan su ID (`// RF-03`); sin hardware real; carpeta de exportación temporal en pruebas ("las rutas son configurables").
- Configuración: valores por defecto en `config/`, vigente en `/var/lib/pos/config/`; los flags no se cambian sin aprobación (ADR 0025).
- Ayuda `H` y CHANGELOG actualizados; documento maestro solo con aprobación.
- Auditoría RN-21: no hay acción sensible nueva (hueco 9).

## Qué existe ya en el código
- `shared/flags`: struct `BalanzaEAN` (Prefijos, PLUDigitos, Valor, ValorDigitos, Decimales) cargada de `features.json`; catálogo la marca `PC-4`; la pantalla de Configuración la muestra solo de lectura (`configuracionVista.ts`). No hay validación semántica visible (largo total 13, valor "importe"/"peso").
- `pos/dominio.ClasificarCodigo` (`ticket.go`): origen lector va siempre a `CODIGO_BARRA`; teclado 01–09 genérico, 100–399 PLU. **No hay rama de balanza.**
- `pos/servicio.EscanearCodigo` / `resolverProducto`: ya agrega pesables por PLU con `GramosMilesimas` o `ImporteCentavos` (`AgregarPesablePorImporte` conserva el importe, RN-06; toma `CostoCentavos` del producto como costo por kg). `validarProductoEscaneable` devuelve `ErrNoDisponible` ("Los pesables por código llegan en una próxima versión") si un `CODIGO_BARRA` apunta a un PESABLE: hay que revisarlo.
- `catalogo`: `producto.plu` (CHECK 100–399, índice único entre activos), `precio_kg_centavos`; `BuscarActivoPorPLU`; etiquetas de góndola (ADR 0021); precio cambia en `productos.go`, aumento masivo (`aumento.go`) y compras.
- No existe nada de exportación de PLU (ni carpeta, ni formato, ni puerto de salida).
- `docs/ideas.md`: sin ideas de balanza; las de etiquetas (Res. 4/2025) son de góndola, no tocan esta tarea.

## Fuera de alcance (y quién lo hace)
- Peso en vivo por USB/serie, atajo `K`, CP-03 → fuera de la fase PC (flag `balanza_serie_enabled`, futuro).
- Comprar/instalar la balanza y probar el software del fabricante → Dueño, fuera de `make test`.
- Etiquetas de góndola (RF-15) → hecho en PC-1 (ADR 0021).
- Cambiar RF-49 / numeración de PLU (100–399) → ya hechos en PC-1.
- Escenarios `@PC-1` de HU-02 → ya cumplidos.

## Dependencias
- Previas: T-PC1 (catálogo con PLU, ticket, pesables, lector/RN-15), T-PC2-08 y flags (`balanza_ean` ya cargado).
- Deja preparado: cierre de PC-4 (fin de StarPOS); T-PC4-02 no depende.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Formato exacto del archivo de PLU: el doc dice solo "PLU, nombre, precio por kg, tipo" y no fija columnas, separador, codificación ni decimales de iTegra/Qendra | a) un solo CSV genérico (`;`, UTF-8, precio en centavos o con coma) b) dos formatos, uno iTegra y otro Qendra, elegibles c) esperar el modelo comprado y su manual | c) con a) como formato inicial editable; b) si el Dueño ya sabe el software | **sí** (es el contrato con la balanza) |
| 2 | Qué significa "tipo" (pesable por kg vs unidad; vencimiento, tara, código de departamento) | a) siempre "pesable por peso" b) campo según producto | a) | sí (junto con 1) |
| 3 | Carpeta de exportación: ruta fija o configurable, y quién la lee (¿carpeta compartida con iTegra/Qendra o se copia a mano?) | a) `POS_DIR_DATOS/balanza/` o similar b) ruta nueva en `config/` (hay que agregar clave: ¿aprobación?) c) variable de entorno | b) o c) con valor por defecto; el nombre del archivo y si se sobrescribe o se versiona | sí |
| 4 | Cuándo se exporta: "cada vez que cambia un precio de pesable". ¿También alta, baja/inactivación, cambio de nombre o PLU? ¿Archivo completo o solo novedades? ¿Un botón "exportar ahora"? | a) archivo completo regenerado ante cualquier cambio de PLU/nombre/precio/activo b) solo diferencias | a) más botón manual en la pantalla de productos | sí |
| 5 | Mecanismo de disparo: evento por outbox (idempotente, reintento si la carpeta no existe) o escritura síncrona tras el cambio. CLAUDE.md pide efectos posteriores por outbox | a) outbox (nuevo evento) b) directo en la misma operación | a); agrupar cambios del aumento masivo en una sola exportación | no (si se acepta a) |
| 6 | Dígito verificador y largo: con prefijo 2 + PLU 5 + importe 5 = 12 dígitos + 1 verificador. ¿Se valida el dígito EAN-13? Con `decimales: 0` el importe son pesos enteros; ¿el prefijo mide dos dígitos y varios prefijos pueden tener otro largo? | a) validar y rechazar con mensaje b) ignorar el verificador | a) (etiqueta mal leída no debería cobrar mal) | sí |
| 7 | Valor del importe: `valor_digitos: 5` y `decimales: 0` implica importe en pesos enteros (máx. $99.999) con la balanza imprimiendo hasta ese monto; otras balanzas usan centavos. Se interpreta `decimales` como cantidad de dígitos fraccionarios (2 = centavos) | a) interpretar así b) preguntar | a); un test con ambos | no |
| 8 | `valor: "peso"` (peso embebido): el escenario solo exige importe. ¿Se implementa también el peso (gramos, `decimales` 3 = kg)? Con peso, el subtotal sale del precio actual del sistema (RN-06 por gramos), no de la etiqueta | a) implementar ambos (RF-03 dice "importe o peso") b) solo importe | a) | no |
| 9 | PLU de 5 dígitos vs PLU del sistema 100–399: la etiqueta trae "00101"; ¿se compara por entero (101)? ¿Y un PLU 5 dígitos fuera de 100–399? | a) entero, y fuera de rango = "PLU no cargado" b) rechazar la etiqueta | a) | no |
| 10 | Errores: PLU sin producto activo, pesable sin precio, producto inactivo, importe 0 o tope de `MaxImporteCentavos`. Mensajes y sonido de error en español rioplatense | a) reutilizar `PLUNoCargado`/`ErrPesableSinPrecio` y avisar | a); redactar textos nuevos para el Dueño | no |
| 11 | Choque entre prefijo de balanza y `CODIGO_BARRA` de un producto normal que empiece con "20" (EAN internos suelen usar 20–29; el importador StarPOS puede traerlos). RN-20 manda interpretar como balanza | a) prefijo manda, sin excepciones b) si el EAN está en `CODIGO_BARRA` exacto, gana el producto | a) (es lo que dice RN-20), con aviso en el resumen del importador solo si hay choque (¿esto último excede el alcance?) | sí (decisión del Dueño) |
| 12 | "Costo real por kg": el escenario lo pide, pero el pesable guarda `costo_centavos` por kg y, si falta, se usa el margen estimado (RN-17). ¿"Real" = el cargado en `producto.costo_centavos`; sin costo, queda estimado? | a) ya cubierto por la línea pesable existente b) hay que agregar algo | a) | no |
| 13 | ¿La etiqueta de balanza es un escaneo (`origen=lector`) y respeta el agrupamiento (RF-60 no agrupa pesables) y el multiplicador `N*`? | a) no agrupa, multiplicador no aplica (igual que PLU por teclado) | a) | no |
| 14 | Tecleo manual del EAN-13 de la etiqueta + `Enter` (sin lector): RN-20 lo ubica solo en lectura del lector | a) solo lector b) también teclado de 13 dígitos con prefijo | a) | no |
| 15 | Mostrar el formato en Configuración: hoy es solo lectura; ¿hace falta editarlo desde la pantalla (ADR 0025 define cuáles flags son editables) | a) solo lectura b) editable con PIN | a) | no |
| 16 | ¿Hay alguna prueba manual [Persona]? El plan no la marca; la prueba con la balanza real (importación en iTegra/Qendra) quedaría pendiente del equipo | a) agregar paso manual al registro b) no | a) en 05-verificacion como "pendiente de balanza" | no |

## Riesgos
- Formato de PLU sin especificar: un archivo mal armado puede cargar precios equivocados en la balanza (dinero); conviene golden files y un número de versión del formato.
- Prefijo "20" puede chocar con EAN internos de productos (hueco 11).
- Subtotal por importe en la etiqueta: si el precio cambió entre la etiqueta y el cobro, el importe de la etiqueta manda (RN-06); no recalcular.
- Exportar fuera de la transacción del cambio de precio: se puede perder el aviso si el proceso cae; el outbox lo resuelve (al menos una vez, idempotente: reemplazar el archivo entero).
