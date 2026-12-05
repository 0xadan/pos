# Revisión — T-PC1-14 Tickets en espera

Ronda: **1** · Commit base: `7058593c72704add4fc1e7a57bfcad4b4e1145b4`

## Resumen
| Revisor | Veredicto | Bloqueantes | Importantes | Menores |
| :--- | :--- | :---: | :---: | :---: |
| `revisor-alcance` | **APROBADO** | 0 | 0 | 0 |
| `revisor-datos` | **APROBADO** | 0 | 0 | 0 |
| `revisor-dinero` | **APROBADO** | 0 | 0 | 1 |
| `revisor-caja` | **APROBADO** | 0 | 0 | 0 |

**Resultado:** Aprobada en ronda 1 sin cambios requeridos.

---

## revisor-alcance — T-PC1-14
Veredicto: APROBADO

Verificado sin hallazgos:
- Criterio *Acepta* (`CP-30`, `@PC-1 HU-03`, `RF-02`) implementado y cubierto en Go, Vitest y Playwright (`trazabilidad.py --tarea T-PC1-14` = `3/3`).
- Dentro de alcance: solo se habilitaron `ver_espera` (`Q`) y `enviar_espera` (`F3`) en `ACCIONES_IMPLEMENTADAS`; funciones y teclas de otras tareas/etapas siguen fuera de alcance. `ListarPausadas` no filtra por `turno_id` ni `usuario_id`. Sin PIN ni entradas nuevas en `LOG_AUDITORIA` (`RN-21`).
- Archivos coinciden con `02-plan.md` más el desvío interno documentado (`frontend/src/lib/ticket.ts` exporta `VentaJSON` y `mapearVenta`). `guardarrailes.py` = `34 archivos · 0 errores · 0 avisos`.
- `docs/analisis-funcional.md`, `backend/migrations/`, `config/`, `go.mod` y `frontend/package.json` sin cambios. `CHANGELOG.md` queda para F6.

## revisor-datos — T-PC1-14
Veredicto: APROBADO

Verificado sin hallazgos:
- Migraciones intactas (`0006_ventas.sql` sin editar).
- SQLite WAL y transacciones: `PausarTicketEnCurso` y `RetomarTicketEnEspera` en `EnTransaccion` cortas; `ListarTicketsEnEspera` en `EnLectura`.
- Solo agregado: sin `DELETE`, `REPLACE` ni `UPSERT`; `EnCurso` vacío tras `Supr` pasa a `Cancelada` con `motivo_cancelacion = NULL`.
- Triggers respetados (`venta_en_curso_dispositivo`, `venta_en_curso_unica_update`, `venta_inmutable_identidad`, `venta_estado_final`, `item_venta_solo_curso`).
- Carga batch sin N+1 (`cargarItemsPausadas`), concurrencia optimista (`WHERE id = ? AND estado = ?` + `RowsAffected() == 1`) y fechas UTC truncadas a milisegundos.

## revisor-dinero — T-PC1-14
Veredicto: APROBADO

- [MENOR] `backend/internal/pos/servicio/espera_test.go` y `frontend/src/lib/espera.test.ts` — Las pruebas de espera cubren importes múltiples de `$100` y pesable por gramos, sin ejercitar explícitamente en pausa/retoma un ítem con centavos no nulos (`125_050` → `"$1.250,50"`) ni un pesable por importe (`CP-40`). Regla: `CLAUDE.md` "Dinero en centavos", `RNF-12`, `RN-06`. **Resolución:** anotado como opcional (el código no recalcula ni redondea al pausar/retomar, y `dinero.test.ts` + `ticket_test.go` ya cubren formato y `CP-40`).

Verificado sin hallazgos:
- Todos los importes y cantidades en `int64` (`Centavos` / `Milesimas`) y enteros JSON `*_centavos` / `*_milesimas`, sin `float`.
- Formato `$1.250,50` y pesables delegados en `frontend/src/lib/dinero.ts` (`BigInt`).
- Invarianza exacta al pausar/retomar sin recalcular ni redondear ítems ni totales.

## revisor-caja — T-PC1-14
Veredicto: APROBADO

Verificado sin hallazgos:
- Modos `ESCANEO`, `BÚSQUEDA` y `MODAL` conformes a `RN-15` y sección 5; `F3` y `Q` habilitadas en `ACCIONES_IMPLEMENTADAS` y ayuda `H`.
- Navegación en `ModalEspera` (`↑`/`↓`, `Enter`, `Esc`/`Alt+V`), foco inicial y restauración al campo `Código`.
- Lector ignorado en `ModalEspera` con `audio.error()` y `"Cerrá esta ventana antes de escanear."`, incluida la protección en `alLeer` para lecturas que arranquen con `Q`.
- Concurrencia con `colaLecturas` (`operandoEspera` + `enviandoModal` + `await colaLecturas.esperar()`), limpieza de entrada y multiplicador, mensajes en rioplatense y operación 100% offline.
