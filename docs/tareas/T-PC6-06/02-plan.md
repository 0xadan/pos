# Plan — T-PC6-06 Tablero de auditoría

Estado: aprobado (Dueño delegado, 2026-12-16)

## Resumen (lo que ve el Dueño)
El Dueño puede consultar por API el registro de acciones sensibles (`LOG_AUDITORIA`, RN-21) de un período en hora argentina, con filtros por acción y usuario. Cada entrada trae quién la hizo, quién la autorizó con PIN, desde qué dispositivo y el detalle, del más nuevo al más viejo y de a páginas. El Cajero recibe 403. Es solo lectura: no escribe nada y no se audita la consulta. Se prueba con Go (tabla, integración con SQLite temporal y el servidor completo para HU-15). La pantalla queda diferida (modo backend).

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/shared/auditoria/consulta.go` | nuevo | `FiltroConsulta`, `EntradaConsulta`, `PaginaConsulta`, `Filtros`; `LeerFiltro` (validación pura: días AR, tope 366, límite, cursor, acción del catálogo) y `(*Servicio) Consultar` / `(*Servicio) Filtros` sobre `base.EnLectura` |
| `backend/internal/shared/auditoria/consulta_sqlite.go` | nuevo | Los dos `SELECT` (entradas con `LEFT JOIN usuario`×2 y `dispositivo`; usuarios para el filtro). Solo lectura |
| `backend/internal/shared/auditoria/http.go` | nuevo | `Rutas(s *Servicio, logger) servidor.Registrador`: `GET /api/auditoria` y `GET /api/auditoria/filtros`; exige operador Dueño (defensa además de `permisos`) |
| `backend/internal/shared/auditoria/consulta_test.go` | nuevo | Tabla de validación + integración con SQLite temporal (reusa `nuevoEntorno` de `auditoria_test.go`) |
| `backend/internal/shared/auditoria/http_test.go` | nuevo | Manejador con `httptest`: forma del JSON, errores, 401/403 |
| `backend/internal/shared/permisos/rutas.go` | modif. | Las 2 rutas en `Vedadas` (como `GET /api/informes/control`) |
| `backend/cmd/server/main.go` | modif. | Registrar `auditoria.Rutas(ini.auditoria, logger)` junto a `usuarios.Rutas` |
| `backend/cmd/server/auditoria_tablero_test.go` | nuevo | HU-15 contra el servidor completo + 403 del Cajero |
| `CHANGELOG.md` | modif. | Entrada «Tablero de auditoría (API)» |
| `docs/tareas/FRONTEND-PENDIENTE.md` | modif. (F7) | Entrada de la pantalla diferida |

## Diseño
- **Módulo:** `shared/auditoria`. Es donde ya vive el único camino de escritura de `LOG_AUDITORIA` y el catálogo cerrado de acciones (`Servicio.acciones`, armado con `accionesAuditoria()` en `cmd/server/inicio.go`). El paquete es plano (el `Servicio` ya usa `*db.Base` directo); se mantiene ese estilo: la SQL va en un archivo aparte (`consulta_sqlite.go`) y la validación es una función pura testeable por tabla. **No hay puerto**: SQLite no es un sistema externo (CLAUDE.md lista los puertos: impresora, ARCA, MP…). No se toca `pos`: el informe de control (RF-76) sigue igual y no se duplica (aquél son 3 tipos con montos y resumen por usuario; éste es el listado general sin agregados).
- **Reutilización (verificada en el código):**
  - Rango de días: misma regla y mismos mensajes que `rangoDias` de `backend/internal/pos/servicio/informe.go` (`time.DateOnly` en America/Argentina/Buenos_Aires, `hasta` incluido = día siguiente exclusivo, `maxDiasPeriodo = 366`, años 2000–9000). Es una función no exportada de otro módulo: se replica (≈25 líneas) en `consulta.go` con los mismos textos; mover la de `pos` a `shared` tocaría el módulo de caja sin necesidad. La zona se carga igual que `zonaControl` (`LoadLocation` con respaldo `FixedZone -3`), patrón que ya repiten 18 paquetes.
  - Fechas de la base: `db.Fecha` / `db.LeerFecha`. Lectura: `base.EnLectura` (pool de lectura, instantánea WAL, rollback).
  - Redacción: `registro.RedactarJSON` sobre cada `detalle_json` al salir (segunda pasada; la primera ocurre al escribir en `detalleJSON`).
  - Respuestas: `servidor.ResponderJSON` / `servidor.ResponderError` (`{"error":{"codigo","mensaje"}}`).
  - Operador y rol: `operador.De(ctx)` (lo pone `permisos.Aplicar`).
- **Consulta** (un solo `SELECT`, pide `limite+1` para saber si hay otra página):
  `SELECT a.id, a.fecha_hora, a.accion, a.usuario_id, COALESCE(u.nombre,''), a.autorizado_por, COALESCE(z.nombre,''), a.dispositivo_id, COALESCE(d.nombre,''), a.entidad, a.entidad_id, a.detalle_json FROM log_auditoria a LEFT JOIN usuario u … LEFT JOIN usuario z … LEFT JOIN dispositivo d … WHERE a.fecha_hora >= ? AND a.fecha_hora < ? [AND a.accion = ?] [AND a.usuario_id = ?] [AND a.id < ?] ORDER BY a.id DESC LIMIT ?`.
  Orden por `id` descendente: es el orden de inserción (estable, sin empates) y permite un cursor exacto; las filas que se agregan mientras se pagina tienen `id` mayor y no corren las páginas siguientes. `usuario_id` filtra al **operador** (no al autorizante).
- **Filtros** (`GET /api/auditoria/filtros`): `acciones` = catálogo del `Servicio` ordenado alfabéticamente (mismo catálogo con que se escribe; barato, sin consulta); `usuarios` = todos los de la tabla `usuario`, **incluidos los dados de baja** (`GET /api/usuarios` solo lista activos y un Cajero dado de baja sigue apareciendo en el registro). Sin rótulos en español en el backend: el maestro no los define; los pone la pantalla.
- **Índice: sin migración.** Sin índice, SQLite recorre `log_auditoria` por `rowid` descendente desde `antes_de` y corta al juntar `limite+1` filas: para el uso normal (días recientes) lee poco más que la página. El peor caso (un período viejo) recorre las filas posteriores. Volumen estimado: solo acciones sensibles de RN-21, del orden de 50–200 por día (≤ ~75 000 por año, filas de ~200 B ≈ 15 MB/año): una pasada entera es de milisegundos con caché y de menos de un segundo en frío en el HDD. El informe de control ya consulta la misma tabla sin índice. Agregar un índice suma una migración (riesgo alto, revisor-pruebas) sin necesidad comprobada; si `revisor-rendimiento` lo pide en el cierre de etapa, va en otra tarea con número de `reservar.py`.
- **Datos:** sin tablas ni columnas nuevas (7.2 `LOG_AUDITORIA`, `USUARIO`, `DISPOSITIVO` tal cual). Sin `UPDATE`/`DELETE` (los triggers de 0001 igual los frenan).
- **Estados (7.4):** ninguno. **Outbox:** ninguno.
- **Seguridad:** `detalle_json` sale como objeto después de `registro.RedactarJSON` (claves `pin`, `token`, `clave`, `frase`, `cert`, … → redactadas en cualquier nivel; los números se conservan sin `float`). Si un detalle no se pudiera redactar (no debería: `CHECK json_valid`), sale `{}` y se loguea solo el `id` (nunca el contenido). No se exponen `pin_hash`, `token_hash` ni ninguna columna de `usuario`/`dispositivo` salvo `id`, `nombre`, `rol`, `activo`. Datos personales del detalle (p. ej. documento del receptor) se muestran: el tablero es solo del Dueño y solo en `127.0.0.1`. **La consulta no se audita:** RN-21 no lista la lectura del registro y auditar cada consulta llenaría la tabla de solo agregado con lecturas (analisis hueco 8).
- **Offline:** solo SQLite local; funciona sin internet.
- **Frontend:** diferido (ver «Pantalla diferida»). No se toca `frontend/`.
- **Carriles (§11):** sin números a reservar (ni migración, ni ADR, ni propuesta). Zonas calientes: ninguna (`permisos/rutas.go` y `main.go` son agregados de una línea).

## Contrato de la API
Ambas rutas: sesión de dispositivo (cookie `pos_sesion`), **solo Dueño** (en `permisos.Vedadas`; no pide PIN ni «Dueño verificado», igual que `GET /api/informes/control`). Son `GET`: no exigen `Origin`. No emiten eventos de WebSocket.

| Ruta | Pide | Devuelve | Errores (código HTTP, `codigo`, mensaje) | PIN / permiso |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/auditoria` | Query: `desde`, `hasta` (obligatorios, `AAAA-MM-DD`, días en hora argentina, ambos incluidos, hasta 366 días); `accion` (opcional, código del catálogo); `usuario_id` (opcional, entero > 0, filtra por quien hizo la acción); `limite` (opcional, 1–500, por defecto 100); `antes_de` (opcional, entero > 0: `siguiente_antes_de` de la página anterior) | `200` `{ "entradas": [Entrada…], "siguiente_antes_de": 123 \| null }` (ver abajo) | `400 datos_invalidos` «Elegí desde y hasta qué fecha.» (falta alguna) · «Esa fecha no es válida.» · «La fecha desde no puede ser posterior a la fecha hasta.» · «Elegí un período de hasta un año.» · «Esa acción no existe.» · «Ese usuario no es válido.» · «El límite tiene que ser de 1 a 500.» · «Esa página no es válida.» (`antes_de`) · `401 sin_sesion` «Esta pantalla no está emparejada. Pedile al Dueño que la empareje.» · `403 sin_permiso` «Esto lo puede hacer solo el Dueño.» · `500 error_interno` «Algo falló. Probá de nuevo.» | Solo Dueño |
| `GET /api/auditoria/filtros` | — | `200` `{ "acciones": ["CAJON_ABIERTO", …], "usuarios": [{ "id": 2, "nombre": "Ana", "rol": "CAJERO", "activo": false }, …] }` (acciones en orden alfabético; usuarios por nombre) | `401`, `403`, `500` iguales | Solo Dueño |

