# Cierre — T-PC6-11 Pruebas de fallas

## Qué se hizo
- Pruebas automáticas que matan el proceso con `kill -9` en tres momentos: a mitad de venta, con un cobro QR o Point abierto y con la impresión pendiente en el outbox. Después lo rearrancan y revisan la base con invariantes.
- Disco lleno (`PRAGMA max_page_count`), base bloqueada (`BEGIN EXCLUSIVE` desde otra conexión), reloj corrido (ventas, outbox y fiscal) y restauración del backup de un Cierre Z real en una carpeta limpia, con totales comparados.
- Ventanas fiscales de corte (§4 del plan): número reservado sin envío, CAE emitido con proceso muerto antes de guardar, CAE guardado con evento sin procesar, facturación en proceso sin comprobante.
- Arreglo de un error real que las pruebas encontraron (§8 b): si el programa se corta entre el commit del Cierre Z y el registro de su backup, al arrancar el último Z sin fila de backup se anota `FALLIDO` (aviso `BACKUP_NO_CREADO`). Un error en esa consulta nunca frena la caja: se registra y el servidor arranca igual. Al restaurar no sale el aviso falso (`AnotarZSinBackup` no anota si hay un `RESTAURAR_BACKUP` posterior al cierre).

## Archivos
- Producción (mínimo): `backend/internal/backups/servicio/arranque.go` (nuevo), `backend/internal/backups/servicio/servicio.go`, `backend/internal/backups/adaptadores/sqlite/repositorio.go`, `backend/cmd/server/main.go` (una llamada a `AnotarZSinBackup` después de migrar).
- Pruebas nuevas: `backend/cmd/server/fallas_{proceso,invariantes,bloqueo,restaurar,backup_z,ayudas}_test.go`, `binario_compartido_test.go`; `backend/internal/pos/servicio/fallas_{disco,caida,reloj}_test.go`; `backend/internal/fiscal/servicio/fallas_{corte,reloj}_test.go`; `backend/internal/backups/servicio/arranque_test.go`.
- Ajustes de pruebas existentes: `cmd/server/sin_arca_real_test.go` (`TestMain` borra el binario compartido), `cmd/server/semilla_test.go` (una sola compilación por corrida).
- Docs: `CHANGELOG.md`, `docs/ideas.md` (dos ideas), registro en `docs/tareas/T-PC6-11/`.

## Pruebas
- `make test`: verde (Go, Vitest, pruebas del kit de agentes: 71 de Python OK). Las pruebas de fallas corren sin tag, con temporales en memoria y adaptadores falsos.
- `make lint`: verde en F3 (no se volvió a correr en F6, sin cambios de código desde entonces).
- Revisión ronda 1: 21 hallazgos (A1–A3, D1–D4, P1–P3 y P5, F1–F4, S1–S2, T1–T4); corregidos o anotados, P5 aceptado. Mutaciones: 1, 4 y 5 muertas desde el inicio; 2 y 3 vivas, muertas después con pruebas nuevas (T1 y T2).

## Entrada de CHANGELOG
```markdown
- T-PC6-11: **pruebas de fallas y aviso del backup del Cierre Z cortado** (no cambia cómo se usa la caja).
  - Si el programa se corta justo al cerrar la caja (Cierre Z) antes de guardar el backup, al volver a abrir avisa que ese backup no se hizo. Al restaurar un backup en una PC nueva ese aviso no sale por error.
  - Se agregaron pruebas automáticas que cortan el programa de golpe (como un corte de luz) a mitad de una venta, con un cobro QR o Point abierto y durante la impresión. Después revisan que no queden ventas a medias, cobros duplicados ni tickets perdidos.
  - También simulan disco lleno, base bloqueada, reloj corrido y la restauración de un backup del Cierre Z en una carpeta vacía, comparando los totales con los del original. Corren dentro de `make test`, sin internet ni impresora real.
```

## Pantalla
No hay pantalla en esta tarea: no se agrega nada a `docs/tareas/FRONTEND-PENDIENTE.md`. No hay atajos nuevos ni cambios en la ayuda `H`. Sin ADR ni propuestas al documento maestro. Sin cambios en `CLAUDE.md`.

## Decisiones del Dueño delegado
- Corte entre el commit del Z y el registro del backup es un error: se anota `FALLIDO` al arrancar y el aviso sale. Rehacer el backup queda en `docs/ideas.md`.
- Impresión «al menos una vez» (ADR 0018); fiscal tras SIGKILL solo con invariantes estructurales, y el «una vez» fiscal en pruebas en proceso.
- Reloj: solo lo garantizado (RNF-15, ADR 0018 y 0039). Disco lleno y base bloqueada con los mecanismos de arriba.

## Qué quedó fuera
- Rehacer al arrancar el backup del Z cortado y limpiar `.posbkp` huérfanos: `docs/ideas.md` (función nueva).
- Solo se mira el último Z: un Z viejo sin fila seguido de un Z con backup queda sin anotar. Límite conocido, en `docs/ideas.md`.
- Los Z históricos sin fila en `backup` no se tocan.
- Disco lleno del backup y del ticket: no simulado.
- Fiscal tras SIGKILL: solo invariantes estructurales, porque el WSFE falso pierde la numeración al reiniciarse; no se prueba que la emisión se vacíe entre procesos.
- Point y QR falsos olvidan las órdenes al reiniciar: el cobro abierto se informa vencido. No es el comportamiento de Mercado Pago real.
- RNF-11 (plazo de 15 min): para el piloto.
- Corte de luz real con impresora y UPS: [Persona], en T-PC6-17, fuera de `make test`.
- UPS y NUT; ARCA, Mercado Pago, Google Drive e impresora reales: no se usan en pruebas.

## Mensaje de commit propuesto
```text
T-PC6-11: pruebas de fallas y aviso del backup del Z cortado
```

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente
