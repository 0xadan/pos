# T-PC4-02 — Revisión (F4, ronda 1)

Revisores: alcance, seguridad, datos, pagos, pruebas (5 mutaciones, 0 sobrevivieron).

## Corregidos
| # | Origen | Hallazgo | Arreglo |
| :-- | :-- | :-- | :-- |
| 1 | seguridad, BLOQUEANTE | El filtro de costos se evadía con otra capitalización de la clave (`Costo_Centavos`) | `strings.EqualFold` en `esClaveCosto` y en la excepción de cero; prueba con claves en mayúsculas |
| 2 | alcance, IMPORTANTE | `TICKET_REIMPRESO` a nombre del Dueño con un Cajero | `operador.ID(ctx, …)` en `reimpresion.go`; prueba en `operador_modulos_test.go` |
| 3 | pagos, IMPORTANTE | `pago.autorizado_por` vacío en el cobro de cuenta digital del Cajero | se guarda `autorizo` |
| 4 | pagos, menor | `operador.ID` devolvía 0 | cae al valor por defecto si `UsuarioID == 0` |
| 5 | pruebas | Lista de rutas vedadas sin valores fijos | `TestVedadas_ListaFijaDeRutasCriticas` |
| 6 | alcance | Faltaba `03-implementacion.md` | creado |

## Riesgo aceptado (a documentar en ADR 0052; nota para el Dueño)
- Seguridad 2/3 y pagos 2: el bloqueo de PIN es por sujeto (Cajero o Dueño). Desde `U` o el emparejamiento se puede bloquear al Dueño 5 minutos con 5 PIN malos, y cada Cajero activo suma 5 intentos por ventana al PIN del Dueño. El backend escucha solo en 127.0.0.1 y requiere dispositivo emparejado; se acepta en PC-4. Mejora posible: contador global por PIN del Dueño.
- Seguridad 5 (timing de usuario inexistente), 6 (`ClavesCosto` fija), 7 (`/ws`), datos 1–5 (marca de auditoría en memoria, índice de `operador_usuario_id`, mensaje 403 en 5 adaptadores, emparejar conserva operador) y pagos 3–5: menores, sin cambio ahora.
- Pruebas M5 («Dueño verificado»): lo cubre `TestOperadorModulos_DuenoVerificadoNoPidePIN` (cmd/server).
- `seguidor_qr.go` y `cobro_point.go` no cambian: corren sin pedido HTTP y atribuyen a la venta.
