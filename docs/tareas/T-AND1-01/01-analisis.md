# Análisis — T-AND1-01 PWA instalable por Tailscale

## Tarea (del plan)
> HTTPS por Tailscale, manifest e instalación, diseño adaptable, token por dispositivo; varios dispositivos (código de un solo uso, nombre, lista, baja); WebSocket filtrado. *Acepta*: la PWA instalada abre por HTTPS; un dispositivo sin token es rechazado; CP-103 y CP-104.

Marcas: [Persona] instalar Tailscale en la PC y en un celular real, y abrir la app instalada.

## En alcance
| ID | Qué pide | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-23 «Vincular» | Código con QR pedido en la PC con PIN, 10 min, un solo uso; nombre; lista y baja | total |
| RF-23 «Quién la usa» | Dueño y cajeros con su PIN; el cajero no ve plata | «¿Quién sos?», operador por celular y bloqueo en el servidor de lo que no corresponde |
| RF-23 «Secciones» | Inicio, Productos, Compras, Imprimir, Más | solo la estructura (supuesto P7) |
| RF-26 | PIN, bloqueo tras 5 fallos | se reusa desde el celular |
| RNF-04 | Token por dispositivo; escuchar también en Tailscale | total para PWA (el visor no cambia) |
| RN-21 | Vincular y dar de baja: PIN y auditoría | total |

**Al cerrar la tarea, la app tiene:** Vincular (QR o código), código vencido o usado, invitación a instalar, «¿Quién sos?», barra con las cinco secciones, Más con quién está y cambiar o salir, celular dado de baja y sin conexión al abrir (también con la PC apagada). En la PC: Configuración › Dispositivos.

### Escenarios
- `@AND-1` HU-09 «Vincular un celular sin desconectar la caja»: la sesión, el ticket y el WebSocket de la PC siguen.

### Casos de prueba
- CP-103: queda vinculado, la PC sigue; código usado o vencido, rechazado.
- CP-104: tras la baja con PIN, el siguiente pedido da 401; la baja queda auditada.
- Sin token: 401 en `/api/*` y `/ws` por la entrada de Tailscale.

### Reglas que aplican o cambian
- **Cambia:** «el backend escucha solo en `127.0.0.1`» (`CLAUDE.md`, `consultas-externas.md`; RNF-04 ya lo prevé). Pide ADR.
- **Cambia:** la lista de lo que sale a internet (Tailscale y la emisión del certificado).
- **Cambia:** ADR 0010 (cookie sin `Secure`, `Origin` y CSP con `http`/`ws`, emparejar siempre «Caja PC») y, según P1, ADR 0133.
- **Aplican:** token fuera de URL y logs (el QR lleva el código, nunca el token); offline primero; migración nueva hacia adelante; lámina aprobada antes de programar; pruebas sin Tailscale real; dependencia nueva solo con aprobación.

## Fuera de alcance
| Qué | Tarea |
| :--- | :--- |
| Productos, alta rápida, cambio de precio, escáner Consultar y Etiqueta, Imprimir, carteles, Vender y cobrar (con `venta_id` y `total_centavos`) | T-AND1-02 |
| CP-105 completo y los otros 3 escenarios de HU-09 | T-AND1-02 (acá, solo que las rutas no filtren) |
| Asistente; HU-10 «Consulta desde el celular» | T-AND1-03 |
| Copia de datos, IndexedDB, edad de la copia, «Datos en el celular» | T-AND2-01 |
| Vender sin sistema, anotar sin conexión | T-AND2-04, T-AND2-05 |
| Inicio del Dueño y del cajero | T-AND3-03 |

## Dependencias
- Usa T-PC1-08 (sesión y WebSocket), T-PC4-02 (cajeros y permisos).
- Deja la base para T-AND1-02, T-AND1-03 y T-AND2-01.

