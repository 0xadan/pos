# Verificación — T-PC1-17

Commit base: `3689851` · Verificado sobre: working tree · Fecha: 2026-12-06

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ 52 paquetes Go `ok`, 0 fallas; Vitest 1090/1090 (31 archivos); `medir-ram_test.sh` ok. (Una primera corrida murió con 137, sin relación con el código; la segunda pasó completa.) |
| `make lint` | ✅ go vet, staticcheck, eslint y svelte-check (552 archivos, 0 errores, 0 avisos) |
| `make test-e2e` | ✅ 84 pasaron, 0 fallas (3,6 min) |
| `guardarrailes.py --base 3689851` | ✅ 100 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC1-17` | ✅ 3/3: RF-04 (9 archivos), RF-39 (13), RF-47 (25) |

## Definición de terminado
### Requisitos
- [x] Descripción y *Acepta* (parte automática): golden tests en verde (`make test`). Parte real: ver [Persona].
- [x] Escenarios `@PC-1` de la etapa: cubiertos por Go + e2e (84).
- [x] RF/CP con prueba que los cita: trazabilidad 3/3.
### Pruebas
- [x] Dominio de tabla: `backend/internal/hardware/hardware_test.go`.
- [x] Adaptador falso de impresora con golden: `backend/internal/hardware/adaptadores/`, `testdata/escpos/`.
- [x] `make test`, `make lint`, `make test-e2e` en verde.
- [x] Ninguna prueba usa la impresora real: `backend/cmd/server/sin_impresora_real_test.go`.
### Reglas
- [x] Centavos int64: no hay `float` de importes en lo nuevo (revisión F4 ronda 2 aprobada, `04-revision.md`).
- [x] Idempotencia/outbox: `ticket_impreso` (`pos/adaptadores/sqlite/ticket_impreso.go`, `servicio/ticket_impreso_test.go`) y repartidor (`repartidor_test.go`); aprobado en F4.
- [x] Offline: la impresión es local, sin red.
- [x] Auditoría/PIN RN-21: reimpresión en `servicio/reimpresion.go` (con prueba `reimpresion_test.go`); aprobada en F4.
- [x] Sin secretos: guardarrailes 0 errores.
- [x] Tablas de registro de solo agregado: guardarrailes 0 errores.
- [x] Backend en `127.0.0.1`: guardarrailes y config sin cambios de bind.
- [x] `guardarrailes.py` sin errores.
### Documentación
- [ ] Ayuda `H` / `config/atajos.json`: sin cambios en el árbol; pendiente de F6 si `P` cambia de estado.
- [ ] `CHANGELOG.md`: pendiente de F6.
- [ ] ADR 0018 y `CLAUDE.md`: pendiente de F6 (último ADR: 0017).
- [x] Documento maestro sin cambios (`git status`: no figura).
- [ ] Propuestas y `06-cierre.md`: pendiente de F6. (`docs/propuestas/plan-respaldo-ia-agy.md` sin trackear es ajeno a esta tarea.)
- [x] Registro `01` a `04` presentes; `05` este archivo.

## Criterio *Acepta* — prueba manual para el Dueño
1. `make dev` y abrir `http://127.0.0.1:5173/` (con impresora falsa).
2. Armar un ticket con un producto con acentos y ñ, cobrar en efectivo, imprimir.
3. Comprobar que el archivo de la impresora falsa tiene el ticket y el pulso del cajón; con un cobro sin efectivo, sin pulso.
4. Apretar `P` y ver la reimpresión del último ticket.
5. Real: seguir el comando de prueba de `backend/cmd/server/pruebaimpresora.go` contra `/dev/epson-pos`.
Debería ver: ticket con acentos y ñ correctos, corte, cajón abierto solo con efectivo.

## [Persona] pendiente
- Imprimir un ticket de prueba en la TM-T20 real (fuera de `make test`) y confirmar acentos y ñ. Por esto la tarea queda "cerrada salvo [Persona]".

## Notas
- `backend/server` (binario de 18 MB, untracked, del 1/12) y el archivo `con` figuran en `git status`; ver que no entren al commit.

## Veredicto
**LISTO PARA CERRAR** (en lo automático). Faltan solo F6 (ADR 0018, CHANGELOG, CLAUDE.md, propuestas, `06-cierre.md`) y el paso [Persona].
