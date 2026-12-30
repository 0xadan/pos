# Verificación — T-NUE-155

Commit base: `4c0e76e1` · Sobre el árbol de trabajo final · 2026-12-30

| Comando | Resultado |
| :--- | :--- |
| `make test`, 1.ª corrida | 1 ✗: `ModalCobroCuenta.test.ts` busca una línea exacta del código, que la corrección había cambiado. Se ajustó el código, no la prueba |
| `make test`, 2.ª corrida | ✅ Go: 138 paquetes. Vitest: 493 archivos, 7.915 pruebas. Kit y documentación: 42 y 24 |
| `make lint` | ✅ |
| `make test-e2e` entera | ✅ 1.157 (377, 123, 418 y 239) |
| `guardarrailes.py --base 4c0e76e1` | 1 error: el documento maestro cambió. Es la propuesta 0176, aprobada por delegación |
| `trazabilidad.py --tarea T-NUE-155` | No reconoce las tareas T-NUE. Las pruebas citan RN-03, RN-12, RN-21, RN-23, RF-08, RF-21 y RF-77 |

## Acepta
«Una venta y una deuda del mismo monto y cuenta con una sola transferencia: el cobro de la deuda no se anota sin que alguien lo
decida»: ✅ a mano y en la espera; en la caja, la ficha y el celular. La primera prueba falló antes del cambio (cobraba las dos).

## Cómo probarlo a mano (`make dev`)
1. Cobrá un producto con Transferencia, cargada a mano.
2. Con `Alt+W`, cobrale a un cliente que deba el mismo importe, por transferencia a la misma cuenta.
3. Tiene que preguntar «¿Es la misma transferencia?». «Es la misma: volver» no cobra; «Es otra: cobrar» sí.

## Sin comprobar
- Con transferencias reales: [Persona].
- La espera de una deuda con el PIN del Dueño, seguida hasta la factura con el módulo de pagos real. Se probó por partes: el PIN, con
  Mercado Pago falso en contabilidad; la factura, en las ventas.
- Alcance no tuvo un revisor propio: lo miró el de pruebas.
