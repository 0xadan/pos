# Cierre Z

El cierre del turno de punta a punta: contar el efectivo, ver el resumen, cerrar, imprimir y guardar la copia de
seguridad. Leelo antes de tocar qué frena el cierre, qué hace por dentro o qué pasa si se corta la luz. No repite cómo
se calcula el efectivo esperado ([Datos: caja y turnos](../datos/caja.md)) ni las demás funciones de la caja
([contabilidad: la caja](../modulos/contabilidad-caja.md)).

## Qué hace

El cajero aprieta `Z`, cuenta los billetes y recién después ve cuánto tendría que haber. Si está de acuerdo toca «Cerrar
el turno». El sistema guarda el cierre, pide las facturas de los cobros recibidos sin venta, cancela los tickets en
espera, imprime y hace una copia de seguridad.

La idea que ordena todo: **el cierre es una sola transacción** (un grupo de cambios que se guarda entero o no se
guarda). No hay cierres a medias. Lo lento o lo que puede fallar (imprimir, facturar, copiar) va después.

Funciona sin internet. Lo puede hacer un Cajero y no pide PIN.

## Diagrama

```mermaid
sequenceDiagram
    actor Cajero
    participant P as Pantalla
    participant S as Servidor (contabilidad)
    participant B as Base
    participant C as Cola

    Cajero->>P: Z y cuenta los billetes
    P->>S: POST /api/caja/turno/cierre-z/previa
    S->>B: calcula el esperado y anota que se vio
    S-->>P: esperado, diferencia y lo que hay que revisar
    Cajero->>P: Cerrar el turno
    P->>S: POST /api/caja/turno/cierre-z
    S->>B: una transacción: controles, cierre, facturas pedidas, esperas canceladas
    Note over S,B: hasta acá, un corte deja el turno abierto
    S->>B: copia de seguridad
    S->>C: despierta la cola
    S-->>P: turno cerrado, con la diferencia
    C->>C: imprime el Z y pide las facturas a ARCA
```

## Paso a paso

**1. Se abre la ventana.** `Z` o el menú Cierres abren `frontend/src/components/ModalDeclaracion.svelte`. Si el ticket
de esta pantalla tiene productos, ni pregunta al servidor: muestra
`frontend/src/components/cierre/ModalCierreBloqueado.svelte`.

**2. Se cuenta sin ver el esperado.** Billete por billete o solo el total. La ventana no muestra el número esperado,
para que nadie cuente «hasta llegar». Si se sale sin cerrar, lo escrito queda en la memoria de la pantalla para ese
turno (`frontend/src/stores/conteoCierre.ts`).

**3. Se pide la vista previa.** `PreviaZ` (`backend/internal/contabilidad/servicio/cierres.go`) devuelve el resumen, el
esperado y la diferencia. Como muestra el esperado, cada vista queda en la auditoría.

**4. Se revisa.** La ventana lista lo que conviene mirar: tickets en espera que se van a cancelar, transferencias de
deudas sin confirmar, lotes de tarjeta y avisos de salud. Aparte pide qué facturas van a salir
(`GET /api/cobros-recibidos/cierre-z`). Si eso falla, avisa y se puede cerrar igual.

**5. Se cierra.** Solo con el botón: `Enter` no cierra. La pantalla manda lo contado, **el esperado que mostró** y los
cobros recibidos que mostró.

**6. El servidor cierra**, en `CerrarZViendo`. Está en la sección que sigue.

**7. Después de guardar**, y antes de responder, hace la copia de seguridad (`BackupCierreZ`,
`backend/internal/backups/servicio/frase.go`) y despierta la cola. Si la copia falla, el turno queda cerrado igual y la
pantalla lo dice. La cola también se mira sola cada segundo, así que el Z puede salir mientras se hace la copia.

**8. La pantalla muestra «Turno cerrado»**, con la diferencia, las facturas pedidas y el estado de la copia. La cola
imprime el Z y las facturas siguen [su camino](cobros-recibidos.md).

## Lo que hace la transacción, en orden

Antes de abrirla se valida lo que mandó la pantalla: la nota (hasta 200 caracteres), el importe y que los billetes sumen
lo contado.

**Primero, lo que lo frena.** Se controla en este orden y sale por el primero que encuentra:

