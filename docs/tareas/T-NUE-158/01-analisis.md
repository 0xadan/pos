# Análisis — T-NUE-158 Oferta por escalera

## Tarea (del plan, línea 448)
> RF-14, RN-31 y RN-18 (propuesta 0192): 1 a 3 escalones desde 2 unidades, para un producto o un grupo de precio;
> cada escalón más barato que el anterior; bajo el piso se guarda solo con PIN del Dueño. Depende de T-NUE-157.
> *Acepta:* CP-133 y CP-143. Láminas: `P-Oferta-escalera-1920`, `-bajo-margen-1920`, `P-Ofertas-tipos-nuevos-1920`.

Marcas: ninguna. Etapa POST (adelantada por el Dueño). Diseño aprobado el 2026-12-31.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-14 | Tipo `ESCALERA`; todas las unidades al precio del escalón alcanzado, 1 sola paga normal; sin pesables, precio libre ni packs; vigencia y días; solo Dueño y solo PC | solo "Escalera" |
| RN-31 | Piso de RN-25 en **cada** escalón; bajo el piso, PIN | solo "Escalera" (más la última viñeta útil, hueco 8) |
| RN-18 | Compite con las demás: cada unidad en una sola oferta, la que más conviene; se devuelve con todas sus unidades juntas; precio rebajado sin redondeo | solo lo de escalera |
| RN-25 | Piso, `OFERTA_BAJO_PISO`, costo estimado marcado; apagado bajo el costo (T-NUE-157) | aplicarlo por escalón |
| RN-30 / RF-83 | Encargado y asistente no arman escaleras (rechazo en el backend) | total |
| RF-95 | Sin sistema no se aplica; «Vender» lista las vigentes; la app vieja ignora el tipo | parte escalera (es el primer tipo nuevo) |
| RF-16 / RF-57 | Cartel y WhatsApp del tipo nuevo (botones dibujados en la ficha) | solo escalera (hueco 4) |
| RF-30, RF-63, RF-93 | Oferta a la vista (consultor, panel, búsqueda); escalera de grupo mezcla sus productos | solo escalera (hueco 3) |
| 7.2 | `OFERTA_ESCALON(oferta_id, cantidad_desde, precio_centavos)`; `OFERTA.tipo` suma `ESCALERA` | total |

### Escenarios Gherkin
No hay escenarios `@POST` de escalera. Valen los CP.

### Casos de prueba del criterio *Acepta*
- CP-133: costo $700, mínimo 10 %, normal $1.000, 2 a $900 y 3+ a $760: sin PIN no se guarda; el 2.º escalón pide ≥ $770. Con PIN se guarda y audita.
- CP-143: 6 llevadas con escalera a $1.490, devolver 5: se devuelven las 6 o ninguna (también vale para la nota de crédito).

### Reglas de CLAUDE.md que aplican
- Centavos `int64`, sin float; porcentajes en pb. PIN y auditoría RN-21 (`OFERTA_BAJO_PISO`, ya existe).
- Migración solo hacia adelante (`oferta.tipo` tiene `CHECK` en 0039). Offline: la caja de la PC la aplica sin internet.
- Teclado y mouse; `docs/sistema/` y `CHANGELOG` en el mismo commit. `make test`, `lint`, `test-e2e` en verde.

## Qué hay hoy y se extiende
- `ofertas/dominio`: `oferta.go` (tipos, `Validar`), `piso.go` (`Evaluar`, un solo conjunto mínimo: falta por escalón), `grupo.go` (`ComoUno`), `partes.go`/`cartel.go`, `publicacion.go`.
- `ofertas/servicio` (`ofertas.go`: `autorizarPiso`, repetir, activar; `sin_oferta.go`, `publicacion.go`), sqlite, rutas, `copia.go`.
- `pos/dominio`: `ofertas*.go` (competencia; `CANTIDAD` es lo más parecido, pero la escalera no arma «juegos»), consultor, devolución (juntas).
- Front: `FichaOferta.svelte`, `Simulador.svelte`, `PanelResultado.svelte`, `ListaOfertas.svelte`, `ofertasApi.ts`; celular `lib/ofertas/*` y aviso de «Vender».

## Fuera de alcance
- Apagado bajo el costo → T-NUE-157. Categoría y participantes → 159. Monto → 160. Sorteo y su pestaña → 161 (en la lista, no agregar la pestaña «Sorteos» ni tipos sin programar).
- Aplicar la escalera en ventas sin sistema (RF-95 lo excluye). Combos sugeridos.

