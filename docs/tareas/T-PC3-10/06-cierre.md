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

## Entrada de CHANGELOG
```markdown
- T-PC3-10: homologación de ARCA y guía para producción (100 comprobantes con cortes simulados, subcomando `pos-server homologacion`, runbook de producción).
```

## Mensaje de commit propuesto
```text
T-PC3-10: homologación con cortes simulados y guion para ARCA real
```

## Verificación
- `make test`: (completar en F5)
- `make lint`: (completar en F5)
- Tiempo de la prueba de 100: (completar en F5)

## Pasos [Persona]
1. Corrida real en homologación con `pos-server homologacion` en una sola invocación y revisión del informe (`docs/tareas/T-PC3-10/persona.md`).
2. Chequeos de la caja en homologación: condiciones 1/4/6 y CUIL tipo 80, NC real, QR impreso (`persona.md`, paso 6).
3. Certificados de producción, PV exclusivo, base limpia (`COUNT(*) = 0`), topes y `POS_ARCA=produccion` (`docs/runbooks/produccion-arca.md`).
4. Primera factura de prueba chica y una semana en producción con 0 incidentes.

## Aprobación
- Dueño aprobó: (pendiente) · Commit: (pendiente)
