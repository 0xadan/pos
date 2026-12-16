# Cierre — T-PC6-12 Diagnóstico para la puesta en marcha

## Qué se hizo
- Subcomando `pos-server diagnostico [imprimir]` (solo consola, sin pantalla ni API): 13 chequeos con ✅ OK, ❌ FALLA y ⚠ AVISO, y códigos de salida 0, 1 y 2. Con `imprimir` agrega la página de prueba existente.
- Paquete `shared/diagnostico` (chequeos puros, informe, puertos `Sistema` y `Carga`) y adaptadores `linux` y `falso`.
- Medición con carga sintética real: servidor temporal en el mismo proceso, carpeta `POS_DIR_DATOS/.diagnostico-*` que se borra al final, 4.000 productos, ticket de 50 ítems, búsquedas y 20 consultas por EAN.
- Extracción de `enviarPaginaPrueba` desde `prueba-impresora` sin cambiar su comportamiento.
- Pruebas: de tabla e informe en `shared/diagnostico` (con cada ❌ posible y el motivo de la falla de la carga), del adaptador `linux` (`TestSistemaLinux`) y de integración en `cmd/server` (carga real, solo lectura, imprimir, uso, falla de carga, restos, `POS_ARCA` igual que el servidor). Verde con `go vet`, `staticcheck` y `gofmt`.
- Documentación: entrada de CHANGELOG, ADR 0070 (con su renglón en el índice de `docs/decisiones/README.md`), renglón en «Hardware» de `CLAUDE.md` y regeneración de `AGENTS.md` con `scripts/agentes/generar.py`.

## Qué quedó fuera
- Pantalla y API: no hay (sin entrada en `FRONTEND-PENDIENTE.md`, sin teclas nuevas).
- Revisión de los umbrales en la PC del local: T-PC6-08 [Persona].
- RAM de la interfaz y `scripts/interfaz/medir-ram.sh`: T-PC6-08.
- Reparar o instalar nada: el diagnóstico solo informa.
- Desvío menor respecto del plan: los umbrales están en `backend/internal/shared/diagnostico/puertos.go` (el plan decía `umbrales.go`). No cambia el comportamiento.
- Riesgo de la carga: `kill -9` puede dejar una carpeta `.diagnostico-*` con una clave descartable (0700) hasta la próxima corrida. No entra en el backup.

## Entrada de CHANGELOG
```markdown
- T-PC6-12: **diagnóstico de la PC para la puesta en marcha** (es un comando de consola; no hay pantalla).
  - Corrés `sudo -u pos pos-server diagnostico` en la PC del local y te muestra un informe de 13 renglones (impresora, regla de udev, grupos, CUPS, carpetas y permisos, reloj, espacio, escritura en disco, memoria, búsqueda y caja, último backup, UPS y modo de ARCA).
  - ✅ OK todo bien; ❌ FALLA hay que arreglarlo (dice qué hacer); ⚠ AVISO no frena, pero conviene mirarlo.
  - Con `sudo -u pos pos-server diagnostico imprimir` además imprime una página de prueba.
  - Códigos de salida: 0 sin ❌ (los ⚠ no cuentan), 1 con al menos un ❌, 2 si el comando se usó mal o la configuración no se puede leer.
  - No toca tus datos ni tu base, no usa internet y no imprime salvo con `imprimir`. Ver `docs/decisiones/0070-diagnostico-puesta-en-marcha.md`.
```

## Mensaje de commit propuesto
```text
T-PC6-12: diagnóstico para la puesta en marcha (cierre)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
- Ninguno en esta tarea. La revisión de los umbrales en la PC del local es T-PC6-08 (ADR 0070).

## Aprobación
- Dueño delegado aprobó (Parada 2, 2026-12-16) · Commit: el de cierre en `tarea/T-PC6-12`