`Entrada`:
```json
{
  "id": 4512,
  "fecha_hora": "2026-12-16T10:05:03-03:00",
  "accion": "DEVOLUCION_REGISTRADA",
  "usuario": { "id": 2, "nombre": "Ana" },
  "autorizante": { "id": 1, "nombre": "Dueño" },
  "dispositivo": { "id": 1, "nombre": "Caja PC" },
  "entidad": "venta",
  "entidad_id": 845,
  "detalle": { "motivo": "Vencido", "monto_centavos": 120000 }
}
```
- `fecha_hora`: RFC 3339 en America/Argentina/Buenos_Aires (con `-03:00`), como el informe de control.
- `autorizante`: `null` si la acción no pidió PIN o la hizo el Dueño sin autorizante.
- `entidad_id`: `null` si la acción no tiene una fila asociada.
- `detalle`: objeto libre que escribió cada acción (importes en `*_centavos` enteros); los valores sensibles vienen como el texto de redacción de `registro`. La pantalla no tiene que interpretarlo: puede mostrarlo como pares clave/valor.
- Orden: del más nuevo al más viejo (`id` descendente). `entradas` vacío = `[]`, nunca `null`.
- `siguiente_antes_de`: `id` de la última entrada si hay más páginas; `null` en la última.
- Nombre vacío (`""`) solo si la fila apunta a un usuario o dispositivo inexistente (no debería pasar por las FK).

