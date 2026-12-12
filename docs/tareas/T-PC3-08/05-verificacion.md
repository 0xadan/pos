# Verificación — T-PC3-08 (2026-12-12)

| Comando | Resultado |
| :--- | :--- |
| `make test` | verde: 80 paquetes Go `ok` + Vitest 64 archivos / 1896 pruebas; scripts de instalación ok (corrida después de la ronda 2). Después se sumaron solo pruebas de mutantes: `go test ./internal/fiscal/...` verde |
| `make lint` | verde: go vet, staticcheck, eslint, svelte-check 696 archivos, 0 errores, 0 avisos |
| `make test-e2e` (suite entera, 1 corrida) | verde: 70 + 74 + 64 = **208 pruebas**; incluye `facturacion-pendiente.spec.ts` (3 specs, lector en modales incluido) |
| `guardarrailes.py --base f142f2a` | 70 archivos, 0 errores, 1 aviso preexistente (`inicio.go:186`, log de «clave generada» sin secreto) |
| `trazabilidad.py --tarea T-PC3-08` | 2/2: RN-19 y CP-10 con pruebas que los citan |
| Mutación a mano (`revisor-pruebas`) | 38 mutantes; 5 vivos → 3 muertos con pruebas nuevas y 2 equivalentes (CHECK de 0019; guarda de `Omitidos`) |

Definición de terminado: escenarios `@PC-3` de la tarea (CP-10) con prueba; centavos sin cambios (no se tocó dinero); idempotencia (número guardado antes de enviar, `FECompConsultar` antes de reenviar o liberar, outbox en la misma tx, `MarcarEnvio`); offline: la pantalla lee el backend local, sin red; auditoría y PIN en las tres acciones nuevas (RN-21, propuesta 0033 pendiente de aprobación); ayuda `H` sin cambios (no hay teclas); `CHANGELOG` y ADR 0045 al día; maestro sin tocar. Nunca ARCA real: solo WSFE falso.

Criterio *Acepta* para el Dueño (sin prueba manual obligatoria): vender con transferencia y documento 11111111 en `make dev` → aparece «Facturación pendiente (1)» en la caja → Reenviar con otro DNI (PIN) o Descartar con motivo (PIN).
