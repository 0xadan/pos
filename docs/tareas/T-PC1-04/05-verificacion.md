# Verificación — T-PC1-04, parte (a): cifrado y arranque

Commit base: `62aa1dc` · Verificado sobre: working tree sin commit (HEAD = base) · Fecha: 2026-11-30

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | OK. Con `go test -count=1 -v ./...`: 168 pruebas de nivel superior pasan (796 ejecuciones con subpruebas), 0 fallas, 0 salteadas |
| `go test -count=3 -race ./...` (extra) | OK |
| `make lint` | OK |
| `make agentes-check` | OK, adaptadores al día (136 archivos) |
| `make test-e2e` | No aplica: no toca la caja y todavía no hay frontend |
| `guardarrailes.py --base 62aa1dc` | 0 errores, 1 aviso en `backend/cmd/server/inicio.go:132`. Es un falso positivo: registra la ruta de la carpeta, no la clave |
| `trazabilidad.py --tarea T-PC1-04` | RNF-04 y RN-21 cubiertos. Falta RF-26, que es de la parte (b) |

## Criterio manual aplicado a (a)
Corrido con `make dev DEV_DATA=<scratchpad>/verif.ZgDi/datos`. El `.dev-data` existente no se tocó.

| Paso | Resultado |
| :--- | :--- |
| 1. Primer arranque | OK. `datos` y `secretos` quedan en 0700; `clave-datos` en 0600 y 32 bytes; `pos.db` en 0600. La clave no aparece en el log (bytes, hex ni base64). El aviso de "falta PIN" es de (b) |
| 2. `make dev-pin` | No aplica, es de (b) |
| 3. Reinicio | OK. Arranca sin pedir nada y la clave es la misma |
| 4. Sin clave, con Dueño insertado por SQL | OK. No arranca, muestra "Falta la clave de datos. Restaurá un backup con tu frase." y no genera otra |
| 4 bis. Sin clave y sin Dueño | Genera una clave nueva. Es lo esperado en (a) |
| 5. Clave en 0644 | OK. No arranca ("La clave de datos tiene permisos inseguros.") y no la modifica |
| Host/Origin | OK. `/salud` responde 200; con `localhost:7070` o un Origin ajeno, 403. Escucha solo en `127.0.0.1` |

Al cortar `make dev` con SIGINT, make muestra `Error 1` después de "apagado". El binario compilado, con la misma señal, sale con código 0.

## Definición de terminado (parte a)
**Requisitos**
- [x] *Acepta 1*: `TestAcepta1_SecretoSobreviveReinicio` (`cifrado/reinicio_test.go`), a31 y paso 3. El *Acepta 2* y la prueba global del *Acepta 3* son de (b).
- Gherkin: N/A, (a) no tiene escenarios de caja.
- [ ] Cada RF/CP con prueba: RF-26 pendiente en (b).

**Pruebas**
- [x] Pruebas de tabla: `cifrado/*_test.go`, `servidor/origen_test.go`, `db/dueno_test.go`.
- Adaptador falso: N/A, no hay sistema externo.
- [x] `make test` y `make lint` en verde.
- `make test-e2e`: N/A.
- [x] Sin ARCA, Mercado Pago ni impresora: la tarea no los usa.

**Reglas**
- Importes, idempotencia externa y outbox: N/A.
- [x] Sin internet: el cifrado y el arranque son locales.
- RN-21 (auditoría y PIN): N/A en (a), es de (b).
- [x] Sin secretos en logs: a7, a19, a28 y el control del paso 1. La clave de `testdata/vectores.json` es de prueba (00..1f).
- [x] Tablas de registro: (a) no agrega escrituras sobre ellas.
- [x] Backend en `127.0.0.1`.
- [x] `guardarrailes.py` sin errores.

**Documentación**
- Atajos y ayuda `H`: N/A, no hay teclas.
- [ ] `CHANGELOG.md`: pendiente de F6.
- [ ] ADR 0006, actualización de ADR 0003 y 0005, versión de `x/crypto` en `CLAUDE.md` y adaptadores: pendiente de F6. Incluye el IMPORTANTE de seguridad de `04-revision.md`, que va antes del commit de (a).
- [x] Documento maestro sin cambios.
- [ ] Registro de la tarea: falta guardar este `05-verificacion.md`, y `ESTADO.md` todavía dice F4.

