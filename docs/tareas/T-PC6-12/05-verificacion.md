# Verificación — T-PC6-12 Diagnóstico para la puesta en marcha

Commit base: `a463c9b` · Verificado sobre: HEAD `3e3ce98` (working tree limpio) · Fecha: 2026-12-16 · Modo backend

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ EXIT 0. Go: 89 paquetes `ok`, 31 sin pruebas, 0 fallas. Vitest: 122 archivos, 3669 pruebas. Kit: 71 pruebas (`unittest`), `medir-ram` e `instalacion_test` ok |
| `make lint` | ✅ EXIT 0. `go vet`, `staticcheck` (con y sin `e2e`), `build` sin CGO, eslint y svelte-check (924 archivos, 0 errores, 0 avisos) |
| `make test-e2e` | no aplica (modo backend: subcomando de consola; `git diff` de `main.go` solo suma el `case` y `txtUso`; `pruebaimpresora.go` extrae `enviarPaginaPrueba` sin cambiar orden ni mensajes; ninguna ruta, respuesta ni permiso HTTP nuevo ni cambiado) |
| `guardarrailes.py --base a463c9b` | ✅ 0 errores, 1 aviso: `pruebaimpresora.go:242` (log del PIN, ya en la base, línea 227; fuera del diff) |
| `trazabilidad.py --tarea T-PC6-12` | ✅ Cubiertos 5/5: RNF-01, RNF-02, RNF-04, RNF-05, RNF-15 (ver abajo) |
| Pruebas del diagnóstico (`-count=1 -v`) | ✅ 209 pruebas de nivel superior `PASS` en `shared/diagnostico`, `adaptadores/linux` y `cmd/server`; 0 `FAIL` |

Trazabilidad: `RNF-01` `chequeos_test.go:287`; `RNF-02` `chequeos_test.go:246,287` y `diagnostico_test.go:134`; `RNF-04` `chequeos_test.go:188,472`, `diagnostico_test.go:196`; `RNF-05` `chequeos_test.go:48,80,102,131`, `diagnostico_test.go:226`; `RNF-15` `chequeos_test.go:223`, `adaptadores/linux/sistema_test.go`.

## Corrida a mano (binario en `$TMPDIR`, carpetas temporales, `env -i`, `POS_IMPRESORA=falso`, `POS_ARCA=falso`)
- `go build -o $TMPDIR/pos-server ./cmd/server`: ✅ EXIT 0 (30 MB).
- `diagnostico` con `config/` del repo copiado: **EXIT 1**. Informe (pegado, sin secretos):
```
Diagnóstico del POS — dev — 16/12/2026 02:58 (hora de Buenos Aires)
Usuario: arod · servicio: arod · sin unidad pos.service · datos: …/vf-run.HIN3/datos
Midiendo con 4.000 productos y un ticket de 50 ítems…
⚠ AVISO  Impresora: simulada: no imprime en papel.
❌ FALLA  Regla udev: falta /etc/udev/rules.d/99-epson-pos.rules. Corré el instalador.
❌ FALLA  Grupos: arod no está en lp ni dialout. Corré el instalador.
❌ FALLA  CUPS: el módulo usblp no está cargado.
❌ FALLA  Carpetas y permisos: falta …/vf-run.HIN3/secretos/clave-datos.
✅ OK     Reloj: sincronizado, zona America/Argentina/Buenos_Aires.
✅ OK     Espacio en disco: libre 371,2 GiB de 463,7 GiB.
✅ OK     Escritura en disco: 1 MiB con fsync en 7 ms.
✅ OK     RAM del backend: 38,8 MiB con 4.000 productos y 50 ítems (tope 100,0 MiB).
✅ OK     Búsqueda: la peor búsqueda tardó 27 ms y la peor consulta a la base 0 ms.
❌ FALLA  Último backup: no hay ningún backup en …/vf-run.HIN3/backups.
⚠ AVISO  UPS: no hay /etc/nut/nut.conf: NUT no está configurado. Si el local tiene UPS, corré el instalador.
⚠ AVISO  Modo de ARCA: POS_ARCA=falso: simulado, no factura.
Resultado: 5 OK, 5 fallas, 3 avisos.
```
- `diagnostico` sin config (carpeta vacía): **EXIT 1**, 3 OK / 7 fallas. La RAM y la búsqueda salen ❌ «la carga de prueba falló» sin causa (ver observaciones).
- `diagnostico imprimir`: **EXIT 1** (las mismas 5 fallas del entorno de dev, más ✅ «Página de prueba: se mandó a …/datos/impresora-falsa.bin»). Archivo simulado creado en la carpeta temporal; no se tocó la impresora real.
- `diagnostico algo` (uso inválido): **EXIT 2**, `Uso: pos-server diagnostico [imprimir]`.
- No se corrió contra `/var/lib/pos`. Código 0 no se observó a mano (en esta PC siempre hay ❌); lo cubren `TestInforme_Codigo` y `TestDiagnostico_Uso`.

