# Un pedido HTTP

Por dónde pasa un pedido de la pantalla antes de llegar al módulo, y cómo vuelven los avisos por el
WebSocket. Leelo si vas a agregar una ruta, o si un pedido da 401 o 403 y no sabés por qué. La lista de
rutas con su permiso está en [`generado/rutas.md`](../generado/rutas.md).

## La cadena

```mermaid
flowchart LR
  P[Pedido] --> O[Origen]
  O --> S[Sesión]
  S --> V[Visor]
  V --> R[Permisos]
  R --> M[Ruta del módulo]
  M --> SV[Servicio]
```

Se arma al final de `run`, en `backend/cmd/server/main.go`. El visor es la pantalla que mira el cliente.

| Eslabón | Qué controla | Si falla |
| :--- | :--- | :--- |
| `servidor.ProtegerOrigen` | Que el pedido venga de la propia interfaz, por los encabezados que pone el navegador (`Host`, `Origin` y, en `/api` y `/ws`, `Sec-Fetch-Site`) | 403 `origen_no_permitido` |
| `sesion.Exigir` | La cookie `pos_sesion`; deja anotado qué dispositivo es | 401 `sin_sesion` |
| `poshttp.AvisarVisor` | Nada: después de un cambio con éxito en la caja, manda el ticket al visor del cliente | No corta |
| `permisos.Aplicar` | Quién opera el dispositivo y si puede usar esa ruta | 403 `sin_permiso` o `sin_permiso_costos` |

**Por qué el origen va primero.** Cualquier página abierta en la misma PC podría mandarle pedidos al
servidor. Un pedido ajeno se rechaza aunque traiga una cookie válida.

**Sesión y operador no son lo mismo.** La sesión dice qué dispositivo pide: la PC se empareja una vez. El
operador dice quién lo está usando, el Dueño o un Cajero, y está guardado en el dispositivo. Por eso
cambiar de cajero no cierra la sesión.

**Sin sesión** responden la interfaz, `/salud`, `GET /api/sesion`, `POST /api/sesion/emparejar` y
`POST /api/dueno/pin`, que solo sirve para crear el primer PIN.

**Permisos del Cajero.** Las rutas vedadas dan 403. En las permitidas, además, un cuerpo que trae costos
se rechaza, y a la respuesta se le sacan los costos antes de mandarla. Ese filtro es corto a propósito: saca
solo las claves de la lista `ClavesCosto` (`shared/permisos/filtro.go`), y solo en respuestas JSON. Un campo
de costo o margen con otro nombre, o una planilla, le llega al Cajero si el módulo no mira quién opera. El
Dueño pasa sin esos controles; las acciones que piden PIN las controla cada servicio, no esta cadena.

## Adentro del módulo

`adaptadores/http` traduce: lee el JSON, llama al servicio y convierte el error del dominio en un código
y un mensaje. El servicio valida las reglas, abre la transacción y escribe. No hay reglas de negocio en
la capa HTTP, porque el celular (fase Android) va a usar las mismas rutas.

Los errores de los módulos llevan un código corto, para que la pantalla decida, y un mensaje para la
persona. Se arman con `servidor.ResponderError`. Una ruta que no existe responde texto plano.

## Límites del servidor

`servidor.Nuevo` fija 5 segundos para recibir los encabezados, 15 para el pedido entero y 60 para una
conexión sin uso. No hay un tope para responder: cada operación lenta pone el suyo. `servidor.LeerJSON`
acepta hasta 64 KiB y rechaza los campos que no conoce: si la pantalla manda un campo nuevo y el backend no
lo espera, da 400.

## La interfaz

El programa lleva adentro la interfaz compilada (`shared/web`). Si se compiló el backend sin compilar
antes el frontend, la página principal responde 503. En desarrollo la sirve Vite en el puerto 5173 y
pasa `/api`, `/ws` y `/salud` al backend. Ese paso también ajusta `Host` (`frontend/vite.config.ts`) y
`Origin` (`frontend/src/lib/proxyOrigen.ts`); sin eso, el primer eslabón rechazaría todo.

## Los avisos por WebSocket

`shared/tiemporeal` mantiene las conexiones de `/ws`. Un módulo publica un tipo y unos datos, y el aviso
sale a todas las pantallas conectadas. La lista de tipos está en
[`generado/eventos.md`](../generado/eventos.md).

- **Los avisos no se guardan.** Si la pantalla estaba desconectada, los perdió. Por eso cada pantalla
  vuelve a pedir el estado al reconectarse, y el aviso nunca es la única forma de enterarse.
- **Publicar no espera.** Cada conexión tiene lugar para 16 avisos sin mandar. Si se llena, se corta esa
  conexión y la pantalla se vuelve a conectar. Una pantalla trabada no frena una venta.
- **Al conectar** el servidor saluda con `hola` y su versión.
- **Emparejar de nuevo** un dispositivo corta las conexiones que tenía.
- No pongas en un aviso datos que no pueda ver un Cajero: el WebSocket no pasa por el filtro de costos.

No confundir con los eventos del [outbox](segundo-plano.md), que sí se guardan y se reintentan.

## Para agregar una ruta

1. Registrala en `adaptadores/http` del módulo, con método y patrón. Si es una función `Rutas…` nueva,
   sumala a la llamada a `servidor.NuevoMux` en `run`: sin eso la ruta no existe.
2. Clasificala en `backend/internal/shared/permisos/rutas.go`: `Vedadas` o `Permitidas` para el Cajero.
3. Si devuelve un costo o un margen con un nombre nuevo y el Cajero puede entrar, sumalo a `ClavesCosto`.
4. Regenerá las listas (cómo, en el [README](../README.md)).

Si falta el segundo paso, `TestPermisos_TodosLosPatronesClasificados`
(`backend/cmd/server/permisos_test.go`) falla. El recorrido completo, desde el servicio hasta la pantalla, está
en la receta [Ruta de la API](../recetas/ruta.md).
