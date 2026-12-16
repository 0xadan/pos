# Verificación — T-PC6-17

Rama `tarea/T-PC6-17`, 2026-12-16.

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` (sobre 1310890) | rc=0 · Go 101 paquetes ok · Vitest 122 archivos, 3669 pruebas · `instalacion_test.sh` todo ok · kit 71 pruebas OK |
| `make lint` (sobre 1310890) | rc=0 · go vet, staticcheck, eslint, svelte-check: 924 archivos, 0 errores, 0 avisos |
| `bash scripts/mint/instalacion_test.sh` (sobre e75d4d9 y otra vez tras el menor de la ronda 2; las correcciones solo tocan scripts y docs) | 5/5 ok: `test_instalar_idempotente_sistema`, `test_instalar_modo_arca_y_ups`, `test_primer_arranque_y_empaquetado`, `test_actualizar_y_rollback_cp33`, `test_volver_atras_y_restaurar_pc_nueva` |
| `make test-e2e` | No corresponde: no toca la caja ni `frontend/` |
| Mutación a mano | «no conservar el modo de la unidad» (`elif false`) → muere en A5 (`FALLA test_instalar_modo_arca_y_ups`) |
| guardarraíles | 0 errores · 0 avisos en cada commit |

## Checklist `terminado.md`
- Escenarios: no hay `@PC-6` ni CP para esto; las pruebas citan RNF-14, RF-09 y T-PC6-17.
- Centavos / idempotencia: no aplica (no hay importes ni operaciones externas). La reinstalación es idempotente y conserva el modo.
- Offline: el instalador no consulta la red.
- Auditoría/PIN: no aplica (acción de instalación como root, fuera de la app).
- Atajos/ayuda: no aplica. CHANGELOG: sí. Documento maestro: sin tocar.
- Secretos: `verificar-ups.sh` nunca muestra líneas de `upsmon.conf` (prueba A8 con la clave).
- Pruebas automáticas sin ARCA real ni servidor en producción: los casos con `produccion` no arrancan el servicio (`STUB_SYSTEMCTL_REAL_POS=0`, variable en línea).

## Criterio *Acepta*
| Acepta | Prueba |
| :--- | :--- |
| La unidad queda con el modo elegido | A1 (`falso`), A2 (PTY: Enter → `homologacion`, `produccion` escrito), A3 (sin terminal → `homologacion`), idempotente |
| Un valor inválido corta la instalación | A4 (`POS_ARCA=prod`, nada creado), A2 (respuesta `x`), A9 (unidad editada con `prod`, sin tocarla) |
| Actualizar no lo cambia | A6: `sha256sum` de `pos.service` igual tras `actualizar.sh` (éxito y rollback) y `POS_ARCA=falso`; A5: reinstalar conserva `produccion` (también con comillas) |
| Sin UPS configurada avisa sin frenar | A7 (sin `nut/`, `MODE=none`, `MONITOR` comentado, sin `SHUTDOWNCMD`), A8 (configurado: sin aviso) |

## [Persona] pendiente
- Ninguno propio de esta tarea (la UPS real y el corte de luz quedan en la instalación en el local).

## Veredicto
Verde.
