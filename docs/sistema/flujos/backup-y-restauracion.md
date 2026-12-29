# Copia y restauración

De punta a punta: cómo se hace una copia de seguridad, cómo llega a Google Drive y cómo se recupera, desde la pantalla o
por terminal. Leelo si vas a tocar cualquiera de las dos cosas, o para saber qué queda frenado después de recuperar. Las
piezas del módulo están en [backups](../modulos/backups.md) y las tablas, en [Copias, outbox y
ajustes](../datos/copias-y-ajustes.md). Para hacerlo en una PC nueva, la guía del Dueño es
`docs/runbooks/recuperar-en-otra-pc.md`.

## Qué hace

Cada Cierre Z guarda una copia cifrada en la PC y, si hay una cuenta de Google conectada, la sube. Recuperar reemplaza
la base, la configuración y las claves por las de la copia. Las fotos, las boletas y las listas no van en la copia: las
que están en la PC no se tocan, y en una PC nueva faltan.

Dos ideas ordenan el flujo:

- **Al copiar, la caja está primero.** Que falle la copia nunca deshace un cierre.
- **Al recuperar, lo que hay está primero.** Lo actual se aparta, y se borra recién cuando lo recuperado abrió bien. Ante
  cualquier duda, queda lo que estaba.

Intervienen dos contraseñas distintas. El **PIN** autoriza. La **contraseña de las copias** (también llamada «frase del
Dueño») abre el archivo, y tiene que ser la que regía el día de esa copia.

## Diagrama

```mermaid
sequenceDiagram
    actor Dueño
    participant P as Pantalla
    participant S as Servidor
    participant D as Disco
    participant G as Google Drive

    Note over S,G: Copiar
    P->>S: Cierre Z
    S->>S: guarda el cierre
    S->>D: arma la copia cifrada y la anota
    S-->>P: turno cerrado y cómo salió la copia
    S->>G: la sube después, de a una

    Note over Dueño,D: Recuperar desde la pantalla
    Dueño->>P: elige una copia y escribe la contraseña
    P->>S: preparar
    S->>D: la abre en una carpeta aparte
    S-->>P: qué se pierde
    Dueño->>P: escribe RECUPERAR
    P->>S: confirmar
    S->>D: deja la marca y se apaga
    Note over S: systemd lo vuelve a prender
    S->>D: aparta lo actual e instala la copia
    P->>S: pregunta hasta que contesta
    S-->>P: cómo salió
```

## Paso a paso: copiar

**1. Se carga la contraseña de las copias, una sola vez.** En Configuración › Copias de seguridad, o en la instalación.
El sistema guarda solo la clave que sale de ella, así el Cierre Z no la vuelve a pedir (`CargarFrase`,
`backend/internal/backups/servicio/frase.go`).

**2. Se cierra el turno.** Con el cierre ya guardado, `BackupCierreZ` arma el archivo. Sigue aunque la pantalla se
desconecte. El resto del cierre está en [Cierre Z](cierre-z.md).

**3. Se anota.** Quede como quede hay una fila en `backup`: `CREADO`, `FALLIDO` o `SIN_FRASE`. Si salió bien y hay una
cuenta de Drive, entra en la cola. Sin cuenta conectada queda solo en la PC, y conectar una después **no** la sube. Al
final se borran del disco las que pasan de 30.

**4. Se sube**, en segundo plano, y se da por subida cuando Drive informa la misma huella que el archivo de la PC (un
número que cambia si cambia el archivo).

También se puede pedir una copia en cualquier momento con «Hacer una copia ahora» (`CopiarAhora`), o por terminal con
`pos-server crear-backup`. La previa a una actualización se hace sola: [Actualización](actualizacion.md).

## Paso a paso: recuperar desde la pantalla

La ventana es `frontend/src/components/configuracion/RecuperarCopia.svelte` y el servidor,
`backend/cmd/server/restaurarpantalla.go`. Sirve para las últimas 10 copias, si el archivo sigue en la PC. Para una más
vieja, o que no figura, va la terminal.

**1. Preparar.** Pide la contraseña de esa copia, siempre, y el PIN si el Dueño no está verificado. No sigue si hay un
turno abierto, un cobro sin terminar o una factura a medio mandar (`impedimentoRestaurar`). Abre la copia en una carpeta
aparte y controla que sirva: que no sea de un programa más nuevo, que sea del mismo modo de ARCA (facturas de prueba o
de verdad) y que su configuración se pueda leer.

