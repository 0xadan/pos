# Revisión — T-PC6-06 Tablero de auditoría

Revisores: alcance, datos, seguridad, caja

Ronda 1 (2026-12-16), sobre `git diff 5b4bf5e..414df62`. Sin BLOQUEANTES. Sin IMPORTANTES de código.

## revisor-alcance
- IMPORTANTE (documentación, se resuelve en F6/F7): falta la entrada de `CHANGELOG.md` y la de `docs/tareas/FRONTEND-PENDIENTE.md`; `ESTADO.md` y `02-plan.md` desactualizados. → **Resuelto**: CHANGELOG y FRONTEND-PENDIENTE en F6/F7; `ESTADO.md` al día; `02-plan.md` pasa a «aprobado» con la nota de la corrección.
- MENOR: el plan decía que la devolución se audita sobre la venta; en el código es `entidad="devolucion"` con la venta en `detalle.venta_id`. → **Resuelto**: nota en `02-plan.md` (la prueba ya estaba corregida en la tanda 3).
- MENOR: `op.Rol != "DUENO"` con literal. → **Sin cambio**: no hay constante exportada compartida (`permisos` usa una privada); el chequeo es defensa en profundidad detrás de `permisos.Vedadas`.

## revisor-datos
- Sin hallazgos de peso. Pool de lectura, fechas en el mismo formato que se guardan (`db.Fecha`), `desde` inclusivo y `hasta` exclusivo con +1 día en hora argentina, paginación estable por `id < antes_de`, todo parametrizado. `EXPLAIN QUERY PLAN`: búsqueda por rowid, sin `SORT`.
- MENORES aceptados: sin índice un filtro muy selectivo en un período viejo recorre la tabla (decisión del plan; lo mira `revisor-rendimiento` en el cierre de PC-6); detalle irredactable sale `{}`; tope de años 2000–9000.

## revisor-seguridad
- Sin hallazgos de peso. Rutas en `Vedadas` y verificación del rol en el manejador; el `SELECT` no toca `pin_hash` ni `token_hash`; el detalle se re-redacta; los logs no llevan contenido del detalle.
- MENOR 2 («no hay prueba de contenido sensible»): **no aplica** — `TestConsultar_DetalleRedactado` (`shared/auditoria/consulta_test.go:258`) inserta una fila cruda con `pin`, `token` y `clave` anidados y comprueba la redacción; `TestHTTPAuditoria_Contrato` y la prueba de filtros verifican que no sale `pin`/`hash`.
- MENOR 3: `usuario_id` inexistente devuelve lista vacía (inocuo; el contrato lo admite).
- **Conclusión pedida por el Dueño delegado (datos personales en los `Detalle`):** revisadas las 54 acciones auditadas. Ninguna escribe DNI ni documento del receptor, nombre ni domicilio de clientes, tokens, certificados, claves ni frases. Salen CUIT y razón social propios, ids de Mercado Pago, lote y cupón, montos e ids. Nada que no deba ver el Dueño en `127.0.0.1`. Regla anotada en `02-plan.md`: un `Detalle` nuevo no incluye documento ni domicilio del receptor ni datos de terceros (la redacción por clave no los frena).

## Pantalla (2026-12-18)
Revisores: alcance, caja, seguridad, diseñador. Sin bloqueantes ni importantes abiertos; el importante del diseñador (pestañas de ancho distinto) se corrigió; CHANGELOG y ESTADO al día.
