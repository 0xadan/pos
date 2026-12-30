# Receta: agregar una ruta de la API

Para que la pantalla (o el celular, más adelante) le pida o le mande algo nuevo al servidor. Una **ruta** es un método
y una dirección, como `GET /api/lotes-tarjeta`. No sirve para avisar algo a la pantalla sin que pregunte: eso es un
aviso por WebSocket ([el pedido HTTP](../arquitectura/pedido-http.md#los-avisos-por-websocket)).

## Antes de empezar

- [Un pedido HTTP](../arquitectura/pedido-http.md): por dónde pasa antes de llegar al módulo.
- [Permisos y PIN](../flujos/permisos-y-pin.md), si la acción es delicada.
- `grep` en [rutas.md](../generado/rutas.md): capaz ya existe una que devuelve ese dato.
- Decidí de entrada: **¿la puede usar un Cajero?** Y si guarda algo, **¿qué pasa si el pedido llega dos veces?**

## Pasos

Los archivos cuelgan de `backend/internal/<módulo>/`.

1. **La regla, en `dominio/`**, con su prueba de tabla. Los errores para la persona se arman con las funciones de su
   `errores.go`, si el módulo lo tiene, no con `errors.New`.
2. **El caso de uso, en `servicio/`.** Valida, abre la transacción y escribe. Si hace falta un dato nuevo de la base,
   el método se declara en la interfaz del servicio y se implementa en `adaptadores/sqlite/`.
3. **La ruta, en `adaptadores/http/`**: una línea `mux.HandleFunc("MÉTODO /api/…", m.funcion)` en la función `Rutas…`
   del módulo, y el manejador, que lee con `servidor.LeerJSON`, llama al servicio y contesta con
   `servidor.ResponderJSON`. Los fallos, con la función del módulo que ya los traduce: `responderFallo` en la mayoría;
   `fallo` en ofertas, hardware y backups; `responderError` en compras_ia.
   **En pos, catalogo, contabilidad, pagos, fiscal y ofertas, el código HTTP sale solo** del `Codigo` del error: 400 si
   el pedido está mal, 403 con un PIN incorrecto, 404 si no existe y **409 para casi todos los demás**, también uno
   nuevo. En compras_ia, backups y hardware el caso se suma a mano: si no, sale 500 (400 en las compras). Un error que
   no es del dominio da 500, con un texto genérico. La pantalla muestra el texto y, si tiene que hacer otra cosa, mira
   el código (`ErrorApi`).
4. **El permiso, en `backend/internal/shared/permisos/rutas.go`**: `Vedadas` si es solo del Dueño, `Permitidas` si la
   usa un Cajero. En una de las dos, nunca en ninguna. Si la ruta la abre el celular, se decide también en
   `backend/internal/shared/permisos/celular.go` (el nivel: `Publica`, `Vinculado`, `ConOperador`, `DuenoOEncargado` o `SoloDueno`) y, si un Encargado la puede usar,
   en `backend/internal/shared/permisos/encargado.go` (la lista exacta del Encargado; lo que no está ahí da 403). Son tres lugares: lo cuidan las listas exactas
   y el recorrido de todos los patrones ([ADR 0147](../../decisiones/0147-encargado-y-vista-simple.md)).
5. **Si la función `Rutas…` es nueva**, sumarla a `servidor.NuevoMux`, en `run` (`backend/cmd/server/main.go`).
6. **El cliente de la pantalla**, en `frontend/src/lib/<tema>Api.ts`: traduce los nombres (`limite_centavos` a
   `limiteCentavos`) y controla lo que llega.
7. **Regenerar las listas.**

## Ejemplo para imitar

Los lotes de tarjeta, `GET /api/lotes-tarjeta` y `POST /api/lotes-tarjeta/controlar`, commit `b433f276`. Hoy están en
`control_lote.go`, en `dominio/`, `servicio/` y `adaptadores/http/` de `backend/internal/contabilidad/`; el cliente,
en `frontend/src/lib/lotesTarjeta.ts`. Es un buen modelo porque el `POST` repetido con los mismos datos contesta 200
en vez de 201 y no escribe de nuevo.

## Lo que piden las pruebas

Se agregó una ruta de lectura de prueba, sin permiso:

- `TestPermisos_TodosLosPatronesClasificados` (`backend/cmd/server/permisos_test.go`) falló y dijo qué ruta faltaba
  clasificar. También falla al revés: si queda clasificada una ruta que ya no existe.
- `python3 scripts/documentacion/generar.py --check` avisó que `rutas.md` quedó vieja.
- Con el permiso puesto, pasaron `cmd/server` entero, `shared/permisos`, `shared/sesion` y las del módulo.

O sea: **si la clasificás mal, ninguna prueba se queja.**

## Qué se olvida siempre

- **Los costos.** Si un Cajero puede entrar y la respuesta trae un costo o un margen con un nombre que no está en
  `ClavesCosto` (`backend/internal/shared/permisos/filtro.go`), lo ve. Se probó con un costo llamado
  `ultimo_costo_centavos` y pasaron todas las pruebas. `TestHTTP_Cajero_SinClavesDeCosto`, del catálogo, solo mira la
  ficha, la lista y las categorías.
- **La lista de rutas críticas.** Si es delicada, sumala a `TestVedadas_ListaFijaDeRutasCriticas`
  (`backend/internal/shared/permisos/permisos_test.go`): es lo que impide que alguien la pase a `Permitidas` sin
  querer.
- **La acción auditada**, si lleva PIN o cambia algo sensible: la constante, su nombre y su frase están en
  [shared: seguridad](../modulos/shared-seguridad.md#dónde-tocar).
- **Un campo desconocido da 400.** `LeerJSON` es estricto. Si la pantalla manda un campo de más, falla todo el pedido,
  así que servidor y pantalla van en el mismo cambio.
- **Un campo que falta no es lo mismo que uno en cero.** Lo que es obligatorio se lee como puntero y se controla que
  no sea nulo, como `DeclaradoCentavos` en el ejemplo.
- **Volver obligatorio un dato que ya existe.** La regla va en `dominio/`, después de sacar los espacios, y el aviso en
  la pantalla. La columna no se toca: lo viejo queda vacío. Buscá quién más llama a esa función y qué pedidos pueden
  haber quedado a medio mandar. Ejemplo: [el motivo de un
  retiro](../modulos/contabilidad-caja.md#retiros-ingresos-y-pagos-a-proveedor).
- **Repetir el pedido.** Si mueve plata, lleva `clave_solicitud` única en la base
  ([cobro de cuenta](../flujos/cobro-de-cuenta.md) es el modelo). La red puede cortarse después de guardar y antes de
  contestar.
- **Una respuesta con datos del cliente o de quien pagó** no va al registro ni a un aviso por WebSocket.

## Cómo comprobarlo

Desde `backend/`:

```bash
go test ./cmd/server -run 'TestPermisos'
go test ./internal/shared/permisos ./internal/<módulo>/adaptadores/http
```

La prueba propia de la ruta va en `adaptadores/http/` del módulo, con los dos roles: el Dueño recibe 200 y el Cajero,
lo que corresponda. Si depende de cómo se conecta todo al arrancar, va en `backend/cmd/server/`, como
`lotes_tarjeta_test.go`.
