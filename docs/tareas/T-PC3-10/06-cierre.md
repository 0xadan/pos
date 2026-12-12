# Cierre — T-PC3-10 Homologación completa y paso a producción

Estado: **cerrada salvo [Persona]** (no se tilda en el plan).

## Qué se hizo
- Decorador `cortes.WSFE` sobre `dominio.WSFE`: cortes sembrados con semilla fija y registro de llamadas. En `make test` se aplica sobre el falso; el subcomando lo aplica sobre la homologación real (solo a mano).
- Siembra en la base de homologación y verificadores `VerificarSeries` y `VerificarSecuencia` (los mismos en falso y en real).
- Prueba de 100 comprobantes (facturas y NC, dos CUIT) por el outbox real con cortes de red simulados: cero duplicados y «consultar antes de reintentar» por la secuencia de llamadas. Corre en `make test`.
- `Corrida` y la prueba opcional de condición IVA inválida (10245), fuera de los 100 y apagada por defecto.
- Subcomando `pos-server homologacion` (ADR 0049): solo con `POS_ARCA=homologacion`, nunca abre la base del local, carpeta propia `0700`, credencial por archivo con clave efímera, informe sin secretos.
- Transporte solo-loopback en las pruebas de `cmd/server`.
- ADR 0049, guion `persona.md`, runbook `docs/runbooks/produccion-arca.md`, CHANGELOG, CLAUDE (Red y Pruebas), ideas, AUTONOMO y la skill `arca-wsfev1` alineada.

## Qué quedó fuera
- Corrida real contra homologación ARCA y certificados de producción: [Persona].
- Semana en producción sin incidentes: [Persona].
- Columna de entorno en `comprobante_fiscal` o guarda de arranque: idea en `docs/ideas.md` (pide migración).
- El falso puede ser más laxo que ARCA: la homologación real queda como verificación pendiente.

## Desvíos del plan
- **CP-23** se verifica con `Llamada.CondicionIVA` (registro del decorador), no con `request_xml` (el falso no guarda el XML). Detalle en `03-implementacion.md`.
- **Caso «dos CAE por un pago»** quitado de `TestVerificarSeries_DetectaFallas`: es inalcanzable por los índices únicos `comprobante_fiscal_pago` (0019) y `comprobante_fiscal_cobro_vigente` (0031). Detalle en `03-implementacion.md`.

## Entrada de CHANGELOG
Igual que en `CHANGELOG.md` (sección «Sin publicar», «Agregado»):
```markdown
- T-PC3-10: **homologación de ARCA y guía para producción**. Hay una prueba automática que emite 100 comprobantes (facturas y notas de crédito, dos CUIT) pasando por la cola real, con cortes de red simulados: no se duplica ningún número ni CAE y, si la respuesta se pierde, se consulta a ARCA antes de reintentar. Corre con `make test` y no sale a internet.
  - Nuevo comando `pos-server homologacion` para correr la misma prueba contra la **homologación real** de ARCA, a mano, con tu certificado de homologación. Usa una carpeta propia que se borra al terminar y **nunca toca la base del local**. Te deja un informe sin claves. Guion paso a paso en `docs/tareas/T-PC3-10/persona.md`.
  - Guía para pasar a producción en `docs/runbooks/produccion-arca.md`: certificado, punto de venta exclusivo, topes y la primera factura de prueba.
  - **Base limpia obligatoria:** antes de pasar a producción, la base del local no puede tener ni un comprobante de homologación (el chequeo está en el runbook). No hay atajo.
  - Pendiente tuyo: la corrida real en homologación y la semana en producción sin incidentes. La tarea queda cerrada salvo esos dos pasos.
```

## Mensaje de commit propuesto
```text
T-PC3-10: homologación con cortes simulados y guion para ARCA real
```

## Verificación
- `make test`: verde (81 paquetes Go ok, Vitest 1978/1978), sobre de103ce
- `make lint`: verde (vet, staticcheck, eslint, svelte-check 706 archivos 0 errores 0 avisos); `make test-e2e` no aplica (no toca la caja)
- Tiempo de la prueba de 100: ~2,6 s (`TestCien_CortesOutboxCeroDuplicados`); revisión ronda 2 con 9 mutantes, 0 vivos

## Pasos [Persona]
1. Corrida real en homologación con `pos-server homologacion` en una sola invocación y revisión del informe (`docs/tareas/T-PC3-10/persona.md`).
2. Chequeos de la caja en homologación: condiciones 1/4/6 y CUIL tipo 80, NC real, QR impreso (`persona.md`, paso 6).
3. Base limpia (chequeos en 0), `POS_ARCA=produccion`, certificado y PV exclusivo por cada CUIT emisor, topes (`docs/runbooks/produccion-arca.md`).
4. Primera factura de prueba chica y una semana en producción con 0 incidentes.

## Aprobación
- Dueño delegado aprobó el cierre (2026-12-12) como `cerrada salvo [Persona]`, sin tildar en el plan · Commit: ver merge `Merge T-PC3-10` en main
