# Vincular un celular

Cómo un celular entra al POS, quién lo opera y cuándo deja de servir. Leelo si tocás el código de vinculación, la
lista de personas del celular, la baja, o si un celular se queda afuera sin razón aparente. Las decisiones están en
[ADR 0142](../../decisiones/0142-entrada-remota-y-app-instalable.md) (la entrada) y
[ADR 0143](../../decisiones/0143-vincular-celular-y-dueno-en-el-celular.md) (vincular y operar).

## Vincular

```mermaid
sequenceDiagram
  participant D as PC (Dispositivos)
  participant S as Servidor
  participant C as Celular
  D->>S: POST /api/dispositivos/codigo (PIN del Dueño)
  S-->>D: código de 6 números y QR, vence en 10 min
  C->>S: POST /api/celular/vincular (código y nombre)
  S-->>C: cookie __Host-pos_celular
```

1. **En la PC**, Configuración › Dispositivos, «Vincular un celular». Pide el PIN del Dueño **siempre**, aunque ya esté
   verificado. Muestra el código y el QR.
2. **En el celular**, la cámara lee el QR y abre la app con el código ya puesto (la app lo borra de la dirección
   antes de mandarlo). Si no hay QR, se escribe el código.
3. **Nombre.** El celular pide un nombre de hasta 40 letras (para la lista de la PC). Queda vinculado y recibe la cookie.

Reglas del código (ADR 0143):

| Caso | Qué pasa |
| :--- | :--- |
| Vale 10 minutos desde que se pidió | A los 10:00 exactos ya no vale |
| Pedir otro | Reemplaza al anterior |
| Cinco errores | Lo anulan. El aviso es el mismo que el de vencido |
| Cerrar la ventana del código en la PC | Lo anula (`POST /api/dispositivos/codigo/anular`) |
| Reiniciar el servidor | Lo anula: vive solo en memoria |
| Se usó con éxito | Se gasta |
| Nombre repetido o «Caja PC» | No gasta el código. «Ya hay un celular con ese nombre. Poné otro.» |

El código se controla antes que el nombre, para que un código malo no revele qué nombres existen.

## Quién opera el celular

Un celular vinculado no opera nadie por sí solo. Hasta que alguien se elige, todo da 403 `sin_operador`.

| Quién | Qué pide | Cuánto dura |
| :--- | :--- | :--- |
| **Cajero** | Su PIN, cada vez que se elige | Queda guardado en el celular hasta que alguien sale o cambia |
| **Dueño** | Su PIN | Una llave en memoria del celular, que vence a los 15 minutos sin pedidos |

- La lista de personas (`GET /api/celular/personas`) trae solo id, nombre y rol.
- **Dueño:** la llave viaja en `X-Pos-Llave` y la app la guarda solo en una variable. Cerrar la app la pierde. No
  cuentan para los 15 minutos `/ws`, `GET /api/celular/sesion` ni la copia de datos (`/api/celular/copia/`). La app también se bloquea sola a los 15 minutos sin
  tocarla.
- **Cambiar el PIN** saca a esa persona de todos los celulares: la llave del Dueño vale solo con el PIN con el que se
  abrió, lo cambie la PC o el guion por terminal.
- **Cambiar de persona** y **salir** (`POST /api/celular/operador/salir`) cortan el WebSocket de ese celular.
- En la PC no cambia nada: el Dueño sigue verificado como indica [permisos y PIN](permisos-y-pin.md).

### Si se pone mal el PIN

A los 5 errores esa persona no entra desde ningún celular: 5 minutos la primera vez, 15 la segunda y 1 hora desde la
tercera, contando los bloqueos de celulares de las últimas 24 horas. **La caja no se entera**, así un celular perdido no
puede impedir su propia baja. Al revés sí: a quien está bloqueado en la caja, el celular lo rechaza.

- La cuenta y el bloqueo viven en memoria: reiniciar el servidor los borra. La escala sale de la auditoría y queda.
- También los borran entrar bien, un PIN nuevo y «Desbloquear» en la PC. Ese botón aparece solo con un bloqueo de la
  caja: a un Cajero bloqueado solo en el celular le queda esperar o recibir un PIN nuevo.
