# Revisión — T-PC4-02 (pantalla, modo frontend)

Revisores: alcance, caja, seguridad, comparación de diseño (disenador; detalle en `04b-comparacion.md`, 2 rondas). Ronda 1. Sin BLOQUEANTES.

| # | Sev. | Revisor | Hallazgo | Estado |
| :-- | :-- | :-- | :-- | :-- |
| p1 | IMPORTANTE | alcance | CHANGELOG sin lo visible de las tandas 2 y 3 | corregido (311eecce) |
| p2 | IMPORTANTE | alcance | Falta `e2e/operador-diseno.spec.ts` (comparación por artboard) | corregido (9475cc59; 22 capturas) |
| p3 | IMPORTANTE | caja | Modo directo: un error de PIN distinto de `pin_requerido` abría la ventana vacía, sin mensaje | corregido (311eecce, Vitest) |
| p4 | IMPORTANTE | caja | 429 sin `Retry-After`: sin «Bloqueado hasta HH:MM» (`bloqueoPinHasta` se escribía y nadie lo leía) | corregido (311eecce `hastaDelBloqueo`; 9b4f0965 `hastaTrasErrorPin`) |
| p5 | IMPORTANTE | seguridad | Si `cargar()` del operador falla o se cae la conexión, quedaba `duenoVerificado` viejo | corregido (311eecce, Vitest) |
| p6 | IMPORTANTE | orquestador | Genéricos con un Cajero: el margen oculto (0) se podía guardar y pisar el real | corregido (e5158ac0: solo lectura, e2e ConfigCajero) |
| p7 | IMPORTANTE | orquestador | `ModalPIN` de gestión mostraba la ventana con el Dueño verificado (plan §2) | corregido (e5158ac0, Vitest + e2e) |
| p8 | MENOR | seguridad | Alta rápida podía mandar costo con rol distinto de Dueño; rol sin cargar mostraba costos y `#/productos/nuevo`/`aumento` | corregido (311eecce) |
| p9 | MENOR | seguridad | `ModalCobroCC`: `ventanaPin.pedir` = false sin aviso | corregido (311eecce) |
| p10 | MENOR | caja | «Reintentar» de la lista de operadores sin teclado | corregido (Enter reintenta) |
| p11 | MENOR | alcance | `TEXTO_SESION` fijo sin uso; `mapa.test.ts:205` con U deshabilitada | corregido / sin cambio (conjunto local sin U; comentado) |
| p12 | CORREGIR | diseño | 9 correcciones de la ronda 1 (insignia, aviso doble en `CajaSinPermiso`, botón bloqueado 60, 429 del Dueño, hueco del teclado, Usuarios: alta verde, error, vacío, campos 56) | corregido (9b4f0965); ronda 2: 8 al píxel |
| p13 | MENOR | diseño | Ronda 2: insignia 25 contra 24 px; borde rojo 1 px afuera en `UsuariosAltaError`; puntos del PIN 4 px a la derecha; «Cambiar operador» 12 px más ancho | aceptado (máximo 2 rondas; para el Dueño) |
| p14 | MENOR | caja | Valores arbitrarios en `em`/px en `IndicadorOperador`, `CajaAvisos`, `ModalOperador` | aceptado (convención de las pantallas Almacén) |
| p15 | PARA EL DUEÑO | diseño | Ícono de borrar del teclado del PIN relleno (compartido); `ConfigCajero` con la descripción y el primario negro de T-DIS-06; «Cambiar operador» del aviso en 44 contra 39 (regla táctil) | listado para el Dueño |

Además, la e2e completa encontró 4 specs viejas que esperaban U deshabilitada y el PIN en dos renglones: actualizadas a lo nuevo sin debilitarlas (e8c40daf).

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
