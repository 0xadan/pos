# Cierre — T-AND1-04

## Qué se hizo
- ADR 0147 (`docs/decisiones/0147-encargado-y-vista-simple.md`) y su fila en el índice: lista propia cerrada del Encargado, caja que falla cerrada, `GET /api/usuarios` sin encargados por defecto, migración 0137 con `defer_foreign_keys`, columnas fuera de 7.2, descarte como FINALIZADA, autor de cada oferta, costo con impuestos abierto al celular. Riesgos aceptados: `bajo_minimo` y 409 en vez de 404 en pedidos ajenos enviados.
- Propuesta 0177 (`docs/propuestas/0177-autor-y-clave-de-borradores-celular.md`): sumar a 7.2 las columnas de autor y clave. Aprobada por delegación y aplicada (v3.53).
- `docs/sistema/`: módulos (shared-seguridad, ofertas, ofertas-carteles, catalogo-productos, catalogo-precios, catalogo-proveedores), flujos (permisos-y-pin, ofertas, etiquetas-y-carteles, vincular-celular), datos (usuarios-y-auditoria, ofertas-carteles-etiquetas, stock-y-compras), frontend (celular, gestion-configuracion, gestion-ofertas-y-etiquetas) y recetas (ruta, migracion).
- `.claude/rules/seguridad.md`: qué no ve ni puede el Encargado; `SiemprePIN` vale también para el código de vinculación.
- `CHANGELOG.md` (en «Sin publicar»): Encargado y vista simple; se quitó de «Lo que todavía no está».
- `docs/tareas/PARA-EL-DUENO.md`: probar la vista simple con quien la usa; mirar las láminas de ofertas.

## Qué quedó fuera
- Combos, venta cruzada y ofertas de grupo desde el celular; activar una oferta o mandar un pedido desde el celular.
- Desvíos con las láminas: `03-implementacion.md`.

## Mensaje de commit propuesto
```text
T-AND1-04: encargado y vista simple del celular
```

## Pasos [Persona]
- Probar la vista simple con quien la va a usar.
- Mirar las láminas de ofertas (04f §6), aprobadas por delegación.

## Aprobación
- Dueño aprobó: delegado 2026-12-30