## Criterio *Acepta*: prueba manual para el Dueño (parte a)
1. Correr `make dev`. Debería arrancar y avisar que generó la clave. `stat -c %a .dev-data/secretos/clave-datos` debería dar `600`.
2. Cortar con Ctrl+C y volver a correr `make dev`. Debería arrancar sin pedir nada y sin generar otra clave.
3. Cortar, correr `chmod 644 .dev-data/secretos/clave-datos` y arrancar. No debería arrancar. Después, volver con `chmod 600`.
4. Probar el cifrado después de reiniciar con `cd backend && go test -count=1 -run Acepta1 -v ./internal/shared/cifrado`.

El caso "borré la clave y ya hay Dueño" conviene probarlo a mano en (b). En (a) nadie crea el Dueño, así que borrar la clave genera una nueva. Tampoco hay que usar (a) con datos reales.

## [Persona] pendiente
- Ninguno.

## Veredicto
**LISTO PARA CERRAR la parte (a), con F6 pendiente antes del commit:**
- ADR 0006.
- Actualización de ADR 0003 y 0005.
- `CHANGELOG.md`.
- `CLAUDE.md` y adaptadores regenerados.
- `05-verificacion.md` y `ESTADO.md`.

La tarea T-PC1-04 completa **no** está lista: falta la parte (b) (RF-26, *Acepta 2* y *Acepta 3*), así que no se tilda en el plan.

No modifiqué archivos del repositorio. Los temporales y logs quedaron en `/tmp/claude-1000/-home-arod-Projects-pos/7a8ccd6e-747d-4c86-a06c-5753b24c5470/scratchpad`.

---

# Verificación — T-PC1-04, parte (b): Dueño y PIN (cierra la tarea)

Commit base de (b): `b5a3a04` (tarea: `62aa1dc`) · Verificado sobre: working tree sin commit (HEAD = `b5a3a04`) · Fecha: 2026-11-30

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | OK. Con `go test -count=1 -v ./...`: 208 pruebas de nivel superior (923 ejecuciones con subpruebas), 0 fallas, 0 salteadas |
| `go test -race -count=1 ./...` | OK |
| `make lint` | OK |
| `make agentes-check` | OK (136 archivos) |
| `make test-e2e` | No aplica: no toca la caja y no hay frontend (T-PC1-08) |
| `guardarrailes.py --base b5a3a04` / `--base 62aa1dc` | 0 errores, 3 avisos (`inicio.go:162`, `duenopin.go:70` y `:92`). Revisados como falsos positivos: registran la carpeta o el error, no valores secretos |
| `trazabilidad.py --tarea T-PC1-04` | 3/3: RNF-04, RN-21, RF-26 |

## Criterio *Acepta*
| Acepta | Evidencia |
| :--- | :--- |
| 1. Descifrar después de reiniciar sin la frase | `TestAcepta1_SecretoSobreviveReinicio`, a31; a mano, el segundo arranque no pide nada |
| 2. PIN incorrecto rechazado y auditado | `TestRequierePIN_Incorrecto_Acepta2` y `_Correcto_Acepta2`. No hay ruta ni comando que llame a `RequierePIN` todavía (llega con las acciones de RN-21): se prueba solo con pruebas automáticas |
| 3. Ningún secreto en los logs | `TestAcepta3_NingunSecretoEnLogs` (texto y JSON), a7, a19, a28 |

## Prueba a mano del binario (carpetas temporales del scratchpad, PIN de prueba, pty real)
| Caso | Resultado |
| :--- | :--- |
| Primer arranque | OK. Carpetas 0700, `clave-datos` 0600 de 32 bytes, `pos.db` 0600, Dueño creado, aviso de falta de PIN, escucha en `127.0.0.1` |
| `dueno-pin` con pipe | Se niega, código 1 |
| `foo` y `dueno-pin extra` | "Uso: pos-server [dueno-pin]", código 1 |
| Ctrl+C en el primer pedido y en "Repetilo"; SIGTERM | "Se canceló…", código 1, terminal con eco, nada guardado ni auditado |
| Tres intentos fallidos | "Demasiados intentos…", código 1, nada guardado |
| PIN válido | "Listo…", código 0, no se ve en pantalla; hash Argon2id m=19456,t=2,p=1; auditoría `PIN_DUENO_CONFIGURADO` |
| Segunda vez | "El PIN ya está configurado…", código 1, hash y auditoría sin cambios |
| Arranque con PIN | Sin aviso |
| Sin clave y con Dueño (servidor y `dueno-pin`) | No arranca, "Falta la clave de datos…", no genera otra |
| Clave en 0644 | No arranca |
| `make dev-pin` (con `DEV_DATA` temporal): Ctrl+C, alta, repetición | OK, terminal con eco. Al cancelar o repetir, `make` agrega su línea "Error 1" |
| `dueno-pin` con el servidor levantado | OK |

