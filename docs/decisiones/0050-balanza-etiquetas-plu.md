# 0050 — Etiquetas de balanza y exportación de PLU (formato genérico, carpeta configurable)

- Estado: aceptada (2026-12-12); pendiente de adaptar al manual de la balanza real
- Tarea: T-PC4-01
- Requisitos: RF-03, sección 10.4 (balanza etiquetadora), RN-06, RN-15, RN-17, RN-20, RN-21; HU-02 `@PC-4`; ADR 0021 (etiquetas de góndola, mismo `POS_IMPRESORA`), ADR 0028 (interfaz gráfica)

## Contexto
La fiambrería va a usar una balanza etiquetadora. Hay dos piezas: (a) la caja tiene que leer la etiqueta EAN-13 que imprime la balanza (prefijo `20`, PLU de 5 dígitos, importe embebido) y agregar el pesable con ese valor (RF-03, RN-06); (b) el sistema tiene que dejar un archivo de PLU en una carpeta para que el software del fabricante (Kretz iTegra o Systel Qendra) lo importe y lo mande a la balanza (10.4).

El documento maestro no fija el formato del archivo: pide «PLU, nombre, precio por kg, tipo» y no dice columnas, separador, codificación ni decimales (análisis de T-PC4-01, pregunta 1). La balanza todavía no se compró (10.4: «comprarla cuando se encare la PC-4»), así que no hay manual ni equipo para probar. Hay que decidir ahora para poder cerrar la lectura de etiquetas y la exportación con pruebas.

Además, el maestro (RN-20.1) dice que un EAN con prefijo de balanza es etiqueta siempre. Eso choca con los EAN internos que empiezan con 20–29 (el importador de StarPOS puede traerlos). Ver propuesta 0035.

## Opciones
### Formato de archivo
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Un CSV genérico `generico-1`: `;`, UTF-8, CRLF, encabezado `PLU;NOMBRE;PRECIO_KG;TIPO`, precio con coma decimal | Lo abre cualquier planilla; es un contrato chico y verificable con golden; se adapta después con otro `formato_plu` | Puede no coincidir con lo que pide iTegra o Qendra; hay que ajustarlo al manual |
| B. Dos formatos cerrados, uno por software (iTegra texto, Qendra CSV) | Listo para importar sin ajustes | Sin el manual, es adivinar dos contratos; el doble de pruebas sin ninguna balanza |
| C. Esperar la balanza comprada y su manual | Formato exacto | Bloquea la lectura de etiquetas (que no depende del archivo) y la exportación |

### Carpeta y ruta
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Clave nueva `archivo_plu` en `config/balanza.json`, vacía = `<POS_DIR_DATOS>/balanza/plu.csv` | Editable en pantalla; las pruebas usan carpeta temporal (CLAUDE.md) | Una clave más en config (se avisó al Dueño) |
| B. Variable de entorno | No se edita en pantalla | Va contra la idea de configuración en `config/` y no tiene pantalla |
| C. Ruta fija | Nada que configurar | No sirve si la carpeta la lee el software del fabricante en otra máquina o carpeta compartida |

### Cuándo se exporta
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Archivo completo por outbox ante cambio de PLU, nombre, precio por kg o estado de un pesable; aumento masivo en un solo evento; botón «Exportar a la balanza» | Idempotente (el archivo es derivado del catálogo); agrupa lo masivo; reintenta si la carpeta falla | Escribe el archivo entero aunque cambie un solo precio |
| B. Solo diferencias | Archivo chico | El software del fabricante necesita el estado completo; más lógica de estado |
| C. Escritura directa dentro de la operación | Simple | Viola CLAUDE.md (efectos fuera de la transacción) y puede bloquear la venta si la carpeta está caída |

