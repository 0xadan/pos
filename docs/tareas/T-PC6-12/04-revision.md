# Revisión — T-PC6-12

Revisores: alcance, seguridad

Riesgo normal (sin dinero, cobros, fiscal, estados, outbox, migraciones ni cripto): por la matriz §6 corresponden `revisor-alcance` (siempre) y `revisor-seguridad` (`cmd/server`, `exec`, secretos). `revisor-rendimiento` corre en el cierre de etapa.

## Ronda 1
| # | Revisor | Severidad | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- |
| 1 | alcance | IMPORTANTE | Faltaba `adaptadores/linux/sistema_test.go` | Corregido: `TestSistemaLinux` |
| 2 | alcance | MENOR | ❌ sin fila de prueba (impresora con error de Stat y ruta vacía, `/proc/modules` ilegible, ruta que no es carpeta, `Listar` con error) | Corregido: filas nuevas en `chequeos_test.go` |
| 3 | alcance | MENOR | `TestInforme_SinSecretos` sin token en `Environment` | Ya estaba cubierto (`POS_MP_TOKEN=MARCA-MP-TOKEN`) |
| 4 | alcance | MENOR | Desvíos de archivos no anotados | Anotados en `03-implementacion.md` |
| 5 | alcance | MENOR | `ChequearModoARCA` duplica `arcaDe` | Corregido: `TestDiagnostico_ModoARCAIgualQueArcaDe` |
| 6 | alcance | MENOR | Falla no identificada de `cmd/server` en una corrida | Se confirma con `make test` completo en F5 |
| 7 | seguridad | MENOR | `LookPath` con el `PATH` del proceso | Corregido: solo `/usr/bin`, `/bin`, `/usr/sbin`, `/sbin`; `Env` fijo sin `POS_*` |
| 8 | seguridad | MENOR | Cancelación antes de «listo» sin esperar al servidor | Corregido: para y espera `fin` (15 s) antes de borrar |
| 9 | seguridad | MENOR | Borrado de restos `.diagnostico-*` sin mirar qué son | Corregido: solo carpetas reales con más de 10 min; prueba |
| 10 | seguridad | MENOR | Se imprime la ruta de `POS_IMPRESORA` | Aceptado: solo admite ruta absoluta o `falso` |

Sin BLOQUEANTE ni IMPORTANTE abiertos.

## Después de F5 (observación del verificador)
| # | Origen | Severidad | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- |
| 11 | verificador | MENOR | RAM y búsqueda decían «la carga de prueba falló» sin causa; el plan pedía «la configuración no es válida» | Corregido: `diagnostico.ErrConfigCarga` (config inválida o servidor temporal que no arranca) y plazo vencido con su motivo, sin repetir el texto del error; prueba «motivo …» en `TestRAMYBusqueda` y corrida a mano con config vacía |
