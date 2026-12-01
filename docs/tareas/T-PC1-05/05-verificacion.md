# Verificación — T-PC1-05, parte a

Commit base: `8fb6c91` · Verificado sobre: working tree sin commitear · Fecha: 2026-11-30

Alcance: rubros, categorías, productos, genéricos, historial y auditoría. La parte b (códigos con pack y proveedores; RF-34, RF-66) no se evalúa ni cuenta como falla.

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | OK. Con `go test -count=1 -json ./...` (sin caché): 1259 pruebas y subpruebas pasan (276 de nivel superior), 0 fallas, 0 salteadas |
| `go test -race -count=1` (catálogo, `cmd/server`, migraciones, servidor) | OK |
| `make lint` | OK (vet, staticcheck, build sin CGO, gofmt) |
| `make test-e2e` | No aplica aún: no hay frontend (T-PC1-08) y la parte a no toca la caja |
| `guardarrailes.py --base 8fb6c91` | 44 archivos, 0 errores, 1 aviso: `backend/cmd/server/inicio.go:164`. Es el log "clave de datos generada" de T-PC1-04; registra la carpeta, no la clave |
| `trazabilidad.py --tarea T-PC1-05` | 3/4. RF-37 y RF-59 cubiertos. RF-34 sin pruebas (parte b). RF-66 figura cubierto solo por el esquema (`migrations/catalogo_test.go`); su ABM es parte b |

## Prueba manual contra un servidor real
Binario compilado en el scratchpad, datos y secretos en carpetas temporales, `127.0.0.1:7391`, PIN de prueba cargado con `dueno-pin` por una terminal simulada. No se usó `/var/lib/pos`.

| Prueba | Resultado |
| :--- | :--- |
| Escucha | solo `127.0.0.1:7391` (`ss`) |
| Datos iniciales | 4 rubros, 5 categorías (3000 pb), genéricos 01–06 (3000 pb) |
| Alta PLU 101 a 1200000 sin PIN | 201 |
| Cambio de precio sin PIN | 409 `falta_dueno` |
| `dueno-pin` | exit 0; el PIN no se muestra ni aparece en el log del servidor |
| Cambio a 1300000 | 200; 1 fila `PRECIO_KG` 1200000 a 1300000, origen `MANUAL` |
| Repetir el mismo PUT | 200; el historial sigue con 1 fila |
| Cambio de costo a 800000 | fila `COSTO` 0 a 800000; auditoría `PRECIO_CAMBIADO` y `COSTO_CAMBIADO` (usuario 1, dispositivo 1, sin autorizante) |
| PLU, referencia y genérico repetidos | 409 `plu_repetido`, `referencia_repetida`, `codigo_generico_repetido` |
| Referencia "101" | 400, rango reservado |
| Baja, reutilizar PLU, reactivar | 204, 201, 409 `plu_repetido` |
| `DELETE /api/productos/7` | 405 |
| Rubros y categorías | alta, cambio, `nombre_repetido`, `tiene_activos`, `padre_inactivo`, baja y reactivación como se esperaba |
| Host u Origin ajeno | 403 |
| `UPDATE`/`DELETE` del historial y `DELETE` de producto por `sqlite3` | rechazados por triggers |

## Definición de terminado
### Requisitos
- [x] Descripción y *Acepta*, en lo que toca a la parte a: ABM por API con pruebas (`catalogo/adaptadores/http/*_test.go`), historial y unicidad (prueba manual). La tarea completa **no** está cumplida: falta la parte b.
- [x] Escenarios `@PC-1`: la tarea no cierra ninguno completo (01-analisis.md); las precondiciones de HU-01, HU-02 y HU-06 están probadas.
- [x] RF/CP de la parte a con pruebas: RF-37, RF-59 y RF-54 (parte). La tarea no cita CP.

### Pruebas
- [x] Pruebas de tabla del dominio: `catalogo/dominio/*_test.go`.
- N/A Adaptador falso: no toca sistemas externos.
- [x] `make test` en verde.
- [x] `make lint` en verde.
- N/A `make test-e2e`: todavía no existe.
- [x] Sin ARCA, Mercado Pago ni impresora: solo SQLite temporal y HTTP local.

### Reglas
- [x] Importes en centavos y márgenes en puntos básicos enteros (`productos.go`, guardarraíles sin errores); la parte a no calcula ni redondea precios.
- N/A Idempotencia externa: no hay operaciones externas.
- N/A Outbox: no hay efectos posteriores.
- [x] Offline: todo local; la prueba manual no usa la red externa.
- [x] RN-21: `PRECIO_CAMBIADO` y `COSTO_CAMBIADO` en `log_auditoria`, sin PIN según el plan (exige que el PIN exista).
- [x] Sin secretos en logs ni API (log revisado, guardarraíles).
- [x] Solo agregado: historial protegido; maestros sin borrado.
- [x] Backend en `127.0.0.1`.
- [x] `guardarrailes.py` sin errores.

