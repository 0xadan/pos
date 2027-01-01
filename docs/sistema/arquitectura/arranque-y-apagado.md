# Arranque y apagado

Qué hace el servidor al prender y al apagar, en qué orden y por qué ese orden importa. Leelo si vas a
agregar un servicio o una tarea de fondo, o si el sistema no arranca. Todo pasa en la función `run` de
`backend/cmd/server/main.go`. Para los comandos por terminal, ver [Subcomandos](subcomandos.md).

## El orden del arranque

```mermaid
flowchart TD
  A[Variables POS_* y registro] --> B[Tomar el puerto]
  B --> C[Instalar una copia pedida desde la pantalla]
  C --> D[Leer config/*.json]
  D --> E[Carpetas, base, clave de datos, Dueño]
  E --> F[Comparar el entorno de ARCA]
  F --> G[Armar servicios y conectarlos]
  G --> H[Rutas y cadena de protección]
  H --> I[Recuperar lo que quedó a medias]
  I --> J[Tareas de fondo]
  J --> K[Atender pedidos]
```

1. **Variables y registro.** `config.Cargar` lee las `POS_*`. El registro (`shared/registro`) pasa por un
   filtro que tacha secretos.
2. **El puerto va antes que la base.** Si ya hay un servidor corriendo, el segundo no llega a tocar la
   base ni a repetir trabajo del primero. Desde acá los pedidos que lleguen esperan en la cola del
   sistema operativo hasta el último paso.
3. **Restauración pendiente.** Si desde la pantalla se confirmó recuperar una copia, se instala ahora:
   antes de abrir la base y de leer la configuración, porque la copia trae las dos cosas.
4. **Configuración.** Se leen los archivos de la carpeta de configuración.
5. **Base** (`inicializar`, en `inicio.go`). Revisa los permisos de las carpetas, abre la base y aplica las
   migraciones que falten, carga la clave de datos (la que cifra los secretos guardados) y se asegura de
   que exista el usuario Dueño. La clave se genera solo en el primer arranque.
6. **Entorno de ARCA.** Si la base se usó en producción y el servidor arranca en homologación (o al
   revés), no sigue. Ver `verificarEntornoARCA` en `arca.go`.
7. **Servicios.** Primero se crea el outbox, porque varios publican en él. Después catálogo, ofertas, IA,
   contabilidad, copias, pagos, fiscal y pos. El orden es el de las dependencias: cada uno recibe a los
   anteriores. Lo que un servicio necesita de otro posterior se conecta más abajo con sus métodos `Con…`.
   Al final van la impresora, la balanza, los manejadores del outbox, la sesión, la configuración
   editable, el asistente y el diagnóstico.
8. **Rutas.** Se juntan las de todos los módulos y se envuelven con la
   [cadena de protección](pedido-http.md).
9. **Recuperar lo que quedó a medias.** Los eventos del outbox que un corte dejó en proceso vuelven a
   pendientes; un Cierre Z que no llegó a tener su copia queda anotado como fallido; las subidas a Drive
   interrumpidas vuelven a la cola.
10. **Tareas de fondo**, y recién entonces se atienden pedidos. Entre ellas, la revisión de ofertas por categoría, que corre
    cada minuto (`tickOfertas`). Antes, con `pagos` ya conectado, `RevisarTodas` de ofertas corre una vez para lo que
    cambió con el servidor apagado (una comisión con fecha que empezó a regir).

## Qué impide arrancar y qué no

- **Corta el arranque:** el puerto ocupado; una variable `POS_*` con un valor desconocido o una carpeta
  `POS_DIR_*` que no es una ruta completa; una restauración pendiente que no se puede instalar; el entorno
  de ARCA distinto del de la base; `features.json` ausente o inválido; `atajos.json`, `ia.json`, `impresora.json`, `comercio.json`, `cobros_recibidos.json`,
  `balanza.json` o `importador_starpos.json` inválidos; permisos inseguros en las
  carpetas de datos o de secretos; una base más nueva que el programa; la clave de datos dañada, o perdida
  cuando ya hay un Dueño cargado.