## Pantalla diferida (solo en modo backend)
- Pantalla o sección: «Auditoría» dentro del panel del Dueño (HU-15 «abro el panel de control»), junto a lo que deje T-PC6-05 (precios desactualizados).
- Rutas: `GET /api/auditoria`, `GET /api/auditoria/filtros` (y `GET /api/operador` para saber si es Dueño).
- Teclas: ninguna nueva en esta tarea (las decide el diseño; ayuda `H` y `config/atajos.json` en `modo: frontend`).
- Falta probar en pantalla: `@PC-6` HU-15 «Panel del Dueño», mitad «veo la anulación en el tablero de auditoría» (Playwright: un Cajero devuelve con PIN del Dueño, el Dueño abre el panel y ve la fila con «Ana» y autorizante «Dueño»). La mitad «Arroz 1kg como precio desactualizado» es de T-PC6-05.
- Notas para el diseño: tabla con fecha y hora, acción (rótulo en español por código; el catálogo sale de `/filtros`), usuario, autorizante, dispositivo y detalle desplegable; filtros de período (hoy por defecto), acción y usuario (incluye dados de baja); botón «Ver más» con `siguiente_antes_de`; estados vacío («No hay acciones en ese período»), error y sin permiso (el Cajero no ve la entrada al panel).

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestLeerFiltro_Validacion` | tabla | RF-46: faltan fechas, fecha inválida, desde > hasta, 367 días, `limite` 0/501/`x` y 100 por defecto, `antes_de` 0/-1/`x`, `usuario_id` inválido, acción fuera del catálogo; mensajes exactos | `shared/auditoria/consulta_test.go` |
| `TestConsultar_OrdenYPaginacion` | integración SQLite | RF-46: `id` descendente; 3 páginas con `limite=2` sin repetidos ni faltantes; una fila nueva entre páginas no corre las siguientes; `siguiente_antes_de` `null` al final | idem |
| `TestConsultar_DiasEnHoraArgentina` | integración | RF-46: 02:59Z del 17 cuenta en el 16 AR; 03:00Z del 17 no; ambos extremos del rango incluidos | idem |
| `TestConsultar_FiltroAccionYUsuario` | integración | RF-46: combinación de filtros; `usuario_id` filtra al operador, no al autorizante | idem |
| `TestConsultar_NombresYAutorizante` | integración | RF-46, RN-21: usuario, autorizante (`nil` sin PIN), dispositivo «Caja PC», `entidad_id` nulo | idem |
| `TestConsultar_DetalleRedactado` | integración | RNF-04, RN-21: fila insertada por SQL con `pin`/`token`/`clave` anidados sale redactada; `*_centavos` grande sin pérdida | idem |
| `TestConsultar_SoloLectura` | integración | RF-46: tras consultar, la cantidad de filas de `log_auditoria` no cambia (no se audita la lectura) | idem |
| `TestFiltros_CatalogoYUsuariosDeBaja` | integración | RF-46: acciones ordenadas = catálogo del `Servicio`; incluye un Cajero con `activo=0`; sin `pin_hash` en la salida | idem |
| `TestHTTPAuditoria_Contrato` | integración `httptest` | RF-46: forma del JSON (claves del contrato, `entradas: []`, `-03:00`), `400 datos_invalidos` con mensaje, `401` sin operador, `403 sin_permiso` con operador Cajero en contexto | `shared/auditoria/http_test.go` |
| `TestTableroAuditoria_HU15` | integración servidor completo | `@PC-6` HU-15 (mitad auditoría), RF-46, RN-21: el Dueño crea a «Ana» (`cajeroEnCaja`), Ana abre turno, vende y devuelve un ítem con el PIN del Dueño; con el Dueño operando, `GET /api/auditoria?desde=<ayer>&hasta=<mañana>&accion=DEVOLUCION_REGISTRADA` trae la fila con usuario Ana, autorizante Dueño, dispositivo de la caja y `entidad_id` = venta | `cmd/server/auditoria_tablero_test.go` |
| `TestTableroAuditoria_CajeroRecibe403` | integración servidor completo | RF-26 PC-4, RF-46: con Ana operando, ambas rutas dan `403 sin_permiso` | idem |
| `TestRutas_TodasClasificadas` (existente) | integración | Las 2 rutas nuevas quedan en `Vedadas` | `cmd/server/permisos_test.go` (sin cambios) |

Notas: las pruebas citan `// RF-46` y `// HU-15 @PC-6`. En `cmd/server` el reloj es real: el período va de ayer a mañana en hora AR para no depender de la medianoche. Ningún CP del maestro cita el tablero (análisis); CP-20/CP-41 ya están cubiertos por sus tareas.