### Documentación
- N/A Atajos y ayuda `H`: no hay teclas nuevas.
- [x] `CHANGELOG.md`: entrada "T-PC1-05 (primera parte)".
- [x] ADR 0007 escrito; sigue en "propuesta" y se acepta en el cierre. `CLAUDE.md` no cambia.
- [x] Documento maestro sin cambios (diff vacío; tampoco `go.mod` ni la migración 0001).
- [ ] Registro completo: falta `06-cierre.md` (F6, todavía no corresponde).

## Criterio *Acepta* — prueba manual para el Dueño
Usa `./.dev-data`, no `/var/lib/pos`. Si ya había cargado un producto con PLU 101, el alta va a dar 409.

1. Con el programa cerrado, correr `make dev-pin` (si ya hay PIN, no lo cambia). Después `make dev` y dejarlo abierto.
2. En otra terminal:
```bash
B=http://127.0.0.1:7070/api
curl -s $B/rubros; echo
curl -s "$B/productos?tipo=PRECIO_LIBRE"; echo
curl -s "$B/categorias?rubro_id=2"; echo   # anotar el id de Fiambrería (en una base nueva, 3)
J='{"referencia":null,"nombre":"Jamón cocido","marca":null,"categoria_id":3,"tipo":"PESABLE","codigo_generico":null,"plu":101,"costo_centavos":0,"precio_venta_centavos":null,"precio_kg_centavos":1200000,"margen_estimado_pb":null}'
curl -s -X POST $B/productos -d "$J"; echo   # anotar el "id"
ID=7                                         # poner el id anotado
curl -s -X PUT $B/productos/$ID -d "${J/1200000/1300000}"; echo
curl -s $B/productos/$ID/historial; echo
curl -s -X POST $B/productos -d "$J"; echo   # PLU repetido
```
Debería ver: los 4 rubros y los genéricos 01–06; el alta con `"id"`; el cambio con `"precio_kg_centavos":1300000` ($13.000); una fila de historial de 1200000 a 1300000; y al final "Ese PLU ya lo tiene otro producto.".

El bloque se ejecutó tal cual contra un servidor temporal nuevo (solo cambiando el puerto a 7391) y dio lo esperado. No se corrió con `make dev` sobre `./.dev-data`.

## [Persona] pendiente
- Ninguno (la tarea no tiene marcas).

## Para el cierre de la parte a
- No tildar T-PC1-05 en el plan: falta la parte b.
- Recordarle al Dueño que el precio de pack queda auditado pero sin historial (hallazgo 3), antes de publicar `0002_catalogo.sql`.
- Queda sin tope máximo de importes (hallazgo 11): lo decide antes de T-PC1-06.

## Veredicto
**LISTO PARA CERRAR** la parte a (pasa a F6). La tarea completa sigue abierta hasta la parte b.

---

# Verificación — T-PC1-05, parte b (y tarea completa)

Commit base: `a2c2984` · Verificado sobre: working tree sin commitear · Fecha: 2026-11-30

