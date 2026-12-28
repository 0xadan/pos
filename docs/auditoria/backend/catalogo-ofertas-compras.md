# Auditoría backend: catálogo, ofertas y compras con IA (temas G, H, I)

Fecha: 2026-12-26. Árbol `frontend/desde-cero` con sus cambios sin commitear. Solo lectura.
Las rutas son relativas a `backend/internal/`, salvo que digan otra cosa.

**Resultado:** ningún hallazgo crítico ni alto. Un medio y tres bajos. No encontré pérdida ni duplicación de plata, y a Gemini solo sale lo que permite la lista blanca, en el código que leí (ver «No revisado»).

Las pruebas `TestAud…` que se citan son mías. Corrieron en una copia temporal, no están en el repo, y registran el resultado que devuelve el código actual.

## Seguimiento de la auditoría del 2026-12-22

| ID anterior | Estado | Evidencia |
|---|---|---|
| M6 | Corregido | `catalogo/servicio/compras_anular.go:55` (`HistoriaCostos`) y `catalogo/dominio/historia_costo.go`; pruebas `TestAnularCompra_*` |
| M8 | Corregido | `catalogo/servicio/impuestos_compra.go:254,273` y `catalogo/adaptadores/sqlite/productos.go:28-35`: con un impuesto de baja, el desglose vuelve vacío y el producto se puede editar |
| M16 | Corregido | `config/ia.json` (`lista_max_output_tokens: 65536`), `compras_ia/adaptadores/gemini/lista.go:26` avisa la respuesta cortada, y confirmar acepta 1 MiB (`compras_ia/adaptadores/http/lista.go:31`) |
| M17 | Corregido | `compras_ia/adaptadores/herramientas/pagos.go:45` |
| B2 | Corregido | `catalogo/servicio/impuestos_compra.go:284` (renombrado en dos vueltas) |
| B10 | Corregido | `ofertas/adaptadores/sqlite/repositorio.go:207` (`ActivasEn`) |
| B14 | Corregido | `modulos_test.go:417` (`TestRestoDeModulos_DominioSinInfraestructura`) |
| B15 | Corregido | `compras_ia/adaptadores/herramientas/informes.go:57-59` |
| B17 | Corregido | `compras_ia/servicio/categorizacion.go:151`: un pedido por vez |
| B13 | Sin verificar | Código usado solo por pruebas: no lo busqué en estos módulos |

`PROMPT_BACKEND.md` cita un `detalle.md` que no existe en `docs/auditorias/`; usé solo `2026-12-22-backend.md`.

## Hallazgos

### IA-1 — El asistente suma las compras anuladas y las usa para comparar costos
- Gravedad: Medio
- Módulo y archivos: `compras_ia/adaptadores/herramientas/compras.go:58,69` (`compras_resumen`) y `:116,127` (`comparar_costos`); la consulta es `catalogo/adaptadores/sqlite/compras.go:134`, a través de `catalogo/servicio/compras.go:79`
- Regla que rompe: RF-65 («La compra anulada se sigue viendo, pero no suma»)
- Qué pasa: se carga una compra de $320.000 por error, se anula y se carga la correcta de $3.200. El asistente contesta 2 compras por $323.200. En otro caso, una compra anulada de «Norte» a $1 sale como el costo más barato frente a los $3.200 de la compra válida.
- Cómo se comprobó: prueba `TestAudAnulada` con el servicio real. `ListarCompras` trae las anuladas marcadas, porque la pantalla las muestra, y estas dos funciones no miran `Compra.Anulada`. Los demás cálculos que revisé sí las excluyen.
- Arreglo sugerido: excluir las anuladas antes de contar, sumar y recortar, con una prueba por función. Si el asistente las tiene que mostrar, que vayan marcadas y fuera del total.
- Esfuerzo: S

### OFE-1 — Un combo aceptado desde una sugerencia no se redondea al múltiplo
- Gravedad: Bajo (queda en borrador y el Dueño ve el precio antes de activarlo)
- Módulo y archivos: `ofertas/servicio/combos.go:428` (`AceptarSugerencia`)
- Regla que rompe: RF-40 y CLAUDE.md (las «ofertas que arma el sistema» van al múltiplo más cercano)
- Qué pasa: con múltiplo de $50 y los mismos tres productos, aceptar la sugerencia deja $3.355 y armar el borrador desde los productos deja $3.350.
- Cómo se comprobó: prueba `TestAudCombo`. La misma cuenta está hecha en dos lugares y solo uno usa `precioBorrador` (`ofertas/servicio/borrador_productos.go:32,91`). La prueba existente de `combos_test.go` espera 335500, pero no configura redondeo.
- Arreglo sugerido: usar `precioBorrador` en los dos caminos, que ya respeta el descuento seguro de RN-25.
- Esfuerzo: S

### CAT-1 — El backend acepta un vencimiento en un producto que controla stock y no tiene
- Gravedad: Bajo (la pantalla lo frena; pasa solo por la API)
- Módulo y archivos: `catalogo/servicio/desactualizados.go:90` (`CambiarVencimiento`); ruta en `catalogo/adaptadores/http/desactualizados.go:98`
- Regla que rompe: RF-36 («Si el producto controla stock y no tiene, la fecha no se puede poner») y CLAUDE.md (el backend valida las reglas igual)
- Qué pasa: producto con control de stock prendido y saldo 0; `PUT /api/productos/{id}/vencimiento` guarda la fecha sin error.
- Cómo se comprobó: prueba `TestAudVence` sobre el servicio. El único freno está en `frontend/src/components/productos/Vencimiento.svelte:20,107`. En la fase Android otra pantalla usaría la misma API.
- Arreglo sugerido: validar dentro de la transacción, solo al poner una fecha (borrarla siempre se puede). Distinguir el producto que nunca se contó, que según la propuesta 0149 sigue avisando.
- Esfuerzo: S

### IA-2 — La revisión de una lista compara un costo sin IVA contra costos finales
- Gravedad: Bajo
- Módulo y archivos: `compras_ia/servicio/lista.go:340,351`; `compras_ia/adaptadores/catalogo/lista.go:49` (`RevisarCostos`) y `:91` (`mejoresOtras`)
- Regla que rompe: RF-17 («La comparación usa el precio final por unidad»)
- Qué pasa: la lista trae $1.000 sin IVA y el costo vigente es $1.210 final. Es el mismo costo, pero la revisión lo muestra como una baja del 17 % y como más barato que otro proveedor a $1.100 final.
- Cómo se comprobó: lectura de la cadena, sin prueba. Podría ser discutible, porque el IVA se declara recién al guardar; igual, la preferencia del proveedor ya se conoce al revisar. La comparación posterior, con la lista guardada, sí lleva todo a precio final.
- Arreglo sugerido: llevar la propuesta a precio final con la preferencia del proveedor o, si no se conoce, avisar «precio sin confirmar IVA» y no calcular la variación.
- Esfuerzo: S

## Revisado y bien

**G. Catálogo, stock y precios**
- Precios y costos: se escriben por `cambiarPreciosTx`, salvo el alta de un producto y el sumarlo a un grupo. El grupo se propaga en la misma transacción.
- Redondeo (`shared/dinero/precio.go`): al más cercano, la mitad sube, mínimo un múltiplo, piso de costo, y una suba nunca queda igual o más baja.
- Aumento masivo: la huella impide aplicar algo distinto de lo que se mostró (con un matiz en «Sospechas»).
- Stock: movimientos idempotentes por clave; el ajuste es solo del Dueño verificado y queda auditado; la merma tiene clave propia.
- Compras: anulación y vuelta atrás de costos correctas.
- Importador de StarPOS: una sola transacción, detecta separador y codificación, trata genéricos y duplicados, y limita a 10 MiB y 20.000 filas.
- Agenda, reposición, rubros, códigos y packs: sin observaciones.
- Red: las fuentes de códigos y de fotos reciben solo el código. Hay lista cerrada de servidores, sin redirecciones a otros, con topes de tamaño y de pedidos por minuto. Con `POS_EAN=falso` o `apagado` no sale nada.