**2. Mostrar qué se pierde.** Ventas, facturas y movimientos de cuentas de clientes que están hoy y no en la copia. Se
comparan registro por registro, no por fecha. **Es una cuenta parcial**: los productos, precios, stock, compras,
movimientos de caja, ofertas y ajustes cargados después también se pierden, y no figuran en la lista.

**3. Confirmar.** Hay que escribir `RECUPERAR` antes de los 10 minutos. El servidor vuelve a mirar que nada lo impida y qué
se pierde; si mientras tanto se cargó algo más, no sigue. Deja una marca en el disco (`restauracion-pendiente.json`) y
se apaga.

**4. Instalar al arrancar.** Lo hace `aplicarRestauracionPendiente` (`backend/cmd/server/restaurarpendiente.go`), antes
de abrir la base: no se puede reemplazar una base que se está usando. La marca vale 15 minutos y se vuelve a controlar
qué se pierde.

**5. Contar cómo salió.** La pantalla pregunta hasta 3 minutos. Si la copia es de antes de emparejar, la sesión ya no
vale: lo toma como recuperada y avisa que hay que emparejar de nuevo. En ese caso no muestra los avisos de lo que quedó
en pausa: hay que mirar en Configuración si la factura automática está apagada.

## Paso a paso: recuperar por terminal

`sudo scripts/restaurar.sh <archivo>`. Es el camino para una PC nueva, una base dañada o una copia bajada de Drive.

1. **El guion para la caja** y llama a `pos-server restaurar-backup` (`backend/cmd/server/restaurarbackup.go`). Si el
   servidor siguiera prendido, el comando se niega.
2. **PIN del Dueño**, el de esta PC. En una PC nueva no hay y no se pide. Con la base dañada tampoco se puede comprobar:
   pide escribir `RECUPERAR`.
3. **Contraseña de la copia**, con 3 intentos.
4. **Qué se pierde.** La misma cuenta parcial. Si da algo, hay que escribir `RECUPERAR`; si da cero, sigue sin preguntar.
5. **Instala**, y el guion prende la caja y espera que conteste. Si algo falló antes, vuelve a prenderla como estaba.

**Si se corta en el medio, se repite el mismo comando.** Antes de preguntar nada, el comando busca una instalación a
medias y repone lo que había; recién entonces pide el PIN y la contraseña, como la primera vez. Prender la caja hace lo
mismo. Un corte no saltea ninguno de los dos.

**Controla menos que la pantalla.** No mira si hay un turno abierto, un cobro sin terminar o una factura a medio mandar,
ni si la configuración de la copia se puede leer. El modo de ARCA lo compara porque el guion se lo pasa: con el comando
suelto, sin `POS_ARCA`, no se compara.

## Lo que hacen los dos al instalar

`instalarRestauracion` (`backend/cmd/server/restaurarbackup.go`), en este orden:

1. **Frena la facturación en la copia, antes de ponerla en su lugar** (`frenarFacturacion`,
   `backend/cmd/server/restaurarbackup_fiscal.go`).
2. **Aparta lo actual** con el nombre terminado en `.rollback` y pone lo de la copia. Antes de mover nada deja la marca
   «aplicando» en `restauracion-pendiente.json`: con ella, un corte se deshace solo al arrancar o al repetir el comando.
3. **Abre la base** y la pone al día si la copia era de una versión anterior.
4. **Desvincula los celulares y deja rastro** en la auditoría, en la misma transacción. Ningún celular de la copia
   queda vinculado; la cantidad va en el detalle (ADR 0143). La vuelta automática de una actualización fallida no
   desvincula: su copia es de minutos antes.
5. **Borra lo apartado.** Si algo falló antes, lo repone. Una base dañada no se borra: queda como
   `pos.db.danada-<fecha>`.

La vuelta atrás de una actualización (`actualizar-guardia`, `REVERTIR`) instala igual pero **sin marca**: con marca, un
corte al final repondría la base nueva con el programa viejo. Si quedan apartados sin marca, los repone
`reponerRestauracionSinMarca` (`backend/cmd/server/restaurarpendiente.go`). Si en ese caso ya había una base puesta, no
se sabe cuál es la buena: la guarda como `pos.db.anterior-<fecha>` en vez de borrarla.