- Se comprueba un solo PIN de celular a la vez, para no demorar al de la caja.

## Cortes del WebSocket

El celular recibe solo lo que está listado para él (hoy, solo `hola`). Su conexión se corta al cambiar de persona, al
salir, al dar de baja al celular o a esa persona, al cambiarle el PIN y al vencer el Dueño.

## Dar de baja

En la PC, Dispositivos, «Dar de baja» en un celular. Pide el PIN como el resto de la PC: si el Dueño ya lo puso, no lo
vuelve a pedir (ADR 0133).

- Queda `activo=0`, `deleted_at`, sin token ni operador. La fila sigue para la auditoría (`DISPOSITIVO_REVOCADO`).
- Su cookie da 401 `celular_no_vinculado` en el próximo pedido, y su conexión se corta. Ahí la app borra los datos
  guardados (RN-28): hasta que no se conecte, los sigue teniendo.
- El nombre se puede volver a usar. Con esa cookie vieja, el celular puede vincularse de nuevo con un código.

## Restaurar una copia

Restaurar (terminal, pantalla o `--volver-atras`) **desvincula todos los celulares** dentro de la misma instalación. La
cantidad va en el detalle de la auditoría. Cada celular tiene que pedir un código nuevo. La vuelta automática de una
actualización fallida no lo hace. Ver [copia y restauración](backup-y-restauracion.md).

## Qué no está comprobado todavía

Sin probar en un celular real ni con la red de Tailscale de verdad: escanear el QR con la cámara; que la app instalada
conserve la sesión; el WebSocket por `tailscale serve`; abrir con la PC apagada o sin internet. Ver el runbook
[celulares-tailscale.md](../../runbooks/celulares-tailscale.md).

## Dónde está el código

| Qué | Dónde |
| :--- | :--- |
| Código, alta, baja, lista | `backend/internal/shared/sesion/codigo.go`, `celulares.go` |
| Rutas de la PC y del celular | `shared/sesion/dispositivos_http.go`, `shared/sesion/celular_http.go` |
| Cookie y origen | `shared/sesion/entrada.go`, `shared/servidor/origen_celular.go` |
| Operador y llave del Dueño | `shared/usuarios/celular.go` |
| PIN malos y bloqueo en los celulares | `shared/usuarios/pin_celular.go` |
| Lista de rutas del celular | `shared/permisos/celular.go` (`permisos.Celular`), `shared/permisos/rutas.go` |
| Avisos a un celular | `shared/tiemporeal/avisos.go` |
| Cadena y listener | `backend/cmd/server/celulares.go` |
| Pantalla de la PC | `frontend/src/components/configuracion/Dispositivos.svelte` |

## Pruebas que lo cuidan

- Go: `shared/sesion/codigo_test.go`, `shared/sesion/celulares_test.go`, `shared/sesion/entrada_celular_test.go`,
  `shared/sesion/dispositivos_http_test.go`, `shared/usuarios/celular_test.go`, `celular_pin_test.go`, `celular_corte_test.go`, `shared/permisos/celular_test.go`,
  `shared/tiemporeal/avisos_test.go`, `shared/servidor/origen_celular_test.go`.
- Integración con el servidor: `backend/cmd/server/celulares_test.go`, `celulares_rutas_test.go`,
  `celulares_restaurar_test.go`, `celulares_arranque_test.go`.
- Frontend: `frontend/e2e/dispositivos.spec.ts` (la PC) y `frontend/e2e/celular.spec.ts` (el celular).
- Nunca Tailscale real: ver [pruebas](../../../.claude/rules/pruebas.md).

## Código de vinculación y PIN del Dueño (T-AND1-04, ADR 0147)

Emparejar un celular pide el PIN del Dueño siempre (`SiemprePIN`), aunque esté verificado en la caja. Al entrar con el celular, la sesión trae `vista_simple` para que la app muestre la vista simple o la común.