**H. Ofertas**
- Los triggers de la migración 0128 mantienen al día las ofertas de grupo.
- Cada unidad entra en una sola oferta, así que el descuento se aplica una vez; ninguna línea queda en $0.
- Vigencia, piso de RN-25 y publicación: bien. Los carteles van por cola, fuera de la transacción.

**I. Compras e IA**
- Catálogo cerrado de 16 funciones: 12 de lectura y 4 de borrador.
- El cupo del asistente se registra antes de llamar. Los topes de boletas, listas y fondos se cuentan en la misma transacción.
- `store:false`, sin reintentos ni redirecciones; la clave va solo en `x-goog-api-key`.
- Para los textos de combos salen solo los nombres. Se rechazan los textos con números inventados.
- Las rutas con costos están vedadas al Cajero (`shared/permisos/rutas.go`, `filtro.go`), y la caja no importa `compras_ia`.

**Dudas que descarté, con su motivo**
- Centavos de diferencia en una compra por pack, y clave de compra repetida sin comparar el contenido: decididos en ADR 0022.
- Compra con dos productos del mismo grupo, gana el último: lo fija `TestGrupo_Compra_DosHermanos_GanaElUltimo`.
- Precio $0 al importar: entra con advertencia, ADR 0008.

## Sospechas sin comprobar

1. `catalogo/servicio/compras_precios.go` (`AplicarPreciosCompra`): dos productos del mismo grupo con precios distintos en una tanda. Ganaría el último, sin aviso, y se contarían dos.
2. `catalogo/servicio/aumento.go:228` (`huellaAumento`): un aumento en pesos sin múltiplo y otro con el múltiplo configurado darían la misma huella.
3. `catalogo/servicio/ean.go:124`: si ninguna fuente conoce el producto, no se devolvería la foto hallada en un supermercado (comparar con ADR 0135, punto 3).
4. `ofertas/servicio/ofertas.go:352,390` (`modificarConVentas`): con un producto de baja o un grupo vacío no se podría acortar la vigencia, solo terminar la oferta.
5. `Crear` y `Modificar` una oferta de grupo leen los productos y escriben en transacciones distintas; la ventana es mínima.
6. `AvisoCruzada` podría avisar una venta cruzada cuyo complemento ya tiene una oferta mejor.
7. `ConfirmarBoleta` no compara el proveedor confirmado con el de la lectura; la lista sí lo hace.
8. `compraDeImagen` cuenta también las compras anuladas: volver a cargar esa boleta pediría aceptar «boleta repetida».
9. `compras_resumen` se corta a 16 KiB y `por_proveedor` y `total` van al final. Con 100 compras y nombres de unas 37 letras ocupó 14.080 bytes y entró completo; con nombres mucho más largos se perdería el total.

## Opinión aparte (no son hallazgos)

- Reutilización: OFE-1 e IA-1 vienen de lo mismo, una regla que cada consumidor tiene que acordarse de aplicar. Convendría una sola función para el precio de un combo y una consulta de compras vigentes, separada del listado que muestra las anuladas.
- La sugerencia de categorías con IA no tiene tope diario. RNF-06 solo lo pide para el asistente.

## Para otros

Nada confirmado de otro tema.

## No revisado

- Completos: `compras_ia/adaptadores/gemini/conversador.go`, `boleta.go` y `fondo.go`; `boletas/disco.go`; `asistente` y `usos` de SQLite; y solo en parte `compras_ia/adaptadores/falso`.
- Catálogo: `balanza.go`, modelos de etiqueta y cartel, `faltantes.go`, `sinonimos.go` y, a fondo, `busqueda*.go`.
- Nada se probó contra servicios reales y no corrí las suites completas, como pide el encargo.
- No leí las skills que el brief agregó al final; la auditoría se hizo contra el documento maestro, los ADR y `CLAUDE.md`.