`.dev-data` y `/var/lib/pos` no se tocaron.

## Definición de terminado (tarea completa)
**Requisitos**
- [x] Descripción y *Acepta* (tabla de arriba).
- Gherkin: N/A, no hay escenarios de caja en esta tarea (HU-03 solo como mecanismo, b18).
- [x] RF-26, RN-21, RNF-04 con pruebas (`trazabilidad.py` 3/3).

**Pruebas**
- [x] De tabla: `cifrado`, `usuarios`, `cmd/server`.
- Adaptador falso: N/A, no hay sistema externo (lector de PIN falso en `duenopin_test.go`).
- [x] `make test` y `make lint` en verde. `make test-e2e`: N/A.
- [x] Sin ARCA, Mercado Pago ni impresora.

**Reglas**
- Importes, idempotencia externa, outbox: N/A.
- [x] Sin internet: todo es local.
- [x] RN-21: `PIN_RECHAZADO` y `PIN_DUENO_CONFIGURADO` (b15, b19, b23). Las acciones concretas llegan en otras tareas.
- [x] Sin secretos en logs, API ni registro (b37; guardarraíles).
- [x] Tablas de registro: solo inserciones en `log_auditoria`.
- [x] Backend en `127.0.0.1`.
- [x] Guardarraíles sin errores.

**Documentación**
- Atajos y ayuda `H`: N/A.
- [ ] `CHANGELOG.md` de (b): F6.
- [ ] ADR 0006 completado con (b) y `CLAUDE.md` con `x/term` v0.48.0 (hoy no figura), adaptadores regenerados: F6.
- [x] Documento maestro sin cambios.
- [ ] Registro: falta el cierre de F6/F7, actualizar `ESTADO.md` y tildar la tarea en el plan.

## Criterio *Acepta*: prueba manual para el Dueño
Usa `.dev-data` (si tiene datos que quieras guardar, copiala antes).
1. `make dev`. Debería arrancar y avisar "Falta configurar el PIN del Dueño…". Cortar con Ctrl+C.
2. `make dev-pin`. Escribir un PIN de prueba dos veces: no se ve y termina con "Listo: el PIN quedó guardado."
3. `make dev-pin` otra vez: "El PIN ya está configurado…" (después `make` muestra "Error 1", es esperado).
4. `make dev`: arranca sin pedir nada y sin el aviso.
5. `mv .dev-data/secretos/clave-datos /tmp/clave-prueba && make dev`: no arranca, "Falta la clave de datos. Restaurá un backup con tu frase." Devolver con `mv /tmp/clave-prueba .dev-data/secretos/clave-datos`.
6. Ctrl+C a mitad: necesita un Dueño sin PIN, así que usar `make dev-pin DEV_DATA=$(mktemp -d)`, apretar Ctrl+C en el pedido y escribir cualquier comando: se tiene que ver lo que tipeás.
7. PIN incorrecto y logs (no hay pantalla todavía): `cd backend && go test -count=1 -run 'Acepta' -v ./internal/shared/cifrado ./internal/shared/usuarios ./cmd/server`.

Para decidir en el cierre (de la revisión): los mensajes nuevos de `dueno-pin` y el código 1 ante un argumento desconocido, que el plan no fijaba.

## [Persona] pendiente
- Ninguno.

## Veredicto
**LISTO PARA CERRAR** (código y pruebas), con F6 pendiente antes del commit: `CHANGELOG.md`, ADR 0006, `CLAUDE.md` + adaptadores, `ESTADO.md`.