## Dependencias
- Usa: T-NUE-157 (apagado y aviso «Sacá el cartel»), grupos de precio, competencia de ofertas, simulador.
- Deja para 159/160: aviso de «Vender» sin sistema, ficha con tipos nuevos, «Ganás» del que menos deja.

## Huecos y preguntas (decide el orquestador por delegación; ninguno bloquea)
| # | Pregunta | Opciones | Recomendación | Propuesta al maestro |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Un escalón queda bajo el costo por suba (RN-25/157 dice «oferta de precio») | a) se apaga toda la escalera b) solo ese escalón y los de abajo siguen | a: un solo cartel con todos los escalones; sigue la regla de 157, incluida la excepción de la forzada con PIN | sí (aclarar RN-25) |
| 2 | Escalón ≥ precio normal (bajó el precio después) o alta con escalón no menor al normal | a) rechazar al guardar; en caja no aplicarlo b) aplicarlo igual | a; también: cantidades distintas y crecientes, precio estrictamente decreciente, > 0, mismo tope de cantidad que `CANTIDAD` | no |
| 3 | Qué se muestra junto al precio (búsqueda, panel, consultor, visor) | a) primer escalón «2 o más: $1.750 c/u»; consultor, todos b) nada c) el más barato | a | no |
| 4 | Cartel y WhatsApp de la escalera sin lámina | a) cartel 80 mm vertical y texto de WhatsApp con todos los escalones, demás modelos deshabilitados b) botones apagados c) todos los modelos | a (diseñador dibuja) | no |
| 5 | ¿Aviso en caja «llevando 1 más» (RF-84 dice solo por cantidad)? | a) no b) sí, al faltar una para un escalón | a: no ampliar alcance; anotar idea | sí si se quiere (b) |
| 6 | «No conviene» y «N veces más» | a) como la lámina: 1 decimal al más cercano (1,7); «no conviene» = escalón bajo el piso, y con ventas la regla actual b) redondear hacia arriba | a; es informativo, no mueve plata | no |
| 7 | Encima del límite de 1 escalón: ¿se aceptan 4+ por API o desde 1 unidad? | a) rechazar b) ignorar | a | no |
| 8 | Aviso de RN-31 «descuento a mano deja un renglón con oferta bajo el margen» (no lo asigna ninguna tarea) | a) hacerlo acá, para cualquier renglón con oferta, solo avisa b) dejarlo para 159 | a; confirmar que no frena el cobro | no |
| 9 | Grupo: producto sumado después o con otro costo | a) entra como en las demás ofertas de grupo; rigen avisos y apagado b) excluir | a; el piso se evalúa con el peor costo y el menor precio del grupo | no |
| 10 | Un producto de la escalera pasa a pesable, precio libre o pack | a) deja de aplicarse sola b) se sigue aplicando | a; la línea de pack nunca toma la escalera | no |
| 11 | Copia del celular | a) la escalera NO va en `ofertas` (la app vieja trataría un tipo desconocido como combo): campo aparte con los títulos vigentes b) va con su tipo | a | no |

## Estados sin lámina (para el diseñador)
- Ficha: un solo escalón y ninguno (vacío, «Guardar» apagado); errores de validación (precio no menor, cantidad repetida o < 2, producto no admitido, sin producto).
- Ficha: PIN incorrecto y bloqueado; escalera vigente forzada con PIN; apagada sola bajo el costo; terminada (solo lectura, «Repetir»); borrador; costo estimado; aviso «se pisa con».
- Ficha con grupo de precio en «Sumar producto»; «Cómo le fue» sin ventas sí está dibujado.
- Caja: renglón con `AJUSTE` de escalera y aviso de descuento a mano bajo margen; consultor con escalones.
- Devolución: mensaje de «se devuelven juntas» (reusar el actual).
- Celular «Vender» sin sistema: lista de vigentes que no se aplican.
- Cartel 80 mm de escalera y vista previa de WhatsApp.

## Riesgos
- Plata: la competencia con `PRECIO`/`CANTIDAD`/`COMBO`/cruzada puede cambiar el resultado de ofertas actuales; probar que sin escalera el ticket queda idéntico.
- Sumar o quitar unidades cambia de escalón: el ajuste se recalcula en todas las unidades, incluidas las repartidas en varios renglones; las de un ticket en espera y la oferta terminada conservan precio (RN-18).
- El motor TS del celular comparte fixtures con el de Go: no debe recibir el tipo nuevo.
- Recrear la tabla `oferta` por el `CHECK` toca claves foráneas: probar la migración con datos.