Alcance: códigos de barras con pack (RF-34), proveedores (RF-66), `proveedor_id` del producto y el criterio *Acepta* de la tarea entera.

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | OK. Con `go test -count=1 -json ./...` (sin caché): 1442 pruebas y subpruebas pasan (323 de nivel superior), 0 fallas, 0 salteadas |
| `go test -race -count=1` (catálogo, `shared/cuit`, `cmd/server`, migraciones, servidor, módulos) | OK |
| `make lint` | OK (vet, staticcheck, build sin CGO, gofmt) |
| `make test-e2e` | No aplica aún: no hay frontend (T-PC1-08) y la tarea no toca la caja |
| `guardarrailes.py --base a2c2984` | 33 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC1-05` | 4/4: RF-34, RF-37, RF-59, RF-66 |

## Prueba manual contra un servidor temporal
Binario compilado en el scratchpad, datos y secretos en carpetas temporales, `127.0.0.1:7391`, PIN de prueba cargado con `dueno-pin` por una terminal simulada. No se usó `/var/lib/pos` ni `./.dev-data`.

| Prueba | Resultado |
| :--- | :--- |
| Escucha | solo `127.0.0.1:7391` |
| Proveedor con CUIT con guiones | 201, guardada sin guiones |
| Nombre repetido en mayúsculas / dígito verificador malo / campo faltante | 409 `nombre_repetido` / 400 / 400 |
| Dos proveedores con la misma CUIT | permitido |
| Sin PIN: código sin precio de pack / con precio de pack | 201 / 409 `falta_dueno` |
| `dueno-pin` | exit 0; el PIN no se muestra ni aparece en el log |
| Pack de 6 con precio | 201 |
| Código repetido (también tras la baja del producto) | 409 `codigo_barra_repetido` |
| Códigos `105`, `02`, `ABC`; precio de pack con 1 unidad; código en un genérico | 400 |
| Código en producto inexistente | 404 |
| Cambiar precio de pack, repetir el mismo PUT, mover, quitar | 200 / 200 sin auditoría nueva / 200 / 204 |
| NORMAL con códigos a pesable | 400, pide quitar los códigos |
| Agregar o mover hacia un producto dado de baja | mover: 409 `padre_inactivo`; quitarle códigos: 204 |
| Código quitado | queda libre (201) |
| Auditoría | 5 filas `PRECIO_PACK_CAMBIADO` (poner, cambiar, mover origen y destino, quitar) con precios y unidades antes y después |
| Historial tras los cambios de pack | vacío |
| Proveedor dado de baja | el producto lo conserva y se puede modificar; asignarlo a otro: 409 `padre_inactivo` |
| Reactivar proveedor con nombre ya usado | 409 `nombre_repetido` |
| `DELETE /api/proveedores/1` / Origin ajeno | 405 / 403 |

## Criterio *Acepta* de la tarea completa
| Punto | Evidencia | Estado |
| :--- | :--- | :--- |
| ABM por API con pruebas | rubros, categorías, productos (parte a), códigos y proveedores: `backend/internal/catalogo/adaptadores/http/*_test.go` y las dos pruebas manuales | cumplido |
| Cambiar un precio deja historial | `GET productos/{id}/historial` devuelve `PRECIO` 150000 a 180000, origen `MANUAL`; pruebas de `servicio/productos_test.go` | cumplido |
| No se repiten referencia, genérico ni PLU entre activos | en el binario actual: 409 `referencia_repetida`, `codigo_generico_repetido`, `plu_repetido` | cumplido |

## Definición de terminado
### Requisitos
- [x] Descripción y *Acepta* (tabla de arriba). Genéricos iniciales, marca y margen estimado: parte a.
- [x] Escenarios `@PC-1`: la tarea no cierra ninguno completo (`01-analisis.md`); deja las precondiciones, incluida 'Distribuidora Sur' de HU-20.
- [x] RF con pruebas que citan su ID (4/4); los archivos de prueba nuevos citan IDs. La tarea no cita CP.

### Pruebas
- [x] Pruebas de tabla del dominio (`catalogo/dominio/*_test.go`, `shared/cuit/cuit_test.go`).
- N/A Adaptador falso: no toca sistemas externos.
- [x] `make test` y `make lint` en verde.
- N/A `make test-e2e`: todavía no existe.
- [x] Sin ARCA, Mercado Pago ni impresora.

### Reglas
- [x] Precio de pack en centavos enteros (`dinero.Centavos`); sin `float` en catálogo ni CUIT; no se calculan precios.
- N/A Idempotencia externa y outbox: no hay operaciones externas ni efectos posteriores.
- [x] Offline: todo local.
- [x] RN-21: precio de pack auditado, sin PIN en la acción, exige que el Dueño tenga PIN.
- [x] Sin secretos en logs ni API (guardarraíles y log revisado).
- [x] Solo agregado: auditoría e historial sin cambios de esquema; el único borrado real nuevo es `codigo_barra`, previsto en el plan.
- [x] Backend en `127.0.0.1`.
- [x] `guardarrailes.py` sin errores.

### Documentación
- N/A Atajos y ayuda `H`: no hay teclas.
- [x] `CHANGELOG.md`: entrada "T-PC1-05 (segunda parte)".
- [x] ADR 0007 ya cubre la parte b (`PRECIO_PACK_CAMBIADO`, borrado de códigos). Su encabezado y la fila de `docs/decisiones/README.md` todavía dicen que está implementada solo la parte (a): actualizar en F6. `CLAUDE.md` no cambia.
- [x] Documento maestro sin cambios; tampoco `go.mod` ni las migraciones.
- [ ] Registro completo: `04-revision.md` no tiene la ronda de la parte b (solo `03-implementacion.md` dice que los revisores aprobaron y lista las 5 correcciones); `ESTADO.md` sigue en "F3"; falta el cierre de la parte b en `06-cierre.md` (F6).

## Criterio *Acepta* — prueba manual para el Dueño (parte b)
Usa `./.dev-data`, no `/var/lib/pos`.

1. Con el programa cerrado, correr `make dev-pin` (si ya hay PIN, no lo cambia). Después `make dev` y dejarlo abierto.
2. En otra terminal con `bash`, pegar las líneas de a una. Después de crear el proveedor y la gaseosa, poner en `PROV` y en `ID` los números `"id"` que devolvieron.

```bash
B=http://127.0.0.1:7070/api
j(){ curl -s -w '  [%{http_code}]\n' -X "$1" "$B/$2" ${3:+-d "$3"}; }
prov(){ echo "{\"nombre\":\"$1\",\"cuit\":$2,\"telefono\":null,\"contacto\":null,\"dias_visita\":\"martes\",\"notas\":null}"; }
prod(){ echo "{\"referencia\":$3,\"nombre\":\"$1\",\"marca\":null,\"categoria_id\":1,\"proveedor_id\":$2,\"tipo\":\"NORMAL\",\"codigo_generico\":null,\"plu\":null,\"costo_centavos\":0,\"precio_venta_centavos\":$4,\"precio_kg_centavos\":null,\"margen_estimado_pb\":null}"; }
j POST proveedores "$(prov 'Distribuidora Sur' '"20-12345678-6"')"
j POST proveedores "$(prov 'distribuidora sur' null)"
j POST proveedores "$(prov 'Prueba CUIT' '"20-12345678-5"')"
PROV=1    # poner el id del proveedor
j POST productos "$(prod 'Gaseosa prueba' $PROV '"5001"' 150000)"
j POST productos "$(prod 'Otra prueba' null '"5001"' 150000)"
ID=7      # poner el id de la gaseosa
j PUT productos/$ID "$(prod 'Gaseosa prueba' $PROV '"5001"' 180000)"
j GET productos/$ID/historial
j POST productos/$ID/codigos '{"codigo":"7790000000001","unidades_por_pack":1,"precio_pack_centavos":null}'
j POST productos/$ID/codigos '{"codigo":"7790000000006","unidades_por_pack":6,"precio_pack_centavos":900000}'
j POST productos/$ID/codigos '{"codigo":"7790000000006","unidades_por_pack":6,"precio_pack_centavos":900000}'
j POST productos/$ID/codigos '{"codigo":"105","unidades_por_pack":1,"precio_pack_centavos":null}'
j PUT codigos/7790000000006 "{\"producto_id\":$ID,\"unidades_por_pack\":6,\"precio_pack_centavos\":950000}"
j DELETE codigos/7790000000006
j POST proveedores/$PROV/baja
j POST productos "$(prod 'Jugo prueba' $PROV null 100000)"
j GET productos/$ID
```

Debería ver, en orden: proveedor creado con la CUIT sin guiones (201); "Ya hay otro con ese nombre."; "La CUIT no es válida"; gaseosa creada (201); "Esa referencia ya la tiene otro producto."; precio en 180000 ($1.800); una fila de historial de 150000 a 180000; dos códigos cargados (201); "Ese código de barras ya está cargado."; el 105 rechazado por ser PLU; pack a 950000 (200); código quitado (204); proveedor dado de baja (204); "El proveedor está dado de baja."; y la gaseosa que conserva su `proveedor_id`.

3. Genérico repetido (el 02 ya es Pan):
```bash
j POST productos '{"referencia":null,"nombre":"G","marca":null,"categoria_id":1,"proveedor_id":null,"tipo":"PRECIO_LIBRE","codigo_generico":"02","plu":null,"costo_centavos":0,"precio_venta_centavos":null,"precio_kg_centavos":null,"margen_estimado_pb":3000}'
```
Debería ver: "Ese código genérico ya lo tiene otro producto.". El PLU repetido se prueba con el bloque de la parte a. Desde esta parte, el cuerpo de un producto lleva además `"proveedor_id":null`: hay que agregarlo al `J` de ese bloque, justo antes de la llave final, o responde "Falta el dato proveedor_id.".

El bloque del paso 2 se ejecutó tal cual contra un servidor temporal nuevo (solo cambiando el puerto a 7391) y dio lo esperado. No se corrió con `make dev` sobre `./.dev-data`: si ya hay datos con esos nombres, referencia o códigos, va a responder "repetido".

## [Persona] pendiente
- Ninguno (la tarea no tiene marcas).

## Pendientes para el cierre
- Anotar la revisión de la parte b en `04-revision.md`, actualizar `ESTADO.md` y el estado de ADR 0007 antes del commit.
- Tildar T-PC1-05 en el plan recién con la aprobación del Dueño.
- Siguen abiertos de la parte a: tope máximo de importes (antes de T-PC1-06) y pantalla de Proveedores sin tarea en el plan.

## Veredicto
**LISTO PARA CERRAR** la tarea completa (pasa a F6): el código cumple el *Acepta*. Antes del commit falta completar el registro (punto sin marcar de la checklist).