## Hallazgos del código que el plan tiene que cubrir
| # | Hoy | Consecuencia desde un celular |
| :--- | :--- | :--- |
| H1 | `operador_usuario_id` NULL = Dueño (`usuarios/operador.go`); `permisos.Aplicar` solo veda al Cajero | Recién vinculado, opera como Dueño sin PIN: ve costos e informes. El servidor tiene que exigir operador elegido en PWA |
| H2 | `POST /api/sesion/emparejar` y `POST /api/dueno/pin` no piden sesión | Desde la red, con el PIN se reemplaza el token de «Caja PC». Tienen que ser solo locales |
| H3 | `Permitidas` asume la PC: turno, Cierre Z, cajón, cobro, devoluciones, configuración, cuentas de cobro, copias, clave de IA | Todo quedaría abierto. PWA necesita lista propia, cerrada por defecto |
| H4 | La verificación del Dueño vive en memoria hasta salir o reiniciar (ADR 0133) | Un celular perdido autoriza lo de RN-21 sin PIN |
| H5 | El WebSocket manda todo a todos: `ticket_visor`, `venta_visor`, `cobro_visor`, `cobro_qr*`, `impresora`, `cobros_recibidos_*`, `esperas_cuenta_cambio`, `cobro_cc_cambio`, `configuracion_cambiada` | No vi costos, pero sí ventas y cobros en plata, contra CP-105. Filtrar por tipo y dispositivo |
| H6 | El visor arma la vista con el dispositivo del pedido bajo `/api/caja/` | Una venta desde el celular pisaría el visor de la caja |
| H7 | El turno es uno; el ticket es por dispositivo; el Cierre Z mira y cancela los de todas las pantallas | Vincular no toca turno ni ticket. En T-AND1-02, un ticket abierto en el celular frena el Z |
| H8 | El frontend tiene solo las vistas de la PC | El celular no puede mostrar caja ni gestión: estructura propia |

## Huecos y preguntas
### Impiden cerrar el plan
| # | Pregunta | Opciones | Recomendación |
| :--- | :--- | :--- | :--- |
| P1 | ¿Cuánto dura el Dueño verificado en el celular? | a) como la PC; b) se corta al cerrar la app o tras 15 min sin uso; c) PIN en cada acción | b: cambia ADR 0133 solo para PWA |
| P2 | Mostrar el QR en la PC no tiene librería en el repo | a) sumar una fija (aprobación); b) generador propio; c) solo los 6 números | a; para leerlo, el detector del navegador, sin librería |

### Se resuelven con un supuesto
| # | Tema | Supuesto |
| :--- | :--- | :--- |
| P3 | Rutas abiertas al celular | Solo sesión, operador, lista de usuarios para «¿Quién sos?» y `/ws`; cada tarea posterior suma las suyas. Emparejar y primer PIN, solo desde la PC |
| P4 | Operador por celular | Arranca sin operador y lo pide; se recuerda el Cajero por celular. El Dueño pone PIN al volver (según P1) |
| P5 | Bloqueo por PIN desde el celular | El mismo de RF-26, por usuario: puede dejar al Dueño bloqueado también en la caja (riesgo del ADR 0052) |
| P6 | Intentos con el código | 5 errores anulan el código; pedir otro anula el anterior; el código vive en memoria |
| P7 | Secciones sin contenido todavía | Las cinco en la barra, con «Todavía no está en el celular.» Cajero: en Compras, solo Faltantes (vacío) |
| P8 | Nombre del celular | Obligatorio, hasta 40 letras, sin repetir entre activos; no se renombra |
| P9 | Lista y baja | Solo en la PC, no en Más del celular. «Caja PC» no se puede dar de baja |
| P10 | Baja | Corta el WebSocket, olvida la verificación y el celular borra lo local. No se reactiva: se vincula de nuevo |
| P11 | Auditoría | `DISPOSITIVO_VINCULADO` (nombre solo en la 0152, no en el maestro) y `DISPOSITIVO_REVOCADO`; PIN mal como `PIN_RECHAZADO`. CP-104 se cumple auditando la baja, no cada 401. Cambiar de operador, sin auditar como hoy |
| P12 | Cómo entra Tailscale (interfaz o `tailscale serve`) | Lo definen investigador-apis y arquitecto. Lo local tiene que distinguirse de lo remoto: con `serve` todo llega desde 127.0.0.1 |
| P13 | Cuenta de Tailscale y certificados HTTPS | El Dueño crea la cuenta; el nombre de la PC queda en el registro público de certificados. Confirmarlo antes del paso [Persona] |

## Diseño que falta (antes de programar, no antes de planificar)
- PC: Configuración › Dispositivos (lista, código con QR, baja con PIN).
- Celular: código vencido o usado, dado de baja, sin conexión al abrir, invitación a instalar, secciones vacías.
- `02-app-flow.md` §2 dice 5 minutos: vale 10 (RF-23).

## Riesgos
- Primer acceso por red: un error en la lista de rutas expone plata (H1 a H3).
- Sin internet en el local, el acceso por Tailscale y la renovación del certificado pueden fallar: investigarlo. La caja no puede depender de Tailscale para arrancar.