De paso anota que hubo una prueba de recuperación, que el sistema pide una vez por mes.

### Qué queda frenado

La copia no sabe qué se facturó después de hacerla. Para no facturar dos veces quedan en pausa la factura automática de
los cobros recibidos y las facturas en trámite sin número. Los avisos dicen qué mirar en ARCA y cómo seguir. **No frena
todo**: los casos que siguen solos, y pueden salir repetidos, están en [Qué cambia una
restauración](../datos/copias-y-ajustes.md#qué-cambia-una-restauración).

También vuelven a los de aquel día el PIN, la contraseña de las copias, las pantallas emparejadas y la cuenta de Drive.
Los celulares no vuelven: quedan sin vincular y cada uno pide un código nuevo ([Vincular un celular](vincular-celular.md)).

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve la persona |
| :--- | :--- | :--- |
| **Sin internet** | La copia se hace igual y la subida reintenta sola | En «Hoy», «El último backup no se subió a Drive.» |
| **Google rechaza el permiso** | La cola espera sin gastar intentos | Un aviso para conectar de nuevo |
| **Drive no contesta a mitad de la subida** | Reintenta con el mismo archivo de Drive: no se duplica | El mismo aviso que sin internet |
| **Disco lleno al copiar** | No queda copia a medias. El cierre vale | «No se pudo hacer la copia» |
| **Se corta la luz entre el cierre y la copia** | Al arrancar se anota que ese cierre no tiene copia. No se rehace: hay que tocar «Hacer una copia ahora» | El aviso en «Hoy» |
| **Contraseña equivocada al recuperar** | No se toca nada | Que esa contraseña no abre la copia |
| **Se corta la luz antes de instalar** | La marca sigue; al volver se instala si no venció | Nada: la ventana que lo contaba ya no está. Queda en `restauracion-resultado.json` y en el registro |
| **Se corta la luz mientras se instala** | Al arrancar se repone lo que había. Por terminal, también al repetir el comando | Lo mismo. Por terminal, que se repuso lo anterior y otra vez el PIN y la contraseña |
| **No se puede reponer lo que había** | El servidor **no arranca**, a propósito: crearía una base vacía | Que el sistema no arranca. El detalle puede estar solo en el registro |
| **Se repite «confirmar»** | La primera ya vale; la segunda se rechaza | «Pasó demasiado tiempo. Empezá de nuevo.», aunque la primera sigue en marcha |
| **La copia tiene otro modo de ARCA** | Se rechaza antes de tocar nada | Que no se puede recuperar acá |

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué lleva la copia o cómo sube | [backups](../modulos/backups.md) |
| Qué impide recuperar, solo desde la pantalla | `impedimentoRestaurar` (`backend/cmd/server/restaurarpendiente.go`) |
| Qué se cuenta como perdido | `backend/cmd/server/restaurarbackup_perdidas.go` |
| Qué se frena después | `frenarFacturacion`; ahí una tabla nueva puede no existir, porque la copia puede ser vieja |
| Un archivo o carpeta más para recuperar | `instalarBackupCompleto` (`backend/cmd/server/restaurarbackup.go`) **y** `destinosRestauracion` (`restaurarpendiente.go`): si difieren, un corte no repone todo |
| La ventana | `RecuperarCopia.svelte` y `frontend/src/lib/backupsApi.ts` |

## Pruebas que lo cuidan

En `backend/cmd/server/`:

- `restaurarpantalla_test.go` y `restaurarpendiente_fallas_test.go`: la pantalla, los cortes y las marcas ilegibles.
- `restaurarbackup_fiscal_test.go`, `restaurarbackup_perdidas_test.go`, `restaurarbackup_danada_test.go`,
  `restaurarbackup_arca_test.go` y `restaurarbackup_prendido_test.go`: cada uno, un caso de los de arriba.
- `restaurarbackup_cortes_test.go`: corta el comando en cada paso y lo repite.
- `fallas_backup_z_test.go`: arranca con la base como queda tras un corte entre el cierre y la copia.
- `fallas_restaurar_test.go`: recupera la copia de un cierre en una carpeta limpia y compara los totales.

Los guiones se prueban en `scripts/mint/instalacion_test.sh`. En `frontend/e2e/`, `configuracion-backup-drive.spec.ts` y
`configuracion-frase-backup.spec.ts`. La ventana de recuperar no tiene una prueba de pantalla propia.