- **Avisa y sigue con los valores de fábrica:** `salud.json`, `rentabilidad.json` y `combos.json`
  inválidos (función `oPorDefecto`). Con `recargos_cuotas.json` inválido, la tabla de recargos queda vacía.
- **Archivos ausentes:** salvo `features.json`, cada uno tiene valores de fábrica en el código.
- **Dependencia olvidada:** no corta. `pos`, `pagos`, `contabilidad` y `fiscal` tienen un método
  `SinConectar` que nombra lo que `run` no conectó, y sale como advertencia en el registro. Sin ese
  aviso, una función quedaría apagada sin ningún error.

Cuando no arranca, el motivo se copia a un archivo `no-arranca` (`noarranca.go`), y
`scripts/mint/iniciar-caja.sh` lo muestra en la caja. Se borra en el siguiente arranque bueno. Se copian
solo los mensajes del registro que empiezan con «no arranca»: un error nuevo tiene que empezar así para
verse. Quedan afuera los que saltan antes de armar el registro, como una `POS_*` inválida, y todo lo que
corre sin systemd (el administrador de servicios de Linux).

## El apagado

Se apaga por una señal del sistema o porque se confirmó una recuperación desde la pantalla. En la PC del
local, systemd lo vuelve a prender en los dos casos, salvo que
alguien lo haya parado a propósito.

1. Deja de aceptar pedidos y espera hasta 10 segundos a que terminen los que están en curso. Los
   WebSocket se cortan en ese momento. Si se pasan los 10 segundos, sigue igual y sale con error.
2. Para las tareas de fondo en orden inverso al que se anotaron. Esta espera no tiene tope.
3. Cierra la base.

El orden inverso no es un detalle: la tarea que espera el permiso de ARCA se anota primera para pararse
última, así un permiso ya emitido llega a guardarse. La base se cierra al final porque todas escriben.

| Se para | Tarea | Qué hace |
| :-- | :--- | :--- |
| 1 | Seguidor de cobros con QR | Mira los cobros abiertos en la caja |
| 2 | Transferencias de cobros de cuenta | Busca la transferencia que se está esperando |
| 3 | Cobros de cuenta con QR | Sigue una deuda que se paga con QR |
| 4 | Cobros recibidos | Trae pagos de Mercado Pago sin venta |
| 5 | Subidor de Drive | Sube las copias, de a una |
| 6 | Worker del outbox | Los dos carriles; espera a que terminen los dos |
| 7 | Búsqueda de fotos | Recorre productos sin foto |
| 8 | Condiciones de IVA | Refresca la lista de ARCA |
| 9 | Permiso de ARCA | Guarda el permiso que se estaba pidiendo |

Los pollers y el subidor de Drive corren dentro de `seguirSiempre` (`tareas.go`): si uno entra en pánico (el
error de Go que cortaría todo el programa), queda en el registro y vuelve a arrancar a los 5 segundos. Sin eso, un error raro dejaría la caja sin enterarse de los cobros
hasta el próximo reinicio.

## Trampas

- Una tarea de fondo que no se anota con `tareas.anotar` puede seguir escribiendo con la base cerrada.
- Lo que se conecta después de registrar las rutas o de arrancar los workers llega tarde: ya puede haber
  un evento procesándose.
- `inicializar` también migra. Los subcomandos que la usan migran la base igual que el servidor.
- Si el arranque falla a mitad de camino, igual se paran las tareas anotadas y se cierra la base.

## Qué lo controla

En `backend/cmd/server/`: `TestRun_OrdenDelArranque` y `TestRun_PuertoOcupadoNoTocaElOutbox`
(`arranque_orden_test.go`); `TestArranque_TareasAnotadas`, `TestApagado_NingunaTareaCorreAlCerrarLaBase`
y `TestArranque_SinDependenciasSinConectar` (`tareas_arranque_test.go`).
