# Estado — FIX-20261230-decisiones: aplicar lo decidido por el Dueño

Fase actual: cerrada, salvo [Persona] · rama `main` · commit base `75079b58` · riesgo alto (lotes de tarjeta).
Plan aprobado: sí, por delegación. Decisiones del Dueño: `~/.local/share/pos-noche/DECISIONES-DUENO.md` (2026-12-30).
- Próximo paso: ninguno. Lo del Dueño está en `docs/tareas/PARA-EL-DUENO.md`.

## Plan
1. **0169, lote de tarjeta:** `anuladoDeLote` (`contabilidad/adaptadores/sqlite/control_lote.go`) resta cada devolución en su turno. Venta con más de un lote (o con un pago sin lote): solo cuando se devolvió toda la tarjeta. El pago deja de contarse cuando se devolvió entero. Sin migración; los cierres hechos no cambian.
2. **Vencimiento al dar de alta desde el celular (RF-36):** `vence_el` opcional en `POST /api/celular/productos`, en la misma transacción y dentro de la huella; campo en `Alta.svelte` y paso en `AltaSimple.svelte`. Lámina `docs/diseno/android/04u-pantallas.html`. El alta pide conexión: no usa la cola de RN-29.
3. **Textos:** T-NUE-127 (no pide elegir algo que puede no estar) y T-NUE-132 («Sin cargar» sin comisión cargada).
4. **Documento maestro (v3.63):** 0169 (RN-22), 0187 (RF-36), 0188 (CP-98 y `por_importe` en 7.2). 0065 rechazada.
5. `docs/ideas.md`: lo de T-AND2-04 y el filtro «Sin foto» del celular.

Revisores: alcance, dinero, datos, pruebas, caja, fiscal (solo el texto) y comparación con la lámina.

## Decisiones
- T-NUE-140: se aplica el texto decidido, «Ya debía (deuda inicial)», aunque T-NUE-153 lo había dejado en «Deuda inicial».

## Revisión
Revisores: alcance, datos (con dinero), pruebas, caja. Una ronda, sin bloqueantes en el código.
- Pruebas (4 bloqueantes, 2 importantes): faltaban la venta mixta, dos terminales con el mismo lote, dos tarjetas devueltas enteras, varios lotes en otro turno, una tarjeta rechazada y el corte del cierre. Agregadas; pasaron sin tocar el código. No se repitieron las mutaciones.
- Alcance: T-NUE-140 con el texto decidido. Caja: el aviso de T-NUE-127 manda a buscar en Cobros recibidos, y «Esa fecha ya pasó.» se anuncia.
- Datos: el control de un lote viejo se recalcula; anotado como límite en la 0169. Costo medido: casi igual que antes.
- La lámina 04u se comparó leyendo el código, sin capturas lado a lado. El revisor fiscal no participó: del módulo cambió un solo texto.

## Verificación (2026-12-31)
- `make test`: 138 paquetes de Go y 8504 pruebas de Vitest. La primera corrida falló por un nombre de columna en una prueba nueva; corregida, la suite entera pasó.
- `make lint`: en verde. `make test-e2e`: 1196 pruebas en verde. Después de las dos cambió solo esa prueba de Go.
