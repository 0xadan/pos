# Verificación — T-AND1-04 (2026-12-30)

| Comando | Resultado |
| :--- | :--- |
| `make test` | OK, 218 s: 138 paquetes de Go, 7991 pruebas de Vitest |
| `make lint` | OK, 83 s (documentación al día) |
| `make test-e2e` (entera) | OK, 886 s: 367 + 138 + 421 + 241 pasadas |

| Criterio | Evidencia |
| :--- | :--- |
| CP-124 | `cmd/server/celulares_encargado_test.go` (recorre todas las rutas), `permisos/encargado_test.go` |
| CP-125 | `celulares_encargado_catalogo_test.go`, `e2e/celular-encargado.spec.ts` |
| CP-126 | `celulares_ofertas_borrador_test.go`, e2e |
| CP-127 | `usuarios/encargado_test.go`, `e2e/operador.spec.ts` |
| CP-128 | `celulares_encargado_test.go`, e2e |

- Migración 0137 sobre una copia temporal con 1.000.000 de filas de auditoría: 4,5 s, claves foráneas sanas.
- Después de `make test` solo cambió documentación.
- No probado: un celular real, la cámara y la impresora real.
