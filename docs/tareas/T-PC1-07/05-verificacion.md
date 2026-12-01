# Verificación — T-PC1-07

Commit base: `f2927949cc6dee5c376fa8e6079551fcd996770c` · Verificado sobre: working tree (HEAD = base, sin commit) · Fecha: 2026-12-01

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | OK. Además `go test -count=1 -v ./...`: 1948 líneas `PASS` (con subpruebas), 0 `FAIL`, 0 `SKIP` |
| `make lint` | OK (`go vet`, staticcheck, build sin CGO, gofmt) |
| `make test-e2e` | no aplica aún (sin frontend hasta T-PC1-08; la tarea no toca la caja) |
| `guardarrailes.py --base f292794…` | 58 archivos, 0 errores, 1 aviso: `cmd/server/inicio.go:165` (log previo que solo muestra la carpeta de secretos) |
| `trazabilidad.py --tarea T-PC1-07` | RF-62 cubierto (1/1, 9 archivos) |

Los `testdata/starpos/VENTAS_*` sin trackear no son de la tarea: no incluirlos en el commit.

## Definición de terminado

### Requisitos
- [x] Descripción y *Acepta*: `TestSugerir_NoEscribe_HU05`, `TestAplicar_SoloSubconjunto_HU05`, `TestLLMClave_SinFuga`, `TestAPI_ClaveNuncaEnRespuestas`, `TestGemini_SinFuga`, y la prueba manual de abajo.
- [x] Escenario `@PC-1` HU-05 "Categorización asistida": `cmd/server/categorizacion_test.go` `TestFlujo_SugerirYConfirmar_HU05`. El otro escenario `@PC-1` de HU-05 (importación) es de T-PC1-06.
- [x] RF-62 citado en pruebas (`trazabilidad.py`).

### Pruebas
- [x] Dominio de tabla: `compras_ia/dominio/{clave,errores,categorizacion}_test.go`.
- [x] LLM: adaptador falso (`adaptadores/falso`) y real contra `httptest` (`adaptadores/gemini`).
- [x] `make test` en verde.
- [x] `make lint` en verde.
- N/A `make test-e2e`: no toca la caja.
- [x] Sin ARCA, MP ni impresora; las pruebas no llaman al endpoint real (aparece solo como texto de configuración).

### Reglas
- N/A importes: la tarea no maneja dinero (margen provisorio en puntos básicos).
- [x] Operaciones externas: sugerir no escribe y no reintenta (`TestGemini_SinReintentos`); aplicar dos veces rechaza con `cambiado` (probado a mano).
- N/A outbox: no hay efectos posteriores a una venta.
- [x] Sin internet: solo sugerir depende de la red; falla sin escribir (`TestSugerir_ErroresLLM`); `TestNingunModuloImportaComprasIA`.
- [x] RN-21: `CONFIGURACION_CAMBIADA` y PIN (`TestGuardarClave_PINYAuditoria`, `TestBorrarClave`; verificado en `log_auditoria` con origen `api` y `terminal`).
- [x] Sin secretos: la clave de prueba no apareció en log, respuestas, eco de terminal ni en los archivos de la carpeta de datos.
- [x] Tablas de registro de solo agregado: la migración 0004 no toca las existentes; `secreto` es configuración y permite `DELETE` (va al ADR 0009).
- [x] Backend en `127.0.0.1:7070` (`ss -ltn`).
- [x] `guardarrailes.py` sin errores.

### Documentación
- N/A atajos y ayuda `H`: no hay teclas.
- [ ] `CHANGELOG.md`: pendiente (F6).
- [ ] ADR 0009: pendiente (F6). Incluir los riesgos anotados en la revisión (`endpoint` solo exige `https://`).
- [x] Documento maestro, `CLAUDE.md`, `go.mod` y migraciones 0001–0003 sin cambios.
- [ ] Registro `docs/tareas/T-PC1-07/`: faltan documentación y cierre.

## Criterio *Acepta* — prueba manual para el Dueño
Usa el LLM falso: no sale nada a internet. La clave y el PIN son inventados; no cargar la clave real.

1. `make dev-pin` (PIN dos veces).
2. `make dev-ia-clave`: pide la clave (escribir `clave-de-prueba`) y el PIN. No se muestran. Es necesario aun con el falso.
3. En una terminal: `make dev`. En otra, parado en la raíz del repo:
```bash
B=http://127.0.0.1:7070
curl -s $B/api/ia/estado
curl -s -F archivo=@testdata/starpos/ARTICULOS1.csv $B/api/catalogo/importar/starpos | head -c 300
curl -s -X POST $B/api/ia/categorizacion/sugerir -H 'Content-Type: application/json' -d '{"limite":3}'
```
Debería ver: `"clave":"configurada"`; 3 sugerencias de `General` a rubro `Almacén`, categoría `Almacén`, marca vacía, `confianza_pb` 5000.

4. Elegir un `producto_id` de la salida y ver que sigue sin cambios: `curl -s $B/api/productos/ID` (`categoria_id` 1).
5. Confirmar solo ese (reemplazar `ID`, `categoria_id_actual`, `marca_actual` y `categoria_id` por los de la salida; `marca_actual` es `null` si no tiene):
```bash
curl -s -X POST $B/api/catalogo/categorizacion/aplicar -H 'Content-Type: application/json' \
  -d '{"items":[{"producto_id":ID,"categoria_id_actual":1,"marca_actual":"Arcor","categoria_id":2,"categoria_nueva":null,"marca":null}]}'
```
Debería ver: `"aplicados":[ID]`. Solo ese producto cambia de categoría. Repetir el mismo comando da el rechazo "El producto cambió mientras revisabas…".

6. Ctrl+C en `make dev` (que `make` diga `Error 1` al cortar es esperable). Buscar `clave-de-prueba` en su salida y en las respuestas: no aparece.
7. `make dev-ia-clave ARGS=borrar` (pide PIN). Con `make dev` de nuevo, sugerir responde "Falta cargar la clave de la IA.".

Comprobado el 2026-12-01 con estos objetivos de `make` y `DEV_DATA` en una carpeta temporal (sin tocar `.dev-data` ni `/var/lib/pos`).

## [Persona] pendiente
- Ninguno en el plan. Opcional: probar con la clave real de Gemini, fuera de `make test` (arrancar sin `POS_LLM=falso`). El adaptador real nunca se probó contra el servicio verdadero.

## Veredicto
**NO LISTO** para cerrar; código y pruebas en verde, se puede pasar a F6. Falta:
1. ADR 0009.
2. Entrada en `CHANGELOG.md`.
3. Aprobación del Dueño de los desvíos visibles: pide la clave antes que el PIN; `marca: ""` es inválida; producto repetido da 400; `limite` 1–100; aplicar admite hasta 100 ítems (el plan decía 200).
