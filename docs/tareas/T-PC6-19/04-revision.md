# Revisión — T-PC6-19

Revisores: alcance, datos

- **alcance**: sin bloqueantes ni importantes. CP-74 y RF-13 tienen prueba (trazabilidad 2/2); el maestro no se tocó; el cambio del frontend es el mínimo (el cliente rechazaba el motivo nuevo). Menores: `PRODUCTO_NUEVO` tampoco lleva precio anterior tachado (anotado en `ESTADO.md`); las pruebas viejas que daban por hecho «el alta no encola» se ajustaron (`crearSinEtiqueta`, filtros por PENDIENTE).
- **datos**: sin bloqueantes ni importantes. La 0057 conserva columnas, CHECK, FK, índices y los 6 triggers; ninguna tabla ni vista apunta a `cola_etiqueta`; las altas encolan en su transacción; el importador y los genéricos no encolan. Menores atendidos: la prueba de migración ahora compara los triggers por nombre y corre `foreign_key_check`. Sin atender: fila con `origen = 'ASISTENTE'` en la prueba de migración (el rearmado copia `origen` y `asistente_paso_id` por nombre y `TestBorradores_*` cubre esa columna).
