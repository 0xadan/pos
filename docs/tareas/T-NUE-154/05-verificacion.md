# Verificación — T-NUE-154

Commit base: `948b91f1` · Sobre el árbol de trabajo final · 2026-12-30

| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 134 paquetes. Vitest: 493 archivos, 7.890 pruebas. Documentación: 24 |
| `make lint` | ✅ Después cambiaron solo dos specs e2e, con eslint ✅ aparte |
| `make test-e2e` entera, 1.ª corrida | 1.150 ✅, 4 ✗, todas por las pruebas (abajo) |
| `make test-e2e` entera, 2.ª corrida | ✅ 1.154 (387, 382 y 385) |
| `guardarrailes.py --base 948b91f1` | 1 error: el documento maestro cambió. Es la propuesta 0175, aprobada por delegación |
| `trazabilidad.py --tarea T-NUE-154` | No reconoce las tareas T-NUE («No existe la tarea»). Las pruebas citan RN-03, RN-12, RN-21, RN-23, RF-08 y RF-77 |

Las 4 fallas de la primera corrida:
- `transferencia-ticket-espera` (2): la spec nueva usaba su mismo código de barras con otro precio. Ahora tiene uno propio.
- `transferencia-repetida`, celular: buscaba un botón que no existe para elegir la cuenta. Solo se veía con cuentas de otras specs.
- `factura-de-nuevo-pago`: cobraba dos veces $20.000 en la misma cuenta y el aviso nuevo la frenaba, como corresponde. La segunda venta usa otros importes; lo que comprueba no cambió.

## Acepta
«Dos ventas del mismo monto y cuenta con una sola transferencia: la segunda no queda pagada sin que alguien lo decida»: ✅ en los
tres órdenes (a mano y espera, las dos a mano, espera y a mano), con ventas y facturas contadas, y con la PC y un celular a la vez.

## Cómo probarlo a mano (`make dev`)
1. Cobrá un producto con Transferencia, cargada a mano.
2. Vendé lo mismo otra vez, a la misma cuenta.
3. Tiene que preguntar «¿Es la misma transferencia?» y mostrar la primera venta. «Es la misma: volver» no cobra; «Es otra: cobrar» sí.

## Sin comprobar
- La ventana y la hoja del PIN, sumadas después de las capturas, no se compararon con una lámina.
- Con transferencias reales: [Persona].
