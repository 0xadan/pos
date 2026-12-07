# Verificación — T-PC1-21 (2026-12-07, base 9d39341)
| Comando | Resultado |
| :--- | :--- |
| `make test` | OK (Vitest 1346, Go sin fallas, medir-ram) |
| `make lint` | OK |
| `make test-e2e` | OK 118/118 |
| guardarraíles | 0 errores, 0 avisos |
| trazabilidad | RF-65 y CP-32 cubiertos |

Definición de terminado: cumplida en requisitos, pruebas y reglas (centavos, `clave_solicitud` única, offline, solo agregado, auditoría `COSTO_CAMBIADO`, sin teclas nuevas, maestro sin cambios). Pendiente al verificar: solo los entregables de F6. [Persona]: ninguno.

## Prueba manual
1. `make dev`, abrir http://127.0.0.1:5173/ .
2. En Productos, elegir uno con costo $0 y anotar su precio.
3. Desde la caja, entrar a Compras y crear un proveedor.
4. Nueva compra: ese producto, cantidad 10, costo unitario $3.200, número cualquiera; guardar. Total $32.000; en Productos, costo nuevo, historial "compra" y mismo precio.
5. Cargar otra compra con el mismo proveedor y número: aparece "Número repetido" (Guardar igual / Volver).

Nota: la marca "costo real" no se ve en pantalla (va en la API, `costo_real`).
