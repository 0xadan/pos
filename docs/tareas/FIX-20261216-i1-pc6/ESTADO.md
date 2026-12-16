# Estado — I1 de RENDIMIENTO-PC-6 (primera búsqueda del turno)

Fase actual: cerrada — Dueño delegado APROBADO (flujo corregir) · rama `corregir/pc-6-3` · carril c1 · motor claude
Riesgo: normal (sin migración, sin dinero, sin cobros; cambia cuándo se calcula «más vendidos»)

## Qué es
RNF-01 (< 50 ms del backend) y RF-87 («más vendidos», «recalculado al abrir la caja»). Hoy «más vendidos» (30 días) se calcula **dentro** de la primera búsqueda de cada turno (`catalogo/servicio/sinonimos.go`, `masVendidos`): 63–95 ms medidos; y el primer pedido tras arrancar, con la base fría, 145 ms. Decisión del delegado (`RENDIMIENTO-PC-6.md`): calcular «más vendidos» fuera del pedido (al abrir el turno o al arrancar) y precalentar la búsqueda tolerante; nada más.

## Plan corto (4 archivos de código + pruebas → parada del delegado)
1. `catalogo/servicio/sinonimos.go`: `PrecalentarBusqueda(ctx, turno int64) error` — calcula «más vendidos» para ese turno y lo deja en la caché (misma regla de «no pisar uno más nuevo»), y corre una búsqueda tolerante de descarte (sinónimos + candidatos de todos los vendibles: deja las páginas de SQLite en memoria). Se extrae `calcularVendidos` para que el pedido y el precalentado usen el mismo código. Si el precalentado no llegó (o falló), la búsqueda sigue calculando como hoy: nunca queda sin orden.
2. `contabilidad/servicio` (`servicio.go`, `turno.go`): `ConAlAbrirTurno(func(ctx, turnoID))`, que `AbrirTurno` llama **después** del commit (nunca dentro de la transacción ni si falló). Sin importar catálogo (se inyecta en `main.go`, como `ConBackup`).
3. `cmd/server/main.go`: al arrancar (antes de escuchar) `PrecalentarBusqueda` con el turno abierto, si hay (sin turno: 0); y `ConAlAbrirTurno` → `PrecalentarBusqueda` con el turno nuevo. Sincrónico (sin goroutines nuevas que haya que parar al apagar): suma ~0,1 s al arranque (hoy 0,16 s) y ~0,1 s a la apertura de caja, que no es un pedido de búsqueda. Un error solo se registra en el log: no frena el arranque ni la apertura.
4. Fuera del alcance: el vencimiento de una hora (H18 de PC-5) sigue recalculando dentro de la búsqueda (una vez por hora con el turno abierto); se anota como MENOR en `RENDIMIENTO-PC-6.md` para medir en el local. Pasarlo a segundo plano cambia la prueba de H18 y suma una goroutine: no se hace sin pedido.

## Pruebas (rojas primero)
- `catalogo/servicio`: `TestPrecalentarBusqueda_MasVendidosFueraDelPedido_I1` — precalentar el turno 2, después cargar ventas que cambiarían el orden y buscar con el turno 2: el orden es el del precalentado (la búsqueda no recalculó). Y con turno 3 sin precalentar, recalcula como hoy.
- `contabilidad/servicio`: `TestAbrirTurno_AvisaDespuesDelCommit_I1` — el aviso llega una vez con el id del turno nuevo y el turno ya se lee abierto fuera de la transacción; con turno ya abierto (error) no llega.
- Sin pruebas de tiempo (H14 de PC-5); el tiempo lo vuelve a medir `revisor-rendimiento`.

Revisores previstos: alcance, rendimiento.

## Dueño delegado — plan
CAMBIOS (1 vuelta), aplicados: plazo de 3 s en el arranque y en la apertura (`plazoPrecalentado`, solo log si vence); prueba del cableado en `cmd/server` (`TestServidor_MasVendidosAlAbrirYAlArrancar_I1`, apertura y rearranque); casos turno 0, turno viejo no pisa, tolerante apagado y catálogo vacío, error del aviso no deshace la apertura; el resto (vencimiento de la hora) como MENOR en `RENDIMIENTO-PC-6.md` y `docs/ideas.md` con condición (> 40 ms en el local). Con eso, aprobado sin otra vuelta.

## Hecho
- Código: `PrecalentarBusqueda` + `calcularVendidos` (catálogo), `ConAlAbrirTurno` después del commit (contabilidad), cableado con plazo en `main.go`.
- Pruebas: 4 en `catalogo/servicio/busqueda_precalentado_test.go`, 1 en `contabilidad/servicio/turno_precalentado_test.go`, 1 en `cmd/server/busqueda_precalentado_test.go`. Rojo mostrado por mutación (4/4 muertas, ver `04-revision.md`): el código se escribió antes que las pruebas en esta corrección.

## Verificación (commit a676ff8f)
- `make test` ✅ (5 min 38 s; Go 105 paquetes ok, 0 FAIL; Vitest 122 archivos / 3669; kit e instalación ok).
- `make lint` ✅ (1 min 1 s; go vet, staticcheck, eslint, svelte-check 0/0).
- Guardarraíles en cada commit: 0 errores.
- e2e: no hace falta (la caja no cambia: mismo contrato de búsqueda y de apertura).
- Medición del revisor de rendimiento: primera búsqueda del turno 73 → 20,6 ms; en frío 124–137 → 32–34 ms.

## Dueño delegado — cierre
APROBADO: las 6 pruebas de I1 pasan y repitió la mutación sin `ConAlAbrirTurno` en una copia (falla). Observación: la apertura suma ~70 ms (tope 3 s); medirla en el HDD del local junto con la condición de `ideas.md`.