## Definición de terminado (`.agents/checklists/terminado.md` y maestro §12)
- [x] Descripción y *Acepta* del plan: informe con ✅/❌/⚠ por punto, prueba que cubre los ❌ (`informe_test.go`, `chequeos_test.go`), sin secretos (`TestInforme_SinSecretos`, y el informe pegado no muestra valores).
- [x] Escenarios Gherkin `@PC-6`: N/A, el análisis confirma que ninguno menciona el diagnóstico y no hay CP.
- [x] RF/CP con prueba que cita su ID: trazabilidad 5/5.
- [x] Pruebas de tabla del dominio (`chequeos_test.go`, `informe_test.go`) y adaptador falso (`adaptadores/falso`, `POS_IMPRESORA=falso`).
- [x] Riesgo normal: `revisor-alcance` y `revisor-seguridad` en `04-revision.md`, sin BLOQUEANTE ni IMPORTANTE abiertos.
- [x] `make test` y `make lint` en verde (arriba).
- [N/A] `make test-e2e`: no toca la caja (motivo arriba).
- [x] Ninguna prueba usa ARCA producción, MP real ni impresora real: `POS_ARCA=falso`, `POS_MP` falso, `POS_IMPRESORA=falso`, `POS_EAN=apagado` en la carga.
- [x] Importes en centavos y redondeo: N/A, no maneja dinero.
- [x] Operaciones externas idempotentes: N/A, no hay operaciones externas; solo lectura (`TestDiagnostico_SoloLee`).
- [x] Funciona sin internet: la carga es loopback y no consulta red (`TestDiagnostico_CargaReal`, `POS_EAN=apagado`).
- [x] RN-21 y PIN: N/A, no cambia estado ni audita; la carga usa un PIN aleatorio en memoria y nunca lo imprime.
- [x] Secretos fuera de repo, logs e informe: `TestInforme_SinSecretos`.
- [x] Tablas de registro solo agregado y backend en `127.0.0.1`: el servidor temporal usa `POS_DIRECCION=127.0.0.1:0`; no hay tablas nuevas.
- [x] `guardarrailes.py` sin errores: 0 errores.
- [N/A] Atajos y ayuda `H`: no hay teclas nuevas (`config/atajos.json` y `frontend/` sin cambios).
- [x] `CHANGELOG.md`: entrada T-PC6-12 presente.
- [x] ADR 0070 con su índice (`docs/decisiones/README.md`); `CLAUDE.md` y `AGENTS.md` actualizados.
- [x] Documento maestro sin cambios: `git diff` no lo toca.
- [x] Registro `docs/tareas/T-PC6-12/`: 01, 02, 03, 04, 06 y ESTADO; falta `05-verificacion.md` (este archivo).
- [N/A] Entrada en `docs/tareas/FRONTEND-PENDIENTE.md`: no hay pantalla (el cierre lo registra); ver observación.

## Criterio *Acepta* — prueba manual para el Dueño
1. En una terminal de la PC, crear tres carpetas temporales y copiar ahí `config/*.json` del repo (`config/` queda como `$R/config`).
2. Correr `POS_DIR_DATOS=$R/datos POS_DIR_CONFIG=$R/config POS_DIR_BACKUPS=$R/backups POS_DIR_SECRETOS=$R/secretos POS_IMPRESORA=falso POS_ARCA=falso $TMPDIR/pos-server diagnostico`.
3. Debería ver 13 renglones con ✅, ❌ o ⚠, sin valores de secretos, y el resumen «Resultado: …». Revisar `echo $?`: debe dar 1 mientras haya ❌.
4. Correr `… diagnostico algo` y ver el uso con `echo $?` = 2.
5. No hace falta correrlo contra `/var/lib/pos`; eso es T-PC6-08 [Persona].

## [Persona] pendiente
- Ninguno en esta tarea. La revisión de los umbrales (250 ms, 100 MiB, etc.) en la PC del local es T-PC6-08 (ADR 0070).

## Observaciones (no bloquean)
- Con la carga fallida, el renglón «RAM del backend» y «Búsqueda» dice «la carga de prueba falló» sin la causa. Conviene agregar el motivo en una tarea posterior.
- El renglón «CUPS» solo revisa el módulo `usblp`, y CLAUDE.md dice que no se da de alta en CUPS. Ajustar la etiqueta.
- `06-cierre.md` propone `Co-Authored-By: Claude Opus 5.5`. El commit real debe llevar la atribución vigente (Haiku 5.5).

## Reverificación sobre HEAD `d720002` (después del hallazgo 11)
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ EXIT 0. Go: 103 líneas `ok` (incluye kit), 31 sin pruebas, 0 `FAIL`. Vitest: 122 archivos, 3669 pruebas. Kit: 71 pruebas, `instalacion_test` ok |
| `make lint` | ✅ EXIT 0. eslint y svelte-check: 924 archivos, 0 errores, 0 avisos; `go vet` y `staticcheck` limpios |
| `guardarrailes.py --base a463c9b` | ✅ 26 archivos, 0 errores, 1 aviso (el mismo de `pruebaimpresora.go:242`, fuera del diff) |

La observación «RAM y búsqueda sin causa» quedó resuelta (hallazgo 11 de `04-revision.md`). La de «CUPS» queda como menor; la atribución del commit es la vigente de la sesión.

## Veredicto
**LISTO PARA CERRAR**. `make test` y `make lint` en verde, guardarraíles sin errores y trazabilidad 5/5, con la corrida a mano del binario confirmada. Las observaciones son menores y no bloquean.
