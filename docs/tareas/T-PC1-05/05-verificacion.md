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