| Control | Código | Qué hay que hacer |
| :--- | :--- | :--- |
| No hay turno abierto | `sin_turno` | Ya está cerrado, o nunca se abrió |
| Una venta tiene una parte cobrada y sin terminar | `cobro_parcial` | Terminarla o devolver esa parte |
| Una venta está en el cobro, o abierta con productos, en **cualquier** pantalla | `ticket_en_curso` | Cobrarla, cancelarla o ponerla en espera |
| Una deuda con QR espera el pago | `cobro_cuenta_en_curso` | Esperar, cancelarla o pasarla a mano |
| El esperado no es el que vio el cajero | `esperado_cambio` | Volver a mirar: entró o salió plata |
| Un lote de tarjeta mal declarado | `datos_invalidos` | Corregirlo. Un lote pendiente o con diferencia no frena |

**La nota del cierre ya existe.** Es «Nota del cierre (opcional)», en el último paso de la ventana, abajo de la
diferencia. La controla `NotaCierre` (`backend/internal/contabilidad/dominio/cierre.go`), antes de abrir la transacción;
se guarda en `caja_turno.nota_cierre` y sale en el papel del Z como «Nota: …». La lista de cierres de la API la trae,
pero la pantalla no la muestra. Para pedirla según la diferencia, el control no puede ir ahí: la diferencia se conoce
recién adentro de la transacción, después de `esperado_cambio`. Lleva un código propio en `errores.go`, que [sale como
409](../recetas/ruta.md#pasos), y la misma regla en `ModalDeclaracion.svelte`.

**Después, lo que guarda:**

1. Los lotes de tarjeta. Van antes de cerrar porque la base no admite sumar un lote a un turno cerrado.
2. El turno cerrado, con esperado, contado, diferencia y nota.
3. El detalle de billetes.
4. Las facturas de los cobros recibidos, en las cuentas que las tienen automáticas: pide las de los que no tienen
   dudas y deja los dudosos «A revisar». Uno sin dudas que la pantalla no llegó a mostrar espera al próximo cierre.
   Solo escribe en la base; no llama a ARCA ni a Mercado Pago. Lo hace `PedirFacturasDelCierre` ([Cobros
   recibidos](../modulos/pagos-cobros-recibidos.md)).
5. Los tickets en espera, cancelados con el motivo «Cierre de caja» (`CancelarEsperaPorCierre`,
   `backend/internal/pos/servicio/cierre_espera.go`). Se salva el que tiene un cobro abierto o plata cobrada: pasa al
   turno siguiente.
6. La auditoría `CIERRE_Z`. De acá salen, al reimprimir, quién cerró y cuántos tickets en espera hubo.
7. El pedido de imprimir el Z.

**El 4 va antes que el 5 a propósito.** Un cobro recibido por el mismo importe que un ticket en espera es dudoso: puede
ser el pago de ese ticket. Si los tickets se cancelaran primero, la duda desaparecería y se facturaría de más.

Si cualquier paso falla, se deshace todo y el turno sigue abierto. En `esperado_cambio`, además, se anota en la
auditoría que el cajero vio cuánto cambió.

## Si se corta la luz

| Cuándo | Cómo queda | Qué pasa al volver |
| :--- | :--- | :--- |
| **Antes de que termine la transacción** | Nada guardado: ni cierre, ni facturas pedidas, ni tickets cancelados | El turno sigue abierto. Hay que contar otra vez: lo escrito estaba en la memoria de la pantalla |
| **Después de guardar, antes de la copia** | Turno cerrado, sin copia | Al arrancar, `AnotarZSinBackup` (`backend/internal/backups/servicio/arranque.go`) lo detecta y sale el aviso «El último backup no se pudo crear.». **No la rehace**: hay que tocar «Hacer una copia ahora», en Configuración. El Z impreso, como en la fila que sigue |
| **Después de la copia, antes de imprimir** | Turno cerrado y copiado | El Z sale solo si pasaron menos de 120 segundos desde el cierre. Si no, se reimprime con `F6` |
| **Con facturas pedidas** | Quedan en la cola | Siguen solas |

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve el cajero |
| :--- | :--- | :--- |
| **Sin internet** | El cierre no la usa. Las facturas y la subida a Google Drive esperan | Cierra normal |
| **No llega la respuesta del cierre** | Pudo cerrar o no. La pantalla no reintenta sola | «No sabemos si el turno se cerró. Tocá Reintentar…». Al tocarlo consulta el turno: si ya no está abierto, lo dice y no manda otro cierre |
| **Se repite el pedido** | No cierra dos veces: ya no hay turno abierto | «El turno ya estaba cerrado». Desde otro lado, el servidor contesta «Primero abrí el turno.» |
| **Entró o salió efectivo entre el resumen y «Cerrar el turno»** | `esperado_cambio` | «Todavía no se puede cerrar», con cuánto cambió |
| **Falla la lista de facturas** | La pantalla cierra sin decir cuáles vio, y el servidor pide las de todos los cobros sin dudas | Un aviso |
| **Falla la copia** | El cierre vale | «No se pudo hacer la copia. Probá de nuevo desde Configuración.» |
| **Falta la contraseña de las copias** | Cierra, pero no hay copia | «Falta la contraseña de las copias: cargala en Configuración.» |
| **Impresora apagada** | Reintenta 120 segundos y descarta | La ventana dice «El cierre se mandó a imprimir.»: no sabe si salió. Se reimprime con `F6`, aun sin turno abierto |
| **Un QR de una deuda se pasó a mano, se cerró la caja y el pago entró después** | No se anota otra vez: se une al cobro a mano si lo hubo, o queda como pago tardío | Si se unió, nada. Si quedó como pago tardío, un aviso al abrir el turno siguiente ([cobro de cuenta con Mercado Pago](cobro-de-cuenta-integrado.md)) |

Una transferencia que alguien esperaba para una deuda **no** frena el cierre: solo se avisa.

Un ticket abierto desde un celular frena el cierre igual que cualquier ticket en curso (`ticket_en_curso`, 409). La PC muestra
qué celular lo tiene (`GET /api/caja/tickets-celular`, solo lectura; la pantalla lo consulta cada 3 s) y deja cancelarlo con
motivo, sin PIN. Con un pago de Mercado Pago sin resolver, «Cancelar igual» cancela igual; un pago ya usado en otra venta se
cancela y la PC avisa una sola vez. Detalle en [venta desde el celular](venta-desde-celular.md).

## Ventas sin sistema

El resumen trae `sin_sistema` cuando en el turno se pasaron ventas hechas sin conexión (RN-28): cantidad, total por medio y el
efectivo que ya se había contado en un cierre anterior. Ya están sumadas en lo demás y el esperado no cambia. Sale también en el
papel. Lo que falta pasar lo dice `GET /api/caja/ventas-en-celulares`: es un aviso, no traba el cierre.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Algo nuevo que frene el cierre | `CerrarZViendo`, la consulta en `backend/internal/contabilidad/adaptadores/sqlite/cierres.go` y el texto en `backend/internal/contabilidad/dominio/errores.go` |
| Algo nuevo que pase al cerrar | Si es de otro módulo, un método `Con…` conectado en `run`. Dentro de la transacción solo se escribe en la base: nada de red ni impresora |
| Qué facturas se piden | `backend/internal/pagos/servicio/facturas_cierre.go` |
| Qué tickets en espera se cancelan | `backend/internal/pos/servicio/cierre_espera.go` |
| La ventana | `frontend/src/components/ModalDeclaracion.svelte` y `frontend/src/components/cierre/` |
| Qué refresca la caja al cerrar | `alCerrarZ`, en `frontend/src/stores/operacionesCaja.svelte.ts` |
| El papel del Z | `backend/internal/hardware/dominio/` |

## Pruebas que lo cuidan

- `backend/internal/contabilidad/servicio/cierres_test.go`: ventas abiertas o a medio cobrar, el esperado que cambia
  y el doble cierre (`TestCierreZ_Doble`). La deuda con QR se prueba en `cobro_integrado_test.go`
  (`backend/internal/contabilidad/adaptadores/http/`) y los lotes, en
  `backend/internal/contabilidad/dominio/cierre_test.go`.
- `backend/internal/contabilidad/servicio/cierres_backup_test.go`: que la copia nunca frene el cierre.
- `backend/cmd/server/fallas_backup_z_test.go`: el corte entre el cierre y la copia (`TestFallas_CorteEntreZYBackup`).
- `backend/cmd/server/cierre_cobros_test.go` y `backend/internal/pagos/servicio/facturas_cierre_test.go`: las facturas
  que se piden.
- `backend/internal/pos/servicio/cierre_espera_test.go`: los tickets en espera.
- `frontend/src/lib/cierre.test.ts`, `cierreCobros.test.ts` y `volverAlCierre.test.ts`.
- `frontend/e2e/caja-cierre.spec.ts` y `cierre-cobros.spec.ts`: la ventana completa.
