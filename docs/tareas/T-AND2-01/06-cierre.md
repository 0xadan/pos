# Cierre — T-AND2-01

## Qué se hizo
- El celular guarda productos, ofertas vigentes, cuentas y clientes, y consulta sin conexión. Cuatro rutas de solo lectura, sin migración ni dependencias.
- ADR 0148, `docs/sistema/` (celular, vincular-celular, catalogo-productos, ofertas, pagos-cuentas, contabilidad-cuenta-corriente), `.claude/rules/seguridad.md` y `CHANGELOG.md`.
- Láminas `docs/diseno/android/04g-pantallas.html`, aprobadas por delegación.

## Qué quedó fuera
- Vender sin sistema (T-AND2-04) y anotar sin conexión, con «Se acabó» y pedir etiqueta (T-AND2-05).
- Aceptados: los MENOR marcados así en `04-revision.md`.

## Mensaje de commit propuesto
```text
T-AND2-01: copia de datos en el celular para consultar sin conexión
```

## Pasos [Persona]
- Probar en un celular real el modo avión, la PC apagada y una baja de producto (`docs/tareas/PARA-EL-DUENO.md`).

## Aprobación
- Dueño aprobó: delegado 2026-12-30
