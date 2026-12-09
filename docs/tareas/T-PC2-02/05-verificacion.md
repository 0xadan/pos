# Verificación — T-PC2-02
Commit base: `e405b0c` · Verificado sobre: working tree (41 archivos sin commitear) · Fecha: 2026-12-08

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 70 paquetes ok, 0 fallas · Vitest: 45 archivos, 1467 pruebas, 0 fallas |
| `make lint` | ✅ vet, staticcheck, build sin CGO, eslint, svelte-check (635 archivos, 0 errores/avisos) |
| `make test-e2e` | ✅ 138 pasaron, 0 fallas (6,2 min); incluye `cuentas-mp.spec.ts` |
| `guardarrailes.py --base e405b0c` | ✅ 48 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC2-02` | ✅ RF-07 cubierto (17 archivos) · 1/1 |

## Definición de terminado
Requisitos
- [x] *Acepta* (token verificado; token fuera de logs y API): `pagos/adaptadores/http/mercadopago_test.go:109-113`, `cliente_test.go`, `cuentas-mp.spec.ts`. Prueba con token real: [Persona].
- [x] Gherkin `@PC-2` (HU-16): `frontend/e2e/cuentas-mp.spec.ts` en verde.
- [x] RF-07 citado por prueba: trazabilidad 1/1.
Pruebas
- [x] Dominio de tabla: `pagos/dominio/mercadopago_test.go`, `entidades_test.go`.
- [x] Adaptador falso (`falso/mercadopago_test.go`) y real con `httptest` (`cliente_test.go`).
- [x] `make test`, `make lint`, `make test-e2e` en verde.
- [x] Sin ARCA, MP ni impresora reales: `POS_MP=falso` en `Makefile` y `e2e/servidor.sh`.

Reglas
- [x] Centavos, outbox e idempotencia externa: N/A (sin importes ni operaciones externas de cobro nuevas).
- [x] Sin internet: la cuenta sigue editable y cobrando en Manual sin conexión (`cobro_test.go`).
- [x] RN-21: `CONFIGURACION_CAMBIADA` con PIN (`pagos/servicio/mercadopago_test.go`).
- [x] Secretos: centinelas `TEST-centinela-*`; token cifrado con AAD por cuenta (`sqlite/token_test.go`).
- [x] Registros de solo agregado: migración 0014 solo agrega triggers e índice.
- [x] Backend en `127.0.0.1`: sin cambios (N/A). `guardarrailes.py` sin errores.

Documentación
- [x] Ayuda `H` y atajos: sin teclas nuevas (confirmado en F6: `config/atajos.json`, `frontend/src/teclado` y la ayuda sin cambios; `ConexionMP` usa `Alt+V`, ya existente).
- [x] `CHANGELOG.md`, ADR 0029, `CLAUDE.md` (regla Red, `POS_MP`): hechos en F6.
- [x] Documento maestro sin cambios.
- [ ] Registro: falta `06-cierre.md` (F6). Los `.py` de la carpeta quedan fuera del commit.

## Criterio *Acepta* — prueba manual para el Dueño
1. Tener el token de producción de MP a mano (`docs/tareas/T-PC2-01/persona.md`, Paso 1) y la sucursal y caja creadas en MP (Paso 3). No pegarlo en el repo ni en el chat.
2. Levantar el backend **real** (sin `POS_MP`) y la interfaz. `make dev` no sirve: fuerza `POS_MP=falso`.
   - Terminal 1 (backend, datos en `./.dev-data`, deja en 127.0.0.1:7070):
     ```
     cd /home/arod/Projects/pos && make dev-config
     cd /home/arod/Projects/pos/backend && POS_DIR_DATOS=/home/arod/Projects/pos/.dev-data POS_DIR_CONFIG=/home/arod/Projects/pos/.dev-data/config POS_LOG_FORMATO=texto POS_LOG_NIVEL=debug POS_LLM=falso POS_IMPRESORA=falso POS_EAN=falso go run ./cmd/server
     ```
   - Terminal 2 (interfaz): `cd /home/arod/Projects/pos/frontend && pnpm dev`, y entrar por `http://127.0.0.1:5173/`.
   - Si falta el PIN del Dueño en `./.dev-data`: `cd /home/arod/Projects/pos && make dev-pin`.
   - Este backend habla con Mercado Pago de verdad: solo se usa para esta prueba.
3. Abrir Configuración → Cuentas de cobro. Si no hay cuenta, dar de alta una `MANUAL` con su CUIT.
4. Elegir la cuenta, "Conectar Mercado Pago", pegar token y PIN. Elegir sucursal y caja de las listas.
5. Debería ver: la cuenta pasa a MP, con `mp_user_id` y listas de sucursales y cajas. El campo del token queda vacío.
6. Revisar la salida de la terminal 1 y los datos: el token no aparece en texto plano (`1` = no aparece):
   ```
   grep -rla "APP_USR-" /home/arod/Projects/pos/.dev-data; echo $?
   ```
7. Opcional: cortar internet y tocar "Verificar de nuevo". Debe avisar en corto y la cuenta sigue conectada.

## [Persona] pendiente
- Paso 3 de `docs/tareas/T-PC2-01/persona.md` (arrastre): sucursal y caja v2 en cada cuenta MP real.
- Prueba manual del *Acepta* con token real (pasos de arriba).

## Veredicto
**LISTO PARA CERRAR** en lo técnico: sin fallas en make test, lint, e2e, guardarrailes ni trazabilidad. Antes de cerrar, en F6: CHANGELOG, ADR 0029, CLAUDE.md, `06-cierre.md`. El [Persona] queda abierto y no bloquea el código.
