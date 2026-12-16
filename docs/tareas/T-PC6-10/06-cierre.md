# Cierre — T-PC6-10 Repetición de una jornada real

## Qué se hizo
- Parser y descubrimiento de exportes StarPOS (`;`, Windows-1252, `int64` sin `float`) en `backend/cmd/server/jornada_starpos_parser_test.go`.
- Fixture sintético versionado en `testdata/starpos/sintetico/{articulos,cabecera,detalle,detalle_cabecera,pie}.csv` (6 ventas inventadas con efectivo, MP manual, «Vale Ofertas», mixto, genéricos `01`–`03`/`Ver1356`→`04`/`HU123467`→`05` y líneas repetidas `RF-60`).
- Prueba punta a punta contra `run(...)` en `backend/cmd/server/jornada_starpos_test.go`:
  - Subtest sintético (siempre en `make test`): 6 ventas (`$32.551,00`), Cierre X, arqueo F2 y Cierre Z (`RN-22` exacto al centavo).
  - Subtest real (`59` ventas, `$460.500,00`): corre con `POS_STARPOS_VENTAS_DIR` o `testdata/starpos/VENTAS_*.csv`; si faltan (CI/worktree), hace `t.Skip` con aviso claro.
- Documentación: entrada agregada en `CHANGELOG.md` (Sin publicar).
- Confirmaciones: sin ADR nuevos, sin propuestas al maestro, sin cambios en `config/atajos.json` ni `CLAUDE.md`, sin pantalla diferida ni entrada en `docs/tareas/FRONTEND-PENDIENTE.md` (solo pruebas y datos de prueba; se tilda `[x]` al cerrar).

## Qué quedó fuera
- Funciones productivas nuevas (por alcance de T-PC6-10: «Vale Ofertas» se mapea en el test a `FIADO` y «MERCADO PAGO» a `QR` manual).
- Versionar los CSV reales `testdata/starpos/VENTAS_*.csv` (siguen en `.gitignore`).

## Entrada de CHANGELOG
```markdown
- T-PC6-10: **prueba automática de una jornada completa de StarPOS** (solo pruebas y datos de prueba; no agrega ni cambia funciones del sistema). En desarrollo, cuando están los exportes reales de StarPOS, reproduce las 59 ventas del día de punta a punta (apertura de turno, carga de productos, genéricos y líneas repetidas, cobro en efectivo, Mercado Pago manual y «Vale Ofertas», Cierre X, arqueo y Cierre Z). En `make test`, donde esos exportes no están, se saltea la parte real con aviso claro y corre siempre una jornada reducida con ventas inventadas del mismo formato. Comprueba al centavo el total de cada venta, lo cobrado por cada medio y el efectivo esperado del Cierre Z.
```

## Mensaje de commit propuesto
```text
T-PC6-10: cierre y documentación de repetición de jornada StarPOS
```
Mensaje de merge (`carril.sh integrar`):
```text
Merge T-PC6-10: repetición de jornada real StarPOS
```

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño delegado: APROBADO (ver ESTADO.md) · Commit: ver git log
