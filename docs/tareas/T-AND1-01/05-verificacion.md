# Verificación — T-AND1-01

Commit base: `eecead74` · Verificado sobre: working tree · Fecha: 2026-12-29

## Comandos
`make test` y `make lint` se corrieron por partes a la vez, con los mismos comandos del `Makefile`.

| Comando | Resultado |
| :--- | :--- |
| Go (`go test -timeout 20m ./...`) | ✅ 97 paquetes con pruebas, 0 fallas |
| Vitest | ✅ 7613 pruebas en 465 archivos |
| `instalacion_test.sh`, `medir-ram_test.sh`, kit de agentes (15) y documentación (24) | ✅ |
| `make lint`: vet, staticcheck, sin CGO, gofmt, eslint, svelte-check y documentación al día | ✅ |
| `-race` en `usuarios` (pruebas del celular) y dos de `cmd/server` | ✅ |
| `make test-e2e` entera (`specs_afectadas.py` dice `TODAS`) | 1132 en verde, 1 falla y 13 sin correr, todas de `dispositivos.spec.ts` |
| `make test-e2e` de `dispositivos` y `celular`, repetidas | ✅ 32 de 32 |
| `guardarrailes.py --base eecead74` | 1 error esperado: el documento maestro (aprobado, va en su commit). 1 aviso viejo en `inicio.go` |
| `trazabilidad.py --tarea T-AND1-01` | ✅ RNF-04, RF-23, CP-103, CP-104 y CP-119 |

**La falla de navegador fue de la máquina, no del código:** el puerto 7272, que usa la parte 2, estaba ocupado por un `pos-server` de otra sesión. La entrada de celulares no se abrió, la caja avisó y siguió, que es lo previsto. En un puerto libre pasan todas.

Tres pruebas salteadas: son capturas que solo se piden a mano.

Después de estas corridas solo cambiaron pruebas (hallazgos 36 a 39) y dos comentarios de prueba. Se repitió lo afectado, en verde: `usuarios` y `config` enteros, las del celular en `cmd/server`, `instalacion_test.sh` entero (28 bloques) y el lint de Go.

## Definición de terminado
- [x] Escenarios y CP de la tarea con prueba (CP-103, CP-104 y CP-119).
- [ ] *Acepta*: «la PWA instalada abre por HTTPS desde el celular». Falta el celular real: `persona.md`.
- [x] Pruebas de dominio, integración con adaptadores falsos y navegador. Nunca Tailscale, sudo ni systemctl reales.
- [x] Riesgo alto: 82 mutaciones de revisor-pruebas. Las 11 que no se detectaban ahora sí; las otras 5 sobrevivientes son equivalentes.
- [x] Sin importes ni operaciones externas nuevas. Sin migración.
- [x] Offline: la caja no depende de la entrada de celulares.
- [x] RN-21: vincular y dar de baja quedan auditados y piden PIN.
- [x] Ningún secreto en el repo, en los registros ni en la API: el código, el token y la llave.
- [x] El backend escucha solo en `127.0.0.1`.
- [x] `CHANGELOG.md`, `docs/sistema/`, ADR 0142 y 0143, reglas y roles al día. Sin teclas nuevas.
- [x] Documento maestro: solo las propuestas 0170 y 0171, aprobadas.

## [Persona] pendiente
Contratar Tailscale, correr `configurar-celulares.sh` y probar con un celular real: `persona.md`.

## Veredicto
LISTA PARA CERRAR, salvo [Persona].
