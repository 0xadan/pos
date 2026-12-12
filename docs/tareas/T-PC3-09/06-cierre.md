# Cierre — T-PC3-09 Tope anual, proyección y recategorización

## Qué se hizo
- Bloque «Tope anual» en Configuración → CUITs: topes por categoría con vigencia (PIN y auditoría `CONFIGURACION_CAMBIADA`), facturado de 12 meses por CUIT (facturas − NC con CAE; «en trámite» aparte), % con alerta amarilla desde 80% y roja desde 95%, y proyección «a este ritmo llega al tope en N meses».
- Recordatorio de recategorización del 1/1 al 5/2 y del 1/7 al 5/8 al abrir la caja (no bloquea, «Entendido»).
- CUIT sugerido (más margen, excluye ≥100%, rojos al final) preseleccionado en el cobro; nunca cambia de CUIT solo y no consulta ARCA.
- Migraciones 0029 y 0030; ADR 0046; propuesta 0034 (el maestro no se tocó).

## Fuera
Venta en curso en el nivel (`docs/ideas.md`), `CUIT_RUBRO`, filtro por rol (T-PC4-02), RF-89/RF-48 (T-PC5-08).

## Evidencia
`make test` 80 paquetes Go + 1935 Vitest; `make lint` 0 errores; `make test-e2e` 211/211; trazabilidad 5/5; revisión 2 rondas sin importantes abiertos.

## Pendiente del Dueño real
Aprobar la propuesta 0034: 10.6 #4 vs «más margen», CP-09 79%→80%, cómo cuentan las facturas en trámite y las NC fuera de ventana. Sin [Persona].

## Mensaje de commit
T-PC3-09: tope anual, proyección y recategorización