## Decisión
1. **Formato `generico-1`**: CSV con `;`, UTF-8 sin BOM, fin de línea CRLF, encabezado `PLU;NOMBRE;PRECIO_KG;TIPO`, precio en pesos con dos decimales y coma (`12000,00`), `TIPO` fijo en `PESABLE`. Golden en `catalogo/dominio/testdata/plu/`. El nombre se sanea (sin `;` ni saltos de línea) y se recorta. Un pesable sin precio no se exporta y la respuesta lo informa (`sin_precio`).
2. **Carpeta configurable** en `config/balanza.json` (`archivo_plu`, `formato_plu`). Vacía = `<POS_DIR_DATOS>/balanza/plu.csv`. Fuera de `config/` por defecto, nunca dentro de la carpeta de secretos ni de la base.
3. **Ruta limpia**: se exige `filepath.Clean`, extensión `.csv` o `.txt`, y se rechazan rutas dentro de `DirSecretos`, `DirConfig` o de la base. Se valida al arrancar (corta) y al guardar la sección (PUT 400).
4. **Escritura atómica**: temporal en la misma carpeta, fsync, rename, fsync de la carpeta. Si el contenido no cambió, no se escribe.
5. **Outbox** con `PublicarSiNoHayPendiente` (agrupa solo contra `PENDIENTE`, en la misma transacción que el cambio). Política `PoliticaPLU` **sin tope de intentos**: si la carpeta de red está caída, el pedido sigue vivo hasta que se pueda escribir. Al arrancar con balanza conectada y al cambiar la ruta en caliente también se pide la exportación.
6. **Lectura de etiqueta**: prefijo de `balanza_ean.prefijos` y EAN de 13 dígitos. Primero se busca el código exacto en `CODIGO_BARRA` de un producto activo: si existe, **gana el producto** (decisión del Dueño, 2026-12-12; se aparta de RN-20.1 literal, ver propuesta 0035). Si no existe, el **dígito verificador es obligatorio**: inválido = rechazo con `etiqueta_balanza_invalida` y aviso, sin agregar nada. PLU fuera de 100–399 o sin pesable activo = `plu_no_cargado`. Sin precio por kg = `ErrPesableSinPrecio`. Sin valor en la etiqueta: «La etiqueta de la balanza no trae el valor.» (un solo texto, no se distingue importe de peso).
7. **Importe o peso**: `FormatoBalanza` lee `valor` (importe o peso), `valor_digitos` y `decimales` de `features.json`; solo enteros. La cantidad se deriva al gramo (RN-06) y el importe de la etiqueta se toma tal cual.
8. **Exportar sin PIN**: RN-21 no lista la exportación de PLU; es idempotente y sale del catálogo, sin cambiar datos del Dueño. **Cambiar la carpeta sí pide PIN** (cambia dónde se escribe el archivo y queda en la auditoría).
9. **Peso en vivo por puerto serie**: fuera de la fase PC (RF-03, `balanza_serie_enabled`).
10. **Rango de PLU** 100–399 como constantes nombradas (`pluPesableMin`/`pluPesableMax`) con cita a 10.4.

## Consecuencias
- El formato `generico-1` es un supuesto: **no está probado contra iTegra ni Qendra** ni con la balanza real. Cuando se compre la balanza, hay que importar el archivo en su software y ajustar el formato (un formato nuevo es un valor nuevo en `formato_plu`, no un cambio de código del dominio).
- Hay que confirmar con el manual si la balanza espera coma o punto decimal, CRLF o LF, y BOM o no.
- La exportación de PLU no toca la venta ni el cobro; si la carpeta falla, el aviso sale en el registro y el outbox reintenta.
- La lectura de etiquetas sigue las reglas de RN-15 (modal de cobro e interfaz de pesable: se ignora con sonido de error).
- No hay teclas nuevas: `config/atajos.json` y la ayuda `H` no cambian.
- Cambios en `CLAUDE.md`: línea de Balanza en Hardware (referencia a este ADR y a `config/balanza.json`).
- Cambio en el documento maestro: **pendiente** (propuesta 0035). Hasta que se apruebe, el código sigue la decisión 6 y el maestro dice lo contrario.

## Cómo se revierte
- Quitar la publicación del outbox (`ManejadorPLU`, `PedirExportacionPLU`) y el cableado en `cmd/server/balanza.go`; la lectura de etiqueta queda detrás de `balanza_ean`.
- Para volver a RN-20.1 literal: quitar el chequeo de `CODIGO_BARRA` en `pos/servicio/balanza.go`, con su prueba `TestEscanear_*` ajustada.
- Para cambiar de formato: agregar otro valor a `formato_plu` (no borrar `generico-1`: sus golden siguen como contrato).