## Verificación
- Comandos: `make test`, `make lint`. e2e: no aplica (modo backend, sin cambios de contrato en rutas existentes).
- Criterio manual para el Dueño: ninguno (pruebas automáticas; pantalla diferida).
- [Persona]: no aplica.

## Decisiones
- ADR necesarios: ninguno (sin dependencias, sin cambio de stack ni de reglas).
- Propuestas al documento maestro: ninguna.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-seguridad (`shared`, `cmd/server`, auditoría, redacción), revisor-datos (auditoría, `SELECT` nuevo sobre tabla de registro). `revisor-rendimiento` mira la consulta en el cierre de etapa PC-6.
**Riesgo: normal** (no toca dinero, cobros, fiscal, estados, outbox, migraciones ni cripto).

## Fuera de alcance
- Precios desactualizados y vencimientos (T-PC6-05); pantalla, teclas y ayuda `H` (diferido).
- CSV del tablero, búsqueda en el detalle, filtro por autorizante o dispositivo, rótulos en español en el backend (el maestro no los pide).
- Registrar acciones nuevas o cambiar las existentes; tablero en el celular (RF-79, AND-3).

## Riesgos
- Fuga por `detalle_json`: mitigado con la segunda redacción y la prueba con claves anidadas; revisor-seguridad repasa los `Detalle:` existentes.
- Consulta lenta con períodos viejos en el HDD: acotada por `limite` y cursor; índice solo si el cierre de etapa lo pide.
- Ruta sin clasificar rompe `permisos_test.go`: se agrega a `Vedadas` en la misma tanda.
- Alternativas descartadas: poner el tablero en `pos` (mezcla caja con un registro transversal); puerto de lectura (SQLite no es externo); índice por `(accion, fecha_hora)` (sin volumen que lo justifique); exportar `rangoDias` a `shared` (toca la caja sin necesidad).

## Notas posteriores a la aprobación
- (F3) La devolución se audita con `entidad="devolucion"` y el id de la devolución; la venta viaja en `detalle.venta_id` (`pos/servicio/devolucion.go`). `TestTableroAuditoria_HU15` lo comprueba así; donde arriba dice `entidad_id` = venta, vale esto.
- (F4, revisor-seguridad) Regla para tareas futuras: un `Detalle` de auditoría nuevo no incluye documento ni domicilio del receptor ni datos de terceros; la redacción por clave de `registro.RedactarJSON` no los frena y el tablero los mostraría.
