# Cierre — T-PC3-08 Estados del comprobante y contingencia

**Hecho:** pantalla «Facturación pendiente» (botón en la caja y en `Alt+T`, sin teclas nuevas) con comprobantes sin CAE de más de 24 h (CP-10, RN-19), rechazados, series trabadas, vencidos (más de 5 días, marca derivada), eventos en espera o con error y ventas omitidas por falta de receptor. Acciones con PIN y auditoría: Reenviar (corrige receptor), Descartar (con motivo) y Destrabar (con motivo; consulta a ARCA y, ante un conflicto, muestra las dos versiones y libera el número solo con confirmación). Sin estados nuevos en 7.4. Migraciones 0027 y 0028 (solo índices).
**Fuera:** CAEA, avisos generales (RF-75, T-PC4-04), conciliación (RF-89, T-PC5-08), refacturar un pago descartado, reintento manual de eventos en ERROR.
**Evidencia:** ver `05-verificacion.md` (80 paquetes Go + 1896 Vitest; lint; e2e 208/208; 38 mutantes).
**[Persona]:** ninguno. Propuesta 0033 (RN-21) pendiente de aprobación del Dueño.

CHANGELOG: entrada T-PC3-08 en «Agregado» (ya escrita). ADR 0045.

Mensaje de commit:
```
T-PC3-08: estados del comprobante y contingencia
```
