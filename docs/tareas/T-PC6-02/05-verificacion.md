# T-PC6-02 — Verificación (F5)

Fecha: 2026-12-15. Carril c3, motor claude. Modo backend (sin `make test-e2e`: no cambia la caja ni rutas existentes).

## Comandos
- `make test` (sobre `HEAD` con todo el código de producción final): Go **100 paquetes ok**, 0 fallas (incluye `catalogo/adaptadores/http` 26,8 s, `catalogo/adaptadores/sqlite`, `migrations`, `cmd/server` 111 s); Vitest **122 archivos, 3669 pruebas ok**; `medir-ram_test.sh` ok; `instalacion_test.sh` ok. Kit de agentes: 70/71 dentro de la iteración; la que falla (`motores_test.FrenoAgy.test_bloquea_ediciones_prohibidas`, `../otro.txt`) es del entorno: la prueba arma su raíz dentro de `$TMPDIR` y el freno permite escribir en `$TMPDIR`. Sin `TMPDIR` (`env -u TMPDIR python3 -B -m unittest discover -s scripts/agentes -p '*_test.py'`): **71 ok**. Esta rama no toca `scripts/`.
- Después de la corrida completa solo cambiaron pruebas (caso de pack en SQLite, tope acumulado en dominio, `gofmt`): `go test ./internal/catalogo/dominio/ ./internal/catalogo/adaptadores/sqlite/` ok.
- `make lint`: **verde** (go vet, staticcheck, eslint, svelte-check 924 archivos, 0 errores, 0 avisos).

## Trazabilidad
RF-18, RF-90, HU-14, CP-70, RN-05, RN-21 citados en las pruebas de `03-implementacion.md`. Escenarios `@PC-6` de HU-14 y CP-70 cubiertos por `TestHTTP_ReposicionYPedidos_HU14_CP70`; su Playwright queda en `FRONTEND-PENDIENTE.md`.

## Definición de terminado
- Centavos `int64` y milésimas; total estimado con `dinero.ImporteLinea` y control de desborde.
- Sin operaciones externas (el enlace `wa.me` solo se arma); 100 % offline.
- Sin PIN ni auditoría (propuesta 0028, RN-21); las 7 rutas solo para el Dueño.
- Tablas de pedido: `ENVIADO` inmutable con triggers; solo un `BORRADOR` se borra.
- CHANGELOG, ADR 0064 (con fila en el índice) y `FRONTEND-PENDIENTE.md` al día. Sin teclas nuevas. Documento maestro sin tocar.

## Pantalla (F5, 2026-12-18)
- `make test-frontend`: Vitest 235 archivos / 5582 pruebas, eslint y svelte-check en verde.
- `make test-e2e` (suite entera, `specs_afectadas` dijo TODAS): 3 partes OK, 280 + 245 + 260 = 785 pasaron.
- `make lint`: verde. `make test` completo sobre el cierre: exit 0 (Go 104 paquetes ok, Vitest 235 archivos / 5582, kit de agentes 77). Una corrida previa había fallado sin identificar paquete y no se repitió (dos corridas completas después en verde).
